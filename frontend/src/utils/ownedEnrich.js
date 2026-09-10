import { reactive } from 'vue'
import {
  EnrichStorePrices,
  EnrichAppReviews,
  CancelOwnedEnrich,
  RefreshOwnedStore,
  RefreshOwnedReview,
  PeekCachedStorePrices,
  PeekCachedAppReviews,
  GetNetworkSettings,
} from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { logApp } from './errorLog.js'
import { parseReviewPercent } from './appIdList.js'
import {
  mergePriceFields,
  logPriceEnrichStart,
} from './storePrices.js'
import { ensureGenreHooks, isGenreFailed, genresOf, ownedGenreJob, peekGenreCache, flushGenreProgress } from './genreEnrich.js'
import { persistGenreCacheNow } from './genreCache.js'
import { notifyTaskProgress, notifyTaskFinished, formatOutcomeSummary } from './taskCenter.js'
import { rememberGameNames } from './gameNameIndex.js'
import { isClassifiedFail, FAIL_KIND_REQUEST, REQUEST_LABEL, FETCH_FAIL_LABEL } from './failKind.js'
import { enrichKey, pairCountOfGroups, uniqueIdsFromGroups } from './storeCatalog.js'
import { createEnrichUiBatch } from './enrichUiBatch.js'

export const ownedStoreJob = reactive({
  busy: false,
  progress: null,
  map: {},
  cc: '',
  summary: '',
  kind: '',
  cancelRequested: false,
})

export const ownedReviewJob = reactive({
  busy: false,
  progress: null,
  map: {},
  cc: '',
  summary: '',
  kind: '',
  cancelRequested: false,
})

let hooked = false
let storeSilentCoolUntil = 0
let reviewSilentCoolUntil = 0
const SILENT_RATE_COOL_MS = 15 * 60 * 1000
let storeProgressBase = 0
let storeProgressTotal = 0
let storeApplyCc = ''
let reviewProgressBase = 0
let reviewProgressTotal = 0
let reviewApplyCc = ''
let storeUiPatch = {}
let storeUiItems = []
let storeUiProgress = null
let reviewUiPatch = {}
let reviewUiItems = []
let reviewUiProgress = null
const storeUi = createEnrichUiBatch(applyQueuedStoreProgress)
const reviewUi = createEnrichUiBatch(applyQueuedReviewProgress)

function mergeKeyedInto(target, items, cc) {
  for (const it of items || []) {
    if (it?.appId == null || it.pending) continue
    const itemCc = String(it.cacheCc || cc || 'CN').toUpperCase()
    target[enrichKey(it.appId, itemCc)] = { ...it, cacheCc: itemCc }
  }
  return target
}

function applyQueuedStoreProgress() {
  const patch = storeUiPatch
  const items = storeUiItems
  const progress = storeUiProgress
  storeUiPatch = {}
  storeUiItems = []
  storeUiProgress = null
  if (Object.keys(patch).length) {
    rememberGameNames(items)
    ownedStoreJob.map = { ...ownedStoreJob.map, ...patch }
  }
  if (progress) {
    ownedStoreJob.progress = progress
    notifyTaskProgress('store', { ...progress, items })
  }
}

function applyQueuedReviewProgress() {
  const patch = reviewUiPatch
  const items = reviewUiItems
  const progress = reviewUiProgress
  reviewUiPatch = {}
  reviewUiItems = []
  reviewUiProgress = null
  if (Object.keys(patch).length) {
    ownedReviewJob.map = { ...ownedReviewJob.map, ...patch }
  }
  if (progress) {
    ownedReviewJob.progress = progress
    notifyTaskProgress('review', { ...progress, items })
  }
}

function flushStoreProgress() {
  storeUi.flush()
}

function flushReviewProgress() {
  reviewUi.flush()
}

function jobWarn(warning) {
  const s = String(warning || '')
  if (/限流|无法连接|网络/.test(s)) return s
  return ''
}

function isRateLimitWarn(text) {
  return /限流/.test(String(text || ''))
}

function armStoreSilentCool() {
  storeSilentCoolUntil = Date.now() + SILENT_RATE_COOL_MS
}

function armReviewSilentCool() {
  reviewSilentCoolUntil = Date.now() + SILENT_RATE_COOL_MS
}

export function storeSilentBlocked() {
  return Date.now() < storeSilentCoolUntil
}

export function reviewSilentBlocked() {
  return Date.now() < reviewSilentCoolUntil
}

export function storeItemOf(appId, cc) {
  const id = Number(appId)
  if (cc) {
    const keyed = ownedStoreJob.map[enrichKey(id, cc)]
    if (keyed) return keyed
  }
  const legacy = ownedStoreJob.map[id] || ownedStoreJob.map[String(id)]
  if (!legacy) return null
  if (!cc || !legacy.cacheCc) return legacy
  if (String(legacy.cacheCc).toUpperCase() === String(cc).toUpperCase()) return legacy
  return null
}

export function reviewItemOf(appId, cc) {
  const id = Number(appId)
  if (cc) {
    const keyed = ownedReviewJob.map[enrichKey(id, cc)]
    if (keyed) return keyed
  }
  const legacy = ownedReviewJob.map[id] || ownedReviewJob.map[String(id)]
  if (!legacy) return null
  if (!cc || !legacy.cacheCc) return legacy
  if (String(legacy.cacheCc).toUpperCase() === String(cc).toUpperCase()) return legacy
  return null
}

function mapPairProgress(data, base, total) {
  const current = base + (Number(data?.current) || 0)
  const all = total || Number(data?.total) || 0
  return {
    ...data,
    current,
    total: all,
    pending: Math.max(0, all - current),
  }
}

export function ensureOwnedEnrichHooks() {
  if (hooked) return
  hooked = true
  EventsOn('store-price-progress', (data) => {
    if (!data) return
    if (data.items?.length) {
      mergeKeyedInto(storeUiPatch, data.items, storeApplyCc)
      storeUiItems.push(...data.items)
      storeUi.bump()
    }
    if (ownedStoreJob.busy) {
      const mapped = mapPairProgress(data, storeProgressBase, storeProgressTotal)
      ownedStoreJob.progress = mapped
      storeUiProgress = mapped
      notifyTaskProgress('store', mapped)
    }
  })
  EventsOn('store-review-progress', (data) => {
    if (!data) return
    if (data.items?.length) {
      mergeKeyedInto(reviewUiPatch, data.items, reviewApplyCc)
      reviewUiItems.push(...data.items)
      reviewUi.bump()
    }
    if (ownedReviewJob.busy) {
      const mapped = mapPairProgress(data, reviewProgressBase, reviewProgressTotal)
      ownedReviewJob.progress = mapped
      reviewUiProgress = mapped
      notifyTaskProgress('review', mapped)
    }
  })
  ensureGenreHooks()
}

export async function logProxyUsage(page, action) {
  try {
    const s = await GetNetworkSettings()
    logApp('info', page, action, `使用网络出口 ${s?.proxyLabel || s?.proxyUrl || '直连'}`)
  } catch { /* ignore */ }
}

export function mergeReviewFields(game, detail) {
  if (!detail || detail.pending) return game
  return {
    ...game,
    totalReviews: detail.totalReviews || 0,
    totalPositive: detail.totalPositive || 0,
    totalNegative: detail.totalNegative || 0,
    positivePercent: detail.positivePercent || '',
    reviewScore: detail.reviewScore || '',
    reviewFailed: !!detail.reviewFailed,
    reviewFailReason: detail.failReason || '',
    reviewFailKind: detail.failKind || '',
    reviewCachedAt: detail.cachedAt || '',
    reviewRate: parseReviewPercent(detail.positivePercent),
    reviewCacheCc: detail.cacheCc || '',
    reviewFallback: !!detail.fallbackCache,
  }
}

export function reviewMapFromItems(items) {
  const map = {}
  for (const it of items || []) {
    if (it?.appId == null || it.pending) continue
    map[it.appId] = it
  }
  return map
}

function applyKeyedItems(map, items, cc) {
  return mergeKeyedInto({ ...map }, items, cc)
}

function applyStoreItems(items, cc) {
  rememberGameNames(items)
  ownedStoreJob.map = applyKeyedItems(ownedStoreJob.map, items, cc)
}

function applyReviewItems(items, cc) {
  ownedReviewJob.map = applyKeyedItems(ownedReviewJob.map, items, cc)
}

export async function peekStoreCache(ids, cc) {
  if (!ids?.length) return
  if (!ownedStoreJob.cc) ownedStoreJob.cc = cc
  try {
    const data = await PeekCachedStorePrices(ids.join(','), cc || 'CN')
    applyStoreItems(data?.items || [], cc)
  } catch { /* ignore */ }
}

export async function peekReviewCache(ids, cc) {
  if (!ids?.length) return
  ownedReviewJob.cc = cc
  try {
    const data = await PeekCachedAppReviews(ids.join(','), cc || 'CN')
    applyReviewItems(data?.items || [], cc)
  } catch { /* ignore */ }
}

function storeHit(it) {
  if (!it || it.pending || it.priceFailed || it.unsupported) return false
  return !!(it.isFree || it.price || it.priceCents)
}

function reviewHit(it) {
  return !!(it && !it.pending && !it.reviewFailed)
}

function fallbackCcs(extraCcs, preferredCc) {
  const pref = String(preferredCc || 'CN').toUpperCase()
  return [...new Set((extraCcs || []).map(c => String(c || '').toUpperCase()).filter(c => c && c !== pref))]
}

function applyStoreFallback(items, preferredCc) {
  rememberGameNames(items)
  const next = { ...ownedStoreJob.map }
  for (const it of items || []) {
    if (!storeHit(it)) continue
    const k = enrichKey(it.appId, preferredCc)
    if (storeHit(next[k])) continue
    next[k] = { ...it, cacheCc: preferredCc, fallbackCache: true }
  }
  ownedStoreJob.map = next
}

function applyReviewFallback(items, preferredCc) {
  const next = { ...ownedReviewJob.map }
  for (const it of items || []) {
    if (!reviewHit(it)) continue
    const k = enrichKey(it.appId, preferredCc)
    if (reviewHit(next[k])) continue
    next[k] = { ...it, cacheCc: preferredCc, fallbackCache: true }
  }
  ownedReviewJob.map = next
}

export async function peekStoreFallbacks(ids, extraCcs, preferredCc) {
  for (const cc of fallbackCcs(extraCcs, preferredCc)) {
    const missing = (ids || []).filter(id => !storeHit(storeItemOf(id, preferredCc)))
    if (!missing.length) return
    try {
      const data = await PeekCachedStorePrices(missing.join(','), cc)
      applyStoreFallback(data?.items || [], preferredCc)
    } catch { /* ignore */ }
  }
}

export async function peekReviewFallbacks(ids, extraCcs, preferredCc) {
  for (const cc of fallbackCcs(extraCcs, preferredCc)) {
    const missing = (ids || []).filter(id => !reviewHit(reviewItemOf(id, preferredCc)))
    if (!missing.length) return
    try {
      const data = await PeekCachedAppReviews(missing.join(','), cc)
      applyReviewFallback(data?.items || [], preferredCc)
    } catch { /* ignore */ }
  }
}

function storeGroupsOf(ids, cc, groups) {
  if (groups && typeof groups === 'object' && Object.keys(groups).length) {
    const out = {}
    const idSet = new Set((ids || []).map(Number))
    for (const [k, list] of Object.entries(groups)) {
      const keep = (list || []).map(Number).filter(id => idSet.has(id))
      if (keep.length) out[String(k).toUpperCase()] = keep
    }
    if (Object.keys(out).length) return out
  }
  return { [String(cc || 'CN').toUpperCase()]: ids }
}

function dropPendingKeys(map, groups, kind) {
  const next = { ...map }
  for (const [cc, ids] of Object.entries(groups || {})) {
    for (const id of ids || []) {
      const k = enrichKey(id, cc)
      const cur = next[k]
      if (isClassifiedFail(cur)) continue
      if (kind === 'review') {
        if (!cur || cur.reviewFailed || cur.pending) delete next[k]
        continue
      }
      if (!cur || cur.priceFailed || cur.pending || cur.unsupported) delete next[k]
    }
  }
  return next
}

export async function runStoreEnrich(ids, cc, toast, groups) {
  const work = storeGroupsOf(ids, cc, groups)
  const pairs = pairCountOfGroups(work)
  if (!pairs || ownedStoreJob.busy) return
  if (!ownedStoreJob.cc) ownedStoreJob.cc = cc
  ownedStoreJob.summary = ''
  ownedStoreJob.kind = ''
  ownedStoreJob.cancelRequested = false
  ownedStoreJob.map = dropPendingKeys(ownedStoreJob.map, work, 'store')
  ownedStoreJob.busy = true
  ownedGenreJob.busy = true
  storeProgressBase = 0
  storeProgressTotal = pairs
  storeApplyCc = ''
  ownedStoreJob.progress = {
    current: 0,
    total: pairs,
    failed: 0,
    message: `正在补全商店信息（含标签）：已完成 0/${pairs}，失败0个`,
  }
  logPriceEnrichStart('owned', pairs, '拥有游戏（含标签）')
  await logProxyUsage('owned', '商店信息（含标签）')
  let lastData = null
  try {
    for (const [groupCc, groupIds] of Object.entries(work)) {
      if (ownedStoreJob.cancelRequested) break
      storeApplyCc = groupCc
      const data = await EnrichStorePrices(groupIds.join(','), groupCc || cc || 'CN')
      flushStoreProgress()
      flushGenreProgress()
      applyStoreItems(data?.items || [], groupCc)
      await peekGenreCache(groupIds, groupCc || cc)
      lastData = data
      storeProgressBase += groupIds.length
      if (data?.kind === 'network') break
    }
    finishStoreJob(work, lastData)
    return
  } catch (e) {
    logApp('warn', 'owned', '商店信息', e?.message || String(e))
  }
  finishStoreJob(work, lastData)
}

export async function runReviewEnrich(ids, cc, toast, groups) {
  const work = storeGroupsOf(ids, cc, groups)
  const pairs = pairCountOfGroups(work)
  if (!pairs || ownedReviewJob.busy) return
  ownedReviewJob.cc = cc
  ownedReviewJob.summary = ''
  ownedReviewJob.kind = ''
  ownedReviewJob.cancelRequested = false
  ownedReviewJob.map = dropPendingKeys(ownedReviewJob.map, work, 'review')
  ownedReviewJob.busy = true
  reviewProgressBase = 0
  reviewProgressTotal = pairs
  reviewApplyCc = ''
  ownedReviewJob.progress = {
    current: 0,
    total: pairs,
    failed: 0,
    message: `正在补全评测数据：已完成 0/${pairs}，失败0个`,
  }
  logApp('info', 'owned', '评测数据', `开始补全拥有游戏评测，共${pairs}个区服请求`)
  await logProxyUsage('owned', '评测数据')
  let lastData = null
  try {
    for (const [groupCc, groupIds] of Object.entries(work)) {
      if (ownedReviewJob.cancelRequested) break
      reviewApplyCc = groupCc
      const data = await EnrichAppReviews(groupIds.join(','), groupCc || cc || 'CN')
      flushReviewProgress()
      applyReviewItems(data?.items || [], groupCc)
      lastData = data
      reviewProgressBase += groupIds.length
      if (data?.kind === 'network') break
    }
    finishReviewJob(work, lastData)
    return
  } catch (e) {
    logApp('warn', 'owned', '评测数据', e?.message || String(e))
  }
  finishReviewJob(work, lastData)
}

function finishStoreJob(groups, data) {
  flushStoreProgress()
  flushGenreProgress()
  persistGenreCacheNow()
  const ids = uniqueIdsFromGroups(groups)
  const pairs = pairCountOfGroups(groups)
  const canceled = ownedStoreJob.cancelRequested
  if (data?.kind === 'network' && !canceled) {
    ownedStoreJob.busy = false
    ownedGenreJob.busy = false
    ownedStoreJob.kind = 'network'
    ownedStoreJob.summary = data.warning || '当前网络无法连接Steam商店，请检查代理配置'
    ownedStoreJob.progress = { current: 0, total: pairs, failed: 0, message: ownedStoreJob.summary }
    logApp('warn', 'owned', '商店信息', ownedStoreJob.summary)
    notifyTaskFinished('store', {
      kind: 'network',
      summary: ownedStoreJob.summary,
      total: pairs,
      success: 0,
      failed: pairs,
      failedList: ids,
      canceled: false,
    })
    return
  }
  const next = { ...ownedStoreJob.map }
  const rateLimited = !canceled && isRateLimitWarn(data?.warning)
  if (rateLimited) armStoreSilentCool()
  if (!canceled && !rateLimited) {
    for (const [cc, list] of Object.entries(groups || {})) {
      for (const id of list || []) {
        const k = enrichKey(id, cc)
        if (!next[k] || next[k].pending) {
          next[k] = { appId: id, cacheCc: cc, priceFailed: true, failReason: REQUEST_LABEL, failKind: FAIL_KIND_REQUEST }
        }
      }
    }
  }
  ownedStoreJob.map = next
  const failItems = failedStoreItemsFromGroups(groups)
  const progressed = Math.min(pairs, Number(ownedStoreJob.progress?.current) || 0)
  const processed = canceled ? Math.min(pairs, Math.max(failItems.length, progressed)) : pairs
  const ok = Math.max(0, processed - failItems.length)
  ownedStoreJob.busy = false
  ownedGenreJob.busy = false
  ownedStoreJob.kind = canceled ? '' : (data?.kind || '')
  ownedStoreJob.summary = canceled
    ? `已取消，已保存${ok}个，可继续补全`
    : (jobWarn(data?.warning) || formatOutcomeSummary(ok, failItems))
  ownedStoreJob.progress = {
    current: processed,
    total: pairs,
    failed: failItems.length,
    message: ownedStoreJob.summary,
  }
  logApp('info', 'owned', '商店信息', ownedStoreJob.summary)
  notifyTaskFinished('store', {
    kind: ownedStoreJob.kind,
    summary: ownedStoreJob.summary,
    total: pairs,
    success: ok,
    failed: failItems.length,
    failedList: failItems.map(f => f.appId),
    failedItems: failItems,
    canceled,
  })
  ownedStoreJob.cancelRequested = false
  ownedGenreJob.cancelRequested = false
}

function finishReviewJob(groups, data) {
  flushReviewProgress()
  const ids = uniqueIdsFromGroups(groups)
  const pairs = pairCountOfGroups(groups)
  const canceled = ownedReviewJob.cancelRequested
  if (data?.kind === 'network' && !canceled) {
    ownedReviewJob.busy = false
    ownedReviewJob.kind = 'network'
    ownedReviewJob.summary = data.warning || '当前网络无法连接Steam商店，请检查代理配置'
    ownedReviewJob.progress = { current: 0, total: pairs, failed: 0, message: ownedReviewJob.summary }
    logApp('warn', 'owned', '评测数据', ownedReviewJob.summary)
    notifyTaskFinished('review', {
      kind: 'network',
      summary: ownedReviewJob.summary,
      total: pairs,
      success: 0,
      failed: pairs,
      failedList: ids,
      canceled: false,
    })
    return
  }
  const next = { ...ownedReviewJob.map }
  const rateLimited = !canceled && isRateLimitWarn(data?.warning)
  if (rateLimited) armReviewSilentCool()
  if (!canceled && !rateLimited) {
    for (const [cc, list] of Object.entries(groups || {})) {
      for (const id of list || []) {
        const k = enrichKey(id, cc)
        if (!next[k] || next[k].pending) {
          next[k] = { appId: id, cacheCc: cc, reviewFailed: true, failReason: FETCH_FAIL_LABEL }
        }
      }
    }
  }
  ownedReviewJob.map = next
  const failItems = failedReviewItemsFromGroups(groups)
  const progressed = Math.min(pairs, Number(ownedReviewJob.progress?.current) || 0)
  const processed = canceled ? Math.min(pairs, Math.max(failItems.length, progressed)) : pairs
  const ok = Math.max(0, processed - failItems.length)
  ownedReviewJob.busy = false
  ownedReviewJob.kind = canceled ? '' : (data?.kind || '')
  ownedReviewJob.summary = canceled
    ? `已取消，已保存${ok}个，可继续补全`
    : (jobWarn(data?.warning) || formatOutcomeSummary(ok, failItems))
  ownedReviewJob.progress = {
    current: processed,
    total: pairs,
    failed: failItems.length,
    message: ownedReviewJob.summary,
  }
  logApp('info', 'owned', '评测数据', ownedReviewJob.summary)
  notifyTaskFinished('review', {
    kind: ownedReviewJob.kind,
    summary: ownedReviewJob.summary,
    total: pairs,
    success: ok,
    failed: failItems.length,
    failedList: failItems.map(f => f.appId),
    failedItems: failItems,
    canceled,
  })
  ownedReviewJob.cancelRequested = false
}

export function failedStoreIds(ids, cc) {
  return (ids || []).filter(id => {
    const it = storeItemOf(id, cc)
    return !!(it && (it.priceFailed || it.unsupported || it.failKind))
  })
}

export function failedStoreItems(ids, cc) {
  return failedStoreIds(ids, cc).map(id => {
    const it = storeItemOf(id, cc) || {}
    return {
      appId: id,
      cc: cc || it.cacheCc || '',
      name: it.name || '',
      reason: it.failReason || REQUEST_LABEL,
      failKind: it.failKind || '',
    }
  })
}

export function failedStoreItemsFromGroups(groups) {
  const out = []
  for (const [cc, ids] of Object.entries(groups || {})) {
    out.push(...failedStoreItems(ids, cc))
  }
  return out
}

export function failedReviewIds(ids, cc) {
  return (ids || []).filter(id => {
    const it = reviewItemOf(id, cc)
    return !!(it && (it.reviewFailed || it.failKind))
  })
}

export function failedReviewItems(ids, cc) {
  return failedReviewIds(ids, cc).map(id => {
    const it = reviewItemOf(id, cc) || {}
    return {
      appId: id,
      cc: cc || it.cacheCc || '',
      name: it.name || '',
      reason: it.failReason || FETCH_FAIL_LABEL,
      failKind: it.failKind || '',
    }
  })
}

export function failedReviewItemsFromGroups(groups) {
  const out = []
  for (const [cc, ids] of Object.entries(groups || {})) {
    out.push(...failedReviewItems(ids, cc))
  }
  return out
}

export async function cancelStoreEnrich() {
  ownedStoreJob.cancelRequested = true
  ownedGenreJob.cancelRequested = true
  try {
    await CancelOwnedEnrich('store')
  } catch { /* ignore */ }
}

export async function cancelReviewEnrich() {
  ownedReviewJob.cancelRequested = true
  try {
    await CancelOwnedEnrich('review')
  } catch { /* ignore */ }
}

export async function refreshOneStore(appId, cc, toast) {
  try {
    const data = await RefreshOwnedStore(appId, cc || 'CN')
    applyStoreItems(data?.items || [], cc)
    await peekGenreCache([appId], cc)
    if (data?.warning) logApp('warn', 'owned', '商店信息', data.warning)
    else toast?.('已刷新商店信息')
  } catch (e) {
    toast?.(e?.message || '刷新商店信息失败')
  }
}

export async function refreshOneReview(appId, cc, toast) {
  try {
    const data = await RefreshOwnedReview(appId, cc || 'CN')
    applyReviewItems(data?.items || [], cc)
    if (data?.warning) logApp('warn', 'owned', '评测数据', data.warning)
    else toast?.('已刷新评测数据')
  } catch (e) {
    toast?.(e?.message || '刷新评测数据失败')
  }
}

export function overlayOwnedGame(game, showStore, showReviews, cc) {
  let row = game
  const region = cc || game.storeCc || game.reviewCacheCc || ''
  if (showStore) {
    const overlay = storeItemOf(game.appId, region)
    if (overlay) row = mergePriceFields(row, overlay)
  }
  if (showReviews) {
    const overlay = reviewItemOf(game.appId, region)
    if (overlay) row = mergeReviewFields(row, overlay)
  }
  return row
}

export function gamesForOwnedExport(games, { showStore, showReviews, region }) {
  const exportedAt = new Date().toISOString()
  return (games || []).map(g => {
    const row = {
      ...g,
      name: g.name || '',
      region: region || '',
      exportedAt,
      tags: isGenreFailed(g.appId) ? '' : (genresOf(g.appId).join(', ') || ''),
    }
    if (!showStore) {
      row.price = ''
      row.priceCents = 0
      row.currency = ''
      row.initialPrice = ''
      row.discountPercent = 0
      row.isDiscounted = false
      row.priceFailed = false
      row.unsupported = false
      row.storeFailReason = ''
      row.storeCachedAt = ''
    } else if (g.priceFailed) {
      row.price = ''
      row.priceCents = 0
      row.initialPrice = ''
      row.discountPercent = 0
    }
    if (!showReviews) {
      row.totalReviews = 0
      row.totalPositive = 0
      row.totalNegative = 0
      row.positivePercent = ''
      row.reviewFailed = false
      row.reviewFailReason = ''
      row.reviewCachedAt = ''
      row.reviewRate = -1
    } else if (g.reviewFailed) {
      row.totalReviews = ''
      row.totalPositive = ''
      row.totalNegative = ''
      row.positivePercent = ''
    }
    return row
  })
}
