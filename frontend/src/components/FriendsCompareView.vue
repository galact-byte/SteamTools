<script setup>
import { ref, computed, watch } from 'vue'
import { useInfiniteScroll } from '../composables/useInfiniteScroll.js'
import { ExportFriendsCompareJSON } from '../../wailsjs/go/main/App'
import { logExport } from '../utils/errorLog.js'
import { formatAccountCaption, shortAccountLabel, exclusiveTabLabel } from '../utils/accountCaption.js'
import { compareState } from '../utils/compareJobs.js'
import { openSteamProfile } from '../utils/compareFormat.js'
import { colorOf } from '../utils/compareColors.js'
import { overlapPct } from '../utils/compareInsights.js'
import CompareSummary from './CompareSummary.vue'
import ExportPicker from './ExportPicker.vue'
import OwnersCountCell from './OwnersCountCell.vue'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
})
const emit = defineEmits(['toast'])
const exportOpen = ref(false)
const search = ref('')
const tab = ref('common')
const PAGE_SIZE = 200
const visibleLimit = ref(PAGE_SIZE)

const job = computed(() => compareState.friends)
const result = computed(() => job.value.result)
const validIds = computed(() => result.value?.validIds || [])
const common = computed(() => result.value?.common || [])
const union = computed(() => result.value?.union || [])
const exclusive = computed(() => result.value?.exclusive || [])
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
  const list = [
    { id: 'common', label: '共同好友', title: '至少 2 个账号都有', count: common.value.length },
    { id: 'union', label: '全部对比', count: union.value.length },
  ]
  for (const block of exclusive.value) {
    list.push({
      id: `exclusive-${block.steamId}`,
      label: exclusiveTabLabel(block.steamId, props.accounts, block.label),
      title: formatAccountCaption(block.steamId, props.accounts, block.label),
      count: block.friends?.length || 0,
    })
  }
  return list
})

const tabSid = computed(() => tab.value.startsWith('exclusive-') ? tab.value.slice(10) : '')
const currentRows = computed(() => {
  if (tab.value === 'common') return common.value
  if (tab.value === 'union') return union.value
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

const visibleRows = computed(() => filteredRows.value.slice(0, visibleLimit.value))
const hasMore = computed(() => filteredRows.value.length > visibleLimit.value)

function loadMore() {
  visibleLimit.value += PAGE_SIZE
}
const { sentinel } = useInfiniteScroll(loadMore, { hasMore })

watch([search, tab], () => {
  visibleLimit.value = PAGE_SIZE
})

watch(
  () => [!!result.value, tabs.value.map(t => t.id).join('\0')],
  ([hasResult, joined]) => {
    if (!hasResult) return
    const ids = joined ? String(joined).split('\0') : []
    if (!ids.includes(tab.value)) tab.value = ids[0] || 'common'
  },
)

const summaryItems = computed(() => [
  { label: '好友总数', value: union.value.length },
  { label: '共同好友（≥2）', value: common.value.length },
  { label: '重合度', value: overlapPct(common.value.length, union.value.length) },
])
const breakdown = computed(() => okAccounts.value.map(a => ({
  sid: a.steamId,
  label: shortAccountLabel(a.steamId, props.accounts, a.label),
  title: formatAccountCaption(a.steamId, props.accounts, a.label),
  value: a.gameCount || 0,
  sub: '好友',
  color: colorOf(a.steamId),
})))
const exportSummaryItems = computed(() => [
  ...summaryItems.value,
  ...breakdown.value.map(b => ({ label: b.title, value: `${b.value} 好友` })),
])
const venn = computed(() => {
  if (!pair.value) return null
  const [a, b] = pair.value
  return {
    aLabel: shortAccountLabel(a, props.accounts),
    bLabel: shortAccountLabel(b, props.accounts),
    aTitle: formatAccountCaption(a, props.accounts),
    bTitle: formatAccountCaption(b, props.accounts),
    aOnly: exclusive.value.find(x => x.steamId === a)?.friends?.length || 0,
    bOnly: exclusive.value.find(x => x.steamId === b)?.friends?.length || 0,
    both: common.value.length,
    aColor: colorOf(a),
    bColor: colorOf(b),
  }
})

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
  <div>
    <CompareSummary :items="summaryItems" :venn="venn" :breakdown="breakdown" breakdown-title="各账号好友数" />
    <div class="toolbar">
      <div class="tabs">
        <button
          v-for="t in tabs"
          :key="t.id"
          class="tab"
          :class="{ active: tab === t.id }"
          :style="t.id.startsWith('exclusive-') ? { '--tab-color': colorOf(t.id.slice(10)) } : {}"
          :title="t.title"
          @click="tab = t.id"
        >{{ t.label }} <span class="badge">{{ t.count }}</span></button>
      </div>
      <div class="export-actions">
        <input v-model="search" type="search" class="search" placeholder="搜索昵称 / SteamID" />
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
            <th style="width:88px" title="悬停数字可查看具体账号">账号数</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in visibleRows" :key="row.steamId">
            <td>
              <img v-if="row.avatarFull" class="avatar" :src="row.avatarFull" :alt="row.personaName" loading="lazy" />
            </td>
            <td>
              <a href="#" class="gname" @click.prevent="openSteamProfile(row.steamId)">{{ row.personaName || row.steamId }}</a>
            </td>
            <OwnersCountCell :row="row" :accounts="accounts" :total="validIds.length" />
          </tr>
        </tbody>
      </table>
      <div v-if="hasMore" ref="sentinel" class="load-more">还有 {{ filteredRows.length - visibleLimit }} 人</div>
    </div>
    <ExportPicker
      :open="exportOpen"
      file-name="friends_compare"
      :fields="exportFields"
      :rows="filteredRows"
      :summary-items="exportSummaryItems"
      @close="exportOpen = false"
      @toast="emit('toast', $event)"
    />
  </div>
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
.load-more { display: flex; justify-content: center; padding: 12px 16px 16px; font-size: 12px; color: var(--muted); }
</style>
