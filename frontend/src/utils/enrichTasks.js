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
  ownedStoreJob,
  ownedReviewJob,
} from './ownedEnrich.js'
import {
  ensureGenreHooks,
  peekGenreCache,
  peekGenreFallbacks,
  failedGenreIds,
  ownedGenreJob,
} from './genreEnrich.js'
import { missingGenreIdsFromMap } from './genreCache.js'
import { filterIgnored, filterIgnoredStoreOrGenre } from './enrichIgnore.js'
import { groupIdsByCc } from './familyLibrary.js'
import { isClassifiedFail } from './failKind.js'
import { ensureCompareJobs } from './compareJobs.js'

let bound = false

function needStoreIds(ids) {
  return (ids || []).filter(id => {
    const it = ownedStoreJob.map[id]
    if (isClassifiedFail(it)) return false
    return !it || it.priceFailed || it.pending || it.unsupported
  })
}

function needReviewIds(ids) {
  return (ids || []).filter(id => {
    const it = ownedReviewJob.map[id]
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

function unionIds(a, b) {
  return [...new Set([...(a || []), ...(b || [])])]
}

function needEnrichIds(ids) {
  return unionIds(needStoreIds(ids), needGenreIds(ids))
}

function failedEnrichIds(ids) {
  return unionIds(failedStoreIds(ids), failedGenreIds(ids))
}

function dropFallbackStoreHits(ids, ccById) {
  const next = { ...ownedStoreJob.map }
  let changed = false
  for (const id of ids) {
    const want = String(ccById?.[id] || ccById?.[String(id)] || '').toUpperCase()
    const it = next[id]
    const got = String(it?.cacheCc || '').toUpperCase()
    if (it?.fallbackCache && got && want && got !== want) {
      delete next[id]
      changed = true
    }
  }
  if (changed) ownedStoreJob.map = next
}

function taskHint(target, familyIds) {
  if (!familyIds?.length) return ''
  const fam = new Set(familyIds.map(Number))
  const familyNeed = target.filter(id => fam.has(id)).length
  return `自己缺${target.length - familyNeed} · 家庭缺${familyNeed} · 实际请求${target.length}`
}

export function ensureTaskSystem() {
  if (!bound) {
    bound = true
    registerTaskRunner('store', {
      run: (task) => runStoreEnrich(task.ids, task.cc, undefined, task.storeCcGroups),
      cancel: () => cancelStoreEnrich(),
    })
    registerTaskRunner('review', {
      run: (task) => runReviewEnrich(task.ids, task.cc),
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

export async function enqueueStoreTask(accountId, ids, cc, opts = {}) {
  ensureTaskSystem()
  const all = (ids || []).map(Number).filter(id => id > 0)
  if (!all.length) return enqueueTask({ type: 'store', accountId, ids: [], cc, silent: opts.silent })
  const groups = opts.ccById ? groupIdsByCc(all, opts.ccById, cc) : null
  if (opts.ccById) {
    for (const [groupCc, groupIds] of Object.entries(groups || {})) {
      await peekStoreCache(groupIds, groupCc)
      await peekGenreCache(groupIds, groupCc)
    }
    dropFallbackStoreHits(all, opts.ccById)
  } else {
    await peekStoreCache(all, cc)
    await peekStoreFallbacks(all, opts.extraCcs || [], cc)
    await peekGenreCache(all, cc)
    await peekGenreFallbacks(all, opts.extraCcs || [], cc)
  }
  const raw = opts.failedOnly ? failedEnrichIds(all) : (opts.force || opts.resume ? all : needEnrichIds(all))
  const target = filterIgnoredStoreOrGenre(raw, accountId)
  return enqueueTask({
    type: 'store',
    accountId,
    ids: target,
    cc,
    silent: opts.silent,
    resume: opts.resume,
    summary: taskHint(target, opts.familyIds),
    filtered: true,
    storeCcGroups: opts.ccById ? groupIdsByCc(target, opts.ccById, cc) : null,
  })
}

export async function enqueueReviewTask(accountId, ids, cc, opts = {}) {
  ensureTaskSystem()
  const all = (ids || []).map(Number).filter(id => id > 0)
  if (!all.length) return enqueueTask({ type: 'review', accountId, ids: [], cc, silent: opts.silent })
  await peekReviewCache(all, cc)
  await peekReviewFallbacks(all, opts.extraCcs || [], cc)
  const raw = opts.failedOnly ? failedReviewIds(all) : (opts.force || opts.resume ? all : needReviewIds(all))
  const target = filterIgnored('review', raw, accountId)
  return enqueueTask({
    type: 'review',
    accountId,
    ids: target,
    cc,
    silent: opts.silent,
    resume: opts.resume,
    summary: taskHint(target, opts.familyIds),
  })
}

export async function enqueueGenreTask(accountId, ids, cc, opts = {}) {
  if (!opts.failedOnly) return enqueueStoreTask(accountId, ids, cc, opts)
  ensureTaskSystem()
  const all = (ids || []).map(Number).filter(id => id > 0)
  if (!all.length) return enqueueTask({ type: 'genre', accountId, ids: [], cc, silent: opts.silent })
  await peekGenreCache(all, cc)
  await peekGenreFallbacks(all, opts.extraCcs || [], cc)
  const target = filterIgnored('genre', failedGenreIds(all), accountId)
  return enqueueTask({
    type: 'genre',
    accountId,
    ids: target,
    cc,
    silent: opts.silent,
    resume: opts.resume,
    summary: taskHint(target, opts.familyIds),
    filtered: true,
    storeCcGroups: opts.ccById ? groupIdsByCc(target, opts.ccById, cc) : null,
  })
}
