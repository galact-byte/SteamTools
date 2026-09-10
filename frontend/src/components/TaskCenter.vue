<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import { useAppConfirm, useEscapeTick } from '../composables/useAppConfirm.js'
import {
  taskCenter,
  currentTasks,
  runningCount,
  hasFinishedHint,
  hasFinished,
  toggleTaskPanel,
  cancelTask,
  retryFailedTask,
  restartTask,
  dismissTask,
  clearFinishedTasks,
  copyFailedTask,
  ignoreFailedItems,
  clearAccountIgnored,
  statusLabel,
  taskOutcomeView,
} from '../utils/taskCenter.js'
import { gameNameOf } from '../utils/gameNameIndex.js'
import { realAppName, unnamedAppLabel } from '../utils/storePrices.js'
import { formatAccountSelectLabel } from '../utils/accountCaption.js'
import {
  enrichIgnore,
  hasIgnored,
  isEmptyDataFail,
  isIgnored,
  globalIgnoreAccount,
} from '../utils/enrichIgnore.js'
import { failKindOf } from '../utils/failKind.js'
import { isGlobalTaskAccount } from '../utils/storeCatalog.js'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
})

function taskAccountTitle(t) {
  if (String(t.type || '').startsWith('cmp_')) return ''
  if (isGlobalTaskAccount(t.accountId) && (t.type === 'store' || t.type === 'review' || t.type === 'genre')) {
    return '全部账号'
  }
  const acc = props.accounts.find(a => a.id === t.accountId)
  if (acc) return formatAccountSelectLabel(acc, props.accounts)
  const raw = t.accountId || ''
  return raw === 'none' ? '' : raw
}

const root = ref(null)
const trigger = ref(null)
const panelStyle = ref({})
const escapeTick = useEscapeTick()
const confirm = useAppConfirm()
const tasks = currentTasks
const running = runningCount
const showDot = computed(() => !running.value && hasFinishedHint.value)
const canClear = hasFinished
const groupOpen = ref({})
const canClearIgnored = computed(() => {
  void enrichIgnore.rev
  return hasIgnored(taskCenter.accountId)
})

watch(escapeTick, () => { taskCenter.open = false })

watch(() => taskCenter.open, (v) => {
  if (v) nextTick(placePanel)
})

function placePanel() {
  const el = trigger.value
  if (!el) return
  const r = el.getBoundingClientRect()
  const width = 480
  const left = Math.min(Math.max(12, r.right - width), window.innerWidth - width - 12)
  panelStyle.value = {
    top: `${r.bottom + 8}px`,
    left: `${left}px`,
    width: `${width}px`,
  }
}

function onDocDown(e) {
  if (!taskCenter.open) return
  const t = e.target
  if (root.value?.contains(t)) return
  if (t?.closest?.('#task-center-panel')) return
  if (t?.closest?.('.modal-backdrop')) return
  taskCenter.open = false
}

function onWin() {
  if (taskCenter.open) placePanel()
}

onMounted(() => {
  document.addEventListener('mousedown', onDocDown)
  window.addEventListener('resize', onWin)
  window.addEventListener('scroll', onWin, true)
})
onUnmounted(() => {
  document.removeEventListener('mousedown', onDocDown)
  window.removeEventListener('resize', onWin)
  window.removeEventListener('scroll', onWin, true)
})

function formatTime(ts) {
  if (!ts) return ''
  const d = new Date(ts)
  return d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}

const FAIL_SHOW = 40

function buildFailRows(t) {
  const raw = t.failedItems?.length
    ? t.failedItems
    : (t.failedList || []).map(id => ({ appId: id, name: '', reason: '' }))
  return raw
    .filter(f => {
      if (f.cc && isIgnored(t.type, f.appId, globalIgnoreAccount(f.cc))) return false
      return !isIgnored(t.type, f.appId, t.accountId)
    })
    .map(f => ({
      ...f,
      name: gameNameOf(f.appId) || realAppName(f.name) || unnamedAppLabel(f.appId),
    }))
}

function buildFailGroups(rows) {
  const region = []
  const nodata = []
  const request = []
  for (const f of rows) {
    const k = failKindOf(f)
    if (k === 'region') region.push(f)
    else if (k === 'nodata' || isEmptyDataFail(f.reason)) nodata.push(f)
    else request.push(f)
  }
  return { region, nodata, request }
}

function shownOf(list) {
  return list.length > FAIL_SHOW ? list.slice(0, FAIL_SHOW) : list
}

const taskViews = computed(() => {
  void enrichIgnore.rev
  return tasks.value.map(t => {
    void t.progress
    void t.success
    void t.pending
    void t.failed
    void t.failedItems
    const rows = buildFailRows(t)
    const groups = buildFailGroups(rows)
    return {
      t,
      accountTitle: taskAccountTitle(t),
      outcome: taskOutcomeView(t, rows),
      rows,
      groups,
      shownRegion: shownOf(groups.region),
      shownNodata: shownOf(groups.nodata),
      shownRequest: shownOf(groups.request),
      moreRegion: Math.max(0, groups.region.length - FAIL_SHOW),
      moreNodata: Math.max(0, groups.nodata.length - FAIL_SHOW),
      moreRequest: Math.max(0, groups.request.length - FAIL_SHOW),
    }
  })
})

function isGroupOpen(taskId, key) {
  return groupOpen.value[`${taskId}:${key}`] === true
}

function toggleGroup(taskId, key) {
  const id = `${taskId}:${key}`
  groupOpen.value = { ...groupOpen.value, [id]: !isGroupOpen(taskId, key) }
}

function openStore(appId) {
  const id = Number(appId)
  if (!(id > 0)) return
  BrowserOpenURL(`https://store.steampowered.com/app/${id}/`)
}

function ignoreOne(taskId, appId, cc) {
  ignoreFailedItems(taskId, [appId], cc)
}

async function onClearIgnored() {
  const ok = await confirm({
    title: '清空忽略列表',
    message: '将清除当前账号下标签、商店信息、评测的全部忽略项。之后补全任务会重新请求这些 AppID。',
    danger: true,
  })
  if (!ok) return
  clearAccountIgnored()
}
</script>

<template>
  <div ref="root" class="task-center">
    <button
      ref="trigger"
      type="button"
      class="task-btn"
      :class="{ spinning: running > 0, open: taskCenter.open }"
      title="任务中心"
      @click="toggleTaskPanel()"
    >
      <svg class="task-ico" viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
        <rect x="4" y="4" width="16" height="16" rx="3" fill="none" stroke="currentColor" stroke-width="1.8" />
        <path d="M8 9h8M8 12.5h8M8 16h5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
      </svg>
      <span v-if="running > 0" class="badge">{{ running > 99 ? '99+' : running }}</span>
      <span v-else-if="showDot" class="dot" />
    </button>

    <Teleport to="body">
      <div
        v-if="taskCenter.open"
        id="task-center-panel"
        class="panel"
        :style="panelStyle"
        role="dialog"
        aria-label="任务中心"
      >
        <div class="panel-head">
          <strong>任务中心</strong>
          <div class="head-actions">
            <button type="button" class="text-btn" :disabled="!canClearIgnored" @click="onClearIgnored">清空忽略列表</button>
            <button type="button" class="text-btn" :disabled="!canClear" @click="clearFinishedTasks">全部清空</button>
          </div>
        </div>
        <div v-if="!tasks.length" class="empty">
          <p>暂无进行中的任务</p>
          <p class="hint">在「拥有游戏」补全商店信息（含标签）或评测，或在比对页开始比对后，进度会显示在这里。</p>
        </div>
        <div v-else class="list">
          <article
            v-for="v in taskViews"
            :key="v.t.taskId"
            class="card"
            :class="[v.t.status, { hl: taskCenter.highlightId === v.t.taskId }]"
          >
            <div class="card-top">
              <div class="title">
                <span class="name">{{ v.t.taskName }}</span>
                <span v-if="v.accountTitle" class="account">{{ v.accountTitle }}</span>
              </div>
              <span class="tag" :class="v.t.status">{{ statusLabel(v.t.status) }}</span>
            </div>
            <div class="bar-row">
              <div class="track">
                <div class="fill" :style="{ width: Math.min(100, v.t.progress || 0) + '%' }" />
              </div>
              <span class="pct">{{ Math.min(100, v.t.progress || 0) }}%</span>
            </div>
            <p class="stats">
              成功 {{ v.outcome.success }}
              <template v-if="v.outcome.region"> / 区域限制 {{ v.outcome.region }}</template>
              <template v-if="v.outcome.nodata"> / 无数据 {{ v.outcome.nodata }}</template>
              / 失败 {{ v.outcome.request }}
              <template v-if="v.outcome.pending > 0"> / 剩余 {{ v.outcome.pending }}</template>
              / 总计 {{ v.outcome.total }}
            </p>
            <div v-if="v.rows.length" class="fails">
              <div class="fail-head">
                <span>结果明细 {{ v.rows.length }}</span>
                <button type="button" class="text-btn" @click="copyFailedTask(v.t.taskId)">复制名单</button>
              </div>
              <section v-if="v.groups.region.length" class="fail-group">
                <button type="button" class="group-head" @click="toggleGroup(v.t.taskId, 'region')">
                  <span>区域限制 {{ v.groups.region.length }}</span>
                  <span class="chev">{{ isGroupOpen(v.t.taskId, 'region') ? '▾' : '▸' }}</span>
                </button>
                <ul v-if="isGroupOpen(v.t.taskId, 'region')">
                  <li v-for="f in v.shownRegion" :key="'r'+ (f.cc || '') + f.appId" class="fail-row">
                    <div class="fail-main">
                      <a class="fail-name" href="#" title="打开 Steam 商店页面" @click.prevent="openStore(f.appId)">{{ f.name || f.appId }}</a>
                      <span v-if="f.name" class="fail-id">{{ f.appId }}</span>
                    </div>
                    <button type="button" class="ignore-btn" @click="ignoreOne(v.t.taskId, f.appId, f.cc)">忽略</button>
                  </li>
                  <li v-if="v.moreRegion" class="fail-more">还有 {{ v.moreRegion }} 条</li>
                </ul>
              </section>
              <section v-if="v.groups.nodata.length" class="fail-group">
                <button type="button" class="group-head" @click="toggleGroup(v.t.taskId, 'nodata')">
                  <span>无数据 {{ v.groups.nodata.length }}</span>
                  <span class="chev">{{ isGroupOpen(v.t.taskId, 'nodata') ? '▾' : '▸' }}</span>
                </button>
                <ul v-if="isGroupOpen(v.t.taskId, 'nodata')">
                  <li v-for="f in v.shownNodata" :key="'n'+ (f.cc || '') + f.appId" class="fail-row">
                    <div class="fail-main">
                      <a class="fail-name" href="#" title="打开 Steam 商店页面" @click.prevent="openStore(f.appId)">{{ f.name || f.appId }}</a>
                      <span v-if="f.name" class="fail-id">{{ f.appId }}</span>
                    </div>
                    <button type="button" class="ignore-btn" @click="ignoreOne(v.t.taskId, f.appId, f.cc)">忽略</button>
                  </li>
                  <li v-if="v.moreNodata" class="fail-more">还有 {{ v.moreNodata }} 条</li>
                </ul>
              </section>
              <section v-if="v.groups.request.length" class="fail-group">
                <button type="button" class="group-head" @click="toggleGroup(v.t.taskId, 'request')">
                  <span>请求失败 {{ v.groups.request.length }}</span>
                  <span class="chev">{{ isGroupOpen(v.t.taskId, 'request') ? '▾' : '▸' }}</span>
                </button>
                <ul v-if="isGroupOpen(v.t.taskId, 'request')">
                  <li v-for="f in v.shownRequest" :key="'q'+ (f.cc || '') + f.appId" class="fail-row">
                    <div class="fail-main">
                      <a class="fail-name" href="#" title="打开 Steam 商店页面" @click.prevent="openStore(f.appId)">{{ f.name || f.appId }}</a>
                      <span v-if="f.name" class="fail-id">{{ f.appId }}</span>
                      <span v-if="f.reason" class="fail-reason request">{{ f.reason }}</span>
                    </div>
                    <button type="button" class="ignore-btn" @click="ignoreOne(v.t.taskId, f.appId, f.cc)">忽略</button>
                  </li>
                  <li v-if="v.moreRequest" class="fail-more">还有 {{ v.moreRequest }} 条</li>
                </ul>
              </section>
            </div>
            <p v-if="v.t.summary" class="summary">{{ v.t.summary }}</p>
            <p class="time">{{ formatTime(v.t.createTime) }}</p>
            <div class="actions">
              <button
                v-if="v.t.status === 'running' || v.t.status === 'pending'"
                type="button"
                class="btn"
                @click="cancelTask(v.t.taskId)"
              >取消</button>
              <template v-else>
                <button
                  v-if="String(v.t.type || '').startsWith('cmp_')"
                  type="button"
                  class="btn"
                  @click="restartTask(v.t.taskId)"
                >重新比对</button>
                <button
                  v-else-if="v.t.status === 'canceled' || v.t.status === 'suspended'"
                  type="button"
                  class="btn"
                  @click="restartTask(v.t.taskId)"
                >继续补全</button>
                <button
                  v-else-if="v.groups.request.length"
                  type="button"
                  class="btn"
                  @click="retryFailedTask(v.t.taskId)"
                >重试失败项</button>
                <button type="button" class="btn" @click="dismissTask(v.t.taskId)">关闭</button>
              </template>
            </div>
          </article>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.task-center { position: relative; }
.task-btn {
  position: relative;
  width: 36px;
  height: 36px;
  display: grid;
  place-items: center;
  border-radius: 8px;
  background: var(--surface);
  border: 1px solid var(--border);
  color: var(--text);
}
.task-btn:hover, .task-btn.open { background: var(--surface-2); }
.task-btn.spinning .task-ico { animation: spin 1.1s linear infinite; }
.badge {
  position: absolute;
  top: -5px;
  right: -5px;
  min-width: 16px;
  height: 16px;
  padding: 0 4px;
  border-radius: 999px;
  background: var(--danger);
  color: #fff;
  font-size: 10px;
  font-weight: 700;
  line-height: 16px;
  text-align: center;
}
.dot {
  position: absolute;
  top: 5px;
  right: 5px;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--warn);
  box-shadow: 0 0 0 2px var(--surface);
}
@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>

<style>
#task-center-panel.panel {
  position: fixed;
  max-height: min(72vh, 560px);
  overflow: hidden;
  display: flex;
  flex-direction: column;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 12px;
  box-shadow: var(--shadow);
  z-index: 120;
  color: var(--text);
}
#task-center-panel .panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 12px 14px;
  border-bottom: 1px solid var(--border);
  font-size: 14px;
}
#task-center-panel .head-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}
#task-center-panel .text-btn {
  font-size: 12px;
  color: var(--accent);
  font-weight: 600;
  background: none;
  border: 0;
  cursor: pointer;
}
#task-center-panel .text-btn:disabled { opacity: .4; cursor: default; }
#task-center-panel .empty {
  padding: 28px 18px;
  text-align: center;
  color: var(--muted);
  font-size: 13px;
}
#task-center-panel .empty .hint { margin-top: 8px; font-size: 12px; line-height: 1.5; }
#task-center-panel .list {
  overflow: auto;
  padding: 10px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
#task-center-panel .card {
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 12px;
  background: var(--surface-2);
}
#task-center-panel .card.hl { outline: 2px solid var(--accent); }
#task-center-panel .card-top { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
#task-center-panel .title { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
#task-center-panel .name { font-size: 13px; font-weight: 650; }
#task-center-panel .account { font-size: 11px; color: var(--muted); }
#task-center-panel .tag {
  font-size: 11px;
  font-weight: 700;
  padding: 2px 8px;
  border-radius: 999px;
}
#task-center-panel .tag.running,
#task-center-panel .tag.pending { color: #1468b3; background: var(--accent-soft); }
#task-center-panel .tag.success { color: var(--success); background: var(--success-soft); }
#task-center-panel .tag.failed { color: var(--danger); background: var(--danger-soft); }
#task-center-panel .tag.canceled,
#task-center-panel .tag.suspended { color: var(--muted); background: var(--surface); border: 1px solid var(--border); }
#task-center-panel .tag.suspended { color: var(--warn); }
#task-center-panel .bar-row { display: flex; align-items: center; gap: 8px; margin-top: 10px; }
#task-center-panel .track {
  flex: 1;
  height: 6px;
  border-radius: 999px;
  background: rgba(26, 159, 255, 0.16);
  overflow: hidden;
}
#task-center-panel .fill {
  height: 100%;
  background: var(--accent);
  border-radius: 999px;
  transition: width .25s ease;
}
#task-center-panel .card.failed .fill { background: var(--danger); }
#task-center-panel .card.success .fill { background: var(--success); }
#task-center-panel .card.canceled .fill,
#task-center-panel .card.suspended .fill { background: var(--muted); }
#task-center-panel .pct { font-size: 12px; font-weight: 700; color: var(--muted); width: 38px; text-align: right; }
#task-center-panel .stats { margin-top: 8px; font-size: 12px; color: var(--text); }
#task-center-panel .fails {
  margin-top: 8px;
  padding: 8px;
  border-radius: 8px;
  background: var(--surface);
  border: 1px solid var(--border);
}
#task-center-panel .fail-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;
  font-weight: 650;
  margin-bottom: 6px;
}
#task-center-panel .fail-head-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}
#task-center-panel .fail-group {
  margin-top: 8px;
}
#task-center-panel .group-head {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 2px;
  border: 0;
  background: none;
  color: var(--muted);
  font-size: 12px;
  font-weight: 650;
  cursor: pointer;
}
#task-center-panel .group-head:hover { color: var(--text); }
#task-center-panel .chev { font-size: 11px; }
#task-center-panel .fails ul {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 6px;
  max-height: 180px;
  overflow: auto;
}
#task-center-panel .fail-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;
  line-height: 1.4;
}
#task-center-panel .fail-main {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 6px;
  min-width: 0;
}
#task-center-panel .fail-name {
  color: var(--accent);
  text-decoration: none;
  cursor: pointer;
  font-weight: 650;
}
#task-center-panel .fail-name:hover { text-decoration: underline; }
#task-center-panel .fail-id { color: var(--muted); font-size: 11px; }
#task-center-panel .fail-reason.empty { color: var(--muted); }
#task-center-panel .fail-reason.request { color: var(--danger); }
#task-center-panel .ignore-btn {
  flex-shrink: 0;
  font-size: 11px;
  color: var(--muted);
  background: none;
  border: 0;
  cursor: pointer;
  padding: 0 2px;
}
#task-center-panel .ignore-btn:hover { color: var(--text); }
#task-center-panel .fail-more {
  color: var(--muted);
  font-size: 11px;
  padding: 2px 0;
}
#task-center-panel .summary { margin-top: 4px; font-size: 12px; color: var(--muted); line-height: 1.4; }
#task-center-panel .time { margin-top: 4px; font-size: 11px; color: var(--muted); }
#task-center-panel .actions { display: flex; gap: 8px; margin-top: 10px; justify-content: flex-end; }
#task-center-panel .btn {
  padding: 4px 10px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface);
  font-size: 12px;
  cursor: pointer;
  color: inherit;
}
[data-theme="dark"] #task-center-panel .tag.running,
[data-theme="dark"] #task-center-panel .tag.pending { color: #7ec8ff; }
</style>
