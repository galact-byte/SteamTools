<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { GetSmisDetail, GetSmisExchange } from '../../wailsjs/go/main/App'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import ToolShell from './ToolShell.vue'
import PriceText from './PriceText.vue'
import EmptyState from './EmptyState.vue'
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

function scheduleReload(ms) {
  clearTimeout(reloadTimer)
  reloadTimer = window.setTimeout(() => loadList(1), ms == null ? 400 : ms)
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

function fmtUpdated(s) {
  const t = String(s || '').trim()
  if (!t) return '—'
  const m = t.match(/(\d{2}-\d{2})[ T](\d{2}:\d{2})/)
  return m ? `${m[1]} ${m[2]}` : t
}

watch([minPrice, maxPrice, minQty, minRate, maxRate, minutes], () => {
  scheduleReload(500)
})

onMounted(() => loadList(1))
onUnmounted(() => clearTimeout(reloadTimer))
defineExpose({ loadList })
</script>

<template>
  <ToolShell
    :loading="loading"
    :error="error"
    :has-result="!!result"
    empty-icon="swap"
    empty-title="饰品挂刀"
    empty-description="读取 smis.club 公开倒余额列表，无需登录。仅 CS2 / Dota 2 饰品，比例仅供参考。"
    :hint="smisHint(model)"
  >
    <template #toolbar>
      <div class="tools">
        <div class="row segs">
          <div class="group">
            <span class="glabel">方向</span>
            <div class="tabs">
              <button type="button" class="tab" :class="{ on: kind === 'hang' }" :disabled="loading" @click="kind = 'hang'; loadList(1)">挂刀</button>
              <button type="button" class="tab" :class="{ on: kind === 'cash' }" :disabled="loading" @click="kind = 'cash'; loadList(1)">套现</button>
            </div>
          </div>
          <div class="group">
            <span class="glabel">计价</span>
            <div class="tabs">
              <button type="button" class="tab" :class="{ on: quote === 'sell' }" :disabled="loading" @click="quote = 'sell'; loadList(1)">按最低卖价</button>
              <button type="button" class="tab" :class="{ on: quote === 'buy' }" :disabled="loading" @click="quote = 'buy'; loadList(1)">按最高求购价</button>
            </div>
          </div>
          <div class="group">
            <span class="glabel">游戏</span>
            <div class="tabs">
              <button type="button" class="tab" :class="{ on: appId === '' }" :disabled="loading" @click="appId = ''; loadList(1)">全部</button>
              <button type="button" class="tab" :class="{ on: appId === '730' }" :disabled="loading" @click="appId = '730'; loadList(1)">CS2</button>
              <button type="button" class="tab" :class="{ on: appId === '570' }" :disabled="loading" @click="appId = '570'; loadList(1)">Dota 2</button>
            </div>
          </div>
        </div>
        <div class="row plats-row">
          <span class="glabel">平台</span>
          <div class="chips">
            <button
              v-for="p in SMIS_PLATS"
              :key="p.id"
              type="button"
              class="chip"
              :class="{ on: platOn(p.id) }"
              :title="p.title || p.label"
              @click="togglePlat(p.id)"
            >{{ p.label }}</button>
          </div>
        </div>
        <form class="row filters" @submit.prevent="loadList(1)">
          <label class="field-inline grow">
            <span>名称</span>
            <input v-model="nameQ" type="search" class="sm name-q" placeholder="筛选本页饰品名" />
          </label>
          <label class="field-inline" title="接口 minPrice / maxPrice，按 Steam 市场价（人民币）筛选">
            <span>{{ smisPriceFilterLabel() }}</span>
            <span class="pair">
              <input v-model.number="minPrice" class="sm" type="number" min="0" />
              <span class="dash">–</span>
              <input v-model.number="maxPrice" class="sm" type="number" min="0" />
            </span>
          </label>
          <label class="field-inline">
            <span>日成交 ≥</span>
            <input v-model.number="minQty" class="sm" type="number" min="0" />
          </label>
          <label class="field-inline">
            <span>比例</span>
            <span class="pair">
              <input v-model.number="minRate" class="sm" type="number" min="0" step="0.01" />
              <span class="dash">–</span>
              <input v-model.number="maxRate" class="sm" type="number" min="0" step="0.01" />
            </span>
          </label>
          <label class="field-inline">
            <span title="只显示该时间内更新过的条目">更新 ≤</span>
            <input v-model.number="minutes" class="sm" type="number" min="5" max="1440" />
            <span>分钟</span>
          </label>
          <button type="submit" class="btn sm primary" :disabled="loading">{{ loading ? '查询中…' : '查询' }}</button>
        </form>
      </div>
    </template>
    <div v-if="result" class="layout">
      <EmptyState v-if="!items.length" icon="swap" :title="page > 1 ? '没有更多条目' : '当前筛选没有条目'" />
      <EmptyState v-else-if="!filteredItems.length" icon="swap" title="本页没有匹配该名称的饰品" />
      <template v-else>
        <div class="table-wrap">
          <table class="data">
            <thead>
              <tr>
                <th class="col-name">饰品</th>
                <th v-if="!appId">游戏</th>
                <th>平台</th>
                <th class="num">{{ smisSteamCol(model) }}</th>
                <th class="num">{{ smisPlatCol(model) }}</th>
                <th class="num" :title="smisNetTip(model)">{{ smisNetCol(model) }}</th>
                <th class="num">{{ smisRatioCol(model) }}</th>
                <th class="num">7日涨跌</th>
                <th class="num">日成交量</th>
                <th class="num">更新时间</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="it in filteredItems" :key="it.id" title="点击查看各平台报价" @click="openDetail(it)">
                <td>
                  <div class="name">
                    <img v-if="smisCover(it.cover)" :src="smisCover(it.cover)" alt="" />
                    <span :title="it.hashName || it.name">{{ it.name || it.hashName }}</span>
                  </div>
                </td>
                <td v-if="!appId">{{ smisGameName(it.appId) }}</td>
                <td>{{ smisPlatName(it.platform) }}</td>
                <td class="num"><PriceText v-bind="smisPriceProps(it.steamPrice)" /></td>
                <td class="num"><PriceText v-bind="smisPriceProps(it.platPrice)" /></td>
                <td class="num"><PriceText v-bind="smisPriceProps(it.netPrice)" /></td>
                <td class="num ratio">{{ smisRatio(it.ratio) }}</td>
                <td class="num" :class="{ up: it.weekChange > 0, down: it.weekChange < 0 }">{{ smisWeek(it.weekChange) }}</td>
                <td class="num">{{ it.steamQty || '—' }}</td>
                <td class="muted nowrap num" :title="it.updated || ''">{{ fmtUpdated(it.updated) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
      <div v-if="items.length || page > 1" class="pager">
        <button type="button" class="btn" :disabled="loading || page <= 1" @click="loadList(page - 1)">上一页</button>
        <span class="muted">
          第 {{ page }} 页 · 本页 {{ items.length }} 条
          <template v-if="nameQ.trim()"> · 名称命中 {{ filteredItems.length }} 条</template>
          <template v-if="lastPage"> · 已到末页</template>
          <template v-else> · 可能还有</template>
        </span>
        <button type="button" class="btn" :disabled="loading || lastPage" @click="loadList(page + 1)">下一页</button>
      </div>
    </div>
    <div v-if="detail || detailBusy" class="mask" @click.self="closeDetail">
      <div class="dlg">
        <button type="button" class="dlg-close" aria-label="关闭" @click="closeDetail">×</button>
        <div v-if="detailBusy && !detail?.item?.name" class="muted">加载详情…</div>
        <template v-else-if="detail?.item">
          <div class="dlg-head">
            <img v-if="smisCover(detail.item.cover)" :src="smisCover(detail.item.cover)" alt="" />
            <div>
              <h3>{{ detail.item.name || detail.item.hashName }}</h3>
              <p class="muted">
                {{ smisSteamCol(model) }} <PriceText v-bind="smisPriceProps(detail.item.steamPrice)" />
                · {{ smisSteamOtherCol(model) }} <PriceText v-bind="smisPriceProps(steamOtherPrice)" />
                · {{ smisNetCol(model) }} <PriceText v-bind="smisPriceProps(detail.item.netPrice)" />
              </p>
            </div>
          </div>
          <table v-if="quotes.length" class="data quotes">
            <thead>
              <tr>
                <th>平台</th>
                <th class="num">最低卖价</th>
                <th class="num">最高求购价</th>
                <th class="num">挂刀比例</th>
                <th class="num">套现比例</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="q in quotes" :key="q.platform">
                <td>{{ smisPlatName(q.platform) }}</td>
                <td class="num"><PriceText v-bind="smisPriceProps(q.sellPrice)" /></td>
                <td class="num"><PriceText v-bind="smisPriceProps(q.buyPrice)" /></td>
                <td class="num">{{ smisRatio(q.toSteamSell) }}</td>
                <td class="num">{{ smisRatio(q.steamToSell) }}</td>
                <td><button v-if="q.url" type="button" class="link" @click="openUrl(q.url)">打开</button></td>
              </tr>
            </tbody>
          </table>
          <p v-else class="muted">{{ detailBusy ? '加载报价…' : '暂无平台报价' }}</p>
          <div class="dlg-actions">
            <button v-if="detail.item.steamUrl" type="button" class="btn" @click="openUrl(detail.item.steamUrl)">Steam 市场</button>
          </div>
        </template>
      </div>
    </div>
  </ToolShell>
</template>

<style scoped>
.tools { display: flex; flex-direction: column; gap: 10px; }
.row { display: flex; align-items: center; gap: 10px 16px; flex-wrap: wrap; }
.group { display: flex; align-items: center; gap: 8px; flex-shrink: 0; }
.glabel { font-size: 11px; color: var(--muted); font-weight: 600; letter-spacing: 0.04em; flex-shrink: 0; }
.tabs, .chips { display: flex; gap: 6px; flex-wrap: wrap; align-items: center; }
.plats-row { align-items: flex-start; }
.plats-row .chips { flex: 1; min-width: 0; }
.tab, .chip {
  display: inline-flex;
  align-items: center;
  height: var(--control-h-sm);
  padding: 0 var(--sp-2);
  border-radius: var(--radius-md);
  border: 1px solid var(--border);
  background: var(--surface);
  font-size: var(--fs-sm);
}
.chip { background: var(--surface-2); }
.tab.on, .chip.on { background: var(--accent); border-color: var(--accent); color: #fff; }
.tab:disabled, .chip:disabled { opacity: 0.55; }
.filters { padding-top: 2px; }
.field-inline { white-space: nowrap; flex-shrink: 0; }
.field-inline.grow { flex: 1 1 180px; min-width: 160px; }
.field-inline .name-q { flex: 1; min-width: 140px; width: auto; background: var(--surface-2); }
.pair { display: inline-flex; align-items: center; gap: 6px; }
.pair input, .field-inline input:not(.name-q) { width: 72px; background: var(--surface-2); }
.dash { color: var(--muted); }
.layout { flex: 1; min-height: 0; height: 100%; display: flex; flex-direction: column; overflow: hidden; }
.muted { font-size: 12px; color: var(--muted); }
.nowrap { white-space: nowrap; }
.table-wrap { flex: 1; min-height: 0; overflow: auto; padding: 0 12px; }
.data { width: 100%; border-collapse: collapse; font-size: 13px; }
.data th, .data td { text-align: left; padding: 8px 10px; border-bottom: 1px solid var(--border); vertical-align: middle; }
.data th {
  font-size: 12px;
  color: var(--muted);
  font-weight: 600;
  position: sticky;
  top: 0;
  background: var(--thead-bg);
  z-index: 1;
  box-shadow: 0 1px 0 var(--border);
}
.data tbody tr { cursor: pointer; }
.data tbody tr:hover { background: var(--row-hover); }
.col-name { width: 38%; }
.name { display: flex; align-items: center; gap: 10px; min-width: 0; }
.name img { width: 36px; height: 36px; object-fit: contain; background: var(--surface-2); border-radius: 4px; flex-shrink: 0; }
.name span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.num { text-align: right; white-space: nowrap; font-variant-numeric: tabular-nums; }
.ratio { font-weight: 700; }
.up { color: var(--danger); }
.down { color: var(--success); }
.pager {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 10px 16px;
  border-top: 1px solid var(--border);
  background: var(--surface);
  flex-shrink: 0;
}
.link { padding: 0; border: 0; background: none; color: var(--accent); font-size: 12px; cursor: pointer; }
.mask { position: fixed; inset: 0; z-index: 95; background: rgba(0,0,0,.35); display: flex; align-items: center; justify-content: center; padding: 24px; }
.dlg {
  position: relative;
  width: min(760px, 100%);
  max-height: 80vh;
  overflow: auto;
  background: var(--surface);
  border-radius: 12px;
  padding: 20px 20px 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  box-shadow: var(--shadow);
}
.dlg-close {
  position: absolute;
  top: 8px;
  right: 10px;
  width: 32px;
  height: 32px;
  font-size: 22px;
  line-height: 1;
  color: var(--muted);
  border-radius: 8px;
}
.dlg-close:hover { background: var(--surface-2); }
.dlg-head { display: flex; align-items: flex-start; gap: 12px; padding-right: 28px; }
.dlg-head img { width: 56px; height: 56px; object-fit: contain; background: var(--surface-2); border-radius: 8px; flex-shrink: 0; }
.dlg h3 { font-size: 16px; line-height: 1.4; }
.dlg .data tbody tr { cursor: default; }
.dlg .data tbody tr:hover { background: transparent; }
.dlg-actions { display: flex; gap: 8px; }
.data :deep(.price-text), .muted :deep(.price-text) { display: inline-flex; }
</style>
