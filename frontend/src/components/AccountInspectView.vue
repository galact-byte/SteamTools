<script setup>
import { computed } from 'vue'
import { failuresFromResult } from '../utils/steamIdList.js'
import { formatAccountCaption, accountNote } from '../utils/accountCaption.js'
import { COMPARE_CONFIGS } from '../compareConfigs.js'
import { compareState, replaceCompare, cancelCompare } from '../utils/compareJobs.js'
import CompareShell from './CompareShell.vue'
import CompareSummary from './CompareSummary.vue'
import DataTable from './DataTable.vue'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  prefillIds: { type: String, default: '' },
})
const emit = defineEmits(['toast'])
const config = COMPARE_CONFIGS.inspect
const job = computed(() => compareState.inspect)
const result = computed(() => job.value.result)
const loading = computed(() => job.value.loading)
const error = computed(() => job.value.error)
const rows = computed(() => result.value?.rows || [])
const failures = computed(() => failuresFromResult(result.value))
const okN = computed(() => rows.value.filter(r => r.status === 'ok').length)
const banN = computed(() => rows.value.filter(r => r.status === 'ok' && (r.vacBanned || r.numberOfGameBans > 0)).length)
const headline = computed(() => `共 ${rows.value.length} 个账号，成功 ${okN.value}，封禁 ${banN.value}`)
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

async function onSubmit(payload) {
  const mode = await replaceCompare('inspect', payload)
  if (mode === 'cache') emit('toast', '已使用 1 小时内缓存')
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
    progress-kind="inspect"
    @submit="onSubmit"
    @cancel="cancelCompare('inspect')"
    @toast="emit('toast', $event)"
  >
    <CompareSummary :items="summaryItems" :headline="headline" />
    <div class="toolbar">
      <span>共 {{ rows.length }} 个账号</span>
    </div>
    <DataTable
      :columns="tableColumns"
      :rows="rows"
      :summary-items="summaryItems"
      export-name="account_inspect"
      @toast="emit('toast', $event)"
    />
  </CompareShell>
</template>

<style scoped>
.toolbar { display: flex; align-items: center; justify-content: space-between; padding: 10px 16px; border-bottom: 1px solid var(--border); font-size: 13px; }
</style>
