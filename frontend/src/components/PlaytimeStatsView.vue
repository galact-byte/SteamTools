<script setup>
import { ref, computed } from 'vue'
import {
  ComparePlaytimeStats,
  ExportPlaytimeStatsJSON,
  ExportPlaytimeStatsCSV,
} from '../../wailsjs/go/main/App'
import { mapSteamError } from '../utils/errorMapper.js'
import { withQueryLog, logExport } from '../utils/errorLog.js'
import { failuresFromResult } from '../utils/steamIdList.js'
import { COMPARE_CONFIGS } from '../compareConfigs.js'
import { useCancellableQuery } from '../composables/useCancellableQuery.js'
import { formatAccountCaption } from '../utils/accountCaption.js'
import CompareShell from './CompareShell.vue'
import AppIdLink from './AppIdLink.vue'
import ExportPicker from './ExportPicker.vue'
import AccountCaption from './AccountCaption.vue'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  prefillIds: { type: String, default: '' },
})

const emit = defineEmits(['toast'])
const config = COMPARE_CONFIGS.playtime
const exportOpen = ref(false)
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
      accessor: r => {
        const c = (r.cells || []).find(x => x.steamId === id)
        return c?.hasGame ? c.playtimeForever : ''
      },
    })
  }
  return fields
})

const { loading, cancel, run } = useCancellableQuery()
const error = ref('')
const result = ref(null)
const tab = ref('summary')

const validIds = computed(() => result.value?.validIds || [])
const accountSummaries = computed(() => result.value?.accounts || [])
const topGames = computed(() => result.value?.topGames || [])
const perGame = computed(() => result.value?.perGameComparison || [])
const failures = computed(() => failuresFromResult(result.value))

function formatPlaytime(minutes) {
  if (!minutes) return '0 分钟'
  const h = Math.floor(minutes / 60)
  const m = minutes % 60
  if (h === 0) return `${m} 分钟`
  return `${h} 小时 ${m} 分钟`
}

async function onSubmit({ steamIds, includeZero }) {
  error.value = ''
  result.value = null
  try {
    const data = await run(() => withQueryLog('playtime', '查询', 'ComparePlaytimeStats', () => ComparePlaytimeStats(steamIds, includeZero)))
    if (data === undefined) return
    result.value = data
    tab.value = 'summary'
  } catch (e) {
    error.value = mapSteamError(e)
    emit('toast', error.value)
  }
}

async function exportJSON() {
  if (!result.value?.validIds?.length) return
  try {
    const path = await ExportPlaytimeStatsJSON(result.value)
    if (path) {
      logExport('playtime', 'JSON', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('playtime', 'JSON', false, e)
    emit('toast', e?.message || String(e))
  }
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
    @submit="onSubmit"
    @cancel="cancel"
    @toast="emit('toast', $event)"
  >
    <div class="summary-bar">
      全账号合计时长：<strong>{{ formatPlaytime(result.totalPlaytimeAll) }}</strong>
    </div>
    <div class="toolbar">
      <div class="tabs">
        <button class="tab" :class="{ active: tab === 'summary' }" @click="tab = 'summary'">账号对比</button>
        <button class="tab" :class="{ active: tab === 'top' }" @click="tab = 'top'">TOP 排行 ({{ topGames.length }})</button>
        <button class="tab" :class="{ active: tab === 'cross' }" @click="tab = 'cross'">跨账号对比 ({{ perGame.length }})</button>
      </div>
      <div class="export-actions">
        <button class="btn" :disabled="!validIds.length" @click="exportJSON">导出 JSON</button>
        <button class="btn" :disabled="!validIds.length" @click="exportCSV">导出 CSV</button>
        <button class="btn" :disabled="!(tab === 'top' ? topGames : perGame).length" @click="exportOpen = true">导出 Excel</button>
      </div>
    </div>

    <div v-if="tab === 'summary'" class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th>账号</th>
            <th>昵称</th>
            <th>游戏数</th>
            <th>总时长</th>
            <th>状态</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="acc in accountSummaries" :key="acc.steamId">
            <td><AccountCaption :steam-id="acc.steamId" :accounts="accounts" :note="acc.label" /></td>
            <td>{{ acc.personaName || '—' }}</td>
            <td>{{ acc.gameCount || '—' }}</td>
            <td>{{ acc.status === 'ok' ? formatPlaytime(acc.totalPlaytime) : '—' }}</td>
            <td>{{ acc.message }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th style="width:90px">AppID</th>
            <th>名称</th>
            <th style="width:120px">合计时长</th>
            <th v-for="id in validIds" :key="id" class="acct-col">
              <AccountCaption :steam-id="id" :accounts="accounts" />
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in (tab === 'top' ? topGames : perGame)" :key="row.appId">
            <td><AppIdLink :id="row.appId" /></td>
            <td>{{ row.name }}</td>
            <td>{{ formatPlaytime(row.totalPlaytime) }}</td>
            <td v-for="id in validIds" :key="id">
              <template v-for="c in row.cells" :key="c.steamId">
                <span v-if="c.steamId === id">{{ c.hasGame ? formatPlaytime(c.playtimeForever) : '—' }}</span>
              </template>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <ExportPicker
      :open="exportOpen"
      file-name="playtime_stats"
      :fields="exportFields"
      :rows="tab === 'top' ? topGames : perGame"
      @close="exportOpen = false"
      @toast="emit('toast', $event)"
    />
  </CompareShell>
</template>

<style scoped>
.summary-bar { padding: 10px 16px; font-size: 13px; border-bottom: 1px solid var(--border); }
.toolbar { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 10px 16px; border-bottom: 1px solid var(--border); flex-wrap: wrap; }
.tabs { display: flex; gap: 6px; flex-wrap: wrap; }
.tab { padding: 6px 12px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 12px; color: var(--muted); }
.tab.active { background: rgba(26, 159, 255, 0.12); border-color: var(--accent); color: var(--accent); font-weight: 600; }
.export-actions { display: flex; gap: 8px; }
.btn { padding: 7px 14px; border-radius: 8px; background: var(--surface); border: 1px solid var(--border); font-size: 12px; }
.btn:disabled { opacity: 0.55; cursor: not-allowed; }
.table-wrap { flex: 1; min-height: 0; min-width: 0; overflow: auto; }
.acct-col { min-width: 140px; max-width: 220px; }
</style>
