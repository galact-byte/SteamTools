<script setup>
import { ref, computed } from 'vue'
import {
  InspectAccounts,
  ExportAccountInspectJSON,
  ExportAccountInspectCSV,
} from '../../wailsjs/go/main/App'
import { mapSteamError } from '../utils/errorMapper.js'
import { withQueryLog, logExport } from '../utils/errorLog.js'
import { failuresFromResult } from '../utils/steamIdList.js'
import { formatAccountCaption, accountNote } from '../utils/accountCaption.js'
import { COMPARE_CONFIGS } from '../compareConfigs.js'
import { useCancellableQuery } from '../composables/useCancellableQuery.js'
import CompareShell from './CompareShell.vue'
import DataTable from './DataTable.vue'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  prefillIds: { type: String, default: '' },
})

const emit = defineEmits(['toast'])
const config = COMPARE_CONFIGS.inspect

const { loading, cancel, run } = useCancellableQuery()
const error = ref('')
const result = ref(null)

const rows = computed(() => result.value?.rows || [])
const failures = computed(() => failuresFromResult(result.value))

function banLabel(row) {
  if (row.vacBanned) return `VAC 封禁 (${row.numberOfVacBans})`
  if (row.numberOfGameBans > 0) return `游戏封禁 (${row.numberOfGameBans})`
  return '正常'
}

const tableColumns = computed(() => [
  { key: 'account', label: '账号', accessor: r => formatAccountCaption(r.steamId, props.accounts, r.label) },
  { key: 'steamId', label: 'SteamID' },
  { key: 'label', label: '账号备注', accessor: r => accountNote(r.steamId, props.accounts, r.label) },
  { key: 'personaName', label: '昵称', accessor: r => r.personaName || '—' },
  { key: 'playerLevel', label: '等级', accessor: r => r.status === 'ok' ? r.playerLevel : '—' },
  { key: 'gameCount', label: '游戏数', accessor: r => r.status === 'ok' ? r.gameCount : '—' },
  { key: 'ban', label: '封禁状态', accessor: r => r.status === 'ok' ? banLabel(r) : '—', sortable: false },
  { key: 'timeCreated', label: '注册时间', accessor: r => r.timeCreated || '—' },
  { key: 'message', label: '状态' },
])

async function onSubmit({ steamIds }) {
  error.value = ''
  result.value = null
  try {
    const data = await run(() => withQueryLog('inspect', '查询', 'InspectAccounts', () => InspectAccounts(steamIds)))
    if (data === undefined) return
    result.value = data
  } catch (e) {
    error.value = mapSteamError(e)
    emit('toast', error.value)
  }
}

async function exportJSON() {
  if (!result.value?.rows?.length) return
  try {
    const path = await ExportAccountInspectJSON(result.value)
    if (path) {
      logExport('inspect', 'JSON', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('inspect', 'JSON', false, e)
    emit('toast', e?.message || String(e))
  }
}

async function exportCSV() {
  if (!result.value?.rows?.length) return
  try {
    const path = await ExportAccountInspectCSV(result.value)
    if (path) {
      logExport('inspect', 'CSV', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('inspect', 'CSV', false, e)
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
    <div class="toolbar">
      <span>共 {{ rows.length }} 个账号</span>
      <div class="export-actions">
        <button class="btn" :disabled="!rows.length" @click="exportJSON">导出 JSON</button>
        <button class="btn" :disabled="!rows.length" @click="exportCSV">导出 CSV</button>
      </div>
    </div>
    <DataTable :columns="tableColumns" :rows="rows" export-name="account_inspect" @toast="emit('toast', $event)" />
  </CompareShell>
</template>

<style scoped>
.toolbar { display: flex; align-items: center; justify-content: space-between; padding: 10px 16px; border-bottom: 1px solid var(--border); font-size: 13px; }
.export-actions { display: flex; gap: 8px; }
.btn { padding: 7px 14px; border-radius: 8px; background: var(--surface); border: 1px solid var(--border); font-size: 12px; }
.btn:disabled { opacity: 0.55; }
</style>
