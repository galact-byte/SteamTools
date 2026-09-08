<script setup>
import { ref, computed } from 'vue'
import {
  CompareFriends,
  ExportFriendsCompareJSON,
} from '../../wailsjs/go/main/App'
import { mapSteamError } from '../utils/errorMapper.js'
import { withQueryLog, logExport } from '../utils/errorLog.js'
import { failuresFromResult } from '../utils/steamIdList.js'
import { COMPARE_CONFIGS } from '../compareConfigs.js'
import { useCancellableQuery } from '../composables/useCancellableQuery.js'
import { formatAccountCaption, exclusiveTabLabel } from '../utils/accountCaption.js'
import CompareShell from './CompareShell.vue'
import ExportPicker from './ExportPicker.vue'
import AccountCaption from './AccountCaption.vue'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  prefillIds: { type: String, default: '' },
})

const emit = defineEmits(['toast'])
const config = COMPARE_CONFIGS.friends
const exportOpen = ref(false)
const exportFields = computed(() => {
  const fields = [
    { key: 'personaName', label: '昵称' },
    { key: 'steamId', label: 'SteamID' },
  ]
  for (const id of validIds.value) {
    const cap = formatAccountCaption(id, props.accounts)
    fields.push({
      key: `in_${id}`,
      label: cap,
      accessor: r => (r.inAccounts || []).includes(id) ? '是' : '否',
    })
  }
  return fields
})

const { loading, cancel, run } = useCancellableQuery()
const error = ref('')
const result = ref(null)
const tab = ref('common')

const validIds = computed(() => result.value?.validIds || [])
const common = computed(() => result.value?.common || [])
const union = computed(() => result.value?.union || [])
const exclusive = computed(() => result.value?.exclusive || [])
const failures = computed(() => failuresFromResult(result.value))

const tabs = computed(() => {
  const list = [
    { id: 'common', label: '共同好友', count: common.value.length },
    { id: 'union', label: '全部汇总', count: union.value.length },
  ]
  for (const block of exclusive.value) {
    list.push({
      id: `exclusive-${block.steamId}`,
      label: exclusiveTabLabel(block.steamId, props.accounts, block.label),
      count: block.friends?.length || 0,
    })
  }
  return list
})

const currentRows = computed(() => {
  if (tab.value === 'common') return common.value
  if (tab.value === 'union') return union.value
  if (tab.value.startsWith('exclusive-')) {
    const sid = tab.value.slice('exclusive-'.length)
    return exclusive.value.find(b => b.steamId === sid)?.friends || []
  }
  return []
})

async function onSubmit({ steamIds }) {
  error.value = ''
  result.value = null
  try {
    const data = await run(() => withQueryLog('friendcompare', '查询', 'CompareFriends', () => CompareFriends(steamIds)))
    if (data === undefined) return
    result.value = data
    tab.value = 'common'
  } catch (e) {
    error.value = mapSteamError(e)
    emit('toast', error.value)
  }
}

async function exportJSON() {
  if (!result.value?.validIds?.length) return
  try {
    const path = await ExportFriendsCompareJSON(result.value)
    if (path) {
      logExport('friendcompare', 'JSON', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('friendcompare', 'JSON', false, e)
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
      <div class="tabs">
        <button v-for="t in tabs" :key="t.id" class="tab" :class="{ active: tab === t.id }" :title="t.label" @click="tab = t.id">
          {{ t.label }} <span class="badge">{{ t.count }}</span>
        </button>
      </div>
      <button class="btn" :disabled="!validIds.length" @click="exportJSON">导出 JSON</button>
      <button class="btn" :disabled="!currentRows.length" @click="exportOpen = true">导出 Excel</button>
    </div>
    <div v-if="!currentRows.length" class="empty-state"><p>当前分类暂无好友</p></div>
    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th style="width:48px"></th>
            <th>SteamID</th>
            <th>昵称</th>
            <th v-for="id in validIds" :key="id" class="acct-col">
              <AccountCaption :steam-id="id" :accounts="accounts" />
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in currentRows" :key="row.steamId">
            <td>
              <img v-if="row.avatarFull" class="avatar" :src="row.avatarFull" :alt="row.personaName" loading="lazy" />
            </td>
            <td><code>{{ row.steamId }}</code></td>
            <td>{{ row.personaName }}</td>
            <td v-for="id in validIds" :key="id">
              {{ row.inAccounts?.includes(id) ? '✓' : '—' }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <ExportPicker
      :open="exportOpen"
      file-name="friends_compare"
      :fields="exportFields"
      :rows="currentRows"
      @close="exportOpen = false"
      @toast="emit('toast', $event)"
    />
  </CompareShell>
</template>

<style scoped>
.toolbar { display: flex; align-items: center; justify-content: space-between; padding: 10px 16px; border-bottom: 1px solid var(--border); flex-wrap: wrap; gap: 8px; }
.tabs { display: flex; flex-wrap: wrap; gap: 6px; }
.tab { padding: 6px 12px; border-radius: 8px; border: 1px solid var(--border); font-size: 12px; color: var(--muted); max-width: 280px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.tab.active { background: rgba(26, 159, 255, 0.12); border-color: var(--accent); color: var(--accent); font-weight: 600; }
.badge { margin-left: 4px; opacity: 0.75; }
.btn { padding: 7px 14px; border-radius: 8px; background: var(--surface); border: 1px solid var(--border); font-size: 12px; }
.btn:disabled { opacity: 0.55; }
.table-wrap { flex: 1; min-height: 0; min-width: 0; overflow: auto; }
.acct-col { min-width: 140px; max-width: 220px; }
.avatar { width: 32px; height: 32px; border-radius: 4px; }
.empty-state { padding: 40px 20px; text-align: center; color: var(--muted); }
</style>
