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
  failedStoreIds,
  failedReviewIds,
  ownedStoreJob,
  ownedReviewJob,
} from './ownedEnrich.js'
import {
  ensureGenreHooks,
  runGenreEnrich,
  cancelGenreEnrich,
  peekGenreCache,
  failedGenreIds,
  ownedGenreJob,
} from './genreEnrich.js'
import { missingGenreIdsFromMap } from './genreCache.js'
import { filterIgnored } from './enrichIgnore.js'
import { isClassifiedFail } from './failKind.js'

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

export function ensureTaskSystem() {
  if (!bound) {
    bound = true
    registerTaskRunner('store', {
      run: (task) => runStoreEnrich(task.ids, task.cc),
      cancel: () => cancelStoreEnrich(),
    })
    registerTaskRunner('review', {
      run: (task) => runReviewEnrich(task.ids, task.cc),
      cancel: () => cancelReviewEnrich(),
    })
    registerTaskRunner('genre', {
      run: (task) => runGenreEnrich(task.ids, task.cc),
      cancel: () => cancelGenreEnrich(),
    })
  }
  ensureOwnedEnrichHooks()
  ensureGenreHooks()
  initTaskCenter()
}

export async function enqueueStoreTask(accountId, ids, cc, opts = {}) {
  ensureTaskSystem()
  const all = (ids || []).map(Number).filter(id => id > 0)
  if (!all.length) return enqueueTask({ type: 'store', accountId, ids: [], cc, silent: opts.silent })
  await peekStoreCache(all, cc)
  const raw = opts.failedOnly ? failedStoreIds(all) : (opts.force || opts.resume ? all : needStoreIds(all))
  const target = filterIgnored('store', raw, accountId)
  return enqueueTask({
    type: 'store',
    accountId,
    ids: target,
    cc,
    silent: opts.silent,
    resume: opts.resume,
  })
}

export async function enqueueReviewTask(accountId, ids, cc, opts = {}) {
  ensureTaskSystem()
  const all = (ids || []).map(Number).filter(id => id > 0)
  if (!all.length) return enqueueTask({ type: 'review', accountId, ids: [], cc, silent: opts.silent })
  await peekReviewCache(all, cc)
  const raw = opts.failedOnly ? failedReviewIds(all) : (opts.force || opts.resume ? all : needReviewIds(all))
  const target = filterIgnored('review', raw, accountId)
  return enqueueTask({
    type: 'review',
    accountId,
    ids: target,
    cc,
    silent: opts.silent,
    resume: opts.resume,
  })
}

export async function enqueueGenreTask(accountId, ids, cc, opts = {}) {
  ensureTaskSystem()
  const all = (ids || []).map(Number).filter(id => id > 0)
  if (!all.length) return enqueueTask({ type: 'genre', accountId, ids: [], cc, silent: opts.silent })
  await peekGenreCache(all, cc)
  const raw = opts.failedOnly ? failedGenreIds(all) : (opts.force || opts.resume ? all : needGenreIds(all))
  const target = filterIgnored('genre', raw, accountId)
  return enqueueTask({
    type: 'genre',
    accountId,
    ids: target,
    cc,
    silent: opts.silent,
    resume: opts.resume,
  })
}
