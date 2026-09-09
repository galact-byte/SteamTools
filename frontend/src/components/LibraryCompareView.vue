<script setup>
import { ref, computed, watch } from 'vue'
import { useInfiniteScroll } from '../composables/useInfiniteScroll.js'
import { ExportLibraryCompareCSV } from '../../wailsjs/go/main/App'
import { logExport } from '../utils/errorLog.js'
import { collectFailedPriceItems, logPriceEnrichFailures } from '../utils/storePrices.js'
import { formatAccountCaption, shortAccountLabel, exclusiveTabLabel } from '../utils/accountCaption.js'
import { compareState } from '../utils/compareJobs.js'
import { playtimeOf, formatOwnedPlaytime, hasGameOf, lastPlayedOf, latestLastPlayed, ownerCountOf } from '../utils/compareFormat.js'
import { colorOf } from '../utils/compareColors.js'
import {
  overlapPct, playtimeDeltaMin, formatDelta, tagsOfApp, uniqueTagsOf,
} from '../utils/compareInsights.js'
import CompareSummary from './CompareSummary.vue'
import StoreGameName from './StoreGameName.vue'
import ExportPicker from './ExportPicker.vue'
import OwnersCountCell from './OwnersCountCell.vue'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
})

const emit = defineEmits(['toast'])
const exportOpen = ref(false)
const search = ref('')
const sortKey = ref('owners')
const sortDir = ref('desc')
const tab = ref('intersection')
const genreFilter = ref('')
const playFilter = ref('')

const job = computed(() => compareState.library)
const result = computed(() => job.value.result)
const loading = computed(() => job.value.loading)
const validIds = computed(() => result.value?.validIds || [])
const intersection = computed(() => result.value?.intersection || [])
const exclusive = computed(() => result.value?.exclusive || [])
const union = computed(() => result.value?.union || [])
const pair = computed(() => validIds.value.length === 2 ? validIds.value : null)
const PAGE_SIZE = 200
const visibleLimit = ref(PAGE_SIZE)

const exportFields = computed(() => {
  const fields = [
    { key: 'appId', label: 'AppID' },
    { key: 'name', label: '游戏名' },
    { key: 'owners', label: '拥有账号数', accessor: r => ownerCountOf(r) },
  ]
  for (const id of validIds.value) {
    const cap = formatAccountCaption(id, props.accounts)
    fields.push({
      key: `${id}_playtime`,
      label: `${cap}｜时长`,
      accessor: r => hasGameOf(r, id) ? playtimeOf(r, id) : '',
    })
  }
  fields.push({ key: 'delta', label: '时长差(分钟)', accessor: r => playtimeDeltaMin(r, validIds.value) })
  return fields
})

const tabs = computed(() => {
  const list = [
    { id: 'intersection', label: '共同游戏', title: '至少 2 个账号都有', count: intersection.value.length },
    { id: 'union', label: '全部对比', count: union.value.length },
  ]
  for (const block of exclusive.value) {
    list.push({
      id: `exclusive-${block.steamId}`,
      label: exclusiveTabLabel(block.steamId, props.accounts, block.label),
      title: formatAccountCaption(block.steamId, props.accounts, block.label),
      count: block.games?.length || 0,
    })
  }
  return list
})

const tabSid = computed(() => tab.value.startsWith('exclusive-') ? tab.value.slice(10) : '')

const currentRows = computed(() => {
  if (tab.value === 'intersection') return intersection.value
  if (tab.value === 'union') return union.value
  if (tabSid.value) return exclusive.value.find(b => b.steamId === tabSid.value)?.games || []
  return []
})

const tagOptions = computed(() => uniqueTagsOf(currentRows.value))

function rowPlaytime(row) {
  if (tabSid.value) return playtimeOf(row, tabSid.value)
  const times = (row.cells || []).map(c => c.playtimeForever || 0)
  return times.length ? Math.max(...times) : 0
}

function inPlayRange(row) {
  if (!playFilter.value) return true
  const h = rowPlaytime(row) / 60
  if (playFilter.value === 'low') return h < 2
  if (playFilter.value === 'mid') return h >= 2 && h <= 10
  return h > 10
}

const filteredRows = computed(() => {
  const q = search.value.trim().toLowerCase()
  let list = currentRows.value.filter(r => {
    if (q && !String(r.name || '').toLowerCase().includes(q) && !String(r.appId).includes(q)) return false
    if (genreFilter.value && !tagsOfApp(r.appId).includes(genreFilter.value)) return false
    if (!inPlayRange(r)) return false
    return true
  })
  const dir = sortDir.value === 'asc' ? 1 : -1
  list = [...list].sort((a, b) => {
    if (sortKey.value === 'name') return String(a.name || '').localeCompare(String(b.name || ''), 'zh-CN') * dir
    if (sortKey.value === 'owners') return (ownerCountOf(a) - ownerCountOf(b)) * dir
    if (sortKey.value === 'delta') return (playtimeDeltaMin(a, validIds.value) - playtimeDeltaMin(b, validIds.value)) * dir
    if (String(sortKey.value).startsWith('playtime:')) {
      const sid = sortKey.value.slice('playtime:'.length)
      return (playtimeOf(a, sid) - playtimeOf(b, sid)) * dir
    }
    return (rowPlaytime(a) - rowPlaytime(b)) * dir
  })
  return list
})

const visibleRows = computed(() => filteredRows.value.slice(0, visibleLimit.value))
const hasMore = computed(() => filteredRows.value.length > visibleLimit.value)

function loadMore() {
  visibleLimit.value += PAGE_SIZE
}
const { sentinel } = useInfiniteScroll(loadMore, { hasMore })

watch([search, sortKey, sortDir, tab, genreFilter, playFilter], () => {
  visibleLimit.value = PAGE_SIZE
})

watch(tagOptions, (opts) => {
  if (genreFilter.value && !opts.includes(genreFilter.value)) genreFilter.value = ''
})

watch(
  () => [!!result.value, tabs.value.map(t => t.id).join('\0')],
  ([hasResult, joined]) => {
    if (!hasResult) return
    const ids = joined ? String(joined).split('\0') : []
    if (!ids.includes(tab.value)) tab.value = ids[0] || 'intersection'
  },
)

const exclusiveTexts = computed(() => exclusive.value.map(b =>
  `${formatAccountCaption(b.steamId, props.accounts, b.label)} 独有 ${b.games?.length || 0}`
))

const summaryItems = computed(() => [
  { label: '总游戏数', value: union.value.length },
  { label: '共同拥有（≥2）', value: intersection.value.length },
  { label: '重合度', value: overlapPct(intersection.value.length, union.value.length) },
])
const breakdown = computed(() => {
  if (pair.value) return []
  return exclusive.value.map(b => ({
    sid: b.steamId,
    label: shortAccountLabel(b.steamId, props.accounts, b.label),
    title: formatAccountCaption(b.steamId, props.accounts, b.label),
    value: b.games?.length || 0,
    sub: '独有',
    color: colorOf(b.steamId),
  }))
})
const exportSummaryItems = computed(() => [
  ...summaryItems.value,
  { label: '各账号独有', value: exclusiveTexts.value.join(' · ') || '—' },
])

const venn = computed(() => {
  if (!pair.value) return null
  const [a, b] = pair.value
  const aOnly = exclusive.value.find(x => x.steamId === a)?.games?.length || 0
  const bOnly = exclusive.value.find(x => x.steamId === b)?.games?.length || 0
  return {
    aLabel: shortAccountLabel(a, props.accounts),
    bLabel: shortAccountLabel(b, props.accounts),
    aTitle: formatAccountCaption(a, props.accounts),
    bTitle: formatAccountCaption(b, props.accounts),
    aOnly,
    bOnly,
    both: intersection.value.length,
    aColor: colorOf(a),
    bColor: colorOf(b),
  }
})

function toggleSort(key) {
  if (sortKey.value === key) sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  else {
    sortKey.value = key
    sortDir.value = key === 'name' ? 'asc' : 'desc'
  }
}

function sortMark(key) {
  if (sortKey.value !== key) return ''
  return sortDir.value === 'asc' ? ' ↑' : ' ↓'
}

watch(loading, (now, was) => {
  if (was && !now && result.value) logPriceEnrichFailures('compare', collectFailedPriceItems(result.value))
})

async function exportCSV() {
  if (!result.value?.validIds?.length) return
  try {
    const path = await ExportLibraryCompareCSV(result.value)
    if (path) {
      logExport('compare', 'CSV', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('compare', 'CSV', false, e)
    emit('toast', e?.message || String(e))
  }
}
</script>

<template>
  <div>
    <CompareSummary :items="summaryItems" :venn="venn" :breakdown="breakdown" breakdown-title="各账号独有" />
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
        <input v-model="search" type="search" class="search" placeholder="搜索游戏名 / 游戏编号" />
        <select v-if="tagOptions.length" v-model="genreFilter" class="search">
          <option value="">全部类型</option>
          <option v-for="t in tagOptions" :key="t" :value="t">{{ t }}</option>
        </select>
        <select v-model="playFilter" class="search">
          <option value="">全部时长</option>
          <option value="low">不到 2 小时</option>
          <option value="mid">2–10 小时</option>
          <option value="high">10 小时以上</option>
        </select>
        <button class="btn" :disabled="!validIds.length" @click="exportCSV">导出 CSV</button>
        <button class="btn" :disabled="!filteredRows.length" @click="exportOpen = true">导出 Excel</button>
      </div>
    </div>
    <div v-if="validIds.length < 2" class="empty-state">
      <strong>有效账号不足</strong>
      <p>至少需要 2 个账号成功返回游戏库</p>
    </div>
    <div v-else-if="!filteredRows.length" class="empty-state"><p>当前分类暂无游戏</p></div>
    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th style="width:56px">排名</th>
            <th class="sortable" @click="toggleSort('name')">游戏名称{{ sortMark('name') }}</th>
            <th style="width:88px" class="sortable" title="悬停数字可查看具体账号" @click="toggleSort('owners')">账号数{{ sortMark('owners') }}</th>
            <th
              v-for="id in validIds"
              :key="id"
              class="sortable"
              :style="{ color: colorOf(id) }"
              :title="formatAccountCaption(id, accounts)"
              @click="toggleSort('playtime:' + id)"
            >{{ shortAccountLabel(id, accounts) }}{{ sortMark('playtime:' + id) }}</th>
            <th class="sortable" @click="toggleSort('delta')">时长差{{ sortMark('delta') }}</th>
            <th style="width:140px">上次游玩</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(row, i) in visibleRows" :key="row.appId">
            <td>{{ i + 1 }}</td>
            <td><StoreGameName :app-id="row.appId" :name="row.name" @copied="emit('toast', `已复制游戏编号 ${$event}`)" /></td>
            <OwnersCountCell :row="row" :accounts="accounts" :total="validIds.length" />
            <td v-for="id in validIds" :key="id">{{ formatOwnedPlaytime(row, id) }}</td>
            <td>{{ formatDelta(playtimeDeltaMin(row, validIds)) }}</td>
            <td>{{ tabSid ? (lastPlayedOf(row, tabSid) || '—') : (latestLastPlayed(row) || '—') }}</td>
          </tr>
        </tbody>
      </table>
      <div v-if="hasMore" ref="sentinel" class="load-more">还有 {{ filteredRows.length - visibleLimit }} 款</div>
    </div>
    <ExportPicker
      :open="exportOpen"
      file-name="library_compare"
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
.search { width: 160px; padding: 6px 10px; border: 1px solid var(--border); border-radius: 8px; font-size: 12px; }
.btn { padding: 7px 14px; border-radius: 8px; background: var(--surface); border: 1px solid var(--border); font-size: 12px; }
.btn:disabled { opacity: 0.55; }
.table-wrap { flex: 1; min-height: 0; overflow: auto; }
.sortable { cursor: pointer; user-select: none; }
.empty-state { padding: 40px 20px; text-align: center; color: var(--muted); }
.nowrap { white-space: nowrap; }
.load-more { display: flex; justify-content: center; padding: 12px 16px 16px; font-size: 12px; color: var(--muted); }
</style>
