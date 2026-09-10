import { reactive } from 'vue'
import {
  CompareGameLibraries,
  CompareWishlists,
  ComparePlaytimeStats,
  CompareAchievements,
  CompareFriends,
  InspectAccounts,
  CancelCompare,
  SeedOwnedQueryCache,
} from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { withQueryLog } from './errorLog.js'
import { mapSteamError } from './errorMapper.js'
import { readQueryCache } from './queryCache.js'
import { writeRecent, readRecent } from './compareRecent.js'
import { readCompareCache, writeCompareCache } from './compareResultCache.js'
import { pushAppIdHistory } from './appIdHistory.js'
import {
  enqueueTask,
  registerTaskRunner,
  notifyTaskProgress,
  notifyTaskFinished,
  cancelTask,
  makeTaskId,
  TASK_META,
} from './taskCenter.js'

export const COMPARE_KINDS = ['library', 'wishlist', 'playtime', 'achievement', 'friends', 'inspect']

const KIND_META = {
  library: { name: '库比对', log: 'compare', api: 'CompareGameLibraries' },
  wishlist: { name: '愿望单比对', log: 'wishcompare', api: 'CompareWishlists' },
  playtime: { name: '时长统计', log: 'playtime', api: 'ComparePlaytimeStats' },
  achievement: { name: '成就比对', log: 'achcompare', api: 'CompareAchievements' },
  friends: { name: '好友比对', log: 'friendcompare', api: 'CompareFriends' },
  inspect: { name: '账号检查', log: 'inspect', api: 'InspectAccounts' },
}

export const compareState = reactive({})
const payloads = {}
const seq = {}
const canceled = {}
let bound = false

export function comparePayloadOf(kind) {
  return payloads[kind] ? { ...payloads[kind] } : null
}

function isCanceledErr(e) {
  const s = String(e?.message || e || '')
  return /context canceled|context cancelled|canceled|cancelled/i.test(s)
}

function emptyJob() {
  return { result: null, error: '', loading: false, seq: 0, fromCache: false, cachedAt: '' }
}

for (const k of COMPARE_KINDS) {
  compareState[k] = emptyJob()
  TASK_META['cmp_' + k] = { name: KIND_META[k].name }
}

function typeOf(kind) {
  return 'cmp_' + kind
}

function hookProgress() {
  EventsOn('batch-progress', (data) => {
    const kind = data?.kind
    if (!kind || !COMPARE_KINDS.includes(kind)) return
    const total = Number(data.total) || 0
    const current = Number(data.current) || 0
    notifyTaskProgress(typeOf(kind), {
      current,
      total,
      success: current,
      pending: Math.max(0, total - current),
      failed: 0,
    })
  })
}

async function seedOwnedCaches(csv) {
  const ids = String(csv || '').split(/[\s,;]+/).filter(Boolean)
  await Promise.all(ids.map(async id => {
    const hit = readQueryCache('owned', id)
    if (!hit?.data) return
    try {
      await SeedOwnedQueryCache(id, JSON.stringify(hit.data), hit.at || '')
    } catch { /* ignore */ }
  }))
}

async function callApi(kind, p) {
  const ids = p.steamIds
  if (kind === 'library') {
    await seedOwnedCaches(ids)
    return CompareGameLibraries(ids, !!p.includeZero)
  }
  if (kind === 'wishlist') return CompareWishlists(ids)
  if (kind === 'playtime') return ComparePlaytimeStats(ids, !!p.includeZero)
  if (kind === 'achievement') return CompareAchievements(ids, p.appId || 0)
  if (kind === 'friends') return CompareFriends(ids)
  return InspectAccounts(ids)
}

function wishlistResultHasPrices(data) {
  const rows = [...(data?.union || []), ...(data?.intersection || [])]
  if (!rows.length) return true
  return rows.some(r =>
    r?.isFree || r?.priceFailed || r?.price || Number(r?.priceCents) > 0 || r?.failKind || r?.storeFailKind
  )
}

function compareCacheReady(kind, data) {
  if (kind === 'wishlist') return wishlistResultHasPrices(data)
  return true
}

function finishCounts(data, fallbackN) {
  const rows = data?.accounts || data?.rows || []
  if (!rows.length) {
    return { total: fallbackN, success: data ? 1 : 0, failed: data ? 0 : 1 }
  }
  const success = rows.filter(a => !a.status || a.status === 'ok').length
  const failed = rows.filter(a => a.status === 'failed').length
  return { total: rows.length, success, failed }
}

async function runKind(kind, task) {
  const meta = KIND_META[kind]
  const job = compareState[kind]
  if (task?.comparePayload) payloads[kind] = { ...task.comparePayload }
  const p = payloads[kind]
  if (!seq[kind]) seq[kind] = 0
  const my = ++seq[kind]
  if (!p?.steamIds) {
    job.loading = false
    notifyTaskFinished(typeOf(kind), { canceled: false, summary: '参数无效', success: 0, failed: 1 })
    return
  }
  canceled[kind] = false
  job.loading = true
  job.error = ''
  try {
    const data = await withQueryLog(meta.log, '查询', meta.api, () => callApi(kind, p))
    if (seq[kind] !== my || canceled[kind]) return
    job.result = data
    job.fromCache = false
    job.cachedAt = ''
    writeCompareCache(kind, p, data)
    notifyTaskFinished(typeOf(kind), { canceled: false, summary: '比对完成', ...finishCounts(data, 1) })
  } catch (e) {
    if (seq[kind] !== my || canceled[kind] || isCanceledErr(e)) return
    job.error = mapSteamError(e)
    notifyTaskFinished(typeOf(kind), { canceled: false, summary: job.error, success: 0, failed: 1 })
  } finally {
    if (seq[kind] === my) job.loading = false
  }
}

function cancelKind(kind) {
  canceled[kind] = true
  seq[kind] = (seq[kind] || 0) + 1
  compareState[kind].loading = false
  CancelCompare(kind).catch(() => {})
}

export function ensureCompareJobs() {
  if (bound) return
  bound = true
  hookProgress()
  for (const kind of COMPARE_KINDS) {
    registerTaskRunner(typeOf(kind), {
      run: (task) => runKind(kind, task),
      cancel: () => cancelKind(kind),
    })
  }
}

export function hydrateCompareKind(kind) {
  ensureCompareJobs()
  const job = compareState[kind]
  if (job.result || job.loading) return
  const p = payloads[kind] || readRecent(kind)
  if (!p?.steamIds) return
  const hit = readCompareCache(kind, p)
  if (!hit || !compareCacheReady(kind, hit.data)) return
  payloads[kind] = { steamIds: p.steamIds, includeZero: !!p.includeZero, appId: p.appId || 0 }
  job.result = hit.data
  job.fromCache = true
  job.cachedAt = hit.at
  job.error = ''
}

export function startCompare(kind, payload) {
  ensureCompareJobs()
  const next = { ...payload }
  payloads[kind] = next
  compareState[kind].error = ''
  compareState[kind].loading = true
  compareState[kind].fromCache = false
  compareState[kind].cachedAt = ''
  const n = String(payload.steamIds || '').split(/[\s,;]+/).filter(Boolean).length
  return enqueueTask({
    type: typeOf(kind),
    accountId: 'none',
    ids: Array.from({ length: Math.max(1, n) }, (_, i) => i + 1),
    filtered: true,
    summary: `${n} 个账号`,
    comparePayload: {
      steamIds: payload.steamIds,
      includeZero: !!payload.includeZero,
      appId: payload.appId || 0,
    },
  })
}

export async function replaceCompare(kind, payload) {
  ensureCompareJobs()
  const next = {
    steamIds: payload.steamIds,
    includeZero: !!payload.includeZero,
    appId: payload.appId || 0,
  }
  writeRecent(kind, next)
  if (next.appId) pushAppIdHistory([next.appId])
  payloads[kind] = next
  if (!payload.force) {
    const hit = readCompareCache(kind, next)
    if (hit && compareCacheReady(kind, hit.data)) {
      compareState[kind].result = hit.data
      compareState[kind].error = ''
      compareState[kind].loading = false
      compareState[kind].fromCache = true
      compareState[kind].cachedAt = hit.at
      return 'cache'
    }
  }
  compareState[kind].fromCache = false
  compareState[kind].cachedAt = ''
  cancelKind(kind)
  await cancelTask(makeTaskId(typeOf(kind), 'none'))
  startCompare(kind, next)
  return 'run'
}

export function cancelCompare(kind) {
  ensureCompareJobs()
  cancelKind(kind)
  cancelTask(makeTaskId(typeOf(kind), 'none'))
}
