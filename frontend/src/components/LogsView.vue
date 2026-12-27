<script setup>
import { ref, computed } from 'vue'
import { SavePlainTextFile } from '../../wailsjs/go/main/App'
import {
  appLogTick, readAppLog, clearAppLog, formatAppLogText, pageLabel, logApp,
} from '../utils/errorLog.js'
import { useAppConfirm } from '../composables/useAppConfirm.js'
import EmptyState from './EmptyState.vue'

const emit = defineEmits(['toast'])
const confirm = useAppConfirm()
const level = ref('all')
const q = ref('')
const filters = [
  { id: 'all', label: '全部' },
  { id: 'info', label: '信息' },
  { id: 'warn', label: '警告' },
  { id: 'error', label: '错误' },
]

const LOG_VIEW_LIMIT = 500

const hasAny = computed(() => { appLogTick.value; return readAppLog().length > 0 })
const filteredRows = computed(() => {
  appLogTick.value
  let list = readAppLog().slice().reverse()
  if (level.value !== 'all') list = list.filter(e => e.level === level.value)
  const s = q.value.trim().toLowerCase()
  if (!s) return list
  return list.filter(e =>
    [pageLabel(e.page), e.page, e.action, e.summary].join(' ').toLowerCase().includes(s)
  )
})
const rows = computed(() => filteredRows.value.slice(0, LOG_VIEW_LIMIT))
const truncated = computed(() => filteredRows.value.length > LOG_VIEW_LIMIT)

function fmtTime(at) {
  try {
    return new Date(at).toLocaleString('zh-CN', {
      month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit', second: '2-digit',
    })
  } catch { return at || '' }
}

function levelText(lv) {
  if (lv === 'error') return '错误'
  if (lv === 'warn') return '警告'
  return '信息'
}

async function onClear() {
  const ok = await confirm({
    title: '清空运行日志',
    message: '将删除本机保存的全部运行日志，且无法撤销。',
    danger: true,
  })
  if (!ok) return
  clearAppLog()
}

async function onExport() {
  try {
    const path = await SavePlainTextFile('steamtools_app_log.txt', formatAppLogText(), '导出运行日志')
    if (path) {
      logApp('info', 'logs', '导出', '运行日志已导出')
      emit('toast', `已导出：${path}`)
    }
  } catch (e) {
    emit('toast', e?.message || String(e))
  }
}
</script>

<template>
  <div class="log-page">
    <div class="log-controls">
      <div class="filters">
        <button
          v-for="f in filters"
          :key="f.id"
          type="button"
          :aria-pressed="level === f.id"
          @click="level = f.id"
        >{{ f.label }}</button>
      </div>
      <input v-model="q" type="search" class="sm" aria-label="搜索运行日志" placeholder="搜索页面 / 动作 / 摘要" />
      <button type="button" class="btn sm" @click="onExport">导出 txt</button>
      <button type="button" class="btn sm" :disabled="!hasAny" @click="onClear">清空</button>
    </div>

    <EmptyState
      v-if="!rows.length"
      icon="clipboard"
      :title="hasAny ? '无匹配日志' : '暂无运行日志'"
      :description="hasAny ? '试试其他级别或搜索词' : '查询、缓存、导出、账号变更与监控操作会记录在这里，仅保存在本机，不会上传。'"
      :hint="hasAny ? '' : '点过查询后可在此查看开始 / 成功 / 失败过程'"
    />

    <ul v-else class="log-list">
      <li v-if="truncated" class="cap-hint">仅显示最近 {{ LOG_VIEW_LIMIT }} 条，共 {{ filteredRows.length }} 条匹配；搜索与筛选仍覆盖全部日志</li>
      <li v-for="(e, i) in rows" :key="e.at + i" class="log-row">
        <time :datetime="e.at">{{ fmtTime(e.at) }}</time>
        <div class="log-entry">
          <span class="lvl" :class="e.level">{{ levelText(e.level) }}</span>
          <b>{{ pageLabel(e.page) }} · {{ e.action }}</b>
          <div v-if="e.summary">{{ e.summary }}</div>
        </div>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.log-page { color: var(--ink); }
.log-controls, .filters { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.log-controls { padding-bottom: 8px; border-bottom: 1px solid var(--line); }
.filters button { color: var(--ink); min-width: 44px; min-height: 44px; }
.filters button:hover { text-decoration: underline; }
.filters [aria-pressed=true] { color: var(--page-accent); font-weight: 700; border-bottom: 2px solid currentColor; }
.log-controls input { flex: 1 1 140px; min-width: 0; color: var(--ink); background: var(--paper); border-color: var(--line); }
.log-list { list-style: none; padding: 0; margin: 0; }
.cap-hint { padding-block: 8px; font-size: 13.5px; color: var(--pine); }
.log-row {
  display: grid;
  grid-template-columns: min(31%, 136px) minmax(0, 1fr);
  gap: 8px;
  padding-block: 10px;
  border-bottom: 1px solid var(--line);
  font-size: 14.5px;
  line-height: 1.5;
  overflow-wrap: anywhere;
}
.log-row time { color: var(--pine); font-size: 13.5px; font-variant-numeric: tabular-nums; }
.log-entry { text-align: right; }
.lvl { color: var(--pine); font-size: 13.5px; margin-right: 6px; }
.lvl.warn { color: var(--warn); }
.lvl.error { color: var(--danger); }
</style>
