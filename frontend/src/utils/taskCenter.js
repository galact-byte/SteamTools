import { computed, reactive } from 'vue'
import { gameNameOf } from './gameNameIndex.js'
import { filterIgnored, ignoreIds, isEmptyDataFail, isIgnored, clearIgnored } from './enrichIgnore.js'
import { classifyIgnoreKind, failKindOf, isClassifiedFail, REQUEST_LABEL, FETCH_FAIL_LABEL } from './failKind.js'
import { bumpEnrich } from './egg.js'
import { realAppName, unnamedAppLabel } from './storePrices.js'

export const TASK_META = {
  store: { name: '补全商店信息（含标签）' },
  review: { name: '补全评测数据' },
  genre: { name: '补全商店信息（含标签）' },
  cmp_library: { name: '库比对' },
  cmp_wishlist: { name: '愿望单比对' },
  cmp_playtime: { name: '时长统计' },
  cmp_achievement: { name: '成就比对' },
  cmp_friends: { name: '好友比对' },
  cmp_inspect: { name: '账号检查' },
}

const STORAGE_KEY = 'steamtools-task-center'
const RETAIN_MS = 30 * 60 * 1000

let toastFn = () => {}
let persistTimer = 0
let sweeper = 0
let started = false
let suppressAllDoneToast = false

export const taskCenter = reactive({
  open: false,
  accountId: '',
  highlightId: '',
  tasks: [],
})

function taskSortWeight(t, aid) {
  if (t.status === 'running' || t.status === 'pending') return 0
  if (t.status === 'suspended') return (t.accountId || 'none') === aid ? 1 : 2
  return 3
}

export const currentTasks = computed(() => {
  const aid = taskCenter.accountId || 'none'
  return [...taskCenter.tasks].sort((a, b) => {
    const dw = taskSortWeight(a, aid) - taskSortWeight(b, aid)
    if (dw) return dw
    const ac = (a.accountId || 'none') === aid ? 0 : 1
    const bc = (b.accountId || 'none') === aid ? 0 : 1
    if (ac !== bc) return ac - bc
    return (b.createTime || 0) - (a.createTime || 0)
  })
})

export const runningCount = computed(() =>
  taskCenter.tasks.filter(t =>
    t.status === 'running' || t.status === 'pending' || t.status === 'suspended'
  ).length
)

export const hasFinishedHint = computed(() =>
  taskCenter.tasks.some(t => t.status === 'success' || t.status === 'failed' || t.status === 'canceled')
)

export const hasFinished = computed(() =>
  taskCenter.tasks.some(t =>
    t.status !== 'running' && t.status !== 'pending' && t.status !== 'suspended'
  )
)

export function makeTaskId(type, accountId) {
  return `${type}_${accountId || 'none'}`
}

export function bindTaskToast(fn) {
  toastFn = typeof fn === 'function' ? fn : () => {}
}

export function setTaskAccount(accountId) {
  taskCenter.accountId = accountId || ''
}

export function toggleTaskPanel(force) {
  taskCenter.open = force == null ? !taskCenter.open : !!force
}

export function openTaskPanel(taskId) {
  taskCenter.open = true
  if (taskId) {
    taskCenter.highlightId = taskId
    setTimeout(() => {
      if (taskCenter.highlightId === taskId) taskCenter.highlightId = ''
    }, 1600)
  }
}

function toast(msg) {
  if (msg) toastFn(msg)
}

function persist() {
  clearTimeout(persistTimer)
  persistTimer = setTimeout(() => {
    try {
      const slim = taskCenter.tasks.map(t => ({
        taskId: t.taskId,
        type: t.type,
        taskName: t.taskName,
        accountId: t.accountId,
        total: t.total,
        success: t.success,
        failed: t.failed,
        pending: t.pending || 0,
        status: t.status,
        progress: t.progress,
        createTime: t.createTime,
        finishedAt: t.finishedAt,
        failedList: t.failedList || [],
        failedItems: t.failedItems || [],
        ids: t.ids || [],
        cc: t.cc || 'CN',
        summary: t.summary || '',
        kind: t.kind || '',
        comparePayload: t.comparePayload || null,
        storeCcGroups: t.storeCcGroups || null,
        cancelRequested: !!t.cancelRequested,
        suspendRequested: !!t.suspendRequested,
      }))
      localStorage.setItem(STORAGE_KEY, JSON.stringify(slim))
    } catch { /* quota */ }
  }, 200)
}

function pruneExpired() {
  const now = Date.now()
  const before = taskCenter.tasks.length
  taskCenter.tasks = taskCenter.tasks.filter(t => {
    if (t.status === 'running' || t.status === 'pending' || t.status === 'suspended') return true
    if (!t.finishedAt) return true
    return now - t.finishedAt < RETAIN_MS
  })
  if (taskCenter.tasks.length !== before) persist()
}

function anyRunning() {
  return taskCenter.tasks.some(t => t.status === 'running')
}

function typeBusy(type) {
  return taskCenter.tasks.some(t => t.type === type && t.status === 'running')
}

const activeJobId = {}

function waitUntil(pred, ms) {
  return new Promise(resolve => {
    const startedAt = Date.now()
    const tick = () => {
      if (pred() || Date.now() - startedAt > ms) resolve()
      else setTimeout(tick, 40)
    }
    tick()
  })
}

function findFinishingTask(type) {
  return findTask(activeJobId[type])
    || taskCenter.tasks.find(x => x.type === type && x.suspendRequested)
    || taskCenter.tasks.find(x => x.type === type && x.cancelRequested)
    || taskCenter.tasks.find(x => x.type === type && x.status === 'running')
}

function findTask(taskId) {
  return taskCenter.tasks.find(t => t.taskId === taskId)
}

function findByTypeAccount(type, accountId) {
  return findTask(makeTaskId(type, accountId))
}

function upsertTask(partial) {
  const i = taskCenter.tasks.findIndex(t => t.taskId === partial.taskId)
  if (i >= 0) {
    taskCenter.tasks[i] = { ...taskCenter.tasks[i], ...partial }
  } else {
    taskCenter.tasks = [partial, ...taskCenter.tasks]
  }
  persist()
  return findTask(partial.taskId)
}

function displayAppName(name, appId) {
  const indexed = gameNameOf(appId)
  if (indexed) return indexed
  return realAppName(name) || unnamedAppLabel(appId)
}

function defaultFailReason(type) {
  return type === 'store' ? REQUEST_LABEL : FETCH_FAIL_LABEL
}

function itemIsFailed(it) {
  if (!it) return false
  return !!(it.priceFailed || it.reviewFailed || it.failed || it.unsupported || it.failKind)
}

function entryFromItem(it) {
  const appId = Number(it.appId)
  const reason = it.failReason || it.reason || (it.priceFailed || it.unsupported ? REQUEST_LABEL : FETCH_FAIL_LABEL)
  return {
    appId,
    name: displayAppName(it.name, appId),
    reason,
    failKind: failKindOf({ ...it, reason }),
  }
}

function mergeFailedItems(existing, items) {
  const map = new Map((existing || []).map(f => [Number(f.appId), f]))
  for (const it of items || []) {
    const id = Number(it.appId)
    if (!id) continue
    if (itemIsFailed(it)) map.set(id, entryFromItem(it))
    else map.delete(id)
  }
  return [...map.values()]
}

function normalizeFailedItems(list, type) {
  const fallback = defaultFailReason(type)
  return (list || []).map(it => {
    if (typeof it === 'number') return { appId: it, name: displayAppName('', it), reason: fallback, failKind: '' }
    const appId = Number(it.appId || it)
    if (!appId) return null
    return {
      appId,
      name: displayAppName(it.name, appId),
      reason: it.reason || it.failReason || fallback,
      failKind: failKindOf(it),
    }
  }).filter(Boolean)
}

function dropIgnoredFails(type, accountId, items) {
  return (items || []).filter(f => !isIgnored(type, f.appId, accountId))
}

export function notifyTaskProgress(type, data) {
  const t = findTask(activeJobId[type]) || taskCenter.tasks.find(x => x.type === type && x.status === 'running')
  if (!t || !data) return
  const total = Number(data.total) || t.total || 0
  const done = Number(data.current) || 0
  const failed = Number(data.failed) || 0
  const success = data.success != null ? Math.max(0, Number(data.success) || 0) : Math.max(0, done - failed)
  t.total = total
  t.failed = failed
  t.success = success
  t.pending = data.pending != null ? Math.max(0, Number(data.pending) || 0) : Math.max(0, total - success - failed)
  t.progress = total > 0 ? Math.min(100, Math.round((done / total) * 100)) : 0
  if (Array.isArray(data.failedItems)) {
    t.failedItems = dropIgnoredFails(t.type, t.accountId, normalizeFailedItems(data.failedItems, t.type))
  } else if (data.items?.length) {
    t.failedItems = dropIgnoredFails(t.type, t.accountId, mergeFailedItems(t.failedItems, data.items))
  }
  t.failedList = (t.failedItems || []).map(f => f.appId)
  t.failed = t.failedItems.length
  persist()
}

function mergeFinishCounts(t, result) {
  const failedItems = dropIgnoredFails(
    t.type,
    t.accountId,
    normalizeFailedItems(result.failedItems?.length ? result.failedItems : result.failedList, t.type),
  )
  t.total = result.total ?? t.total
  t.success = result.success ?? t.success
  t.failed = result.failed ?? failedItems.length
  t.failedList = failedItems.map(f => f.appId)
  t.failedItems = failedItems
  t.summary = result.summary || t.summary || ''
  t.kind = result.kind || ''
}

function applySuspended(t) {
  t.status = 'suspended'
  t.cancelRequested = false
  t.suspendRequested = false
  t.finishedAt = 0
  t.summary = '已挂起，可继续补全'
  t.pending = Math.max(0, (t.total || 0) - (t.success || 0) - (t.failed || 0))
  t.progress = t.total > 0
    ? Math.min(99, Math.round((((t.success || 0) + (t.failed || 0)) / t.total) * 100))
    : 0
  persist()
}

function finishTaskStatus(t, result) {
  const canceled = t.cancelRequested || result.canceled
  t.finishedAt = Date.now()
  t.pending = 0
  if (canceled) {
    t.status = 'canceled'
    t.summary = t.summary || '已取消，进度已保存，可继续补全'
    t.pending = Math.max(0, (t.total || 0) - (t.success || 0) - (t.failed || 0))
    t.progress = t.total > 0
      ? Math.min(99, Math.round((((t.success || 0) + (t.failed || 0)) / t.total) * 100))
      : 0
  } else if (t.kind === 'network' || t.failed > 0) {
    t.status = 'failed'
    t.progress = 100
  } else {
    t.status = 'success'
    t.progress = 100
  }
  t.cancelRequested = false
}

export function notifyTaskFinished(type, result = {}) {
  const t = findFinishingTask(type)
  if (!t) {
    kickQueue(type)
    return
  }
  if (
    t.status !== 'running' &&
    t.status !== 'pending' &&
    !t.cancelRequested &&
    !t.suspendRequested
  ) {
    kickQueue(type)
    return
  }
  const hadRunning = anyRunning()
  mergeFinishCounts(t, result)
  if (t.suspendRequested || result.suspended) {
    applySuspended(t)
    kickQueue(type)
    return
  }
  finishTaskStatus(t, result)
  if (!result.canceled && (t.type === 'store' || t.type === 'review' || t.type === 'genre')) {
    bumpEnrich(result.success)
  }
  persist()
  kickQueue(type)
  if (hadRunning && !anyRunning() && !suppressAllDoneToast) toast('所有后台任务已完成')
}

async function cancelForSuspend(t) {
  t.cancelRequested = true
  persist()
  const cancel = runners[t.type]?.cancel
  if (typeof cancel === 'function') await cancel()
  await waitUntil(() => t.status !== 'running', 8000)
  if (t.status === 'running') applySuspended(t)
}

export async function suspendOtherAccountTasks(accountId) {
  const aid = accountId || 'none'
  const live = taskCenter.tasks.filter(t =>
    !String(t.type || '').startsWith('cmp_') &&
    (t.accountId || 'none') !== aid && (t.status === 'running' || t.status === 'pending')
  )
  for (const t of live) {
    t.suspendRequested = true
    if (t.status === 'pending') applySuspended(t)
    else await cancelForSuspend(t)
  }
}

const runners = {}

export function registerTaskRunner(type, fns) {
  runners[type] = fns
}

function startRunner(type, next) {
  const run = runners[type]?.run
  if (typeof run !== 'function') {
    next.status = 'failed'
    next.summary = '任务执行器不可用'
    next.finishedAt = Date.now()
    persist()
    return
  }
  Promise.resolve()
    .then(() => run(next))
    .catch(() => {
      notifyTaskFinished(type, { canceled: false, summary: '任务执行失败', failed: next.total, success: 0 })
    })
    .finally(() => {
      if (activeJobId[type] === next.taskId) delete activeJobId[type]
    })
}

function kickQueue(type) {
  if (typeBusy(type)) return
  const next = taskCenter.tasks
    .filter(t => t.type === type && t.status === 'pending')
    .sort((a, b) => (a.createTime || 0) - (b.createTime || 0))[0]
  if (!next) return
  next.status = 'running'
  next.progress = next.progress || 0
  activeJobId[type] = next.taskId
  persist()
  startRunner(type, next)
}

export function enqueueTask({ type, accountId, ids, cc, silent, resume, summary, filtered, comparePayload, storeCcGroups }) {
  const meta = TASK_META[type]
  if (!meta) return null
  const aid = accountId || 'none'
  const taskId = makeTaskId(type, aid)
  const existing = findTask(taskId)
  if (existing && (existing.status === 'running' || existing.status === 'pending')) {
    if (!silent) openTaskPanel(taskId)
    return existing
  }
  const raw = (ids || []).map(Number).filter(id => id > 0)
  const list = filtered ? raw : filterIgnored(type, raw, aid)
  if (!list.length) {
    if (!silent && !resume) toast('没有需要补全的项目')
    return null
  }
  const keep = !!(resume && existing)
  upsertTask({
    taskId,
    type,
    taskName: meta.name,
    accountId: aid,
    total: list.length,
    success: keep ? (existing.success || 0) : 0,
    failed: 0,
    pending: keep ? Math.max(0, list.length - (existing.success || 0)) : list.length,
    status: 'pending',
    progress: keep ? (existing.progress || 0) : 0,
    createTime: keep ? (existing.createTime || Date.now()) : Date.now(),
    finishedAt: 0,
    failedList: [],
    failedItems: [],
    ids: list,
    cc: cc || 'CN',
    summary: keep ? '正在从断点继续…' : (summary || ''),
    kind: '',
    comparePayload: comparePayload || existing?.comparePayload || null,
    storeCcGroups: storeCcGroups || existing?.storeCcGroups || null,
    cancelRequested: false,
    suspendRequested: false,
  })
  if (!silent && resume) toast('已从断点继续')
  else if (!silent) toast('已加入后台任务')
  kickQueue(type)
  return findTask(taskId)
}

export async function cancelTask(taskId) {
  const t = findTask(taskId)
  if (!t) return
  if (t.status === 'pending') {
    t.status = 'canceled'
    t.finishedAt = Date.now()
    t.summary = '已取消'
    persist()
    return
  }
  if (t.status !== 'running') return
  t.cancelRequested = true
  persist()
  const cancel = runners[t.type]?.cancel
  if (typeof cancel === 'function') await cancel()
  const cur = findTask(taskId)
  if (cur && cur.status === 'running') {
    notifyTaskFinished(cur.type, { canceled: true, summary: '已取消', success: cur.success || 0, failed: cur.failed || 0 })
  }
}

export function retryFailedTask(taskId) {
  const t = findTask(taskId)
  if (!t) return
  if (String(t.type || '').startsWith('cmp_')) {
    restartTask(taskId)
    return
  }
  const rows = t.failedItems?.length
    ? t.failedItems
    : (t.failedList || []).map(id => ({ appId: id, reason: defaultFailReason(t.type) }))
  const ids = rows
    .filter(f => !isClassifiedFail(f) && !isEmptyDataFail(f.reason) && !isIgnored(t.type, f.appId, t.accountId))
    .map(f => Number(f.appId))
    .filter(id => id > 0)
  if (!ids.length) {
    toast('没有可重试的请求失败项')
    return
  }
  enqueueTask({ type: t.type, accountId: t.accountId, ids, cc: t.cc, storeCcGroups: t.storeCcGroups })
}

export function ignoreFailedItems(taskId, ids) {
  const t = findTask(taskId)
  if (!t) return 0
  const list = [...new Set((ids || []).map(Number).filter(id => id > 0))]
  if (!list.length) return 0
  const byKind = { region: [], nodata: [], request: [] }
  const rows = t.failedItems || []
  for (const id of list) {
    const row = rows.find(f => Number(f.appId) === id)
    byKind[classifyIgnoreKind(row)].push(id)
  }
  for (const [kind, group] of Object.entries(byKind)) {
    if (!group.length) continue
    ignoreIds(t.type, group, t.accountId, kind)
    if (t.type === 'store' || t.type === 'genre') {
      ignoreIds(t.type === 'store' ? 'genre' : 'store', group, t.accountId, kind)
    }
  }
  const drop = new Set(list)
  t.failedItems = (t.failedItems || []).filter(f => !drop.has(Number(f.appId)))
  t.failedList = t.failedItems.map(f => f.appId)
  t.failed = t.failedItems.length
  persist()
  toast('已加入忽略列表')
  return list.length
}

export function ignoreEmptyFailedItems(taskId) {
  const t = findTask(taskId)
  if (!t) return 0
  const ids = (t.failedItems || []).filter(f => isEmptyDataFail(f.reason) || failKindOf(f) === 'nodata').map(f => f.appId)
  return ignoreFailedItems(taskId, ids)
}

export async function copyFailedTask(taskId) {
  const t = findTask(taskId)
  const ids = (t?.failedItems?.length ? t.failedItems.map(f => f.appId) : (t?.failedList || []))
    .map(Number)
    .filter(id => id > 0 && !isIgnored(t.type, id, t.accountId))
  if (!ids.length) return false
  try {
    await navigator.clipboard.writeText(ids.join('\n'))
    toast(`已复制${ids.length}个失败项`)
    return true
  } catch {
    toast('复制失败')
    return false
  }
}

export function clearAccountIgnored() {
  if (!clearIgnored(taskCenter.accountId)) {
    toast('当前没有忽略项')
    return false
  }
  toast('已清空忽略列表')
  return true
}

export function restartTask(taskId) {
  const t = findTask(taskId)
  if (!t) return
  const cmp = String(t.type || '').startsWith('cmp_')
  if (cmp && !t.comparePayload?.steamIds) {
    toast('无法继续，请回到比对页重新发起')
    return
  }
  enqueueTask({
    type: t.type,
    accountId: t.accountId,
    ids: t.ids,
    cc: t.cc,
    resume: !cmp,
    filtered: cmp,
    comparePayload: t.comparePayload,
    storeCcGroups: t.storeCcGroups,
    summary: t.summary,
  })
}

export function dismissTask(taskId) {
  taskCenter.tasks = taskCenter.tasks.filter(t => t.taskId !== taskId)
  persist()
}

export function clearFinishedTasks() {
  taskCenter.tasks = taskCenter.tasks.filter(t =>
    t.status === 'running' || t.status === 'pending' || t.status === 'suspended'
  )
  persist()
}

function restoreStoredTask(t, now) {
  const live = t.status === 'running' || t.status === 'pending'
  if (!live && t.finishedAt && now - t.finishedAt >= RETAIN_MS) return null
  const failedItems = dropIgnoredFails(
    t.type,
    t.accountId,
    normalizeFailedItems(t.failedItems?.length ? t.failedItems : t.failedList, t.type),
  )
  return {
    ...t,
    failedItems,
    failedList: failedItems.map(f => f.appId),
    failed: failedItems.length,
    status: live ? 'suspended' : t.status,
    summary: live ? (t.summary || '已挂起，可继续补全') : (t.summary || ''),
    cancelRequested: false,
    suspendRequested: false,
    progress: t.progress || 0,
  }
}

function mergeGenreTasksIntoStore(list) {
  const rest = []
  const genre = []
  const byAid = new Map()
  for (const t of list) {
    if (t.type === 'genre') genre.push(t)
    else rest.push(t)
    if (t.type === 'store') byAid.set(t.accountId || 'none', t)
  }
  for (const t of genre) foldGenreTaskIntoStore(t, rest, byAid)
  return rest
}

function foldGenreTaskIntoStore(t, rest, byAid) {
  const aid = t.accountId || 'none'
  const live = t.status === 'pending' || t.status === 'suspended' || t.status === 'running'
  const existing = byAid.get(aid)
  if (existing) {
    existing.ids = [...new Set([...(existing.ids || []), ...(t.ids || [])])]
    existing.taskName = TASK_META.store.name
    if (live && existing.status !== 'running' && existing.status !== 'pending') {
      existing.status = t.status === 'running' ? 'suspended' : t.status
    }
    return
  }
  const converted = {
    ...t,
    type: 'store',
    taskId: makeTaskId('store', aid),
    taskName: TASK_META.store.name,
    status: t.status === 'running' ? 'suspended' : t.status,
  }
  byAid.set(aid, converted)
  rest.push(converted)
}

export function initTaskCenter() {
  if (started) return
  started = true
  try {
    const parsed = JSON.parse(localStorage.getItem(STORAGE_KEY) || '[]')
    taskCenter.tasks = Array.isArray(parsed)
      ? mergeGenreTasksIntoStore(parsed.filter(t => t && t.taskId && t.type).map(t => restoreStoredTask(t, Date.now())).filter(Boolean))
      : []
  } catch {
    taskCenter.tasks = []
  }
  persist()
  if (!sweeper) sweeper = window.setInterval(pruneExpired, 60 * 1000)
}

export function statusLabel(status) {
  if (status === 'running' || status === 'pending') return '进行中'
  if (status === 'suspended') return '已挂起'
  if (status === 'success') return '已完成'
  if (status === 'failed') return '失败'
  if (status === 'canceled') return '已取消'
  return status || ''
}
