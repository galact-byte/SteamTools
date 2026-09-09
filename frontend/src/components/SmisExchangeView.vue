<script setup>
import { computed, onMounted, ref } from 'vue'
import { GetSmisDetail, GetSmisExchange } from '../../wailsjs/go/main/App'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import ToolShell from './ToolShell.vue'
import PriceText from './PriceText.vue'
import {
  SMIS_PLATS, defaultSmisQuery, smisCover, smisGameName, smisHint,
  smisModelOf, smisOpenUrl, smisPlatCol, smisPlatName, smisPriceProps,
  smisRatio, smisSteamCol, smisWeek,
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
const result = ref(null)
const loading = ref(false)
const error = ref('')
const listSeq = ref(0)
const detail = ref(null)
const detailBusy = ref(false)
const detailSeq = ref(0)

const model = computed(() => smisModelOf(kind.value, quote.value))
const items = computed(() => result.value?.items || [])
const page = computed(() => result.value?.page || 1)
const lastPage = computed(() => !!result.value?.lastPage)
const quotes = computed(() => detail.value?.item?.quotes || detail.value?.quotes || [])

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
    return
  }
  platforms.value = [...platforms.value, id]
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
    emit('toast', e?.message || String(e))
  } finally {
    if (seq === detailSeq.value) detailBusy.value = false
  }
}

onMounted(() => loadList(1))
</script>

<template>
  <ToolShell
    :loading="loading"
    :error="error"
    :has-result="!!result"
    empty-icon="💱"
    empty-title="饰品挂刀"
    empty-description="读取 smis.club 公开倒余额列表，无需登录。仅 CS2 / Dota 2 饰品，比例仅供参考。"
    :hint="smisHint(model)"
  >
    <template #toolbar>
      <div class="tools">
        <div class="tabs">
          <button type="button" class="tab" :class="{ on: kind === 'hang' }" :disabled="loading" @click="kind = 'hang'; loadList(1)">挂刀</button>
          <button type="button" class="tab" :class="{ on: kind === 'cash' }" :disabled="loading" @click="kind = 'cash'; loadList(1)">套现</button>
        </div>
        <div class="tabs">
          <button type="button" class="tab" :class="{ on: quote === 'sell' }" :disabled="loading" @click="quote = 'sell'; loadList(1)">挂底价</button>
          <button type="button" class="tab" :class="{ on: quote === 'buy' }" :disabled="loading" @click="quote = 'buy'; loadList(1)">丢求购</button>
        </div>
        <div class="tabs">
          <button type="button" class="tab" :class="{ on: appId === '' }" :disabled="loading" @click="appId = ''; loadList(1)">全部</button>
          <button type="button" class="tab" :class="{ on: appId === '730' }" :disabled="loading" @click="appId = '730'; loadList(1)">CS2</button>
          <button type="button" class="tab" :class="{ on: appId === '570' }" :disabled="loading" @click="appId = '570'; loadList(1)">Dota 2</button>
        </div>
        <label v-for="p in SMIS_PLATS" :key="p.id" class="check">
          <input type="checkbox" :checked="platOn(p.id)" :disabled="loading" @change="togglePlat(p.id)" />
          {{ p.label }}
        </label>
        <label class="num">价 <input v-model.number="minPrice" type="number" min="0" :disabled="loading" />–<input v-model.number="maxPrice" type="number" min="0" :disabled="loading" /></label>
        <label class="num">成交≥ <input v-model.number="minQty" type="number" min="0" :disabled="loading" /></label>
        <label class="num">比例 <input v-model.number="minRate" type="number" min="0" step="0.01" :disabled="loading" />–<input v-model.number="maxRate" type="number" min="0" step="0.01" :disabled="loading" /></label>
        <label class="num">分钟 <input v-model.number="minutes" type="number" min="5" max="1440" :disabled="loading" /></label>
        <button type="button" class="btn primary" :disabled="loading" @click="loadList(1)">查询</button>
        <button type="button" class="btn" :disabled="loading || page <= 1" @click="loadList(page - 1)">上一页</button>
        <span class="muted">第 {{ page }} 页</span>
        <button type="button" class="btn" :disabled="loading || lastPage" @click="loadList(page + 1)">下一页</button>
      </div>
    </template>
    <template v-if="result">
      <div v-if="!items.length" class="empty">当前筛选没有条目</div>
      <div v-else class="table-wrap">
        <table class="data">
          <thead>
            <tr>
              <th>饰品</th>
              <th>游戏</th>
              <th>平台</th>
              <th>比例</th>
              <th>{{ smisSteamCol(model) }}</th>
              <th>{{ smisPlatCol(model) }}</th>
              <th>7日</th>
              <th>日成交</th>
              <th>更新</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="it in items" :key="it.id" @click="openDetail(it)">
              <td class="name">
                <img v-if="smisCover(it.cover)" :src="smisCover(it.cover)" alt="" />
                <span :title="it.hashName">{{ it.name || it.hashName }}</span>
              </td>
              <td>{{ smisGameName(it.appId) }}</td>
              <td>{{ smisPlatName(it.platform) }}</td>
              <td class="ratio">{{ smisRatio(it.ratio) }}</td>
              <td><PriceText v-bind="smisPriceProps(it.steamPrice)" /></td>
              <td><PriceText v-bind="smisPriceProps(it.platPrice)" /></td>
              <td :class="{ up: it.weekChange > 0, down: it.weekChange < 0 }">{{ smisWeek(it.weekChange) }}</td>
              <td>{{ it.steamQty || '—' }}</td>
              <td class="muted">{{ it.updated || '—' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
    <div v-if="detail || detailBusy" class="mask" @click.self="closeDetail">
      <div class="dlg">
        <div v-if="detailBusy && !detail?.item?.name" class="muted">加载详情…</div>
        <template v-else-if="detail?.item">
          <h3>{{ detail.item.name || detail.item.hashName }}</h3>
          <p class="muted">
            Steam 卖一 <PriceText v-bind="smisPriceProps(detail.steamSell || detail.item.steamPrice)" />
            · 求购 <PriceText v-bind="smisPriceProps(detail.steamBuy)" />
          </p>
          <table v-if="quotes.length" class="data">
            <thead>
              <tr><th>平台</th><th>卖一</th><th>求购</th><th>挂刀卖一</th><th>套现卖一</th><th></th></tr>
            </thead>
            <tbody>
              <tr v-for="q in quotes" :key="q.platform">
                <td>{{ smisPlatName(q.platform) }}</td>
                <td><PriceText v-bind="smisPriceProps(q.sellPrice)" /></td>
                <td><PriceText v-bind="smisPriceProps(q.buyPrice)" /></td>
                <td>{{ smisRatio(q.toSteamSell) }}</td>
                <td>{{ smisRatio(q.steamToSell) }}</td>
                <td><button v-if="q.url" type="button" class="link" @click="openUrl(q.url)">打开</button></td>
              </tr>
            </tbody>
          </table>
          <p v-else class="muted">{{ detailBusy ? '加载报价…' : '暂无平台报价' }}</p>
          <button v-if="detail.item.steamUrl" type="button" class="btn" @click="openUrl(detail.item.steamUrl)">Steam 市场</button>
        </template>
      </div>
    </div>
  </ToolShell>
</template>

<style scoped>
.tools { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; padding: 0 4px; }
.tabs { display: flex; gap: 6px; }
.tab, .btn { padding: 6px 12px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 12px; }
.tab.on, .btn.primary { background: var(--accent); border-color: var(--accent); color: #fff; }
.tab:disabled, .btn:disabled { opacity: 0.55; }
.check, .num { display: flex; align-items: center; gap: 4px; font-size: 12px; color: var(--muted); white-space: nowrap; }
.num input { width: 64px; padding: 4px 6px; border: 1px solid var(--border); border-radius: 6px; }
.muted { font-size: 12px; color: var(--muted); }
.empty { padding: 40px 16px; text-align: center; color: var(--muted); }
.table-wrap { overflow: auto; padding: 8px 16px 16px; }
.data { width: 100%; border-collapse: collapse; font-size: 13px; }
.data th, .data td { text-align: left; padding: 8px 10px; border-bottom: 1px solid var(--border); vertical-align: middle; }
.data th { font-size: 12px; color: var(--muted); font-weight: 600; }
.data tbody tr { cursor: pointer; }
.data tbody tr:hover { background: var(--surface-2); }
.name { display: flex; align-items: center; gap: 8px; min-width: 180px; }
.name img { width: 36px; height: 36px; object-fit: contain; background: var(--surface-2); border-radius: 4px; }
.ratio { font-weight: 700; }
.up { color: var(--danger); }
.down { color: var(--success); }
.link { padding: 0; border: 0; background: none; color: var(--accent); font-size: 12px; cursor: pointer; }
.mask { position: fixed; inset: 0; z-index: 95; background: rgba(0,0,0,.35); display: flex; align-items: center; justify-content: center; padding: 24px; }
.dlg { width: min(720px, 100%); max-height: 80vh; overflow: auto; background: var(--surface); border-radius: 12px; padding: 16px; display: flex; flex-direction: column; gap: 10px; }
.dlg .data tbody tr { cursor: default; }
.data :deep(.price-text), .muted :deep(.price-text) { display: inline-flex; }
</style>
