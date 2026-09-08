<script setup>
import { ref, computed } from 'vue'
import { ExportFriendsCompareJSON } from '../../wailsjs/go/main/App'
import { logExport } from '../utils/errorLog.js'
import { failuresFromResult } from '../utils/steamIdList.js'
import { COMPARE_CONFIGS } from '../compareConfigs.js'
import { formatAccountCaption, exclusiveTabLabel } from '../utils/accountCaption.js'
import { compareState, replaceCompare, cancelCompare } from '../utils/compareJobs.js'
import { openSteamProfile } from '../utils/compareFormat.js'
import { colorOf } from '../utils/compareColors.js'
import { overlapPct, friendsHeadline } from '../utils/compareInsights.js'
import CompareShell from './CompareShell.vue'
import CompareSummary from './CompareSummary.vue'
import ExportPicker from './ExportPicker.vue'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  prefillIds: { type: String, default: '' },
})
const emit = defineEmits(['toast'])
const config = COMPARE_CONFIGS.friends
const exportOpen = ref(false)
const search = ref('')
const tab = ref('common')

const job = computed(() => compareState.friends)
const result = computed(() => job.value.result)
const loading = computed(() => job.value.loading)
const error = computed(() => job.value.error)
const validIds = computed(() => result.value?.validIds || [])
const common = computed(() => result.value?.common || [])
const union = computed(() => result.value?.union || [])
const exclusive = computed(() => result.value?.exclusive || [])
const failures = computed(() => failuresFromResult(result.value))
const okAccounts = computed(() => (result.value?.accounts || []).filter(a => a.status === 'ok'))
const pair = computed(() => validIds.value.length === 2 ? validIds.value : null)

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

const tabs = computed(() => {
  const list = [{ id: 'common', label: '共同好友', count: common.value.length }]
  for (const block of exclusive.value) {
    list.push({
      id: `exclusive-${block.steamId}`,
      label: exclusiveTabLabel(block.steamId, props.accounts, block.label),
      count: block.friends?.length || 0,
    })
  }
  return list
})

const tabSid = computed(() => tab.value.startsWith('exclusive-') ? tab.value.slice(10) : '')
const currentRows = computed(() => {
  if (tab.value === 'common') return common.value
  if (tabSid.value) return exclusive.value.find(b => b.steamId === tabSid.value)?.friends || []
  return []
})

const filteredRows = computed(() => {
  const q = search.value.trim().toLowerCase()
  return currentRows.value.filter(r =>
    !q ||
    String(r.personaName || '').toLowerCase().includes(q) ||
    String(r.steamId || '').includes(q)
  )
})

const accountTexts = computed(() => okAccounts.value.map(a =>
  `${formatAccountCaption(a.steamId, props.accounts, a.label)} ${a.gameCount || 0} 好友`
))
const headline = computed(() => friendsHeadline(union.value.length, common.value.length, accountTexts.value))
const summaryItems = computed(() => [
  { label: '好友总数', value: union.value.length },
  { label: '共同好友', value: common.value.length },
  { label: '重合度', value: overlapPct(common.value.length, union.value.length) },
  { label: '各账号好友数', value: accountTexts.value.join(' · ') || '—' },
])
const venn = computed(() => {
  if (!pair.value) return null
  const [a, b] = pair.value
  return {
    aLabel: formatAccountCaption(a, props.accounts),
    bLabel: formatAccountCaption(b, props.accounts),
    aOnly: exclusive.value.find(x => x.steamId === a)?.friends?.length || 0,
    bOnly: exclusive.value.find(x => x.steamId === b)?.friends?.length || 0,
    both: common.value.length,
    aColor: colorOf(a),
    bColor: colorOf(b),
  }
})

async function onSubmit(payload) {
  const mode = await replaceCompare('friends', payload)
  tab.value = 'common'
  if (mode === 'cache') emit('toast', '已使用 1 小时内缓存')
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
    :from-cache="!!job.fromCache"
    :cached-at="job.cachedAt || ''"
    progress-kind="friends"
    @submit="onSubmit"
    @cancel="cancelCompare('friends')"
    @toast="emit('toast', $event)"
  >
    <CompareSummary :items="summaryItems" :headline="headline" :venn="venn" />
    <div class="toolbar">
      <div class="tabs">
        <button
          v-for="t in tabs"
          :key="t.id"
          class="tab"
          :class="{ active: tab === t.id }"
          :style="t.id.startsWith('exclusive-') ? { '--tab-color': colorOf(t.id.slice(10)) } : {}"
          @click="tab = t.id"
        >{{ t.label }} <span class="badge">{{ t.count }}</span></button>
      </div>
      <div class="export-actions">
        <input v-model="search" type="search" class="search" placeholder="搜索昵称" />
        <button class="btn" :disabled="!validIds.length" @click="exportJSON">导出 JSON</button>
        <button class="btn" :disabled="!filteredRows.length" @click="exportOpen = true">导出 CSV / Excel</button>
      </div>
    </div>
    <div v-if="!filteredRows.length" class="empty-state"><p>当前分类暂无好友</p></div>
    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th style="width:48px"></th>
            <th>昵称</th>
            <th>个人资料</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in filteredRows" :key="row.steamId">
            <td>
              <img v-if="row.avatarFull" class="avatar" :src="row.avatarFull" :alt="row.personaName" loading="lazy" />
            </td>
            <td>
              <a href="#" class="gname" @click.prevent="openSteamProfile(row.steamId)">{{ row.personaName || row.steamId }}</a>
            </td>
            <td>
              <a href="#" class="gname" @click.prevent="openSteamProfile(row.steamId)">打开主页</a>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <ExportPicker
      :open="exportOpen"
      file-name="friends_compare"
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
.tabs { display: flex; flex-wrap: wrap; gap: 6px; }
.tab { padding: 6px 12px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 12px; color: var(--muted); }
.tab.active { background: var(--accent-soft); border-color: var(--tab-color, var(--accent)); color: var(--tab-color, var(--accent)); font-weight: 600; }
.badge { margin-left: 4px; opacity: 0.75; }
.export-actions { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.search { width: 180px; padding: 6px 10px; border: 1px solid var(--border); border-radius: 8px; font-size: 12px; }
.btn { padding: 7px 14px; border-radius: 8px; background: var(--surface); border: 1px solid var(--border); font-size: 12px; }
.btn:disabled { opacity: 0.55; }
.table-wrap { flex: 1; min-height: 0; overflow: auto; }
.avatar { width: 32px; height: 32px; border-radius: 4px; }
.empty-state { padding: 40px 20px; text-align: center; color: var(--muted); }
.gname { color: var(--accent); text-decoration: none; cursor: pointer; }
.gname:hover { text-decoration: underline; }
</style>
