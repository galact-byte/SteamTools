<script setup>
import { ref, computed, watch } from 'vue'
import { useInfiniteScroll } from '../composables/useInfiniteScroll.js'
import { ExportAchievementCompareJSON } from '../../wailsjs/go/main/App'
import { logExport } from '../utils/errorLog.js'
import { formatAccountCaption, shortAccountLabel } from '../utils/accountCaption.js'
import { compareState } from '../utils/compareJobs.js'
import { colorOf } from '../utils/compareColors.js'
import { onlyUnlockedRows, allLockedRows } from '../utils/compareInsights.js'
import CompareSummary from './CompareSummary.vue'
import StoreGameName from './StoreGameName.vue'
import ExportPicker from './ExportPicker.vue'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
})
const emit = defineEmits(['toast'])
const exportOpen = ref(false)
const search = ref('')
const sortKey = ref('name')
const sortDir = ref('asc')
const tab = ref('common')
const PAGE_SIZE = 200
const visibleLimit = ref(PAGE_SIZE)

const job = computed(() => compareState.achievement)
const result = computed(() => job.value.result)
const validIds = computed(() => result.value?.validIds || [])
const accountResults = computed(() => result.value?.accounts || [])
const commonUnlocked = computed(() => result.value?.commonUnlocked || [])
const okAccounts = computed(() => accountResults.value.filter(a => a.status === 'ok'))
const lockedRows = computed(() => allLockedRows(okAccounts.value))

const tabs = computed(() => {
  const list = [{ id: 'common', label: '共同解锁', title: '所有成功账号都已解锁', count: commonUnlocked.value.length }]
  for (const acc of okAccounts.value) {
    list.push({
      id: `only-${acc.steamId}`,
      label: `${shortAccountLabel(acc.steamId, props.accounts, acc.label)} 独有解锁`,
      title: formatAccountCaption(acc.steamId, props.accounts, acc.label),
      count: onlyUnlockedRows(okAccounts.value, acc.steamId).length,
    })
  }
  list.push({ id: 'locked', label: '都未解锁', count: lockedRows.value.length })
  return list
})

const tabSid = computed(() => tab.value.startsWith('only-') ? tab.value.slice(5) : '')
const currentRows = computed(() => {
  if (tab.value === 'common') return commonUnlocked.value
  if (tab.value === 'locked') return lockedRows.value
  if (tabSid.value) return onlyUnlockedRows(okAccounts.value, tabSid.value)
  return []
})

const filteredRows = computed(() => {
  const q = search.value.trim().toLowerCase()
  let list = currentRows.value.filter(r =>
    !q ||
    String(r.displayName || '').toLowerCase().includes(q) ||
    String(r.apiName || '').toLowerCase().includes(q) ||
    String(r.description || '').toLowerCase().includes(q)
  )
  const dir = sortDir.value === 'asc' ? 1 : -1
  return [...list].sort((a, b) => {
    if (sortKey.value === 'status') return (Number(!!a.achieved) - Number(!!b.achieved)) * dir
    return String(a.displayName || a.apiName || '').localeCompare(String(b.displayName || b.apiName || ''), 'zh-CN') * dir
  })
})

const visibleRows = computed(() => filteredRows.value.slice(0, visibleLimit.value))
const hasMore = computed(() => filteredRows.value.length > visibleLimit.value)

function loadMore() {
  visibleLimit.value += PAGE_SIZE
}
const { sentinel } = useInfiniteScroll(loadMore, { hasMore })

watch([search, sortKey, sortDir, tab], () => {
  visibleLimit.value = PAGE_SIZE
})

watch(
  () => [!!result.value, tabs.value.map(t => t.id).join('\0')],
  ([hasResult, joined]) => {
    if (!hasResult) return
    const ids = joined ? String(joined).split('\0') : []
    if (!ids.includes(tab.value)) tab.value = ids[0] || 'common'
  },
)

const rates = computed(() => okAccounts.value.map(a => {
  const pct = a.totalCount ? Math.round((a.unlockedCount / a.totalCount) * 100) : 0
  return {
    sid: a.steamId,
    label: shortAccountLabel(a.steamId, props.accounts, a.label),
    title: formatAccountCaption(a.steamId, props.accounts, a.label),
    pct,
    n: a.unlockedCount,
  }
}))
const gap = computed(() => {
  const ns = rates.value.map(r => r.n)
  if (ns.length < 2) return 0
  return Math.max(...ns) - Math.min(...ns)
})
const summaryItems = computed(() => [
  { label: '总成就数', value: okAccounts.value[0]?.totalCount || '—' },
  { label: '解锁数差距', value: gap.value },
])
const breakdown = computed(() => rates.value.map(r => ({
  sid: r.sid,
  label: r.label,
  title: r.title,
  value: r.n,
  sub: `${r.pct}%`,
  color: colorOf(r.sid),
})))
const exportSummaryItems = computed(() => [
  ...summaryItems.value,
  ...rates.value.map(r => ({ label: r.title, value: `${r.n}（${r.pct}%）` })),
])

const exportFields = [
  { key: 'displayName', label: '成就名称', accessor: r => r.displayName || r.apiName },
  { key: 'description', label: '描述' },
  { key: 'achieved', label: '解锁状态', accessor: r => r.achieved ? '已解锁' : '未解锁' },
  { key: 'unlockTime', label: '解锁时间' },
]

function toggleSort(key) {
  if (sortKey.value === key) sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  else {
    sortKey.value = key
    sortDir.value = 'asc'
  }
}

function sortMark(key) {
  if (sortKey.value !== key) return ''
  return sortDir.value === 'asc' ? ' ↑' : ' ↓'
}

function iconOf(row) {
  return row.achieved ? (row.icon || row.iconGray) : (row.iconGray || row.icon)
}

function statusText(row) {
  if (tab.value === 'locked') return '都未解锁'
  if (tabSid.value) return '仅该账号解锁'
  return row.achieved ? '已解锁' : '未解锁'
}

async function exportJSON() {
  if (!result.value?.validIds?.length) return
  try {
    const path = await ExportAchievementCompareJSON(result.value)
    if (path) {
      logExport('achcompare', 'JSON', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('achcompare', 'JSON', false, e)
    emit('toast', e?.message || String(e))
  }
}
</script>

<template>
  <div>
    <p v-if="result?.skipped" class="skip">{{ result.skipReason }}</p>
    <div v-if="result?.gameName" class="game-title">
      <StoreGameName :app-id="result.appId" :name="result.gameName" @copied="emit('toast', `已复制游戏编号 ${$event}`)" />
    </div>
    <CompareSummary :items="summaryItems" :breakdown="breakdown" breakdown-title="各账号解锁 / 完成率" />
    <div class="toolbar">
      <div class="tabs">
        <button
          v-for="t in tabs"
          :key="t.id"
          class="tab"
          :class="{ active: tab === t.id }"
          :style="t.id.startsWith('only-') ? { '--tab-color': colorOf(t.id.slice(5)) } : {}"
          :title="t.title"
          @click="tab = t.id"
        >{{ t.label }} <span class="badge">{{ t.count }}</span></button>
      </div>
      <div class="export-actions">
        <input v-model="search" type="search" class="search" placeholder="搜索名称 / API / 描述" />
        <button class="btn" :disabled="!validIds.length" @click="exportJSON">导出 JSON</button>
        <button class="btn" :disabled="!filteredRows.length" @click="exportOpen = true">导出 CSV / Excel</button>
      </div>
    </div>
    <div v-if="!filteredRows.length" class="empty-state"><p>当前分类暂无成就</p></div>
    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th style="width:48px"></th>
            <th class="sortable" @click="toggleSort('name')">名称{{ sortMark('name') }}</th>
            <th>描述</th>
            <th style="width:120px">状态</th>
            <th style="width:150px">解锁时间</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in visibleRows" :key="row.apiName">
            <td>
              <img v-if="iconOf(row)" class="icon" :src="iconOf(row)" alt="" loading="lazy" />
            </td>
            <td>{{ row.displayName || row.apiName }}</td>
            <td>{{ row.description || '—' }}</td>
            <td>{{ statusText(row) }}</td>
            <td>{{ row.unlockTime || '—' }}</td>
          </tr>
        </tbody>
      </table>
      <div v-if="hasMore" ref="sentinel" class="load-more">还有 {{ filteredRows.length - visibleLimit }} 项</div>
    </div>
    <ExportPicker
      :open="exportOpen"
      file-name="achievement_compare"
      :fields="exportFields"
      :rows="filteredRows"
      :summary-items="exportSummaryItems"
      @close="exportOpen = false"
      @toast="emit('toast', $event)"
    />
  </div>
</template>

<style scoped>
.skip { padding: 8px 16px; font-size: 12px; color: var(--muted); border-bottom: 1px solid var(--border); }
.game-title { padding: 10px 16px; font-weight: 600; border-bottom: 1px solid var(--border); }
.toolbar { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 10px 16px; border-bottom: 1px solid var(--border); flex-wrap: wrap; }
.tabs { display: flex; flex-wrap: wrap; gap: 6px; }
.tab { padding: 6px 12px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 12px; color: var(--muted); }
.tab.active { background: var(--accent-soft); border-color: var(--tab-color, var(--accent)); color: var(--tab-color, var(--accent)); font-weight: 600; }
.badge { margin-left: 4px; opacity: 0.75; }
.export-actions { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.search { width: 180px; padding: 6px 10px; border: 1px solid var(--border); border-radius: 8px; font-size: 12px; }
.btn { padding: 7px 14px; border-radius: 8px; background: var(--surface); border: 1px solid var(--border); font-size: 12px; }
.btn:disabled { opacity: 0.55; }
.table-wrap { flex: 1; min-height: 0; overflow: auto; }
.sortable { cursor: pointer; user-select: none; }
.empty-state { padding: 40px 20px; text-align: center; color: var(--muted); }
.icon { width: 32px; height: 32px; border-radius: 4px; }
.load-more { display: flex; justify-content: center; padding: 12px 16px 16px; font-size: 12px; color: var(--muted); }
</style>
