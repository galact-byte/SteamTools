<script setup>
import { ref, computed, watch } from 'vue'
import { useInfiniteScroll } from '../composables/useInfiniteScroll.js'
import { ExportWishlistCompareCSV } from '../../wailsjs/go/main/App'
import { logExport } from '../utils/errorLog.js'
import { collectFailedPriceItems, logPriceEnrichFailures, logNameFailures, realAppName } from '../utils/storePrices.js'
import { formatAccountCaption, shortAccountLabel, exclusiveTabLabel } from '../utils/accountCaption.js'
import { compareState } from '../utils/compareJobs.js'
import { formatCents, initialCentsOf, saveCentsOf, sumWishlistValue, ownerCountOf } from '../utils/compareFormat.js'
import { colorOf } from '../utils/compareColors.js'
import { overlapPct, discountedRows, sumSaveByCurrency } from '../utils/compareInsights.js'
import { ClipboardSetText } from '../../wailsjs/runtime/runtime'
import CompareSummary from './CompareSummary.vue'
import StoreGameName from './StoreGameName.vue'
import ExportPicker from './ExportPicker.vue'
import PriceText from './PriceText.vue'
import OwnersCountCell from './OwnersCountCell.vue'
import { failKindOf, REGION_LABEL, NODATA_LABEL, REGION_TIP, NODATA_TIP } from '../utils/failKind.js'
import { fxEnabled, fxUnify, toCNY, formatCNY } from '../composables/useFx.js'
const props = defineProps({
  accounts: { type: Array, default: () => [] },
})
const emit = defineEmits(['toast'])
const exportOpen = ref(false)
const search = ref('')
const sortKey = ref('discount')
const sortDir = ref('desc')
const tab = ref('intersection')
const PAGE_SIZE = 200
const visibleLimit = ref(PAGE_SIZE)

const job = computed(() => compareState.wishlist)
const result = computed(() => job.value.result)
const loading = computed(() => job.value.loading)
const validIds = computed(() => result.value?.validIds || [])
const intersection = computed(() => result.value?.intersection || [])
const union = computed(() => result.value?.union || [])
const exclusive = computed(() => result.value?.exclusive || [])

const exportFields = computed(() => [
  { key: 'appId', label: 'AppID' },
  { key: 'name', label: '游戏名', accessor: r => realAppName(r.name) },
  { key: 'owners', label: '拥有账号数', accessor: r => ownerCountOf(r) },
  { key: 'price', label: '当前价格' },
  { key: 'discountPercent', label: '折扣率' },
  { key: 'initial', label: '原价', accessor: r => formatCents(initialCentsOf(r), r.currency) },
  { key: 'save', label: '降价金额', accessor: r => formatCents(saveCentsOf(r), r.currency) },
])

const tabs = computed(() => {
  const list = [
    { id: 'intersection', label: '共同愿望', title: '至少 2 个账号都有', count: intersection.value.length },
    { id: 'union', label: '全部对比', count: union.value.length },
  ]
  for (const block of exclusive.value) {
    list.push({
      id: `exclusive-${block.steamId}`,
      label: exclusiveTabLabel(block.steamId, props.accounts, block.label),
      title: formatAccountCaption(block.steamId, props.accounts, block.label),
      count: block.items?.length || 0,
    })
  }
  return list
})

const tabSid = computed(() => tab.value.startsWith('exclusive-') ? tab.value.slice(10) : '')
const currentRows = computed(() => {
  if (tab.value === 'intersection') return intersection.value
  if (tab.value === 'union') return union.value
  if (tabSid.value) return exclusive.value.find(b => b.steamId === tabSid.value)?.items || []
  return []
})

function sortVal(row) {
  if (sortKey.value === 'name') return realAppName(row.name)
  if (sortKey.value === 'price') return Number(row.priceCents) || 0
  if (sortKey.value === 'owners') return ownerCountOf(row)
  return Number(row.discountPercent) || 0
}

const filteredRows = computed(() => {
  const q = search.value.trim().toLowerCase()
  let list = currentRows.value.filter(r =>
    !q || realAppName(r.name).toLowerCase().includes(q) || String(r.appId).includes(q)
  )
  const dir = sortDir.value === 'asc' ? 1 : -1
  return [...list].sort((a, b) => {
    const va = sortVal(a)
    const vb = sortVal(b)
    if (typeof va === 'string') return String(va).localeCompare(String(vb), 'zh-CN') * dir
    return (va - vb) * dir
  })
})

const visibleRows = computed(() => filteredRows.value.slice(0, visibleLimit.value))
const hasMore = computed(() => filteredRows.value.length > visibleLimit.value)

function loadMore() {
  visibleLimit.value += PAGE_SIZE
}
const { sentinel } = useInfiniteScroll(loadMore, { hasMore })

watch([search, sortKey, sortDir, tab], () => {
  visibleLimit.value = PAGE_SIZE
})

watch(
  () => [!!result.value, tabs.value.map(t => t.id).join('\0')],
  ([hasResult, joined]) => {
    if (!hasResult) return
    const ids = joined ? String(joined).split('\0') : []
    if (!ids.includes(tab.value)) tab.value = ids[0] || 'intersection'
  },
)

const deals = computed(() => discountedRows(intersection.value, 1))
const hotDeals = computed(() => discountedRows(intersection.value, 50))
function sumToCny(rows, centsOf) {
  let total = 0
  for (const r of rows || []) {
    if (r.isFree || r.priceFailed) continue
    const cents = centsOf(r)
    if (!cents) continue
    total += toCNY(cents, r.currency)
  }
  return total > 0 ? formatCNY(total) : '—'
}
const unifyMoney = computed(() => fxEnabled.value && fxUnify.value)
const saveText = computed(() => unifyMoney.value
  ? sumToCny(deals.value, r => saveCentsOf(r))
  : sumSaveByCurrency(deals.value)
)
const valueText = computed(() => unifyMoney.value
  ? sumToCny(union.value, r => r.priceCents)
  : sumWishlistValue(union.value)
)
const pair = computed(() => validIds.value.length === 2 ? validIds.value : null)
const venn = computed(() => {
  if (!pair.value) return null
  const [a, b] = pair.value
  const aOnly = exclusive.value.find(x => x.steamId === a)?.items?.length || 0
  const bOnly = exclusive.value.find(x => x.steamId === b)?.items?.length || 0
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

const summaryItems = computed(() => [
  { label: '总愿望单数', value: union.value.length },
  { label: '共同愿望（≥2）', value: intersection.value.length },
  { label: '重合度', value: overlapPct(intersection.value.length, union.value.length) },
  { label: '共同中打折', value: `${deals.value.length}（≥50% ${hotDeals.value.length}）` },
  { label: '优惠合计', value: saveText.value },
  { label: '总预估价值', value: valueText.value },
])
const breakdown = computed(() => {
  if (pair.value) return []
  return exclusive.value.map(b => ({
    sid: b.steamId,
    label: shortAccountLabel(b.steamId, props.accounts, b.label),
    title: formatAccountCaption(b.steamId, props.accounts, b.label),
    value: b.items?.length || 0,
    sub: '独有',
    color: colorOf(b.steamId),
  }))
})

function toggleSort(key) {
  if (sortKey.value === key) sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  else {
    sortKey.value = key
    sortDir.value = key === 'name' ? 'asc' : 'desc'
  }
}

function storeKind(row) {
  const k = failKindOf({
    failKind: row?.storeFailKind || row?.failKind,
    failReason: row?.storeFailReason || row?.failReason,
    unsupported: row?.unsupported,
  })
  if (k) return k
  for (const cell of row?.cells || []) {
    const ck = failKindOf(cell)
    if (ck) return ck
  }
  return ''
}

function rowPriceFailed(row) {
  if (row?.isFree) return false
  if (row?.priceFailed || row?.unsupported) return true
  if (row?.price || Number(row?.priceCents) > 0) return false
  return (row?.cells || []).some(c => c.priceFailed)
}

function sortMark(key) {
  if (sortKey.value !== key) return ''
  return sortDir.value === 'asc' ? ' ↑' : ' ↓'
}

watch(loading, (now, was) => {
  if (!(was && !now) || !result.value) return
  logNameFailures('wishcompare', result.value.union || [])
  logPriceEnrichFailures('wishcompare', collectFailedPriceItems(result.value))
  const fail = (result.value.messages || []).find(m => String(m).includes('该区服价格'))
  if (fail) emit('toast', fail)
})

async function copyExclusiveIds() {
  const ids = filteredRows.value.map(r => r.appId).filter(Boolean)
  if (!ids.length) {
    emit('toast', '当前列表没有游戏编号')
    return
  }
  try {
    await ClipboardSetText(ids.join(','))
    emit('toast', `已复制 ${ids.length} 个游戏编号`)
  } catch {
    emit('toast', '复制失败')
  }
}

async function exportCSV() {
  if (!result.value?.validIds?.length) return
  try {
    const path = await ExportWishlistCompareCSV(result.value)
    if (path) {
      logExport('wishcompare', 'CSV', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('wishcompare', 'CSV', false, e)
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
        <button class="btn" :disabled="!tabSid || !filteredRows.length" @click="copyExclusiveIds">复制游戏编号</button>
        <button class="btn" :disabled="!validIds.length" @click="exportCSV">导出 CSV</button>
        <button class="btn" :disabled="!filteredRows.length" @click="exportOpen = true">导出 Excel</button>
      </div>
    </div>
    <div v-if="!filteredRows.length" class="empty-state"><p>当前分类暂无游戏</p></div>
    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th class="sortable" @click="toggleSort('name')">游戏名称{{ sortMark('name') }}</th>
            <th style="width:88px" class="sortable" title="悬停数字可查看具体账号" @click="toggleSort('owners')">账号数{{ sortMark('owners') }}</th>
            <th style="width:140px" class="sortable" @click="toggleSort('price')">当前价格{{ sortMark('price') }}</th>
            <th style="width:90px" class="sortable" @click="toggleSort('discount')">折扣率{{ sortMark('discount') }}</th>
            <th style="width:120px">原价</th>
            <th style="width:120px">降价金额</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in visibleRows" :key="row.appId">
            <td><StoreGameName :app-id="row.appId" :name="realAppName(row.name)" @copied="emit('toast', `已复制游戏编号 ${$event}`)" /></td>
            <OwnersCountCell :row="row" :accounts="accounts" :total="validIds.length" />
            <td :class="{ hot: (row.discountPercent || 0) >= 50 }">
              <span v-if="storeKind(row) === 'region'" class="muted" :title="REGION_TIP">{{ REGION_LABEL }}</span>
              <span v-else-if="storeKind(row) === 'nodata'" class="muted" :title="NODATA_TIP">{{ NODATA_LABEL }}</span>
              <PriceText
                v-else
                :price="row.price"
                :price-cents="row.priceCents"
                :currency="row.currency"
                :is-free="row.isFree"
                :failed="rowPriceFailed(row)"
              />
            </td>
            <td>{{ row.discountPercent ? `-${row.discountPercent}%` : '—' }}</td>
            <td>
              <span v-if="storeKind(row)" class="muted">—</span>
              <PriceText
                v-else-if="initialCentsOf(row)"
                :price="formatCents(initialCentsOf(row), row.currency)"
                :price-cents="initialCentsOf(row)"
                :currency="row.currency"
                :is-free="row.isFree"
                :failed="rowPriceFailed(row)"
              />
              <template v-else>—</template>
            </td>
            <td>
              <span v-if="storeKind(row)" class="muted">—</span>
              <PriceText
                v-else-if="saveCentsOf(row)"
                :price="formatCents(saveCentsOf(row), row.currency)"
                :price-cents="saveCentsOf(row)"
                :currency="row.currency"
                :failed="rowPriceFailed(row)"
              />
              <template v-else>—</template>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="hasMore" ref="sentinel" class="load-more">还有 {{ filteredRows.length - visibleLimit }} 款</div>
    </div>
    <ExportPicker
      :open="exportOpen"
      file-name="wishlist_compare"
      :fields="exportFields"
      :rows="filteredRows"
      :summary-items="summaryItems"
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
.sortable { cursor: pointer; user-select: none; }
.empty-state { padding: 40px 20px; text-align: center; color: var(--muted); }
.muted { color: var(--muted); }
.hot :deep(.now), .hot :deep(.price-text) { color: var(--danger); font-weight: 700; }
.load-more { display: flex; justify-content: center; padding: 12px 16px 16px; font-size: 12px; color: var(--muted); }
</style>
