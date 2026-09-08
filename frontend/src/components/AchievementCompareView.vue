<script setup>
import { ref, computed } from 'vue'
import { ExportAchievementCompareJSON } from '../../wailsjs/go/main/App'
import { logExport } from '../utils/errorLog.js'
import { failuresFromResult } from '../utils/steamIdList.js'
import { COMPARE_CONFIGS } from '../compareConfigs.js'
import { formatAccountCaption } from '../utils/accountCaption.js'
import { compareState, replaceCompare, cancelCompare, comparePayloadOf } from '../utils/compareJobs.js'
import { colorOf } from '../utils/compareColors.js'
import { achievementHeadline, onlyUnlockedRows, allLockedRows } from '../utils/compareInsights.js'
import CompareShell from './CompareShell.vue'
import CompareSummary from './CompareSummary.vue'
import StoreGameName from './StoreGameName.vue'
import ExportPicker from './ExportPicker.vue'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  prefillIds: { type: String, default: '' },
})
const emit = defineEmits(['toast'])
const config = COMPARE_CONFIGS.achievement
const exportOpen = ref(false)
const search = ref('')
const sortKey = ref('name')
const sortDir = ref('asc')
const tab = ref('common')

const job = computed(() => compareState.achievement)
const result = computed(() => job.value.result)
const loading = computed(() => job.value.loading)
const error = computed(() => job.value.error)
const validIds = computed(() => result.value?.validIds || [])
const accountResults = computed(() => result.value?.accounts || [])
const commonUnlocked = computed(() => result.value?.commonUnlocked || [])
const failures = computed(() => failuresFromResult(result.value))
const restoreAppId = computed(() => result.value?.appId || comparePayloadOf('achievement')?.appId || '')
const okAccounts = computed(() => accountResults.value.filter(a => a.status === 'ok'))
const lockedRows = computed(() => allLockedRows(okAccounts.value))

const tabs = computed(() => {
  const list = [{ id: 'common', label: '共同解锁', count: commonUnlocked.value.length }]
  for (const acc of okAccounts.value) {
    list.push({
      id: `only-${acc.steamId}`,
      label: `${formatAccountCaption(acc.steamId, props.accounts, acc.label)} 已解锁对方未解锁`,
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

const rates = computed(() => okAccounts.value.map(a => {
  const pct = a.totalCount ? Math.round((a.unlockedCount / a.totalCount) * 100) : 0
  return { sid: a.steamId, label: formatAccountCaption(a.steamId, props.accounts, a.label), pct, n: a.unlockedCount }
}))
const gap = computed(() => {
  const ns = rates.value.map(r => r.n)
  if (ns.length < 2) return 0
  return Math.max(...ns) - Math.min(...ns)
})
const headline = computed(() => achievementHeadline(
  okAccounts.value[0]?.totalCount || commonUnlocked.value.length,
  rates.value.map(r => `${r.label} ${r.pct}%`),
  gap.value,
))
const summaryItems = computed(() => [
  { label: '总成就数', value: okAccounts.value[0]?.totalCount || '—' },
  { label: '各账号解锁数', value: rates.value.map(r => `${r.label} ${r.n}`).join(' · ') || '—' },
  { label: '完成率', value: rates.value.map(r => `${r.label} ${r.pct}%`).join(' · ') || '—' },
  { label: '解锁数差距', value: gap.value },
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

async function onSubmit(payload) {
  const mode = await replaceCompare('achievement', payload)
  tab.value = 'common'
  if (mode === 'cache') emit('toast', '已使用 1 小时内缓存')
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
    :restore-app-id="restoreAppId"
    :from-cache="!!job.fromCache"
    :cached-at="job.cachedAt || ''"
    progress-kind="achievement"
    @submit="onSubmit"
    @cancel="cancelCompare('achievement')"
    @toast="emit('toast', $event)"
  >
    <p v-if="result.skipped" class="skip">{{ result.skipReason }}</p>
    <div v-if="result.gameName" class="game-title">
      <StoreGameName :app-id="result.appId" :name="result.gameName" />
    </div>
    <CompareSummary :items="summaryItems" :headline="headline" />
    <div class="toolbar">
      <div class="tabs">
        <button
          v-for="t in tabs"
          :key="t.id"
          class="tab"
          :class="{ active: tab === t.id }"
          :style="t.id.startsWith('only-') ? { '--tab-color': colorOf(t.id.slice(5)) } : {}"
          @click="tab = t.id"
        >{{ t.label }} <span class="badge">{{ t.count }}</span></button>
      </div>
      <div class="export-actions">
        <input v-model="search" type="search" class="search" placeholder="搜索成就名称" />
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
          <tr v-for="row in filteredRows" :key="row.apiName">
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
    </div>
    <ExportPicker
      :open="exportOpen"
      file-name="achievement_compare"
      :fields="exportFields"
      :rows="filteredRows"
      :summary-items="summaryItems"
      @close="exportOpen = false"
      @toast="emit('toast', $event)"
    />
  </CompareShell>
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
</style>
