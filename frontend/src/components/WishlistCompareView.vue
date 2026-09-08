<script setup>
import { ref, computed } from 'vue'
import {
  CompareWishlists,
  ExportWishlistCompareJSON,
  ExportWishlistCompareCSV,
} from '../../wailsjs/go/main/App'
import { mapSteamError } from '../utils/errorMapper.js'
import { withQueryLog, logExport } from '../utils/errorLog.js'
import { collectFailedPriceItems, logPriceEnrichFailures, logNameFailures, realAppName } from '../utils/storePrices.js'
import { failuresFromResult } from '../utils/steamIdList.js'
import { COMPARE_CONFIGS } from '../compareConfigs.js'
import { useCancellableQuery } from '../composables/useCancellableQuery.js'
import { formatAccountCaption, exclusiveTabLabel } from '../utils/accountCaption.js'
import CompareShell from './CompareShell.vue'
import AppIdLink from './AppIdLink.vue'
import ExportPicker from './ExportPicker.vue'
import PriceText from './PriceText.vue'
import AccountCaption from './AccountCaption.vue'
import { fxUnify, setFxUnify, lowestPriceIds } from '../composables/useFx.js'

const unifyOn = fxUnify

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  prefillIds: { type: String, default: '' },
})

const emit = defineEmits(['toast'])
const config = COMPARE_CONFIGS.wishlist
const exportOpen = ref(false)
const exportFields = computed(() => {
  const fields = [
    { key: 'appId', label: 'AppID' },
    { key: 'name', label: '游戏名', accessor: r => realAppName(r.name) },
    { key: 'price', label: '价格', accessor: r => r.price || '' },
    { key: 'discountPercent', label: '折扣' },
  ]
  for (const id of validIds.value) {
    const cap = formatAccountCaption(id, props.accounts)
    fields.push({
      key: `${id}_in`,
      label: `${cap}｜在愿望单`,
      accessor: r => (r.cells || []).find(x => x.steamId === id)?.hasGame ? '是' : '否',
    })
    fields.push({
      key: `${id}_price`,
      label: `${cap}｜价格`,
      accessor: r => {
        const c = (r.cells || []).find(x => x.steamId === id)
        if (!c || c.priceFailed) return ''
        return c.price || ''
      },
    })
  }
  return fields
})

const { loading, cancel, run } = useCancellableQuery()
const error = ref('')
const result = ref(null)
const tab = ref('intersection')

const validIds = computed(() => result.value?.validIds || [])
const intersection = computed(() => result.value?.intersection || [])
const union = computed(() => result.value?.union || [])
const exclusive = computed(() => result.value?.exclusive || [])
const failures = computed(() => failuresFromResult(result.value))

const tabs = computed(() => {
  const list = [
    { id: 'intersection', label: '共同愿望', count: intersection.value.length },
    { id: 'union', label: '全部汇总', count: union.value.length },
  ]
  for (const block of exclusive.value) {
    list.push({
      id: `exclusive-${block.steamId}`,
      label: exclusiveTabLabel(block.steamId, props.accounts, block.label),
      count: block.items?.length || 0,
    })
  }
  return list
})

function regionOf(id) {
  return result.value?.accounts?.find(a => a.steamId === id)?.region || ''
}

const currentRows = computed(() => {
  if (tab.value === 'intersection') return intersection.value
  if (tab.value === 'union') return union.value
  if (tab.value.startsWith('exclusive-')) {
    const sid = tab.value.slice('exclusive-'.length)
    return exclusive.value.find(b => b.steamId === sid)?.items || []
  }
  return []
})

async function onSubmit({ steamIds }) {
  error.value = ''
  result.value = null
  try {
    const data = await run(() => withQueryLog('wishcompare', '查询', 'CompareWishlists', () => CompareWishlists(steamIds)))
    if (data === undefined) return
    result.value = data
    tab.value = 'intersection'
    logNameFailures('wishcompare', data?.union || [])
    logPriceEnrichFailures('wishcompare', collectFailedPriceItems(data))
    const fail = (data?.messages || []).find(m => String(m).includes('该区服价格'))
    if (fail) emit('toast', fail)
  } catch (e) {
    error.value = mapSteamError(e)
    emit('toast', error.value)
  }
}

async function exportJSON() {
  if (!result.value?.validIds?.length) return
  try {
    const path = await ExportWishlistCompareJSON(result.value)
    if (path) {
      logExport('wishcompare', 'JSON', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('wishcompare', 'JSON', false, e)
    emit('toast', e?.message || String(e))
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
      <div class="export-actions">
        <label class="check">
          <input type="checkbox" :checked="unifyOn" @change="setFxUnify($event.target.checked)" />
          统一基准货币
        </label>
        <button class="btn" :disabled="!validIds.length" @click="exportJSON">导出 JSON</button>
        <button class="btn" :disabled="!validIds.length" @click="exportCSV">导出 CSV</button>
        <button class="btn" :disabled="!currentRows.length" @click="exportOpen = true">导出 Excel</button>
      </div>
    </div>
    <div v-if="!currentRows.length" class="empty-state"><p>当前分类暂无游戏</p></div>
    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th style="width:90px">AppID</th>
            <th>名称</th>
            <th v-for="id in validIds" :key="id" class="acct-col">
              <div class="acct-head" :title="`${formatAccountCaption(id, accounts)}｜${regionOf(id)} 价格`">
                <AccountCaption :steam-id="id" :accounts="accounts" />
              </div>
              <div class="sub-th">{{ regionOf(id) }} 价格</div>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in currentRows" :key="row.appId" :class="{ discounted: row.isDiscounted }">
            <td><AppIdLink :id="row.appId" /></td>
            <td class="name-cell" :title="realAppName(row.name)">
              {{ realAppName(row.name) }}
              <span v-if="row.isDiscounted" class="disc-tag">-{{ row.discountPercent }}%</span>
            </td>
            <td v-for="id in validIds" :key="id">
              <template v-for="c in row.cells" :key="c.steamId">
                <div v-if="c.steamId === id" class="cell-price">
                  <span>{{ c.hasGame ? '✓' : '—' }}</span>
                  <PriceText
                    :price="c.price"
                    :price-cents="c.priceCents"
                    :currency="c.currency"
                    :is-free="c.isFree"
                    :failed="c.priceFailed"
                    :low="lowestPriceIds(row.cells).has(c.steamId)"
                    :unify="unifyOn"
                  />
                </div>
              </template>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <ExportPicker
      :open="exportOpen"
      file-name="wishlist_compare"
      :fields="exportFields"
      :rows="currentRows"
      @close="exportOpen = false"
      @toast="emit('toast', $event)"
    />
  </CompareShell>
</template>

<style scoped>
.toolbar { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 10px 16px; border-bottom: 1px solid var(--border); flex-wrap: wrap; }
.tabs { display: flex; flex-wrap: wrap; gap: 6px; }
.tab { padding: 6px 12px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 12px; color: var(--muted); max-width: 280px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.tab.active { background: rgba(26, 159, 255, 0.12); border-color: var(--accent); color: var(--accent); font-weight: 600; }
.badge { margin-left: 4px; opacity: 0.75; }
.export-actions { display: flex; gap: 8px; }
.btn { padding: 7px 14px; border-radius: 8px; background: var(--surface); border: 1px solid var(--border); font-size: 12px; }
.btn:disabled { opacity: 0.55; cursor: not-allowed; }
.table-wrap { flex: 1; min-height: 0; min-width: 0; overflow: auto; }
.acct-col { min-width: 160px; max-width: 240px; }
.acct-head { max-width: 220px; font-weight: 600; }
tr.discounted { background: rgba(76, 175, 80, 0.08); }
.disc-tag { margin-left: 6px; font-size: 10px; padding: 1px 6px; border-radius: 4px; background: rgba(76, 175, 80, 0.25); color: #2e7d32; }
.empty-state { padding: 40px 20px; text-align: center; color: var(--muted); }
.check { display: flex; align-items: center; gap: 6px; font-size: 12px; color: var(--muted); }
.sub-th { font-weight: 400; color: var(--muted); font-size: 11px; margin-top: 2px; }
.cell-price { display: flex; flex-direction: column; gap: 4px; font-size: 12px; }
.name-cell { max-width: 280px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
</style>
