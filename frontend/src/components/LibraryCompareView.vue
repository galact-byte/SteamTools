<script setup>
import { ref, computed, watch } from 'vue'
import { ExportLibraryCompareCSV } from '../../wailsjs/go/main/App'
import { logExport } from '../utils/errorLog.js'
import { collectFailedPriceItems, logPriceEnrichFailures } from '../utils/storePrices.js'
import { failuresFromResult } from '../utils/steamIdList.js'
import { COMPARE_CONFIGS } from '../compareConfigs.js'
import { formatAccountCaption, exclusiveTabLabel } from '../utils/accountCaption.js'
import { compareState, replaceCompare, cancelCompare } from '../utils/compareJobs.js'
import { formatPlaytime, playtimeOf, lastPlayedOf } from '../utils/compareFormat.js'
import CompareShell from './CompareShell.vue'
import CompareSummary from './CompareSummary.vue'
import StoreGameName from './StoreGameName.vue'
import ExportPicker from './ExportPicker.vue'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  prefillIds: { type: String, default: '' },
})

const emit = defineEmits(['toast'])
const config = COMPARE_CONFIGS.library
const exportOpen = ref(false)
const search = ref('')
const sortKey = ref('playtime')
const sortDir = ref('desc')
const tab = ref('intersection')

const job = computed(() => compareState.library)
const result = computed(() => job.value.result)
const loading = computed(() => job.value.loading)
const error = computed(() => job.value.error)
const validIds = computed(() => result.value?.validIds || [])
const intersection = computed(() => result.value?.intersection || [])
const exclusive = computed(() => result.value?.exclusive || [])
const union = computed(() => result.value?.union || [])
const failures = computed(() => failuresFromResult(result.value))

const exportFields = computed(() => {
  const fields = [
    { key: 'appId', label: 'AppID' },
    { key: 'name', label: '游戏名' },
  ]
  for (const id of validIds.value) {
    const cap = formatAccountCaption(id, props.accounts)
    fields.push({
      key: `${id}_playtime`,
      label: `${cap}｜时长`,
      accessor: r => playtimeOf(r, id) || '',
    })
  }
  return fields
})

const tabs = computed(() => {
  const list = [{ id: 'intersection', label: '共同游戏', count: intersection.value.length }]
  for (const block of exclusive.value) {
    list.push({
      id: `exclusive-${block.steamId}`,
      label: exclusiveTabLabel(block.steamId, props.accounts, block.label),
      count: block.games?.length || 0,
    })
  }
  return list
})

const tabSid = computed(() => tab.value.startsWith('exclusive-') ? tab.value.slice(10) : '')

const currentRows = computed(() => {
  if (tab.value === 'intersection') return intersection.value
  if (tabSid.value) return exclusive.value.find(b => b.steamId === tabSid.value)?.games || []
  return []
})

function rowPlaytime(row) {
  if (tabSid.value) return playtimeOf(row, tabSid.value)
  const times = (row.cells || []).map(c => c.playtimeForever || 0)
  return times.length ? Math.max(...times) : 0
}

function rowLastPlayed(row) {
  if (tabSid.value) return lastPlayedOf(row, tabSid.value) || '—'
  const hit = (row.cells || []).find(c => c.hasGame && c.lastPlayed)
  return hit?.lastPlayed || '—'
}

const filteredRows = computed(() => {
  const q = search.value.trim().toLowerCase()
  let list = currentRows.value.filter(r =>
    !q || String(r.name || '').toLowerCase().includes(q) || String(r.appId).includes(q)
  )
  const dir = sortDir.value === 'asc' ? 1 : -1
  list = [...list].sort((a, b) => {
    if (sortKey.value === 'name') return String(a.name || '').localeCompare(String(b.name || ''), 'zh-CN') * dir
    return (rowPlaytime(a) - rowPlaytime(b)) * dir
  })
  return list
})

const summaryItems = computed(() => [
  { label: '总游戏数', value: union.value.length },
  { label: '共同拥有', value: intersection.value.length },
  {
    label: '各账号独有',
    value: exclusive.value.map(b => `${formatAccountCaption(b.steamId, props.accounts, b.label)} ${b.games?.length || 0}`).join(' · ') || '—',
  },
])

function toggleSort(key) {
  if (sortKey.value === key) sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  else {
    sortKey.value = key
    sortDir.value = key === 'name' ? 'asc' : 'desc'
  }
}

function sortMark(key) {
  if (sortKey.value !== key) return ''
  return sortDir.value === 'asc' ? ' ↑' : ' ↓'
}

watch(loading, (now, was) => {
  if (was && !now && result.value) logPriceEnrichFailures('compare', collectFailedPriceItems(result.value))
})

async function onSubmit(payload) {
  await replaceCompare('library', payload)
  tab.value = 'intersection'
}

async function exportCSV() {
  if (!result.value?.validIds?.length) return
  try {
    const path = await ExportLibraryCompareCSV(result.value)
    if (path) {
      logExport('compare', 'CSV', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('compare', 'CSV', false, e)
    emit('toast', e?.message || String(e))
  }
}
</script>

<template>
  <CompareShell
    :accounts="accounts"
    :prefill-ids="prefillIds"
    :config="config"
    :loading="loading"
    :error="error"
    :has-result="!!result"
    :failures="failures"
    progress-kind="library"
    @submit="onSubmit"
    @cancel="cancelCompare('library')"
    @toast="emit('toast', $event)"
  >
    <CompareSummary :items="summaryItems" />
    <div class="toolbar">
      <div class="tabs">
        <button
          v-for="t in tabs"
          :key="t.id"
          class="tab"
          :class="{ active: tab === t.id }"
          @click="tab = t.id"
        >{{ t.label }} <span class="badge">{{ t.count }}</span></button>
      </div>
      <div class="export-actions">
        <input v-model="search" type="search" class="search" placeholder="搜索游戏名 / AppID" />
        <button class="btn" :disabled="!validIds.length" @click="exportCSV">导出 CSV</button>
        <button class="btn" :disabled="!filteredRows.length" @click="exportOpen = true">导出 Excel</button>
      </div>
    </div>
    <div v-if="validIds.length < 2" class="empty-state">
      <strong>有效账号不足</strong>
      <p>至少需要 2 个账号成功返回游戏库</p>
    </div>
    <div v-else-if="!filteredRows.length" class="empty-state"><p>当前分类暂无游戏</p></div>
    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th style="width:56px">排名</th>
            <th class="sortable" @click="toggleSort('name')">游戏名称{{ sortMark('name') }}</th>
            <th style="width:140px" class="sortable" @click="toggleSort('playtime')">游戏时长{{ sortMark('playtime') }}</th>
            <th style="width:160px">上次游玩</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(row, i) in filteredRows" :key="row.appId">
            <td>{{ i + 1 }}</td>
            <td><StoreGameName :app-id="row.appId" :name="row.name" /></td>
            <td>{{ formatPlaytime(rowPlaytime(row)) }}</td>
            <td>{{ rowLastPlayed(row) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <ExportPicker
      :open="exportOpen"
      file-name="library_compare"
      :fields="exportFields"
      :rows="filteredRows"
      @close="exportOpen = false"
      @toast="emit('toast', $event)"
    />
  </CompareShell>
</template>

<style scoped>
.toolbar { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 10px 16px; border-bottom: 1px solid var(--border); flex-wrap: wrap; }
.tabs { display: flex; flex-wrap: wrap; gap: 6px; }
.tab { padding: 6px 12px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 12px; color: var(--muted); }
.tab.active { background: var(--accent-soft); border-color: var(--accent); color: var(--accent); font-weight: 600; }
.badge { margin-left: 4px; opacity: 0.75; }
.export-actions { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.search { width: 180px; padding: 6px 10px; border: 1px solid var(--border); border-radius: 8px; font-size: 12px; }
.btn { padding: 7px 14px; border-radius: 8px; background: var(--surface); border: 1px solid var(--border); font-size: 12px; }
.btn:disabled { opacity: 0.55; }
.table-wrap { flex: 1; min-height: 0; overflow: auto; }
.sortable { cursor: pointer; user-select: none; }
.empty-state { padding: 40px 20px; text-align: center; color: var(--muted); }
</style>
