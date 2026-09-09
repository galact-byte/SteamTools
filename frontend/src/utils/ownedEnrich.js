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
  priceMapFromItems,
  logPriceEnrichStart,
} from './storePrices.js'
import { ensureGenreHooks, isGenreFailed, genresOf, ownedGenreJob, peekGenreCache, failedGenreIds, failedGenreItems } from './genreEnrich.js'
import { notifyTaskProgress, notifyTaskFinished } from './taskCenter.js'
import { rememberGameNames } from './gameNameIndex.js'
import { isClassifiedFail, FAIL_KIND_REQUEST, REQUEST_LABEL, FETCH_FAIL_LABEL } from './failKind.js'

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

export function ensureOwnedEnrichHooks() {
  if (hooked) return
  hooked = true
  EventsOn('store-price-progress', (data) => {
    if (!data) return
    if (data.items?.length) applyStoreItems(data.items)
    if (ownedStoreJob.busy) {
      ownedStoreJob.progress = data
      notifyTaskProgress('store', data)
    }
  })
  EventsOn('store-review-progress', (data) => {
    if (!data) return
    if (data.items?.length) applyReviewItems(data.items)
    if (ownedReviewJob.busy) {
      ownedReviewJob.progress = data
      notifyTaskProgress('review', data)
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

function applyStoreItems(items) {
  rememberGameNames(items)
  ownedStoreJob.map = { ...ownedStoreJob.map, ...priceMapFromItems(items) }
}

function applyReviewItems(items) {
  ownedReviewJob.map = { ...ownedReviewJob.map, ...reviewMapFromItems(items) }
}

export async function peekStoreCache(ids, cc) {
  if (!ids?.length) return
  if (!ownedStoreJob.cc) ownedStoreJob.cc = cc
  try {
    const data = await PeekCachedStorePrices(ids.join(','), cc || 'CN')
    const drop = new Set(ids.map(Number))
    const next = {}
    for (const [k, v] of Object.entries(ownedStoreJob.map)) {
      if (!drop.has(Number(k))) next[k] = v
    }
    ownedStoreJob.map = next
    applyStoreItems(data?.items || [])
  } catch { /* ignore */ }
}

export async function peekReviewCache(ids, cc) {
  if (!ids?.length) return
  if (ownedReviewJob.cc && ownedReviewJob.cc !== cc) ownedReviewJob.map = {}
  ownedReviewJob.cc = cc
  try {
    const data = await PeekCachedAppReviews(ids.join(','), cc || 'CN')
    applyReviewItems(data?.items || [])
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

function applyStoreFallback(items, cc) {
  rememberGameNames(items)
  const next = { ...ownedStoreJob.map }
  for (const it of items || []) {
    if (!storeHit(it) || storeHit(next[it.appId])) continue
    next[it.appId] = { ...it, cacheCc: cc, fallbackCache: true }
  }
  ownedStoreJob.map = next
}

function applyReviewFallback(items, cc) {
  const next = { ...ownedReviewJob.map }
  for (const it of items || []) {
    if (!reviewHit(it) || reviewHit(next[it.appId])) continue
    next[it.appId] = { ...it, cacheCc: cc, fallbackCache: true }
  }
  ownedReviewJob.map = next
}

export async function peekStoreFallbacks(ids, extraCcs, preferredCc) {
  for (const cc of fallbackCcs(extraCcs, preferredCc)) {
    const missing = (ids || []).filter(id => !storeHit(ownedStoreJob.map[id]))
    if (!missing.length) return
    try {
      const data = await PeekCachedStorePrices(missing.join(','), cc)
      applyStoreFallback(data?.items || [], cc)
    } catch { /* ignore */ }
  }
}

export async function peekReviewFallbacks(ids, extraCcs, preferredCc) {
  for (const cc of fallbackCcs(extraCcs, preferredCc)) {
    const missing = (ids || []).filter(id => !reviewHit(ownedReviewJob.map[id]))
    if (!missing.length) return
    try {
      const data = await PeekCachedAppReviews(missing.join(','), cc)
      applyReviewFallback(data?.items || [], cc)
    } catch { /* ignore */ }
  }
}

function storeGroupsOf(ids, cc, groups) {
  if (groups && typeof groups === 'object' && Object.keys(groups).length) {
    const out = {}
    const idSet = new Set(ids.map(Number))
    for (const [k, list] of Object.entries(groups)) {
      const keep = (list || []).map(Number).filter(id => idSet.has(id))
      if (keep.length) out[k] = keep
    }
    if (Object.keys(out).length) return out
  }
  return { [cc || 'CN']: ids }
}

export async function runStoreEnrich(ids, cc, toast, groups) {
  if (!ids?.length || ownedStoreJob.busy) return
  if (!ownedStoreJob.cc) ownedStoreJob.cc = cc
  ownedStoreJob.summary = ''
  ownedStoreJob.kind = ''
  ownedStoreJob.cancelRequested = false
  const nextMap = { ...ownedStoreJob.map }
  for (const id of ids) {
    const cur = nextMap[id]
    if (isClassifiedFail(cur)) continue
    if (!cur || cur.priceFailed || cur.pending || cur.unsupported) delete nextMap[id]
  }
  ownedStoreJob.map = nextMap
  ownedStoreJob.busy = true
  ownedGenreJob.busy = true
  ownedStoreJob.progress = {
    current: 0,
    total: ids.length,
    failed: 0,
    message: `正在补全商店信息（含标签）：已完成 0/${ids.length}，失败0个`,
  }
  logPriceEnrichStart('owned', ids.length, '拥有游戏（含标签）')
  await logProxyUsage('owned', '商店信息（含标签）')
  let lastData = null
  try {
    for (const [groupCc, groupIds] of Object.entries(storeGroupsOf(ids, cc, groups))) {
      if (ownedStoreJob.cancelRequested) break
      const data = await EnrichStorePrices(groupIds.join(','), groupCc || cc || 'CN')
      applyStoreItems(data?.items || [])
      await peekGenreCache(groupIds, groupCc || cc)
      lastData = data
      if (data?.kind === 'network') break
    }
    finishStoreJob(ids, lastData)
    return
  } catch (e) {
    logApp('warn', 'owned', '商店信息', e?.message || String(e))
  }
  finishStoreJob(ids, lastData)
}

export async function runReviewEnrich(ids, cc, toast) {
  if (!ids?.length || ownedReviewJob.busy) return
  if (ownedReviewJob.cc && ownedReviewJob.cc !== cc) ownedReviewJob.map = {}
  ownedReviewJob.cc = cc
  ownedReviewJob.summary = ''
  ownedReviewJob.kind = ''
  ownedReviewJob.cancelRequested = false
  const nextMap = { ...ownedReviewJob.map }
  for (const id of ids) {
    const cur = nextMap[id]
    if (isClassifiedFail(cur)) continue
    if (!cur || cur.reviewFailed || cur.pending) delete nextMap[id]
  }
  ownedReviewJob.map = nextMap
  ownedReviewJob.busy = true
  ownedReviewJob.progress = {
    current: 0,
    total: ids.length,
    failed: 0,
    message: `正在补全评测数据：已完成 0/${ids.length}，失败0个`,
  }
  logApp('info', 'owned', '评测数据', `开始补全拥有游戏评测，共${ids.length}个AppID`)
  await logProxyUsage('owned', '评测数据')
  try {
    const data = await EnrichAppReviews(ids.join(','), cc || 'CN')
    applyReviewItems(data?.items || [])
    finishReviewJob(ids, data)
    return
  } catch (e) {
    logApp('warn', 'owned', '评测数据', e?.message || String(e))
  }
  finishReviewJob(ids, null)
}

function finishStoreJob(ids, data) {
  const canceled = ownedStoreJob.cancelRequested
  if (data?.kind === 'network' && !canceled) {
    ownedStoreJob.busy = false
    ownedGenreJob.busy = false
    ownedStoreJob.kind = 'network'
    ownedStoreJob.summary = data.warning || '当前网络无法连接Steam商店，请检查代理配置'
    ownedStoreJob.progress = { current: 0, total: ids.length, failed: 0, message: ownedStoreJob.summary }
    logApp('warn', 'owned', '商店信息', ownedStoreJob.summary)
    notifyTaskFinished('store', {
      kind: 'network',
      summary: ownedStoreJob.summary,
      total: ids.length,
      success: 0,
      failed: ids.length,
      failedList: ids,
      canceled: false,
    })
    return
  }
  const next = { ...ownedStoreJob.map }
  if (!canceled) {
    for (const id of ids || []) {
      if (!next[id] || next[id].pending) {
        next[id] = { appId: id, priceFailed: true, failReason: REQUEST_LABEL, failKind: FAIL_KIND_REQUEST }
      }
    }
  }
  ownedStoreJob.map = next
  const failIds = [...new Set([...failedStoreIds(ids), ...failedGenreIds(ids)])]
  const failItems = [...failedStoreItems(ids), ...failedGenreItems(ids)]
  const fail = failIds.length
  const ok = Math.max(0, (ids || []).length - fail)
  ownedStoreJob.busy = false
  ownedGenreJob.busy = false
  ownedStoreJob.kind = canceled ? '' : (data?.kind || (fail ? '' : ''))
  ownedStoreJob.summary = canceled
    ? `已取消，已保存${ok}个，可继续补全`
    : (data?.warning || `补全完成：成功${ok}个，失败${fail}个`)
  ownedStoreJob.progress = {
    current: ids.length,
    total: ids.length,
    failed: fail,
    message: ownedStoreJob.summary,
  }
  logApp('info', 'owned', '商店信息', ownedStoreJob.summary)
  notifyTaskFinished('store', {
    kind: ownedStoreJob.kind,
    summary: ownedStoreJob.summary,
    total: ids.length,
    success: ok,
    failed: fail,
    failedList: failIds,
    failedItems: failItems,
    canceled,
  })
  ownedStoreJob.cancelRequested = false
  ownedGenreJob.cancelRequested = false
}

function finishReviewJob(ids, data) {
  const canceled = ownedReviewJob.cancelRequested
  if (data?.kind === 'network' && !canceled) {
    ownedReviewJob.busy = false
    ownedReviewJob.kind = 'network'
    ownedReviewJob.summary = data.warning || '当前网络无法连接Steam商店，请检查代理配置'
    ownedReviewJob.progress = { current: 0, total: ids.length, failed: 0, message: ownedReviewJob.summary }
    logApp('warn', 'owned', '评测数据', ownedReviewJob.summary)
    notifyTaskFinished('review', {
      kind: 'network',
      summary: ownedReviewJob.summary,
      total: ids.length,
      success: 0,
      failed: ids.length,
      failedList: ids,
      canceled: false,
    })
    return
  }
  const next = { ...ownedReviewJob.map }
  if (!canceled) {
    for (const id of ids || []) {
      if (!next[id] || next[id].pending) {
        next[id] = { appId: id, reviewFailed: true, failReason: FETCH_FAIL_LABEL }
      }
    }
  }
  ownedReviewJob.map = next
  const fail = (ids || []).filter(id => ownedReviewJob.map[id]?.reviewFailed).length
  const ok = (ids || []).filter(id => ownedReviewJob.map[id] && !ownedReviewJob.map[id].reviewFailed && !ownedReviewJob.map[id].pending).length
  ownedReviewJob.busy = false
  ownedReviewJob.kind = canceled ? '' : (data?.kind || '')
  ownedReviewJob.summary = canceled
    ? `已取消，已保存${ok}个，可继续补全`
    : (data?.warning || `补全完成：成功${ok}个，失败${fail}个`)
  ownedReviewJob.progress = {
    current: ids.length,
    total: ids.length,
    failed: fail,
    message: ownedReviewJob.summary,
  }
  logApp('info', 'owned', '评测数据', ownedReviewJob.summary)
  notifyTaskFinished('review', {
    kind: ownedReviewJob.kind,
    summary: ownedReviewJob.summary,
    total: ids.length,
    success: ok,
    failed: fail,
    failedList: failedReviewIds(ids),
    failedItems: failedReviewItems(ids),
    canceled,
  })
  ownedReviewJob.cancelRequested = false
}

export function failedStoreIds(ids) {
  return (ids || []).filter(id => {
    const it = ownedStoreJob.map[id]
    return !!(it && (it.priceFailed || it.unsupported || it.failKind))
  })
}

export function failedStoreItems(ids) {
  return failedStoreIds(ids).map(id => {
    const it = ownedStoreJob.map[id] || {}
    return {
      appId: id,
      name: it.name || '',
      reason: it.failReason || REQUEST_LABEL,
      failKind: it.failKind || '',
    }
  })
}

export function failedReviewIds(ids) {
  return (ids || []).filter(id => {
    const it = ownedReviewJob.map[id]
    return !!(it && (it.reviewFailed || it.failKind))
  })
}

export function failedReviewItems(ids) {
  return failedReviewIds(ids).map(id => {
    const it = ownedReviewJob.map[id] || {}
    return {
      appId: id,
      name: it.name || '',
      reason: it.failReason || FETCH_FAIL_LABEL,
      failKind: it.failKind || '',
    }
  })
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
    applyStoreItems(data?.items || [])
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
    applyReviewItems(data?.items || [])
    if (data?.warning) logApp('warn', 'owned', '评测数据', data.warning)
    else toast?.('已刷新评测数据')
  } catch (e) {
    toast?.(e?.message || '刷新评测数据失败')
  }
}

export function overlayOwnedGame(game, showStore, showReviews) {
  let row = game
  if (showStore) {
    const overlay = ownedStoreJob.map[game.appId]
    if (overlay) row = mergePriceFields(row, overlay)
  }
  if (showReviews) {
    const overlay = ownedReviewJob.map[game.appId]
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
