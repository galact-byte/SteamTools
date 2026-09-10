import { reactive } from 'vue'
import {
  EnrichAppGenres,
  PeekCachedAppGenres,
  CancelOwnedEnrich,
  GetNetworkSettings,
} from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { logApp } from './errorLog.js'
import {
  readValidGenreCache,
  missingGenreIdsFromMap,
  mergeGenreItems,
  persistGenreCacheNow,
  tagCacheKey,
} from './genreCache.js'
import { notifyTaskProgress, notifyTaskFinished, formatOutcomeSummary } from './taskCenter.js'
import { rememberGameNames } from './gameNameIndex.js'
import { FETCH_FAIL_LABEL } from './failKind.js'
import { unnamedAppLabel } from './storePrices.js'
import { createEnrichUiBatch } from './enrichUiBatch.js'

export const ownedGenreJob = reactive({
  busy: false,
  progress: null,
  map: {},
  summary: '',
  kind: '',
  cancelRequested: false,
})

let hooked = false
const loggedFails = new Set()
let genreBuf = []
let genreProgressHold = null
const genreUi = createEnrichUiBatch(applyQueuedGenreProgress)

function applyQueuedGenreProgress() {
  const items = genreBuf
  const progress = genreProgressHold
  genreBuf = []
  genreProgressHold = null
  if (items.length) applyGenreItems(items, false)
  if (progress && ownedGenreJob.busy) {
    ownedGenreJob.progress = progress
    notifyTaskProgress('genre', { ...progress, items })
  }
}

export function flushGenreProgress() {
  genreUi.flush()
}

export function ensureGenreHooks() {
  if (hooked) return
  hooked = true
  EventsOn('store-genre-progress', (data) => {
    if (!data || typeof data !== 'object') return
    if (data.items?.length) {
      genreBuf.push(...data.items)
      genreUi.bump()
    }
    if (ownedGenreJob.busy) genreProgressHold = data
  })
  bootstrapLegacyGenres()
}

function bootstrapLegacyGenres() {
  const legacy = readValidGenreCache()
  if (!Object.keys(legacy).length) return
  ownedGenreJob.map = { ...legacy, ...ownedGenreJob.map }
}

export function genreMapFromItems(items) {
  const map = {}
  for (const it of items || []) {
    if (it?.appId == null) continue
    const tags = (it.tags || it.genres || []).filter(Boolean)
    const rec = it.failed || !tags.length
      ? {
          tags: [],
          genres: [],
          failed: !!it.failed,
          failReason: it.failReason || (it.failed ? FETCH_FAIL_LABEL : ''),
          failKind: it.failKind || '',
          name: it.name || '',
          updateTime: Date.now(),
          at: it.cachedAt || '',
        }
      : {
          tags,
          genres: tags,
          failed: false,
          failReason: '',
          failKind: '',
          name: it.name || '',
          updateTime: Date.now(),
          at: it.cachedAt || '',
        }
    if (!rec.failed && !rec.tags.length) continue
    map[it.appId] = rec
    map[String(it.appId)] = rec
    map[tagCacheKey(it.appId)] = rec
  }
  return map
}

function applyGenreItems(items, logFails = false) {
  const failed = (items || []).filter(it => it?.failed)
  if (logFails) {
    for (const it of failed) {
      if (loggedFails.size >= 50) break
      const key = String(it.appId)
      if (loggedFails.has(key)) continue
      loggedFails.add(key)
      logApp('warn', 'owned', '游戏标签', `AppID ${it.appId} ${it.failReason || FETCH_FAIL_LABEL}`)
    }
  }
  const mapped = genreMapFromItems(items)
  if (Object.keys(mapped).length) {
    rememberGameNames(items)
    ownedGenreJob.map = { ...ownedGenreJob.map, ...mapped }
    mergeGenreItems((items || []).filter(it => !it?.failed && (it.tags || it.genres || []).length))
  }
}

export function recOf(appId) {
  return ownedGenreJob.map[appId]
    || ownedGenreJob.map[String(appId)]
    || ownedGenreJob.map[tagCacheKey(appId)]
    || null
}

export function genresOf(appId) {
  const rec = recOf(appId)
  return rec?.tags || rec?.genres || []
}

export function primaryGenre(appId) {
  return genresOf(appId)[0] || ''
}

export function allGenreLabels(appIds) {
  const set = new Set()
  for (const id of appIds || []) {
    for (const t of genresOf(id)) set.add(t)
  }
  return [...set].sort((a, b) => a.localeCompare(b, 'zh-CN'))
}

export async function peekGenreCache(ids, cc) {
  ensureGenreHooks()
  if (!ids?.length) return
  flushGenreProgress()
  try {
    const data = await PeekCachedAppGenres(ids.join(','), cc || 'CN')
    applyGenreItems(data?.items || [])
  } catch { /* ignore */ }
}

export async function peekGenreFallbacks(ids, extraCcs, preferredCc) {
  const pref = String(preferredCc || 'CN').toUpperCase()
  const ccs = [...new Set((extraCcs || []).map(c => String(c || '').toUpperCase()).filter(c => c && c !== pref))]
  for (const cc of ccs) {
    const missing = missingGenreIdsFromMap(ids, ownedGenreJob.map)
    if (!missing.length) return
    try {
      const data = await PeekCachedAppGenres(missing.join(','), cc)
      applyGenreItems(data?.items || [])
    } catch { /* ignore */ }
  }
}

export async function runGenreEnrich(ids, cc, toast) {
  ensureGenreHooks()
  const appIds = (ids || []).map(id => Number(id)).filter(id => id > 0)
  if (!appIds.length) {
    logApp('warn', 'owned', '游戏标签', '开始补全游戏标签，共0个AppID')
    return ownedGenreJob.map
  }
  if (ownedGenreJob.busy) return ownedGenreJob.map
  loggedFails.clear()
  ownedGenreJob.summary = ''
  ownedGenreJob.kind = ''
  ownedGenreJob.cancelRequested = false
  const nextMap = { ...ownedGenreJob.map }
  for (const id of appIds) {
    const rec = recOf(id)
    if (rec?.failed && rec?.failKind !== 'region' && rec?.failKind !== 'nodata') {
      delete nextMap[id]
      delete nextMap[String(id)]
      delete nextMap[tagCacheKey(id)]
    }
  }
  ownedGenreJob.map = nextMap
  const missing = missingGenreIdsFromMap(appIds, ownedGenreJob.map)
  ownedGenreJob.busy = true
  ownedGenreJob.progress = {
    current: appIds.length - missing.length,
    total: appIds.length,
    failed: 0,
    message: `正在补全游戏标签：已完成 ${appIds.length - missing.length}/${appIds.length}，失败0个`,
  }
  logApp('info', 'owned', '游戏标签', `开始补全游戏标签，共${appIds.length}个AppID`)
  try {
    const net = await GetNetworkSettings()
    logApp('info', 'owned', '游戏标签', `使用网络出口 ${net?.proxyLabel || net?.proxyUrl || '直连'}`)
  } catch { /* ignore */ }
  try {
    const fn = EnrichAppGenres
    if (typeof fn !== 'function') {
      throw new Error('标签补全接口不可用，请重启应用')
    }
    const data = await fn(appIds.join(','), cc || 'CN')
    flushGenreProgress()
    applyGenreItems(data?.items || [], false)
    finishGenreJob(appIds, data)
    return ownedGenreJob.map
  } catch (e) {
    logApp('warn', 'owned', '游戏标签', e?.message || String(e))
  }
  finishGenreJob(appIds, null)
  return ownedGenreJob.map
}

function finishGenreJob(appIds, data) {
  flushGenreProgress()
  const canceled = ownedGenreJob.cancelRequested
  if (data?.kind === 'network' && !canceled) {
    persistGenreCacheNow()
    ownedGenreJob.busy = false
    ownedGenreJob.kind = 'network'
    ownedGenreJob.summary = data.warning || '当前网络无法连接Steam商店，请检查代理配置'
    ownedGenreJob.progress = { current: 0, total: appIds.length, failed: 0, message: ownedGenreJob.summary }
    logApp('warn', 'owned', '游戏标签', ownedGenreJob.summary)
    notifyTaskFinished('genre', {
      kind: 'network',
      summary: ownedGenreJob.summary,
      total: appIds.length,
      success: 0,
      failed: appIds.length,
      failedList: appIds,
      failedItems: (appIds || []).map(id => ({ appId: id, name: unnamedAppLabel(id), reason: ownedGenreJob.summary })),
      canceled: false,
    })
    return
  }
  if (!canceled) {
    for (const id of appIds || []) {
      if (!recOf(id)) {
        applyGenreItems([{ appId: id, failed: true, failReason: FETCH_FAIL_LABEL, tags: [], genres: [] }])
      }
    }
  }
  persistGenreCacheNow()
  const failItems = failedGenreItems(appIds)
  const fail = failItems.length
  const ok = Math.max(0, (appIds || []).length - fail)
  ownedGenreJob.busy = false
  ownedGenreJob.kind = canceled ? '' : (data?.kind || '')
  ownedGenreJob.summary = canceled
    ? `已取消，已保存${ok}个，可继续补全`
    : (data?.warning && /限流|无法连接|网络/.test(data.warning)
      ? data.warning
      : formatOutcomeSummary(ok, failItems))
  ownedGenreJob.progress = {
    current: appIds.length,
    total: appIds.length,
    failed: fail,
    message: ownedGenreJob.summary,
  }
  logApp('info', 'owned', '游戏标签', ownedGenreJob.summary)
  notifyTaskFinished('genre', {
    kind: ownedGenreJob.kind,
    summary: ownedGenreJob.summary,
    total: appIds.length,
    success: ok,
    failed: fail,
    failedList: failedGenreIds(appIds),
    failedItems: failedGenreItems(appIds),
    canceled,
  })
  ownedGenreJob.cancelRequested = false
}

export function failedGenreIds(ids) {
  return (ids || []).filter(id => recOf(id)?.failed)
}

export function failedGenreItems(ids) {
  return failedGenreIds(ids).map(id => {
    const rec = recOf(id) || {}
    return {
      appId: id,
      name: rec.name || '',
      reason: rec.failReason || FETCH_FAIL_LABEL,
      failKind: rec.failKind || '',
    }
  })
}

export function isGenreFailed(appId) {
  return !!recOf(appId)?.failed
}

export async function cancelGenreEnrich() {
  ownedGenreJob.cancelRequested = true
  try {
    await CancelOwnedEnrich('genre')
  } catch { /* ignore */ }
}
