<script setup>
import { computed, ref } from 'vue'
import PriceText from './PriceText.vue'
import ProgressBar from './ProgressBar.vue'
import AppIdLink from './AppIdLink.vue'
import ExportPicker from './ExportPicker.vue'
import { priceCompareJob, cancelPriceCompare, refreshPriceCompare, compareOccupied } from '../utils/priceCompareJob.js'
import {
  cheapestCCs, ccHeaderText, ccHasAccount, cheapestOwnedHint,
  exportPriceText, compareRegionShort,
} from '../utils/priceCompare.js'
import { REGION_LABEL, NODATA_LABEL, isRegionFail, isNoDataFail } from '../utils/failKind.js'
import { fxEnabled, fxRates } from '../composables/useFx.js'

const props = defineProps({
  accountCc: { type: String, default: 'CN' },
  accounts: { type: Array, default: () => [] },
})
const emit = defineEmits(['toast'])
const exportOpen = ref(false)
const job = priceCompareJob
const fxOn = fxEnabled
const ccs = computed(() => job.ccs)
const occupied = computed(() => compareOccupied())
const canExport = computed(() => job.rows.length > 0 && !job.busy)

function lows(row) {
  void fxOn.value
  void fxRates.value
  return cheapestCCs(row.byCc)
}

function cellOf(row, cc) {
  return row.byCc[cc] || null
}

function querying(row, cc) {
  return job.busy && job.currentCc === cc && !cellOf(row, cc)
}

function headerOf(cc) {
  return ccHeaderText(cc, props.accounts)
}

function showOwned(row, cc) {
  return lows(row).has(cc) && ccHasAccount(cc, props.accounts)
}

function ccField(cc) {
  return { key: `cc_${cc}`, label: headerOf(cc), accessor: r => exportPriceText(r.byCc?.[cc]) }
}

const exportFields = computed(() => [
  { key: 'name', label: '游戏名' },
  { key: 'appId', label: 'AppID' },
  ...ccs.value.map(ccField),
  { key: 'cheapest', label: '最便宜区', accessor: r => [...cheapestCCs(r.byCc)].map(compareRegionShort).join('、') || '—' },
  { key: 'owned', label: '本地有号', accessor: r => cheapestOwnedHint(r, props.accounts) },
])

function onCancel() {
  cancelPriceCompare()
}

async function onRefresh() {
  if (occupied.value) {
    emit('toast', '商店通道占用中')
    return
  }
  await refreshPriceCompare(props.accountCc)
}
</script>

<template>
  <div v-if="job.rows.length || job.busy" class="compare">
    <p class="hint">商店区服价目仅供参考，不保证能购买。未上架显示「本区未上架」。有号只表示本机保存了该区账号。{{ fxOn ? '' : '同币种已标出最低价。开启汇率后可比较折合人民币。' }}</p>
    <div v-if="job.busy && job.progress" class="bar">
      <ProgressBar
        :current="job.progress.current || 0"
        :total="job.progress.total || 0"
        :message="job.progress.message || ''"
      />
      <button type="button" class="btn" @click="onCancel">取消</button>
    </div>
    <div v-else-if="job.rows.length" class="bar">
      <span class="muted">对照完成</span>
      <button type="button" class="btn" :disabled="occupied" @click="onRefresh">刷新对照</button>
      <button type="button" class="btn" :disabled="!canExport" @click="exportOpen = true">导出 Excel</button>
    </div>
    <p v-if="job.error" class="err">{{ job.error }}</p>
    <div v-if="job.rows.length" class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th>名称</th>
            <th v-for="cc in ccs" :key="cc">{{ headerOf(cc) }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in job.rows" :key="row.appId">
            <td class="name-cell">
              <AppIdLink plain :id="row.appId">{{ row.name }}</AppIdLink>
            </td>
            <td v-for="cc in ccs" :key="cc">
              <span v-if="querying(row, cc)" class="muted">查询中</span>
              <span v-else-if="!cellOf(row, cc)" class="muted">—</span>
              <span v-else-if="isRegionFail(cellOf(row, cc))" class="muted">{{ REGION_LABEL }}</span>
              <span v-else-if="isNoDataFail(cellOf(row, cc))" class="muted">{{ NODATA_LABEL }}</span>
              <span v-else class="cell">
                <PriceText
                  :price="cellOf(row, cc).price"
                  :price-cents="cellOf(row, cc).priceCents"
                  :currency="cellOf(row, cc).currency"
                  :is-free="!!cellOf(row, cc).isFree"
                  :failed="!!cellOf(row, cc).priceFailed || !!cellOf(row, cc).unsupported"
                  :low="lows(row).has(cc)"
                />
                <span v-if="showOwned(row, cc)" class="tag">你有这个区的号</span>
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <ExportPicker
      :open="exportOpen"
      file-name="price-compare"
      :fields="exportFields"
      :rows="job.rows"
      @close="exportOpen = false"
      @toast="emit('toast', $event)"
    />
  </div>
</template>

<style scoped>
.compare {
  padding: 10px 16px 12px;
  border-bottom: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-height: 0;
  flex: 0 1 auto;
  max-height: min(52vh, 640px);
}
.hint { margin: 0; font-size: 12px; color: var(--muted); line-height: 1.5; }
.bar { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; font-size: 12px; }
.bar :deep(.progress-wrap) { flex: 1; margin-bottom: 0; min-width: 160px; }
.btn {
  padding: 6px 12px;
  border-radius: 8px;
  background: var(--surface);
  border: 1px solid var(--border);
  font-size: 12px;
}
.err { margin: 0; font-size: 12px; color: var(--danger); }
.table-wrap { overflow: auto; flex: 1 1 auto; min-height: 0; }
.name-cell { max-width: 280px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.data-table { font-size: 13px; }
.data-table th { white-space: nowrap; font-size: 12px; }
.muted { color: var(--muted); }
.cell { display: inline-flex; flex-wrap: wrap; align-items: baseline; gap: 6px; }
.tag { font-size: 12px; color: var(--success); font-weight: 600; }
</style>
