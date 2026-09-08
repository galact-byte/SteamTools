<script setup>
import { ref, computed, watch } from 'vue'
import { ExportPlaytimeStatsCSV } from '../../wailsjs/go/main/App'
import { logExport } from '../utils/errorLog.js'
import { failuresFromResult } from '../utils/steamIdList.js'
import { COMPARE_CONFIGS } from '../compareConfigs.js'
import { formatAccountCaption } from '../utils/accountCaption.js'
import { compareState, replaceCompare, cancelCompare } from '../utils/compareJobs.js'
import { formatPlaytime, playtimeOf, sharePercent, topRowsByAccount } from '../utils/compareFormat.js'
import { colorOf } from '../utils/compareColors.js'
import { egg } from '../utils/egg.js'
import { playtimeDeltaMin, formatDelta, playtimeHeadline } from '../utils/compareInsights.js'
import CompareShell from './CompareShell.vue'
import CompareSummary from './CompareSummary.vue'
import StoreGameName from './StoreGameName.vue'
import ExportPicker from './ExportPicker.vue'
import AccountCaption from './AccountCaption.vue'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  prefillIds: { type: String, default: '' },
})
const emit = defineEmits(['toast', 'navigate'])
const config = COMPARE_CONFIGS.playtime
const exportOpen = ref(false)
const search = ref('')
const sortDir = ref('desc')
const tab = ref('rank')
const topSid = ref('')

const job = computed(() => compareState.playtime)
const result = computed(() => job.value.result)
const loading = computed(() => job.value.loading)
const error = computed(() => job.value.error)
const validIds = computed(() => result.value?.validIds || [])
const topGames = computed(() => result.value?.topGames || [])
const perGame = computed(() => result.value?.perGameComparison || [])
const failures = computed(() => failuresFromResult(result.value))

const exportFields = computed(() => {
  const fields = [
    { key: 'appId', label: 'AppID' },
    { key: 'name', label: '游戏名' },
    { key: 'totalPlaytime', label: '合计时长(分钟)' },
  ]
  for (const id of validIds.value) {
    const cap = formatAccountCaption(id, props.accounts)
    fields.push({
      key: `${id}_playtime`,
      label: `${cap}｜时长`,
      accessor: r => playtimeOf(r, id) || '',
    })
  }
  fields.push({ key: 'delta', label: '时长差(分钟)', accessor: r => playtimeDeltaMin(r, validIds.value) })
  return fields
})

const currentRows = computed(() => {
  if (tab.value === 'rank') return topGames.value
  if (tab.value === 'cross') return perGame.value
  const sid = topSid.value || validIds.value[0]
  return topRowsByAccount(perGame.value, sid, 20)
})

const filteredRows = computed(() => {
  const q = search.value.trim().toLowerCase()
  let list = currentRows.value.filter(r =>
    !q || String(r.name || '').toLowerCase().includes(q) || String(r.appId).includes(q)
  )
  const dir = sortDir.value === 'asc' ? 1 : -1
  return [...list].sort((a, b) => {
    if (tab.value === 'perTop') {
      const sid = topSid.value || validIds.value[0]
      return (playtimeOf(a, sid) - playtimeOf(b, sid)) * dir
    }
    return ((a.totalPlaytime || 0) - (b.totalPlaytime || 0)) * dir
  })
})

watch(validIds, (ids) => {
  if (!ids.length) return
  if (!ids.includes(topSid.value)) topSid.value = ids[0]
}, { immediate: true })

const okAccounts = computed(() => (result.value?.accounts || []).filter(a => a.status === 'ok'))
const gameCount = computed(() => perGame.value.length)
const accountTexts = computed(() => okAccounts.value.map(a =>
  `${formatAccountCaption(a.steamId, props.accounts, a.label)} ${formatPlaytime(a.totalPlaytime)} / ${a.gameCount || 0} 款`
))
const headline = computed(() => playtimeHeadline(formatPlaytime(result.value?.totalPlaytimeAll), accountTexts.value))
const summaryItems = computed(() => [
  { label: '合计时长', value: formatPlaytime(result.value?.totalPlaytimeAll) },
  { label: '人均时长', value: okAccounts.value.length ? formatPlaytime(Math.round((result.value?.totalPlaytimeAll || 0) / okAccounts.value.length)) : '—' },
  { label: '游戏数（并集）', value: gameCount.value },
  { label: '各账号', value: accountTexts.value.join(' · ') || '—' },
])

async function onSubmit(payload) {
  const mode = await replaceCompare('playtime', payload)
  tab.value = 'rank'
  topSid.value = compareState.playtime.result?.validIds?.[0] || ''
  if (mode === 'cache') emit('toast', '已使用 1 小时内缓存')
}

async function exportCSV() {
  if (!result.value?.validIds?.length) return
  try {
    const path = await ExportPlaytimeStatsCSV(result.value)
    if (path) {
      logExport('playtime', 'CSV', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('playtime', 'CSV', false, e)
    emit('toast', e?.message || String(e))
  }
}

function rowMinutes(row) {
  if (tab.value === 'perTop') return playtimeOf(row, topSid.value || validIds.value[0])
  return row.totalPlaytime || 0
}

function shareBase() {
  if (tab.value === 'perTop') {
    const sid = topSid.value || validIds.value[0]
    return (result.value?.accounts || []).find(a => a.steamId === sid)?.totalPlaytime || 0
  }
  return result.value?.totalPlaytimeAll || 0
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
    :from-cache="!!job.fromCache"
    :cached-at="job.cachedAt || ''"
    progress-kind="playtime"
    @submit="onSubmit"
    @cancel="cancelCompare('playtime')"
    @toast="emit('toast', $event)"
  >
    <CompareSummary :items="summaryItems" :headline="headline" />
    <p class="hint-row">
      多账号对比在本页完成。单账号时长分布、类型占比请到
      <button type="button" class="link" @click="emit('navigate', 'gamestats')">游戏统计</button>
      （读本地缓存，不重复请求）。
    </p>
    <div class="toolbar">
      <div class="tabs">
        <button class="tab" :class="{ active: tab === 'rank' }" @click="tab = 'rank'">总时长排行</button>
        <button class="tab" :class="{ active: tab === 'cross' }" @click="tab = 'cross'">跨账号对比</button>
        <button class="tab" :class="{ active: tab === 'perTop' }" @click="tab = 'perTop'">各账号 TOP 榜</button>
      </div>
      <div class="export-actions">
        <select v-if="tab === 'perTop'" v-model="topSid" class="search">
          <option v-for="id in validIds" :key="id" :value="id">{{ formatAccountCaption(id, accounts) }}</option>
        </select>
        <input v-model="search" type="search" class="search" placeholder="搜索游戏名称" />
        <button class="btn" @click="sortDir = sortDir === 'desc' ? 'asc' : 'desc'">
          时长{{ sortDir === 'desc' ? ' ↓' : ' ↑' }}
        </button>
        <button class="btn" :disabled="!validIds.length" @click="exportCSV">导出 CSV</button>
        <button class="btn" :disabled="!filteredRows.length" @click="exportOpen = true">导出 Excel</button>
      </div>
    </div>
    <div v-if="!filteredRows.length" class="empty-state"><p>当前分类暂无游戏</p></div>
    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th style="width:56px">排名</th>
            <th>游戏名称</th>
            <th v-if="egg.forceAppId" style="width:90px">AppID</th>
            <th style="width:140px">总时长</th>
            <th v-for="id in validIds" :key="id" class="acct-col" :style="{ color: colorOf(id) }">
              <AccountCaption :steam-id="id" :accounts="accounts" />
            </th>
            <th v-if="tab === 'cross'" style="width:120px">时长差</th>
            <th style="width:80px">占比</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(row, i) in filteredRows" :key="row.appId">
            <td>{{ i + 1 }}</td>
            <td><StoreGameName :app-id="row.appId" :name="row.name" /></td>
            <td v-if="egg.forceAppId">{{ row.appId }}</td>
            <td>{{ formatPlaytime(rowMinutes(row)) }}</td>
            <td v-for="id in validIds" :key="id">{{ playtimeOf(row, id) ? formatPlaytime(playtimeOf(row, id)) : '—' }}</td>
            <td v-if="tab === 'cross'">{{ formatDelta(playtimeDeltaMin(row, validIds)) }}</td>
            <td>{{ sharePercent(rowMinutes(row), shareBase()) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <ExportPicker
      :open="exportOpen"
      file-name="playtime_stats"
      :fields="exportFields"
      :rows="filteredRows"
      :summary-items="summaryItems"
      @close="exportOpen = false"
      @toast="emit('toast', $event)"
    />
  </CompareShell>
</template>

<style scoped>
.toolbar { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 10px 16px; border-bottom: 1px solid var(--border); flex-wrap: wrap; }
.tabs { display: flex; gap: 6px; flex-wrap: wrap; }
.tab { padding: 6px 12px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 12px; color: var(--muted); }
.tab.active { background: var(--accent-soft); border-color: var(--accent); color: var(--accent); font-weight: 600; }
.export-actions { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.search { width: 180px; padding: 6px 10px; border: 1px solid var(--border); border-radius: 8px; font-size: 12px; }
.btn { padding: 7px 14px; border-radius: 8px; background: var(--surface); border: 1px solid var(--border); font-size: 12px; }
.btn:disabled { opacity: 0.55; }
.table-wrap { flex: 1; min-height: 0; overflow: auto; }
.acct-col { min-width: 120px; max-width: 200px; }
.empty-state { padding: 40px 20px; text-align: center; color: var(--muted); }
.hint-row { padding: 8px 16px; font-size: 12px; color: var(--muted); border-bottom: 1px solid var(--border); margin: 0; }
.link { color: var(--accent); background: none; border: none; padding: 0; font-size: 12px; cursor: pointer; }
</style>
