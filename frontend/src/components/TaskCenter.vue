<script setup>
import { computed, nextTick, ref, watch } from 'vue'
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

const emit = defineEmits(['open'])
const trigger = ref(null)
const panel = ref(null)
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

function closePanel() {
  toggleTaskPanel(false)
  nextTick(() => trigger.value?.focus())
}

function openLogs() {
  toggleTaskPanel(false)
  emit('open', 'logs')
}

watch(escapeTick, () => { if (taskCenter.open) closePanel() })
watch(() => taskCenter.open, open => {
  if (open) panel.value?.querySelector('h1')?.focus({ preventScroll: true })
}, { flush: 'post' })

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

const taskPages = computed(() => {
  const active = []
  const history = []
  for (const view of taskViews.value) {
    if (['running', 'pending', 'suspended'].includes(view.t.status)) active.push(view)
    else history.push(view)
  }
  return [active, history]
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
  <div class="task-center">
    <button
      ref="trigger"
      type="button"
      class="task-btn"
      :class="{ open: taskCenter.open }"
      :aria-expanded="taskCenter.open"
      aria-controls="task-pages"
      title="任务中心"
      @click="toggleTaskPanel()"
    >
      <svg class="task-ico" viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
        <rect x="4" y="4" width="16" height="16" rx="3" fill="none" stroke="currentColor" stroke-width="1.8" />
        <path d="M8 9h8M8 12.5h8M8 16h5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
      </svg>
      <span role="status" aria-atomic="true">任务中心{{ running ? ` (${running})` : '' }}</span>
      <span v-if="showDot" class="dot" aria-label="有已结束的任务" />
    </button>
  </div>

  <Teleport v-if="taskCenter.open" to="#task-pages">
    <div id="task-center-panel" ref="panel" @pointerdown.stop>
      <section v-for="(views, side) in taskPages" :key="side" class="paper chapter insert" :class="side ? 'right-page' : 'left-page'">
        <div class="paperhead">
          <template v-if="!side">
            <h1 tabindex="-1">任务中心</h1>
            <button type="button" @click="closePanel">关闭任务中心</button>
          </template>
          <template v-else>
            <h2>任务历史</h2>
            <button type="button" :disabled="!canClear" @click="clearFinishedTasks">清空历史</button>
          </template>
        </div>
        <div class="note">
          <h3 v-if="!side">运行中</h3>
          <div v-if="!views.length" class="empty">
            <p>{{ side ? '暂无任务历史' : '暂无进行中的任务' }}</p>
            <p v-if="!side" class="hint">补全商店信息、评测或开始比对后，可在这里查看进度。</p>
          </div>
          <article
            v-for="v in views"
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
                class="btn sm"
                @click="cancelTask(v.t.taskId)"
              >取消</button>
              <template v-else>
                <button
                  v-if="String(v.t.type || '').startsWith('cmp_')"
                  type="button"
                  class="btn sm"
                  @click="restartTask(v.t.taskId)"
                >重新比对</button>
                <button
                  v-else-if="v.t.status === 'canceled' || v.t.status === 'suspended'"
                  type="button"
                  class="btn sm"
                  @click="restartTask(v.t.taskId)"
                >继续补全</button>
                <button
                  v-else-if="v.groups.request.length"
                  type="button"
                  class="btn sm"
                  @click="retryFailedTask(v.t.taskId)"
                >重试失败项</button>
                <button type="button" class="btn sm" @click="dismissTask(v.t.taskId)">关闭</button>
              </template>
            </div>
          </article>
        </div>
        <footer>
          <template v-if="side">
            <button type="button" @click="openLogs">运行日志</button>
            <button type="button" :disabled="!canClearIgnored" @click="onClearIgnored">清空忽略列表</button>
          </template>
          <span v-else>{{ running }} 项未结束</span>
        </footer>
      </section>
    </div>
  </Teleport>
</template>

<style scoped>
.task-btn { position: relative; gap: 4px; }
.task-btn.open { background: color-mix(in srgb, currentColor 14%, transparent); }
.dot {
  position: absolute;
  top: 5px;
  right: 5px;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--gold);
}
#task-center-panel {
  display: contents;
  --text: var(--ink);
  --muted: color-mix(in srgb, var(--ink) 79%, var(--paper));
  --accent: var(--page-accent);
  --border: var(--rule);
}
#task-center-panel .note { overflow-wrap: anywhere; }
#task-center-panel .note h3 { margin-top: .5em; }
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
  padding: 16px;
  border-left: 3px solid var(--gold);
  background: color-mix(in srgb, var(--gold) 24%, transparent);
}
#task-center-panel .empty .hint { margin-top: 8px; font-size: 12px; line-height: 1.5; }
#task-center-panel .card {
  padding: 12px 4px;
  border-bottom: 1px solid var(--rule);
}
#task-center-panel .card.hl { background: var(--hover); }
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
#task-center-panel .tag.pending { color: var(--ink); background: var(--hover); }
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
  background: var(--rule);
  overflow: hidden;
}
#task-center-panel .fill {
  height: 100%;
  background: var(--accent);
  border-radius: 999px;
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
  background: var(--paper);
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
#task-center-panel .tag { white-space: nowrap; }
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
#task-center-panel .actions { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 10px; justify-content: flex-end; }
</style>
