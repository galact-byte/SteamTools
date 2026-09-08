<script setup>
import { ref, computed } from 'vue'
import {
  CompareGameLibraries,
  ExportLibraryCompareJSON,
  ExportLibraryCompareCSV,
} from '../../wailsjs/go/main/App'
import { mapSteamError } from '../utils/errorMapper.js'
import { withQueryLog, logExport } from '../utils/errorLog.js'
import { collectFailedPriceItems, logPriceEnrichFailures } from '../utils/storePrices.js'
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
const config = COMPARE_CONFIGS.library
const exportOpen = ref(false)
const exportFields = computed(() => {
  const fields = [
    { key: 'appId', label: 'AppID' },
    { key: 'name', label: '游戏名' },
  ]
  for (const id of validIds.value) {
    const cap = formatAccountCaption(id, props.accounts)
    fields.push({
      key: `${id}_playtime`,
      label: `${cap}｜时长`,
      accessor: r => {
        const c = (r.cells || []).find(x => x.steamId === id)
        return c?.hasGame ? c.playtimeForever : ''
      },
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
const accountStatuses = computed(() => result.value?.accounts || [])
const intersection = computed(() => result.value?.intersection || [])
const union = computed(() => result.value?.union || [])
const exclusive = computed(() => result.value?.exclusive || [])
const failures = computed(() => failuresFromResult(result.value))

const tabs = computed(() => {
  const list = [
    { id: 'intersection', label: '共有游戏', count: intersection.value.length },
    { id: 'union', label: '全部汇总', count: union.value.length },
  ]
  for (const block of exclusive.value) {
    list.push({
      id: `exclusive-${block.steamId}`,
      label: exclusiveTabLabel(block.steamId, props.accounts, block.label),
      count: block.games?.length || 0,
    })
  }
  return list
})

const currentRows = computed(() => {
  if (tab.value === 'intersection') return intersection.value
  if (tab.value === 'union') return union.value
  if (tab.value.startsWith('exclusive-')) {
    const sid = tab.value.slice('exclusive-'.length)
    return exclusive.value.find(b => b.steamId === sid)?.games || []
  }
  return []
})

function formatPlaytime(minutes) {
  if (!minutes) return '0 分钟'
  const h = Math.floor(minutes / 60)
  const m = minutes % 60
  if (h === 0) return `${m} 分钟`
  return `${h} 小时 ${m} 分钟`
}

function statusClass(status) {
  if (status === 'ok') return 'ok'
  if (status === 'failed') return 'fail'
  return 'warn'
}

function statusLabel(status) {
  if (status === 'ok') return '已纳入'
  if (status === 'failed') return '请求失败'
  return '已排除'
}

function regionOf(id) {
  return result.value?.accounts?.find(a => a.steamId === id)?.region || ''
}

async function onSubmit({ steamIds, includeZero }) {
  error.value = ''
  result.value = null
  try {
    const data = await run(() => withQueryLog('compare', '查询', 'CompareGameLibraries', () => CompareGameLibraries(steamIds, includeZero)))
    if (data === undefined) return
    result.value = data
    tab.value = 'intersection'
    logPriceEnrichFailures('compare', collectFailedPriceItems(data))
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
    const path = await ExportLibraryCompareJSON(result.value)
    if (path) {
      logExport('compare', 'JSON', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('compare', 'JSON', false, e)
    emit('toast', e?.message || String(e))
  }
}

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
    <div class="status-grid">
      <div v-for="acc in accountStatuses" :key="acc.steamId" class="status-card">
        <AccountCaption class="acct-name" :steam-id="acc.steamId" :accounts="accounts" :note="acc.label" />
        <span class="tag" :class="statusClass(acc.status)">{{ statusLabel(acc.status) }}</span>
        <span v-if="acc.gameCount" class="count">{{ acc.gameCount }} 款</span>
        <p v-if="acc.message" class="msg">{{ acc.message }}</p>
      </div>
    </div>

    <div class="toolbar">
      <div class="tabs">
        <button
          v-for="t in tabs"
          :key="t.id"
          class="tab"
          :class="{ active: tab === t.id }"
          :title="t.label"
          @click="tab = t.id"
        >
          {{ t.label }}
          <span class="badge">{{ t.count }}</span>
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

    <div v-if="validIds.length < 2" class="empty-state">
      <strong>有效账号不足</strong>
      <p>至少需要 2 个账号成功返回游戏库才能计算交集与独有项</p>
    </div>
    <div v-else-if="!currentRows.length" class="empty-state"><p>当前分类暂无游戏</p></div>
    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th style="width:90px">AppID</th>
            <th>名称</th>
            <th v-for="id in validIds" :key="id" class="acct-col">
              <div
                class="acct-head"
                :title="`${formatAccountCaption(id, accounts)}｜时长 / ${regionOf(id)} 价格`"
              >
                <AccountCaption :steam-id="id" :accounts="accounts" />
              </div>
              <div class="sub-th">时长 / {{ regionOf(id) }} 价格</div>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="row in currentRows"
            :key="row.appId"
            :class="{ highlight: row.highlight }"
            :title="row.highlightReason || ''"
          >
            <td><AppIdLink :id="row.appId" /></td>
            <td>
              {{ row.name }}
              <span v-if="row.highlight" class="hl-tag">时长差异大</span>
            </td>
            <td v-for="id in validIds" :key="id" class="acct-cell">
              <template v-for="c in row.cells" :key="c.steamId">
                <div v-if="c.steamId === id">
                  <template v-if="c.hasGame">
                    <div :class="{ 'pt-max': row.highlight && c.steamId === row.highlightSteamId }">
                      {{ formatPlaytime(c.playtimeForever) }}
                    </div>
                    <div class="last-played">{{ c.lastPlayed || '从未/未知' }}</div>
                    <PriceText
                      :price="c.price"
                      :price-cents="c.priceCents"
                      :currency="c.currency"
                      :is-free="c.isFree"
                      :failed="c.priceFailed"
                      :low="lowestPriceIds(row.cells).has(c.steamId)"
                      :unify="unifyOn"
                    />
                  </template>
                  <span v-else class="muted">
                    <PriceText
                      :price="c.price"
                      :price-cents="c.priceCents"
                      :currency="c.currency"
                      :is-free="c.isFree"
                      :failed="c.priceFailed"
                      :low="lowestPriceIds(row.cells).has(c.steamId)"
                      :unify="unifyOn"
                    />
                  </span>
                </div>
              </template>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <ExportPicker
      :open="exportOpen"
      file-name="library_compare"
      :fields="exportFields"
      :rows="currentRows"
      @close="exportOpen = false"
      @toast="emit('toast', $event)"
    />
  </CompareShell>
</template>

<style scoped>
.status-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 10px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
}
.status-card {
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface-2);
  font-size: 12px;
  min-width: 0;
}
.status-card .acct-name { display: block; font-weight: 600; margin-bottom: 6px; max-width: 100%; }
.status-card .msg { margin-top: 6px; color: var(--muted); line-height: 1.4; }
.tag { font-size: 11px; padding: 2px 8px; border-radius: 999px; margin-right: 6px; }
.tag.ok { background: var(--success-soft); color: var(--success); }
.tag.warn { background: #fff3cd; color: #856404; }
.tag.fail { background: var(--danger-soft); color: var(--danger); }
.count { font-size: 11px; color: var(--muted); }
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
.sub-th { font-weight: 400; color: var(--muted); font-size: 11px; margin-top: 2px; }
.acct-cell { font-size: 12px; }
.last-played { color: var(--muted); font-size: 11px; margin-top: 2px; }
.muted { color: var(--muted); }
tr.highlight { background: rgba(255, 193, 7, 0.12); }
.hl-tag { display: inline-block; margin-left: 6px; font-size: 10px; padding: 1px 6px; border-radius: 4px; background: rgba(255, 193, 7, 0.35); color: #856404; }
.pt-max { font-weight: 700; color: #c77800; }
.empty-state { padding: 40px 20px; text-align: center; color: var(--muted); }
.check { display: flex; align-items: center; gap: 6px; font-size: 12px; color: var(--muted); }
</style>
