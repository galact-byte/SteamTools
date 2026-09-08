<script setup>
import { ref, computed, watch } from 'vue'
import { ExportWishlistCompareCSV } from '../../wailsjs/go/main/App'
import { logExport } from '../utils/errorLog.js'
import { collectFailedPriceItems, logPriceEnrichFailures, logNameFailures, realAppName } from '../utils/storePrices.js'
import { failuresFromResult } from '../utils/steamIdList.js'
import { COMPARE_CONFIGS } from '../compareConfigs.js'
import { formatAccountCaption, exclusiveTabLabel } from '../utils/accountCaption.js'
import { compareState, replaceCompare, cancelCompare } from '../utils/compareJobs.js'
import { formatCents, initialCentsOf, saveCentsOf, sumWishlistValue } from '../utils/compareFormat.js'
import { colorOf } from '../utils/compareColors.js'
import { egg } from '../utils/egg.js'
import { overlapPct, discountedRows, sumSaveByCurrency, wishlistHeadline } from '../utils/compareInsights.js'
import { ClipboardSetText } from '../../wailsjs/runtime/runtime'
import CompareShell from './CompareShell.vue'
import CompareSummary from './CompareSummary.vue'
import StoreGameName from './StoreGameName.vue'
import ExportPicker from './ExportPicker.vue'
import PriceText from './PriceText.vue'
import { fxUnify, setFxUnify } from '../composables/useFx.js'

const unifyOn = fxUnify
const props = defineProps({
  accounts: { type: Array, default: () => [] },
  prefillIds: { type: String, default: '' },
})
const emit = defineEmits(['toast'])
const config = COMPARE_CONFIGS.wishlist
const exportOpen = ref(false)
const search = ref('')
const sortKey = ref('discount')
const sortDir = ref('desc')
const tab = ref('intersection')

const job = computed(() => compareState.wishlist)
const result = computed(() => job.value.result)
const loading = computed(() => job.value.loading)
const error = computed(() => job.value.error)
const validIds = computed(() => result.value?.validIds || [])
const intersection = computed(() => result.value?.intersection || [])
const union = computed(() => result.value?.union || [])
const exclusive = computed(() => result.value?.exclusive || [])
const failures = computed(() => failuresFromResult(result.value))

const exportFields = computed(() => [
  { key: 'appId', label: 'AppID' },
  { key: 'name', label: '游戏名', accessor: r => realAppName(r.name) },
  { key: 'price', label: '当前价格' },
  { key: 'discountPercent', label: '折扣率' },
  { key: 'initial', label: '原价', accessor: r => formatCents(initialCentsOf(r), r.currency) },
  { key: 'save', label: '降价金额', accessor: r => formatCents(saveCentsOf(r), r.currency) },
])

const tabs = computed(() => {
  const list = [{ id: 'intersection', label: '共同愿望', count: intersection.value.length }]
  for (const block of exclusive.value) {
    list.push({
      id: `exclusive-${block.steamId}`,
      label: exclusiveTabLabel(block.steamId, props.accounts, block.label),
      count: block.items?.length || 0,
    })
  }
  return list
})

const tabSid = computed(() => tab.value.startsWith('exclusive-') ? tab.value.slice(10) : '')
const currentRows = computed(() => {
  if (tab.value === 'intersection') return intersection.value
  if (tabSid.value) return exclusive.value.find(b => b.steamId === tabSid.value)?.items || []
  return []
})

function sortVal(row) {
  if (sortKey.value === 'name') return realAppName(row.name)
  if (sortKey.value === 'price') return Number(row.priceCents) || 0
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

const deals = computed(() => discountedRows(intersection.value, 1))
const hotDeals = computed(() => discountedRows(intersection.value, 50))
const saveText = computed(() => sumSaveByCurrency(deals.value))
const valueText = computed(() => sumWishlistValue(union.value))
const headline = computed(() =>
  wishlistHeadline(union.value.length, intersection.value.length, deals.value.length, saveText.value, valueText.value)
)
const pair = computed(() => validIds.value.length === 2 ? validIds.value : null)
const venn = computed(() => {
  if (!pair.value) return null
  const [a, b] = pair.value
  const aOnly = exclusive.value.find(x => x.steamId === a)?.items?.length || 0
  const bOnly = exclusive.value.find(x => x.steamId === b)?.items?.length || 0
  return {
    aLabel: formatAccountCaption(a, props.accounts),
    bLabel: formatAccountCaption(b, props.accounts),
    aOnly,
    bOnly,
    both: intersection.value.length,
    aColor: colorOf(a),
    bColor: colorOf(b),
  }
})

const summaryItems = computed(() => [
  { label: '总愿望单数', value: union.value.length },
  { label: '共同愿望', value: intersection.value.length },
  { label: '重合度', value: overlapPct(intersection.value.length, union.value.length) },
  { label: '共同中打折', value: `${deals.value.length}（≥50% ${hotDeals.value.length}）` },
  { label: '优惠合计', value: saveText.value },
  { label: '总预估价值', value: valueText.value },
])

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
  if (!(was && !now) || !result.value) return
  logNameFailures('wishcompare', result.value.union || [])
  logPriceEnrichFailures('wishcompare', collectFailedPriceItems(result.value))
  const fail = (result.value.messages || []).find(m => String(m).includes('该区服价格'))
  if (fail) emit('toast', fail)
})

async function onSubmit(payload) {
  const mode = await replaceCompare('wishlist', payload)
  tab.value = 'intersection'
  if (mode === 'cache') emit('toast', '已使用 1 小时内缓存')
}

async function copyExclusiveIds() {
  const ids = filteredRows.value.map(r => r.appId).filter(Boolean)
  if (!ids.length) {
    emit('toast', '当前列表没有 AppID')
    return
  }
  try {
    await ClipboardSetText(ids.join(','))
    emit('toast', `已复制 ${ids.length} 个 AppID`)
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
    progress-kind="wishlist"
    @submit="onSubmit"
    @cancel="cancelCompare('wishlist')"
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
        <input v-model="search" type="search" class="search" placeholder="搜索游戏名 / AppID" />
        <label class="check">
          <input type="checkbox" :checked="unifyOn" @change="setFxUnify($event.target.checked)" />
          统一基准货币
        </label>
        <button class="btn" :disabled="!tabSid || !filteredRows.length" @click="copyExclusiveIds">复制 AppID</button>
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
            <th v-if="egg.forceAppId" style="width:90px">AppID</th>
            <th style="width:140px" class="sortable" @click="toggleSort('price')">当前价格{{ sortMark('price') }}</th>
            <th style="width:90px" class="sortable" @click="toggleSort('discount')">折扣率{{ sortMark('discount') }}</th>
            <th style="width:120px">原价</th>
            <th style="width:120px">降价金额</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in filteredRows" :key="row.appId">
            <td><StoreGameName :app-id="row.appId" :name="realAppName(row.name)" /></td>
            <td v-if="egg.forceAppId">{{ row.appId }}</td>
            <td :class="{ hot: (row.discountPercent || 0) >= 50 }">
              <PriceText
                :price="row.price"
                :price-cents="row.priceCents"
                :currency="row.currency"
                :is-free="row.isFree"
                :failed="row.priceFailed"
                :unify="unifyOn"
              />
            </td>
            <td>{{ row.discountPercent ? `-${row.discountPercent}%` : '—' }}</td>
            <td>{{ formatCents(initialCentsOf(row), row.currency) }}</td>
            <td>{{ formatCents(saveCentsOf(row), row.currency) }}</td>
          </tr>
        </tbody>
      </table>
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
.sortable { cursor: pointer; user-select: none; }
.empty-state { padding: 40px 20px; text-align: center; color: var(--muted); }
.check { display: flex; align-items: center; gap: 6px; font-size: 12px; color: var(--muted); }
.hot :deep(.now), .hot :deep(.price-text) { color: var(--danger); font-weight: 700; }
</style>
