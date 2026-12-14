<script setup>
import { computed, onActivated, onMounted, ref, watch } from 'vue'
import { useInfiniteScroll } from '../composables/useInfiniteScroll.js'
import {
  ExportWishlistFromResultJSON,
  ExportWishlistFromResultCSV,
} from '../../wailsjs/go/main/App'
import { isPrivateError } from '../utils/errorMapper.js'
import { logExport } from '../utils/errorLog.js'
import Icon from './Icon.vue'
import {
  readFetchPricesPref,
  writeFetchPricesPref,
  mergePriceFields,
  gamesForPriceExport,
  displayAppName,
  realAppName,
} from '../utils/storePrices.js'
import {
  wishlistStoreJob,
  failedWishlistStoreIds,
  peekWishlistCache,
  runWishlistStoreEnrich,
  ensureWishlistEnrichHooks,
} from '../utils/wishlistEnrich.js'
import { REGION_LABEL, NODATA_LABEL, REGION_TIP, NODATA_TIP, failKindOf, isClassifiedFail } from '../utils/failKind.js'
import { storeCC } from '../utils/regions.js'
import {
  PRICE_COMPARE_MAX,
  PRICE_COMPARE_CC_MAX,
  accountRegions,
  selectFiltered,
  headerSelected,
  headerSelectTitle,
  readExtraCcs,
  writeExtraCcs,
  availableExtraCcs,
  mergeCompareCcs,
  compareRegionShort,
  extraCcFits,
  extraCcSlots,
} from '../utils/priceCompare.js'
import {
  runPriceCompare,
  compareBlockReason,
  resetPriceCompare,
} from '../utils/priceCompareJob.js'
import { loadMonitorSettings } from '../utils/wishlistMonitor.js'
import AppIdLink from './AppIdLink.vue'
import ExportPicker from './ExportPicker.vue'
import PriceText from './PriceText.vue'
import ProgressBar from './ProgressBar.vue'
import PriceComparePanel from './PriceComparePanel.vue'
import { steampyMatchJob, runSteampyMatch, cancelSteampyMatch, steampyHasToken, refreshSteampyToken } from '../utils/steampyMatch.js'
import { pyOff, pyPriceProps } from '../utils/steampy.js'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
  accounts: { type: Array, default: () => [] },
  accountId: { type: String, default: '' },
  region: { type: String, default: 'CN' },
})

const emit = defineEmits(['toast'])
const exportOpen = ref(false)
const fetchPrices = ref(readFetchPricesPref('wishlist'))
const search = ref('')
const sortKey = ref('')
const sortDir = ref('desc')
const visibleLimit = ref(200)
const PAGE_SIZE = 200
const selected = ref(new Set())
const extraCcs = ref(readExtraCcs())

const exportFields = [
  { key: 'name', label: '游戏名', accessor: r => realAppName(r.name) },
  { key: 'appId', label: 'AppID' },
  { key: 'priority', label: '优先级' },
  { key: 'dateAdded', label: '添加日期', accessor: r => formatDate(r.dateAdded) },
  { key: 'price', label: '价格', accessor: r => r.priceFailed ? '' : (r.price || '') },
]

const accountCC = computed(() => storeCC(props.region || 'CN'))
const rawItems = computed(() => props.result?.items || [])
const items = computed(() => {
  void wishlistStoreJob.map
  void wishlistStoreJob.busy
  void wishlistStoreJob.cc
  const sameCC = wishlistStoreJob.cc === accountCC.value
  return rawItems.value.map(it => {
    const overlay = sameCC ? wishlistStoreJob.map[it.appId] : null
    if (overlay) return mergePriceFields(it, overlay)
    return it
  })
})
const filteredItems = computed(() => {
  const q = search.value.trim().toLowerCase()
  let list = items.value
  if (q) {
    list = list.filter(it => {
      const name = String(displayAppName(it) || it.name || '').toLowerCase()
      return name.includes(q) || String(it.appId).includes(q)
    })
  }
  const key = sortKey.value
  if (!key) return list
  const dir = sortDir.value === 'asc' ? 1 : -1
  return [...list].sort((a, b) => {
    const va = sortValue(a, key)
    const vb = sortValue(b, key)
    if (va == null && vb == null) return 0
    if (va == null) return 1
    if (vb == null) return -1
    if (typeof va === 'number' && typeof vb === 'number') return (va - vb) * dir
    return String(va).localeCompare(String(vb), 'zh-CN') * dir
  })
})
const visibleItems = computed(() => filteredItems.value.slice(0, visibleLimit.value))
const hasMore = computed(() => filteredItems.value.length > visibleLimit.value)
const exportRows = computed(() => gamesForPriceExport(filteredItems.value, fetchPrices.value))
const activeId = ref(null)
const batch = ref(false)
const filtering = ref(false)
const listBody = ref(null)
const current = computed(() => {
  if (props.error) return null
  return visibleItems.value.find(it => it.appId === activeId.value) || visibleItems.value[0] || null
})
const monitor = ref(loadMonitorSettings())
onActivated(() => { monitor.value = loadMonitorSettings() })
const monitored = computed(() => monitor.value.enabled && monitor.value.accountIds?.includes(props.accountId))
const sortOptions = { name: '名称', priority: '优先级', discountPercent: '折扣', dateAdded: '添加日期' }

function priceStatus(item) {
  if (pricePending(item)) return '补全中'
  if (storeKind(item) === 'region') return REGION_LABEL
  if (storeKind(item) === 'nodata') return NODATA_LABEL
  if (item.unsupported) return '该区服暂不支持'
  return ''
}

function priceTip(item) {
  if (storeKind(item) === 'region') return REGION_TIP
  if (storeKind(item) === 'nodata') return NODATA_TIP
  return item.storeFailReason || item.failReason || ''
}

function priceProps(item) {
  return {
    price: item.price, priceCents: item.priceCents, currency: item.currency,
    isFree: item.isFree, failed: !!item.priceFailed, unqueried: !fetchPrices.value,
  }
}

const selectedCount = computed(() => selected.value.size)
const accountCcs = computed(() => accountRegions(props.accounts))
const extraChoices = computed(() => availableExtraCcs(accountCcs.value))
const compareCcs = computed(() => mergeCompareCcs(accountCcs.value, extraCcs.value))
const headerOn = computed(() => headerSelected(selected.value, filteredItems.value))
const headerIndet = computed(() => selectedCount.value > 0 && !headerOn.value)
const headerTitle = computed(() => headerSelectTitle(filteredItems.value))
const compareHint = computed(() => compareBlockReason(selectedCount.value, compareCcs.value.length))
const failedStoreCount = computed(() => {
  void wishlistStoreJob.map
  return failedWishlistStoreIds(rawItems.value.map(it => it.appId)).length
})
const selectedGames = computed(() => {
  const ids = selected.value
  const list = []
  const seen = new Set()
  for (const it of filteredItems.value) {
    const id = Number(it.appId)
    if (!ids.has(id) || seen.has(id)) continue
    list.push(it)
    seen.add(id)
  }
  for (const it of items.value) {
    const id = Number(it.appId)
    if (!ids.has(id) || seen.has(id)) continue
    list.push(it)
  }
  return list
})

function isPicked(id) {
  return selected.value.has(Number(id))
}

function clearSelected() {
  selected.value = new Set()
}

function onRowCheck(id, ev) {
  const n = Number(id)
  const on = !!ev?.target?.checked
  const next = new Set(selected.value)
  if (on) {
    if (next.size >= PRICE_COMPARE_MAX && !next.has(n)) {
      ev.target.checked = false
      emit('toast', `最多对照 ${PRICE_COMPARE_MAX} 款`)
      return
    }
    next.add(n)
  } else {
    next.delete(n)
  }
  selected.value = next
}

function onHeaderCheck(ev) {
  if (ev?.target?.checked) selected.value = selectFiltered(filteredItems.value)
  else clearSelected()
}

function extraOn(cc) {
  return extraCcs.value.includes(cc)
}

function extraBlocked(cc) {
  return !extraCcFits(accountCcs.value, extraCcs.value, cc)
}

const extraSlotLeft = computed(() => extraCcSlots(accountCcs.value))

function onExtraCheck(cc, ev) {
  const on = !!ev?.target?.checked
  if (!on) {
    extraCcs.value = writeExtraCcs(extraCcs.value.filter(c => c !== cc))
    return
  }
  if (!extraCcFits(accountCcs.value, extraCcs.value, cc)) {
    ev.target.checked = false
    emit('toast', `最多对照 ${PRICE_COMPARE_CC_MAX} 个区服（账号区已占 ${accountCcs.value.length} 个）`)
    return
  }
  extraCcs.value = writeExtraCcs([...extraCcs.value, cc])
}

async function startCompare() {
  const reason = compareHint.value
  if (reason) {
    emit('toast', reason)
    return
  }
  await runPriceCompare({
    games: selectedGames.value,
    ccs: compareCcs.value,
    accountCc: accountCC.value,
    force: false,
  })
}

async function startCdkMatch() {
  if (!selectedCount.value) {
    emit('toast', '请先勾选游戏')
    return
  }
  if (steampyMatchJob.busy) return
  await runSteampyMatch(selectedGames.value)
  if (steampyMatchJob.error) emit('toast', steampyMatchJob.error)
}

function cdkOf(item) {
  return steampyMatchJob.map[Number(item.appId)]
}

function storeKind(item) {
  return failKindOf({
    failKind: item?.storeFailKind || item?.failKind,
    failReason: item?.storeFailReason || item?.failReason,
    unsupported: item?.unsupported,
  })
}

function priceBlocked(item) {
  return !!item?.priceFailed || !!item?.unsupported || !!storeKind(item)
}

function hasLastPrice(item) {
  return !!(item?.isFree || item?.price || item?.priceFailed || item?.unsupported || storeKind(item))
}

function pricePending(item) {
  return !!(
    fetchPrices.value
    && wishlistStoreJob.busy
    && wishlistStoreJob.cc === accountCC.value
    && !wishlistStoreJob.map[item.appId]
    && !hasLastPrice(item)
  )
}

function formatDate(ts) {
  if (!ts) return '—'
  const d = new Date(ts * 1000)
  return d.toLocaleDateString('zh-CN')
}

function sortValue(it, key) {
  if (key === 'discountPercent') return Number(it.discountPercent) || 0
  if (key === 'dateAdded') return Number(it.dateAdded) || 0
  if (key === 'priority') return Number(it.priority) || 0
  if (key === 'name') return displayAppName(it) || it.name || ''
  return it[key]
}

function toggleSort(key) {
  if (sortKey.value === key) sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  else {
    sortKey.value = key
    sortDir.value = ['discountPercent', 'dateAdded', 'priority'].includes(key) ? 'desc' : 'asc'
  }
}

function sortMark(key) {
  if (sortKey.value !== key) return ''
  return sortDir.value === 'asc' ? ' ↑' : ' ↓'
}

function loadMore() {
  visibleLimit.value += PAGE_SIZE
}
const { sentinel } = useInfiniteScroll(loadMore, { hasMore })

watch([search, sortKey, sortDir], () => {
  visibleLimit.value = PAGE_SIZE
  if (listBody.value) listBody.value.scrollTop = 0
})

watch([() => props.result, () => props.accountId], () => {
  activeId.value = null
  batch.value = false
  filtering.value = false
  exportOpen.value = false
  monitor.value = loadMonitorSettings()
  search.value = ''
  sortKey.value = ''
  sortDir.value = 'desc'
  visibleLimit.value = PAGE_SIZE
  selected.value = new Set()
  resetPriceCompare()
})

async function startEnrich(opts = {}) {
  if (!fetchPrices.value) return
  const all = rawItems.value.map(it => it.appId)
  if (!all.length) return
  const cc = accountCC.value
  wishlistStoreJob.summary = ''
  const result = props.result
  const account = props.accountId
  await peekWishlistCache(all, cc)
  if (!fetchPrices.value || result !== props.result || account !== props.accountId || cc !== accountCC.value) return
  const ids = opts.failedOnly ? failedWishlistStoreIds(all) : all.filter(id => {
    const it = wishlistStoreJob.cc === cc ? wishlistStoreJob.map[id] : null
    if (isClassifiedFail(it)) return false
    return !it || it.priceFailed || it.pending || it.unsupported
  })
  if (!ids.length) return
  await runWishlistStoreEnrich(ids, cc)
}

watch(fetchPrices, (on) => {
  writeFetchPricesPref(on, 'wishlist')
  if (on) startEnrich()
})

watch(() => [props.result, props.accountId, accountCC.value], () => {
  if (props.result?.items?.length && fetchPrices.value) startEnrich({ silent: true })
}, { immediate: true })

onMounted(() => {
  ensureWishlistEnrichHooks()
  refreshSteampyToken()
})

function exportPayload() {
  return {
    ...props.result,
    items: exportRows.value,
    count: exportRows.value.length,
  }
}

async function exportJSON() {
  if (!exportRows.value.length) return
  try {
    const path = await ExportWishlistFromResultJSON(exportPayload())
    if (path) {
      logExport('wishlist', 'JSON', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('wishlist', 'JSON', false, e)
    emit('toast', e?.message || String(e))
  }
}

async function exportCSV() {
  if (!exportRows.value.length) return
  try {
    const path = await ExportWishlistFromResultCSV(exportPayload())
    if (path) {
      logExport('wishlist', 'CSV', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('wishlist', 'CSV', false, e)
    emit('toast', e?.message || String(e))
  }
}
</script>

<template>
  <div class="leaf-pair wishlist">
    <section class="leaf">
      <header class="leaf-head wish-head">
        <h1>愿望单</h1>
        <span v-if="result && !error">{{ filteredItems.length }}<template v-if="search"> / {{ items.length }}</template> 款</span>
        <slot name="query" />
      </header>
      <div v-if="filtering && !error" class="wish-actions filters">
        <input v-model="search" type="search" aria-label="搜索游戏名或游戏编号" placeholder="游戏名 / 编号" />
        <select :value="sortKey" aria-label="排序字段" @change="toggleSort($event.target.value)">
          <option value="">默认顺序</option>
          <option v-for="(label, key) in sortOptions" :key="key" :value="key">{{ label }}</option>
        </select>
        <button class="btn" :disabled="!sortKey" aria-label="反转排序" @click="toggleSort(sortKey)">{{ sortKey ? sortMark(sortKey) : '↕' }}</button>
      </div>
      <div ref="listBody" class="leaf-body" :aria-busy="loading">
        <p v-if="loading && !result" role="status">正在查询愿望单…</p>
        <div v-else-if="error" role="alert">
          <strong>{{ isPrivateError(error) ? '账号资料私有，无法获取数据' : '查询失败' }}</strong>
          <p>{{ error }}</p>
        </div>
        <p v-else-if="!result">选择账号后点击「查询」</p>
        <template v-else>
          <p v-if="result.warning" role="status">{{ result.warning }}</p>
          <p v-if="!items.length">无愿望单数据，请确认愿望单已公开。</p>
          <p v-else-if="!filteredItems.length">无匹配游戏，请调整筛选条件。</p>
          <template v-else>
            <div v-for="(item, index) in visibleItems" :key="item.appId" class="wish-row leaf-lines">
              <label v-if="batch" class="check pick">
                <input type="checkbox" :aria-label="`勾选 ${displayAppName(item)}`" :checked="isPicked(item.appId)" @change="onRowCheck(item.appId, $event)" />
              </label>
              <button class="wish-entry" :class="{ marked: current === item }" :aria-pressed="current === item"
                :title="displayAppName(item)" @click="activeId = item.appId; batch = false">
                <i>{{ String(index + 1).padStart(2, '0') }}</i>
                <span class="wish-name">{{ displayAppName(item) }}</span>
                <span v-if="priceStatus(item)" :title="priceTip(item)">{{ priceStatus(item) }}</span>
                <PriceText v-else v-bind="priceProps(item)" />
                <span v-if="batch && steampyHasToken && cdkOf(item)" class="cdk">CDK
                  <PriceText v-if="cdkOf(item).found" v-bind="pyPriceProps(cdkOf(item).game.keyPrice)" />
                  <template v-else>{{ cdkOf(item).warning ? '失败' : '未找到' }}</template>
                </span>
              </button>
            </div>
          </template>
          <button v-if="hasMore" ref="sentinel" class="btn" @click="loadMore">还有 {{ filteredItems.length - visibleLimit }} 款</button>
        </template>
      </div>
      <footer class="leaf-foot">
        <template v-if="items.length && !error">
          <button class="btn" :aria-expanded="filtering" @click="filtering = !filtering">{{ filtering ? '收起筛选' : search || sortKey ? '已筛选' : '筛选排序' }}</button>
          <button class="btn" :aria-expanded="batch" @click="batch = !batch">{{ batch ? '返回价格' : '比价与导出' }}</button>
        </template>
        <span v-else>愿望单须公开</span>
      </footer>
    </section>
    <section class="leaf">
      <header class="leaf-head">
        <h2>{{ batch && !error ? '比价与导出' : '价格标签' }}</h2>
        <span>{{ accountCC }} 区</span>
      </header>
      <div :key="batch ? 'batch' : current?.appId" class="leaf-body wish-detail">
        <template v-if="current && !batch">
          <div class="price-tag" aria-live="polite">
            <b>{{ displayAppName(current) }}</b>
            <strong v-if="priceStatus(current)" :title="priceTip(current)">{{ priceStatus(current) }}</strong>
            <strong v-else><PriceText v-bind="priceProps(current)" /></strong>
          </div>
          <dl>
            <div><dt>原价</dt><dd>{{ fetchPrices && !priceBlocked(current) && current.initialPrice || '—' }}</dd></div>
            <div><dt>折扣</dt><dd>{{ !priceBlocked(current) && current.discountPercent ? `-${current.discountPercent}%` : '—' }}</dd></div>
            <div><dt>账号折扣监控</dt><dd>{{ monitored ? '已开启' : '关闭' }}</dd></div>
            <div><dt>优先级</dt><dd>{{ current.priority ?? '—' }}</dd></div>
            <div><dt>添加日期</dt><dd>{{ formatDate(current.dateAdded) }}</dd></div>
            <div v-if="steampyHasToken"><dt>CDK</dt><dd>
              <span v-if="steampyMatchJob.busy && !cdkOf(current)">匹配中</span>
              <template v-else-if="cdkOf(current)?.found">
                <PriceText v-bind="pyPriceProps(cdkOf(current).game.keyPrice)" />
                <span v-if="pyOff(cdkOf(current).game)"> -{{ pyOff(cdkOf(current).game) }}%</span>
              </template>
              <span v-else>{{ cdkOf(current)?.warning ? '失败' : cdkOf(current) ? '未找到' : '—' }}</span>
            </dd></div>
            <div><dt>商店</dt><dd><AppIdLink plain :id="current.appId" @copied="emit('toast', `已复制游戏编号 ${$event}`)">游戏编号 {{ current.appId }}</AppIdLink></dd></div>
          </dl>
        </template>
        <template v-if="result && !error && fetchPrices && wishlistStoreJob.cc === accountCC">
          <div v-if="wishlistStoreJob.busy && wishlistStoreJob.progress" class="price-progress">
            <ProgressBar
              :current="wishlistStoreJob.progress.current || 0"
              :total="wishlistStoreJob.progress.total || 0"
              :message="wishlistStoreJob.progress.message || '正在补全愿望单价格…'"
            />
          </div>
          <p v-else-if="wishlistStoreJob.summary" class="done-hint">{{ wishlistStoreJob.summary }}</p>
        </template>
        <template v-if="batch && !error">
          <div class="wish-actions">
            <label class="check" :title="headerTitle">
              <input type="checkbox" :checked="headerOn" :indeterminate.prop="headerIndet" :disabled="!filteredItems.length" @change="onHeaderCheck" />
              全选（{{ selectedCount }}/{{ PRICE_COMPARE_MAX }}）
            </label>
            <button class="btn" :disabled="!selectedCount" @click="clearSelected">清空</button>
            <button class="btn" :disabled="!!compareHint" :title="compareHint" @click="startCompare">跨区对照</button>
            <button v-if="steampyHasToken" class="btn" :disabled="!selectedCount || steampyMatchJob.busy"
              title="勾选游戏后查询 SteamPy CDK 价" @click="startCdkMatch">查 CDK 价</button>
            <span v-else class="toolbar-note">查 CDK 价需在「设置 → SteamPy」填写 token</span>
            <button v-if="steampyMatchJob.busy" class="btn" @click="cancelSteampyMatch">取消</button>
          </div>
          <div v-if="extraChoices.length" class="extra-group">
            <span title="对照会带上本机各区账号；港/美/日为额外区服">加对照区</span>
            <label v-for="cc in extraChoices" :key="cc" class="check extra" :class="{ dim: extraBlocked(cc) }"
              :title="extraBlocked(cc) ? `已满 ${PRICE_COMPARE_CC_MAX} 个区服，先取消其它加区` : `加入${compareRegionShort(cc)}对照`">
              <input type="checkbox" :checked="extraOn(cc)" :disabled="extraBlocked(cc)" @change="onExtraCheck(cc, $event)" />
              {{ compareRegionShort(cc) }}
            </label>
            <span v-if="extraSlotLeft === 0" class="toolbar-note">账号区服已占满 {{ PRICE_COMPARE_CC_MAX }} 个名额</span>
          </div>
          <div v-if="steampyMatchJob.busy && steampyMatchJob.progress" class="price-progress">
            <ProgressBar
              :current="steampyMatchJob.progress.current || 0"
              :total="steampyMatchJob.progress.total || 0"
              :message="steampyMatchJob.progress.message || '正在匹配 CDK…'"
            />
          </div>
          <PriceComparePanel :account-cc="accountCC" :accounts="accounts" @toast="emit('toast', $event)" />
          <p>导出当前筛选结果（{{ filteredItems.length }} 款）</p>
          <div class="wish-actions">
            <button class="btn" :disabled="!filteredItems.length" @click="exportJSON">导出 JSON</button>
            <button class="btn" :disabled="!filteredItems.length" @click="exportCSV">导出 CSV</button>
            <button class="btn" :disabled="!filteredItems.length" @click="exportOpen = true">导出 Excel</button>
          </div>
        </template>
        <p class="hint"><Icon name="alert" :size="15" /> 愿望单使用 Steam 未公开接口，版本更新后可能失效。商店价格按当前区服单独请求，缓存 7 天。</p>
      </div>
      <footer class="leaf-foot">
        <label class="check">
          <input v-model="fetchPrices" type="checkbox" />补全商店价格
        </label>
        <button v-if="fetchPrices && !error && failedStoreCount && !wishlistStoreJob.busy" class="btn"
          @click="startEnrich({ failedOnly: true })">重试失败项</button>
      </footer>
    </section>
    <ExportPicker
      :open="exportOpen"
      file-name="wishlist"
      :fields="exportFields"
      :rows="exportRows"
      @close="exportOpen = false"
      @toast="emit('toast', $event)"
    />
  </div>
</template>

<style scoped>
.wishlist .wish-head span { white-space: nowrap; }
.wish-row, .wish-entry { display: flex; align-items: center; min-width: 0; }
.wish-entry { flex: 1; min-height: 44px; gap: 8px; flex-wrap: wrap; }
.wish-entry .cdk { flex-basis: 100%; max-width: 100%; text-align: right; }
.wish-entry i { color: var(--page-accent); font-family: var(--title); }
.wish-entry > :nth-child(3) { max-width: 46%; overflow-wrap: anywhere; justify-content: end; }
.wish-name { flex: 1; text-align: left; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.marked .wish-name { text-decoration: underline; text-underline-offset: 3px; }
.wish-actions, .extra-group { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; margin-block: 8px; }
.filters input { min-width: 80px; width: 0; flex: 1; }
.filters select { max-width: 42%; }
.wish-detail { overflow-wrap: anywhere; }
.price-tag {
  margin: 6% 4%;
  padding: clamp(12px, 2vh, 24px);
  text-align: center;
  background: var(--memo, color-mix(in srgb, var(--gold) 38%, var(--paper)));
  transform: rotate(-1.5deg);
  box-shadow: 1px 2px 6px var(--shadow);
}
.price-tag strong {
  display: block;
  margin-top: 4px;
  font: bold clamp(24px, 2.6vw, 40px) var(--title);
  color: var(--page-accent);
}
.price-tag :deep(.price-text) { justify-content: center; }
.wish-detail dl > div {
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-height: clamp(36px, 5.5vh, 64px);
  border-bottom: 1px solid var(--line);
}
.wish-detail dd { margin: 0; text-align: right; font-weight: 600; }
.wish-detail :deep(.compare) { padding-inline: 0; max-height: none; }
.wish-detail :deep(.table-wrap) { max-height: 45vh; }

.hint {
  width: 100%;
  margin: 0;
  font-size: 12px;
  color: var(--muted);
  line-height: 1.5;
}

.toolbar-note { font-size: 12px; color: var(--muted); }
.done-hint {
  margin: 8px 16px 0;
  font-size: 12px;
  color: var(--muted);
}
.pick { justify-content: center; width: 36px; min-height: 44px; }

.check {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  font-weight: 400;
  color: var(--muted);
  cursor: pointer;
  line-height: 1.2;
}

.check input {
  width: 14px;
  height: 14px;
  margin: 0;
  flex-shrink: 0;
}

.check.extra.dim { opacity: 0.55; cursor: not-allowed; }

.price-progress {
  padding: 10px 16px 0;
  display: flex;
  align-items: center;
  gap: 10px;
}

.price-progress :deep(.progress-wrap) {
  margin-bottom: 8px;
  flex: 1;
}

</style>
