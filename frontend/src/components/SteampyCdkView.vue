<script setup>
import { computed, onMounted, ref } from 'vue'
import { GetSteamPyDetail, GetSteamPyList, GetSteamPyStatus, MatchSteamPyByApp } from '../../wailsjs/go/main/App'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import ToolReader from './ToolReader.vue'
import PriceText from './PriceText.vue'
import { gameNameOf } from '../utils/gameNameIndex.js'
import {
  pyCover, pyDetailUrl, pyLooksLikeAppId, pyLooksLikeGameId, pyMatchesQuery,
  pyOff, pyOpenUrl, pyPriceProps,
} from '../utils/steampy.js'

const emit = defineEmits(['toast'])
const query = ref('')
const result = ref(null)
const loading = ref(false)
const hasToken = ref(false)
const error = ref('')
const detail = ref(null)
const detailBusy = ref(false)
const detailError = ref('')
let listSeq = 0, detailSeq = 0
const items = computed(() => result.value?.items || [])
const page = computed(() => result.value?.page || 1)
const totalPages = computed(() => result.value?.totalPages || 1)
function openUrl(url) {
  pyOpenUrl(url, BrowserOpenURL)
}
async function fetchPyList(p, q) {
  if (pyLooksLikeGameId(q)) {
    const d = await GetSteamPyDetail(q)
    return { items: d?.game ? [d.game] : [], page: 1, totalPages: 1, warning: d?.warning, detail: d }
  }
  if (pyLooksLikeAppId(q)) {
    const appId = Number(q)
    const cachedName = gameNameOf(appId)
    if (cachedName) {
      try {
        const r = await MatchSteamPyByApp(appId, cachedName)
        if (r?.found && r.game) return { items: [r.game], page: 1, totalPages: 1, warning: r.warning }
      } catch { /* 名称匹配不可用时仍可筛选货架 */ }
    }
    const data = await GetSteamPyList(p, '')
    return { ...data, items: (data.items || []).filter(it => pyMatchesQuery(it, q)) }
  }
  return GetSteamPyList(p, q)
}
async function loadList(nextPage) {
  const seq = ++listSeq
  loading.value = true
  error.value = ''
  try {
    const status = await GetSteamPyStatus()
    if (seq !== listSeq) return
    hasToken.value = !!status?.hasToken
    if (!hasToken.value) {
      result.value = null
      return
    }
    const data = await fetchPyList(Math.max(1, Number(nextPage) || 1), query.value.trim())
    if (seq === listSeq) result.value = data
  } catch (e) {
    if (seq === listSeq) error.value = e?.message || String(e)
  } finally {
    if (seq === listSeq) loading.value = false
  }
}
async function openDetail(item) {
  const seq = ++detailSeq
  detail.value = result.value?.detail || null
  detailError.value = ''
  detailBusy.value = !!item?.gameId && !detail.value
  if (!detailBusy.value) return
  try {
    const data = await GetSteamPyDetail(item.gameId)
    if (seq !== detailSeq) return
    detail.value = data
    if (data?.warning) emit('toast', data.warning)
  } catch (e) {
    if (seq === detailSeq) detailError.value = e?.message || String(e)
  } finally {
    if (seq === detailSeq) detailBusy.value = false
  }
}
onMounted(() => loadList(1))
defineExpose({ loadList })
</script>

<template>
  <ToolReader kind="steampy" title="SteamPy CDK" :rows="items" :image="row => pyCover(row.cover)" :loading="loading"
    :error="error" :warning="result?.warning" :filtered="!!query" @select="openDetail" @refresh="loadList(page)"
    :empty="hasToken ? '暂无条目' : '请先在「设置 → SteamPy」填写 token，再搜索或查看最新货架。'">
    <template #filters>
      <form @submit.prevent="loadList(1)">
        <input v-model="query" type="search" aria-label="搜索 CDK" placeholder="游戏名 / 游戏编号" />
        <div class="tool-actions">
          <button type="submit" class="btn primary" :disabled="loading">搜索</button>
          <button type="button" class="btn" :disabled="loading" @click="query = ''; loadList(1)">最新货架</button>
        </div>
      </form>
    </template>
    <template #default="{ row }">
      <h3>{{ row.name || row.gameId }}</h3>
      <p class="price-summary">CDK <PriceText v-bind="pyPriceProps(row.keyPrice)" />
        <template v-if="row.oriPrice">　Steam 原价 <del><PriceText v-bind="pyPriceProps(row.oriPrice)" /></del></template>
        <b v-if="pyOff(row)">　省 {{ pyOff(row) }}%</b>
      </p>
      <table v-if="detail?.sales?.length" class="offers" aria-label="卖家挂单">
        <thead><tr><th>卖家</th><th>库存</th><th>已售</th><th>报价</th></tr></thead>
        <tbody><tr v-for="s in detail.sales" :key="s.saleId">
          <td>{{ s.steamName || '—' }}</td><td>{{ s.stock }}</td><td>{{ s.sold }}</td><td><PriceText v-bind="pyPriceProps(s.keyPrice)" /></td>
        </tr></tbody>
      </table>
      <p v-else-if="detailError" role="alert">{{ detailError }} <button class="outlet" @click="openDetail(row)">重试</button></p>
      <p v-else role="status">{{ detailBusy ? '加载挂单…' : '暂无挂单' }}</p>
      <div class="outlets">
        <button v-if="detail?.game?.steamUrl || row.steamUrl" class="outlet" @click="openUrl(detail?.game?.steamUrl || row.steamUrl)">Steam 商店 ↗</button>
        <button v-if="pyDetailUrl(row.gameId)" class="outlet" @click="openUrl(pyDetailUrl(row.gameId))">SteamPy 页面 ↗</button>
      </div>
    </template>
    <template #after>
      <div v-if="result" class="tool-actions paging">
        <button class="btn sm" :disabled="loading || page <= 1" @click="loadList(page - 1)">上一页</button>
        <span>{{ page }} / {{ totalPages }}</span>
        <button class="btn sm" :disabled="loading || page >= totalPages" @click="loadList(page + 1)">下一页</button>
      </div>
      <small>国区 CDK 非正式接口，不提供下单与取码。折扣按 Steam 原价计算。</small>
    </template>
  </ToolReader>
</template>
