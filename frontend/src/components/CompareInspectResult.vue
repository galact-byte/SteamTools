<script setup>
import { computed } from 'vue'
import { formatAccountCaption, accountNote } from '../utils/accountCaption.js'
import { compareState } from '../utils/compareJobs.js'
import CompareSummary from './CompareSummary.vue'
import DataTable from './DataTable.vue'

const props = defineProps({ accounts: { type: Array, default: () => [] } })
const emit = defineEmits(['toast', 'navigate'])
const rows = computed(() => compareState.inspect.result?.rows || [])
const okN = computed(() => rows.value.filter(r => r.status === 'ok').length)
const banN = computed(() => rows.value.filter(r => r.status === 'ok' && (r.vacBanned || r.numberOfGameBans > 0)).length)
const summaryItems = computed(() => [
  { label: '账号数', value: rows.value.length },
  { label: '成功', value: okN.value },
  { label: '失败 / 跳过', value: rows.value.length - okN.value },
  { label: '有封禁', value: banN.value },
])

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
</script>

<template>
  <div>
    <CompareSummary :items="summaryItems" />
    <DataTable
      :columns="tableColumns"
      :rows="rows"
      :summary-items="summaryItems"
      export-name="account_inspect"
      @toast="emit('toast', $event)"
    />
  </div>
</template>
