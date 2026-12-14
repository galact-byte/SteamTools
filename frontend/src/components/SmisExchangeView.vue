<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { GetSmisDetail, GetSmisExchange } from '../../wailsjs/go/main/App'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import ToolReader from './ToolReader.vue'
import PriceText from './PriceText.vue'
import {
  SMIS_PLATS, defaultSmisQuery, smisCover, smisGameName, smisHint, smisMatchName,
  smisModelOf, smisNetCol, smisNetTip, smisOpenUrl, smisPlatCol, smisPlatName, smisPriceFilterLabel,
  smisPriceProps, smisRatio, smisRatioCol, smisSteamCol, smisSteamOtherCol, smisWeek,
} from '../utils/smis.js'

const emit = defineEmits(['toast'])
const kind = ref('hang')
const quote = ref('sell')
const appId = ref('')
const platforms = ref(SMIS_PLATS.map(p => p.id))
const minPrice = ref(30)
const maxPrice = ref(5000)
const minQty = ref(50)
const minRate = ref(0)
const maxRate = ref(1.5)
const minutes = ref(120)
const nameQ = ref('')
const result = ref(null)
const loading = ref(false)
const error = ref('')
const listSeq = ref(0)
const detail = ref(null)
const detailBusy = ref(false)
const detailError = ref('')
const detailSeq = ref(0)
let reloadTimer = 0

const model = computed(() => smisModelOf(kind.value, quote.value))
const items = computed(() => result.value?.items || [])
const filteredItems = computed(() => items.value.filter(it => smisMatchName(it, nameQ.value)))
const page = computed(() => result.value?.page || 1)
const pageSize = computed(() => result.value?.pageSize || 50)
const lastPage = computed(() => items.value.length < pageSize.value)
const quotes = computed(() => detail.value?.item?.quotes || detail.value?.quotes || [])
const steamOtherPrice = computed(() => Number(model.value) === 1 ? detail.value?.steamSell : detail.value?.steamBuy)

function openUrl(url) {
  smisOpenUrl(url, BrowserOpenURL)
}
function platOn(id) {
  return platforms.value.includes(id)
}
function togglePlat(id) {
  if (platOn(id)) {
    if (platforms.value.length <= 1) {
      emit('toast', '至少保留一个平台')
      return
    }
    platforms.value = platforms.value.filter(p => p !== id)
  } else {
    platforms.value = [...platforms.value, id]
  }
  loadList(1)
}

function queryOf(nextPage) {
  return {
    ...defaultSmisQuery(),
    page: Math.max(1, Number(nextPage) || 1),
    appId: appId.value,
    model: model.value,
    platforms: platforms.value,
    minPrice: Number(minPrice.value),
    maxPrice: Number(maxPrice.value),
    minQty: Number(minQty.value),
    minRate: Number(minRate.value),
    maxRate: Number(maxRate.value),
    minutes: Number(minutes.value),
  }
}

async function loadList(nextPage) {
  clearTimeout(reloadTimer)
  const seq = ++listSeq.value
  loading.value = true
  error.value = ''
  try {
    const data = await GetSmisExchange(queryOf(nextPage))
    if (seq !== listSeq.value) return
    result.value = data
    if (data?.warning) emit('toast', data.warning)
  } catch (e) {
    if (seq !== listSeq.value) return
    error.value = e?.message || String(e)
    emit('toast', error.value)
  } finally {
    if (seq === listSeq.value) loading.value = false
  }
}

function closeDetail() {
  detailSeq.value += 1
  detail.value = null
  detailBusy.value = false
}

async function openDetail(item) {
  closeDetail()
  detailError.value = ''
  if (!item?.id) return
  const seq = ++detailSeq.value
  detailBusy.value = true
  detail.value = { item }
  try {
    const data = await GetSmisDetail(item.id, model.value)
    if (seq !== detailSeq.value) return
    detail.value = data
  } catch (e) {
    if (seq !== detailSeq.value) return
    detailError.value = e?.message || String(e)
  } finally {
    if (seq === detailSeq.value) detailBusy.value = false
  }
}

function fmtUpdated(s) {
  const t = String(s || '').trim()
  if (!t) return '—'
  const m = t.match(/(\d{2}-\d{2})[ T](\d{2}:\d{2})/)
  return m ? `${m[1]} ${m[2]}` : t
}

watch([minPrice, maxPrice, minQty, minRate, maxRate, minutes], () => {
  clearTimeout(reloadTimer)
  reloadTimer = window.setTimeout(() => loadList(1), 500)
})

onMounted(() => loadList(1))
onUnmounted(() => clearTimeout(reloadTimer))
defineExpose({ loadList })
</script>

<template>
  <ToolReader kind="smis" title="饰品挂刀" :rows="filteredItems" :image="row => smisCover(row.cover)" :loading="loading" :error="error"
    :empty="page > 1 && !items.length ? '没有更多条目' : '本页没有匹配的饰品'" :filtered="!!nameQ" @refresh="loadList(page)" @select="openDetail">
    <template #modes>
      <div class="choices" role="group" aria-label="饰品游戏">
        <button v-for="game in [{ id: '', label: '全部' }, { id: '730', label: 'CS2' }, { id: '570', label: 'Dota 2' }]"
          :key="game.id" :disabled="loading" :aria-pressed="appId === game.id"
          @click="appId = game.id; loadList(1)">{{ game.label }}</button>
      </div>
    </template>
    <template #filters>
    <form @submit.prevent="loadList(1)">
      <label class="tool-field">饰品<input v-model="nameQ" type="search" placeholder="筛选本页饰品名" /></label>
      <label class="tool-field">方向
        <select v-model="kind" :disabled="loading" @change="loadList(1)">
          <option value="hang">挂刀</option><option value="cash">套现</option>
        </select>
      </label>
      <label class="tool-field">计价
        <select v-model="quote" :disabled="loading" @change="loadList(1)">
          <option value="sell">按最低卖价</option><option value="buy">按最高求购价</option>
        </select>
      </label>
      <details>
        <summary>平台与价格筛选</summary>
        <div class="tool-field">平台
          <div class="tool-actions">
            <button v-for="p in SMIS_PLATS" :key="p.id" type="button" class="btn sm"
              :aria-pressed="platOn(p.id)" :title="p.title || p.label" @click="togglePlat(p.id)">
              {{ platOn(p.id) ? '✓ ' : '' }}{{ p.label }}
            </button>
          </div>
        </div>
        <div class="tool-field" title="按 Steam 市场价（人民币）筛选">{{ smisPriceFilterLabel() }}（元）
          <span class="pair">
            <input v-model.number="minPrice" type="number" min="0" aria-label="Steam 价格下限" />–
            <input v-model.number="maxPrice" type="number" min="0" aria-label="Steam 价格上限" />
          </span>
        </div>
        <label class="tool-field">日成交 ≥<input v-model.number="minQty" type="number" min="0" /></label>
        <div class="tool-field">比例
          <span class="pair">
            <input v-model.number="minRate" type="number" min="0" step="0.01" aria-label="比例下限" />–
            <input v-model.number="maxRate" type="number" min="0" step="0.01" aria-label="比例上限" />
          </span>
        </div>
        <label class="tool-field" title="只显示该时间内更新过的条目">更新 ≤（分钟）
          <input v-model.number="minutes" type="number" min="5" max="1440" />
        </label>
      </details>
      <div class="tool-actions">
        <button type="submit" class="btn primary" :disabled="loading">{{ loading ? '查询中…' : '查询' }}</button>
        <template v-if="result && (items.length || page > 1)">
          <button type="button" class="btn" :disabled="loading || page <= 1" @click="loadList(page - 1)">上一页</button>
          <button type="button" class="btn" :disabled="loading || lastPage" @click="loadList(page + 1)">下一页</button>
        </template>
      </div>
    </form>
      <small v-if="result">第 {{ page }} 页 · 本页 {{ items.length }} 条 · {{ lastPage ? '已到末页' : '可能还有' }}</small>
    </template>
    <template #default="{ row: it }">
        <h3 :title="it.hashName || it.name">{{ it.name || it.hashName }}</h3>
        <span class="tool-value">{{ smisGameName(it.appId) }} <strong>{{ smisPlatName(it.platform) }}</strong></span>
        <span class="tool-value">{{ smisSteamCol(model) }} <PriceText v-bind="smisPriceProps(it.steamPrice)" /></span>
        <span class="tool-value">{{ smisPlatCol(model) }} <PriceText v-bind="smisPriceProps(it.platPrice)" /></span>
        <span class="tool-value" :title="smisNetTip(model)">{{ smisNetCol(model) }} <PriceText v-bind="smisPriceProps(it.netPrice)" /></span>
        <span class="tool-value">{{ smisRatioCol(model) }} <strong>{{ smisRatio(it.ratio) }}</strong></span>
        <span class="tool-value">7日涨跌 <span>{{ smisWeek(it.weekChange) }}</span></span>
        <span class="tool-value">日成交量 <span>{{ it.steamQty || '—' }}</span></span>
        <span class="tool-value" :title="it.updated || ''">更新时间 <span>{{ fmtUpdated(it.updated) }}</span></span>
        <span v-if="steamOtherPrice != null" class="tool-value">{{ smisSteamOtherCol(model) }} <PriceText v-bind="smisPriceProps(steamOtherPrice)" /></span>
        <p v-if="detailError" role="alert">{{ detailError }} <button class="outlet" @click="openDetail(it)">重试</button></p>
        <p v-else-if="!quotes.length" role="status">{{ detailBusy ? '加载报价…' : '暂无平台报价' }}</p>
        <div v-for="q in quotes" :key="q.platform" class="quote">
          <div class="outlets"><strong>{{ smisPlatName(q.platform) }}</strong><button v-if="q.url" class="outlet" @click="openUrl(q.url)">打开平台 ↗</button></div>
          <div class="tool-value">最低卖价 <PriceText v-bind="smisPriceProps(q.sellPrice)" />　最高求购价 <PriceText v-bind="smisPriceProps(q.buyPrice)" /></div>
          <div class="tool-value">挂刀比例 {{ smisRatio(q.toSteamSell) }}　套现比例 {{ smisRatio(q.steamToSell) }}</div>
        </div>
        <button v-if="detail?.item?.steamUrl" class="outlet" @click="openUrl(detail.item.steamUrl)">Steam 市场 ↗</button>
    </template>
    <template #after><small>smis.club 公开列表，仅 CS2 / Dota 2。{{ smisHint(model) }}</small></template>
  </ToolReader>
</template>

<style scoped>
summary { line-height: 44px; color: var(--page-accent); cursor: pointer; }
details[open] { margin-bottom: 8px; }
.pair { display: grid; grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr); align-items: center; gap: 4px; }
.tool-value { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 4px; padding-block: 5px; border-bottom: 1px solid var(--rule); }
.quote { padding-block: 6px; }
.tool-value strong { color: var(--pine); }
</style>
