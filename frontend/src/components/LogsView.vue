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
  <div class="panel">
    <div class="toolbar">
      <div class="filters">
        <button
          v-for="f in filters"
          :key="f.id"
          type="button"
          class="chip"
          :class="{ active: level === f.id }"
          @click="level = f.id"
        >{{ f.label }}</button>
      </div>
      <input v-model="q" type="search" class="search-input" placeholder="搜索页面 / 动作 / 摘要" />
      <div class="actions">
        <button type="button" class="btn sm" :disabled="!hasAny" @click="onClear">清空</button>
        <button type="button" class="btn sm" @click="onExport">导出 txt</button>
      </div>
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
        <time>{{ fmtTime(e.at) }}</time>
        <span class="lvl" :class="e.level">{{ levelText(e.level) }}</span>
        <span class="page">{{ pageLabel(e.page) }}</span>
        <span class="sum"><b>{{ e.action }}</b> {{ e.summary }}</span>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.panel {
  display: flex;
  flex-direction: column;
  min-width: 0;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
}
.toolbar {
  display: flex;
  gap: 10px;
  align-items: center;
  flex-wrap: wrap;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
}
.filters { display: flex; gap: 6px; }
.chip {
  padding: 5px 12px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  font-size: 12px;
}
.chip.active { border-color: var(--accent); background: var(--accent-soft); color: var(--accent); font-weight: 600; }
.search-input {
  flex: 1;
  min-width: 160px;
  padding: 8px 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  font-size: 13px;
}
.actions { display: flex; gap: 6px; margin-left: auto; }
.btn.sm { padding: 6px 12px; border-radius: 6px; border: 1px solid var(--border); font-size: 12px; }
.btn.sm:disabled { opacity: 0.5; }
.log-list { list-style: none; padding: 0 0 12px; }
.cap-hint {
  padding: 8px 16px;
  font-size: 12px;
  color: var(--muted);
  border-bottom: 1px solid var(--border);
}
.log-row {
  display: grid;
  grid-template-columns: 132px 52px 88px 1fr;
  gap: 8px;
  align-items: start;
  padding: 10px 16px;
  border-bottom: 1px solid var(--border);
  font-size: 12px;
}
.log-row time { color: var(--muted); font-variant-numeric: tabular-nums; }
.page { color: var(--muted); }
.sum { line-height: 1.5; min-width: 0; word-break: break-word; }
.sum b { font-weight: 600; margin-right: 6px; }
.lvl {
  display: inline-block;
  text-align: center;
  padding: 1px 0;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
}
.lvl.info { color: var(--success); background: var(--success-soft); }
.lvl.warn { color: var(--warn); background: var(--warn-soft); }
.lvl.error { color: var(--danger); background: var(--danger-soft); }
@media (max-width: 900px) {
  .log-row { grid-template-columns: 1fr 1fr; }
  .sum { grid-column: 1 / -1; }
}
</style>
