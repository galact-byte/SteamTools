import {
  enqueueTask,
  initTaskCenter,
  registerTaskRunner,
} from './taskCenter.js'
import {
  ensureOwnedEnrichHooks,
  runStoreEnrich,
  runReviewEnrich,
  cancelStoreEnrich,
  cancelReviewEnrich,
  peekStoreCache,
  peekReviewCache,
  peekStoreFallbacks,
  peekReviewFallbacks,
  failedStoreIds,
  failedReviewIds,
  storeItemOf,
  reviewItemOf,
  storeSilentBlocked,
  reviewSilentBlocked,
} from './ownedEnrich.js'
import {
  ensureGenreHooks,
  peekGenreCache,
  peekGenreFallbacks,
  failedGenreIds,
  ownedGenreJob,
} from './genreEnrich.js'
import { missingGenreIdsFromMap } from './genreCache.js'
import { filterIgnored } from './enrichIgnore.js'
import { groupIdsByCc } from './familyLibrary.js'
import { isClassifiedFail } from './failKind.js'
import { ensureCompareJobs } from './compareJobs.js'
import {
  GLOBAL_TASK_ACCOUNT,
  catalogGroupsFromAccounts,
  filterGroupsIgnored,
  needGroupsFrom,
  attachGenreNeed,
  uniqueIdsFromGroups,
  pairCountOfGroups,
  groupHint,
} from './storeCatalog.js'

let bound = false

function needStoreIds(ids, cc) {
  return (ids || []).filter(id => {
    const it = storeItemOf(id, cc)
    if (isClassifiedFail(it)) return false
    if (it && !it.pending && !it.priceFailed) return false
    return !it || it.priceFailed || it.pending
  })
}

function needReviewIds(ids, cc) {
  return (ids || []).filter(id => {
    const it = reviewItemOf(id, cc)
    if (isClassifiedFail(it)) return false
    return !it || it.reviewFailed || it.pending
  })
}

function needGenreIds(ids) {
  return missingGenreIdsFromMap(ids, ownedGenreJob.map).filter(id => {
    const rec = ownedGenreJob.map[id] || ownedGenreJob.map[String(id)]
    return !isClassifiedFail(rec)
  })
}

async function peekGroups(groups, kind) {
  for (const [cc, ids] of Object.entries(groups || {})) {
    if (!ids?.length) continue
    if (kind === 'review') await peekReviewCache(ids, cc)
    else {
      await peekStoreCache(ids, cc)
      await peekGenreCache(ids, cc)
    }
  }
}

function pageGroups(ids, cc, opts) {
  if (opts.ccById) return groupIdsByCc(ids, opts.ccById, cc)
  return { [String(cc || 'CN').toUpperCase()]: ids }
}

function workGroups(ids, cc, opts, kind) {
  const catalog = catalogGroupsFromAccounts(opts.accounts || [])
  if (opts.failedOnly) {
    const groups = pageGroups(ids, cc, opts)
    return filterGroupsIgnored(groups, opts.accounts || [], kind)
  }
  if (pairCountOfGroups(catalog)) {
    return filterGroupsIgnored(catalog, opts.accounts || [], kind)
  }
  return filterGroupsIgnored(pageGroups(ids, cc, opts), opts.accounts || [], kind)
}

export function ensureTaskSystem() {
  if (!bound) {
    bound = true
    registerTaskRunner('store', {
      run: (task) => runStoreEnrich(task.ids, task.cc, undefined, task.storeCcGroups),
      cancel: () => cancelStoreEnrich(),
    })
    registerTaskRunner('review', {
      run: (task) => runReviewEnrich(task.ids, task.cc, undefined, task.storeCcGroups),
      cancel: () => cancelReviewEnrich(),
    })
    registerTaskRunner('genre', {
      run: (task) => runStoreEnrich(task.ids, task.cc, undefined, task.storeCcGroups),
      cancel: () => cancelStoreEnrich(),
    })
  }
  ensureOwnedEnrichHooks()
  ensureGenreHooks()
  ensureCompareJobs()
  initTaskCenter()
}

async function peekCurrentPage(ids, cc, opts, kind) {
  if (!ids?.length) return
  const groups = pageGroups(ids, cc, opts)
  await peekGroups(groups, kind)
  if (!opts.ccById) {
    if (kind === 'review') await peekReviewFallbacks(ids, opts.extraCcs || [], cc)
    else {
      await peekStoreFallbacks(ids, opts.extraCcs || [], cc)
      await peekGenreFallbacks(ids, opts.extraCcs || [], cc)
    }
  }
}

export async function enqueueStoreTask(accountId, ids, cc, opts = {}) {
  ensureTaskSystem()
  if (opts.silent && !opts.force && !opts.failedOnly && !opts.resume && storeSilentBlocked()) return null
  const pageIds = (ids || []).map(Number).filter(id => id > 0)
  await peekCurrentPage(pageIds, cc, opts, 'store')
  const catalog = workGroups(pageIds, cc, opts, 'store')
  await peekGroups(catalog, 'store')
  let need = opts.failedOnly
    ? needGroupsFrom(catalog, (list, groupCc) => {
      const failed = failedStoreIds(list, groupCc)
      return [...new Set([...failed, ...failedGenreIds(list)])]
    })
    : (opts.force || opts.resume
      ? catalog
      : attachGenreNeed(
        needGroupsFrom(catalog, needStoreIds),
        needGenreIds(uniqueIdsFromGroups(catalog)),
        cc,
        catalog,
      ))
  if (!opts.failedOnly) need = filterGroupsIgnored(need, opts.accounts || [], 'store')
  return enqueueTask({
    type: 'store',
    accountId: GLOBAL_TASK_ACCOUNT,
    ids: uniqueIdsFromGroups(need),
    cc,
    silent: opts.silent,
    resume: opts.resume,
    summary: groupHint(need),
    filtered: true,
    storeCcGroups: need,
  })
}

export async function enqueueReviewTask(accountId, ids, cc, opts = {}) {
  ensureTaskSystem()
  if (opts.silent && !opts.force && !opts.failedOnly && !opts.resume && reviewSilentBlocked()) return null
  const pageIds = (ids || []).map(Number).filter(id => id > 0)
  await peekCurrentPage(pageIds, cc, opts, 'review')
  const catalog = workGroups(pageIds, cc, opts, 'review')
  await peekGroups(catalog, 'review')
  const need = opts.failedOnly
    ? needGroupsFrom(catalog, failedReviewIds)
    : (opts.force || opts.resume ? catalog : needGroupsFrom(catalog, needReviewIds))
  const filtered = opts.failedOnly ? need : filterGroupsIgnored(need, opts.accounts || [], 'review')
  return enqueueTask({
    type: 'review',
    accountId: GLOBAL_TASK_ACCOUNT,
    ids: uniqueIdsFromGroups(filtered),
    cc,
    silent: opts.silent,
    resume: opts.resume,
    summary: groupHint(filtered),
    filtered: true,
    storeCcGroups: filtered,
  })
}

export async function enqueueGenreTask(accountId, ids, cc, opts = {}) {
  if (!opts.failedOnly) return enqueueStoreTask(accountId, ids, cc, opts)
  ensureTaskSystem()
  const pageIds = (ids || []).map(Number).filter(id => id > 0)
  if (!pageIds.length) return enqueueTask({ type: 'store', accountId: GLOBAL_TASK_ACCOUNT, ids: [], cc, silent: opts.silent })
  await peekGenreCache(pageIds, cc)
  await peekGenreFallbacks(pageIds, opts.extraCcs || [], cc)
  const target = filterIgnored('genre', failedGenreIds(pageIds), accountId)
  const groups = groupIdsByCc(target, opts.ccById, cc)
  return enqueueTask({
    type: 'store',
    accountId: GLOBAL_TASK_ACCOUNT,
    ids: target,
    cc,
    silent: opts.silent,
    resume: opts.resume,
    summary: groupHint(groups),
    filtered: true,
    storeCcGroups: groups,
  })
}
