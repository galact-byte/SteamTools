<script setup>
import { ref, computed } from 'vue'
import {
  CompareAchievements,
  ExportAchievementCompareJSON,
} from '../../wailsjs/go/main/App'
import { mapSteamError } from '../utils/errorMapper.js'
import { withQueryLog, logExport } from '../utils/errorLog.js'
import { failuresFromResult } from '../utils/steamIdList.js'
import { COMPARE_CONFIGS } from '../compareConfigs.js'
import { useCancellableQuery } from '../composables/useCancellableQuery.js'
import CompareShell from './CompareShell.vue'
import AppIdLink from './AppIdLink.vue'
import ExportPicker from './ExportPicker.vue'
import AccountCaption from './AccountCaption.vue'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  prefillIds: { type: String, default: '' },
})

const emit = defineEmits(['toast'])
const config = COMPARE_CONFIGS.achievement
const exportOpen = ref(false)
const exportFields = [
  { key: 'displayName', label: '成就名称', accessor: r => r.displayName || r.apiName },
  { key: 'description', label: '描述' },
]

const { loading, cancel, run } = useCancellableQuery()
const error = ref('')
const result = ref(null)
const tab = ref('accounts')

const validIds = computed(() => result.value?.validIds || [])
const accountResults = computed(() => result.value?.accounts || [])
const commonUnlocked = computed(() => result.value?.commonUnlocked || [])
const failures = computed(() => failuresFromResult(result.value))

async function onSubmit({ steamIds, appId }) {
  error.value = ''
  result.value = null
  try {
    const data = await run(() => withQueryLog('achcompare', '查询', 'CompareAchievements', () => CompareAchievements(steamIds, appId)))
    if (data === undefined) return
    result.value = data
    tab.value = 'accounts'
  } catch (e) {
    error.value = mapSteamError(e)
    emit('toast', error.value)
  }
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
    <div v-if="result.skipped" class="info-banner">{{ result.skipReason }}</div>
    <div v-if="result.gameName" class="game-title">{{ result.gameName }} · <AppIdLink :id="result.appId" /></div>
    <div class="toolbar">
      <div class="tabs">
        <button class="tab" :class="{ active: tab === 'accounts' }" @click="tab = 'accounts'">各账号成就</button>
        <button class="tab" :class="{ active: tab === 'common' }" @click="tab = 'common'">共同解锁 ({{ commonUnlocked.length }})</button>
      </div>
      <button class="btn" :disabled="!validIds.length" @click="exportJSON">导出 JSON</button>
      <button class="btn" :disabled="!commonUnlocked.length" @click="exportOpen = true">导出 Excel</button>
    </div>

    <div v-if="tab === 'common'" class="table-wrap">
      <div v-if="!commonUnlocked.length" class="empty-state"><p>暂无所有有效账号共同解锁的成就</p></div>
      <table v-else class="data-table">
        <thead><tr><th>成就名</th><th>描述</th></tr></thead>
        <tbody>
          <tr v-for="a in commonUnlocked" :key="a.apiName">
            <td>{{ a.displayName || a.apiName }}</td>
            <td>{{ a.description || '—' }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-else class="acc-list">
      <div v-for="acc in accountResults" :key="acc.steamId" class="acc-card">
        <div class="acc-head">
          <AccountCaption class="acct-name" :steam-id="acc.steamId" :accounts="accounts" :note="acc.label" />
          <span>{{ acc.personaName }}</span>
          <span v-if="acc.status === 'ok'" class="count">{{ acc.unlockedCount }} / {{ acc.totalCount }}</span>
          <span v-else class="status">{{ acc.message }}</span>
        </div>
        <div v-if="acc.missing?.length" class="missing-list">
          <div class="missing-title">未解锁 ({{ acc.missing.length }})</div>
          <div v-for="a in acc.missing" :key="a.apiName" class="missing-item">
            {{ a.displayName || a.apiName }}
          </div>
        </div>
      </div>
    </div>
    <ExportPicker
      :open="exportOpen"
      file-name="achievement_compare"
      :fields="exportFields"
      :rows="commonUnlocked"
      @close="exportOpen = false"
      @toast="emit('toast', $event)"
    />
  </CompareShell>
</template>

<style scoped>
.game-title { padding: 10px 16px; font-weight: 600; border-bottom: 1px solid var(--border); }
.toolbar { display: flex; align-items: center; justify-content: space-between; padding: 10px 16px; border-bottom: 1px solid var(--border); }
.tabs { display: flex; gap: 6px; }
.tab { padding: 6px 12px; border-radius: 8px; border: 1px solid var(--border); font-size: 12px; color: var(--muted); }
.tab.active { background: rgba(26, 159, 255, 0.12); border-color: var(--accent); color: var(--accent); font-weight: 600; }
.btn { padding: 7px 14px; border-radius: 8px; background: var(--surface); border: 1px solid var(--border); font-size: 12px; }
.btn:disabled { opacity: 0.55; }
.acc-list { flex: 1; min-height: 0; min-width: 0; overflow: auto; padding: 12px 16px; display: flex; flex-direction: column; gap: 12px; }
.acc-card { border: 1px solid var(--border); border-radius: 8px; padding: 12px; }
.acc-head { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; font-size: 13px; margin-bottom: 8px; min-width: 0; }
.acc-head .acct-name { font-weight: 600; max-width: min(420px, 70%); }
.count { font-weight: 600; color: var(--accent); }
.status { color: var(--muted); font-size: 12px; }
.missing-title { font-size: 12px; color: var(--muted); margin-bottom: 6px; }
.missing-item { font-size: 12px; padding: 3px 0; }
.table-wrap { flex: 1; min-height: 0; min-width: 0; overflow: auto; }
.empty-state { padding: 40px 20px; text-align: center; color: var(--muted); }
.info-banner { padding: 10px 16px; background: #fff8e6; border-bottom: 1px solid #f0e0a0; font-size: 12px; color: #856404; }
</style>
