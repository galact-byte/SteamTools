<script setup>
import { computed, onMounted, ref } from 'vue'
import { GetSteamPyDetail, GetSteamPyList, GetSteamPyStatus, MatchSteamPyByApp } from '../../wailsjs/go/main/App'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import MiniToolFrame from './MiniToolFrame.vue'
import MarketDetail from './MarketDetail.vue'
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
const booting = ref(true)
const hasToken = ref(false)
const error = ref('')
const detail = ref(null)
const detailBusy = ref(false)
const listSeq = ref(0)
const detailSeq = ref(0)

const items = computed(() => result.value?.items || [])
const page = computed(() => result.value?.page || 1)
const totalPages = computed(() => result.value?.totalPages || 1)

function openUrl(url) {
  pyOpenUrl(url, BrowserOpenURL)
}
function closeDetail() {
  detailSeq.value += 1
  detail.value = null
  detailBusy.value = false
}

async function refreshToken() {
  try {
    const s = await GetSteamPyStatus()
    hasToken.value = !!s?.hasToken
  } catch {
    hasToken.value = false
  }
  return hasToken.value
}

async function fetchPyList(p, q) {
  if (pyLooksLikeGameId(q)) {
    try {
      const d = await GetSteamPyDetail(q)
      if (d?.game) {
        return { items: [d.game], page: 1, totalPages: 1, warning: d.warning }
      }
    } catch { /* not a known SteamPy id */ }
    return { items: [], page: 1, totalPages: 1 }
  }
  if (pyLooksLikeAppId(q)) {
    const appId = Number(q)
    const cachedName = gameNameOf(appId)
    if (cachedName) {
      try {
        const r = await MatchSteamPyByApp(appId, cachedName)
        if (r?.found && r.game) {
          return { items: [r.game], page: 1, totalPages: 1, warning: r.warning }
        }
      } catch { /* fall back to shelf scan */ }
    }
    const data = await GetSteamPyList(p, '')
    return { ...data, items: (data.items || []).filter(it => pyMatchesQuery(it, q)) }
  }
  return GetSteamPyList(p, q)
}

async function loadList(nextPage) {
  if (!hasToken.value) {
    await refreshToken()
    if (!hasToken.value) return
  }
  const q = query.value.trim()
  const p = Math.max(1, Number(nextPage) || 1)
  const seq = ++listSeq.value
  closeDetail()
  loading.value = true
  error.value = ''
  try {
    const data = await fetchPyList(p, q)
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

async function openDetail(item) {
  const id = item?.gameId
  if (!id) return
  const seq = ++detailSeq.value
  detailBusy.value = true
  detail.value = { game: item }
  try {
    const data = await GetSteamPyDetail(id)
    if (seq !== detailSeq.value) return
    detail.value = data
    if (data?.warning) emit('toast', data.warning)
  } catch (e) {
    if (seq !== detailSeq.value) return
    emit('toast', e?.message || String(e))
  } finally {
    if (seq === detailSeq.value) detailBusy.value = false
  }
}

onMounted(async () => {
  try {
    await refreshToken()
    if (hasToken.value) await loadList(1)
  } finally {
    booting.value = false
  }
})
defineExpose({ loadList })
</script>

<template>
  <MiniToolFrame :loading="loading || booting" :error="error">
    <form @submit.prevent="loadList(1)">
      <label class="tool-field">条目<input v-model="query" type="search" placeholder="游戏名 / 游戏编号" /></label>
      <div class="tool-actions search-actions">
        <button type="submit" class="btn primary" :disabled="loading || booting">搜索</button>
        <button type="button" class="btn" :disabled="loading || booting" @click="query = ''; loadList(1)">最新货架</button>
      </div>
    </form>
    <p class="tool-note">国区 CDK 非正式接口，不提供下单与取码。折扣按 CDK 价相对 Steam 原价计算。</p>
    <p v-if="loading || booting" role="status">正在读取货架…</p>
    <p v-else-if="!hasToken" role="status">请先在「设置 → SteamPy」填写 token，再搜索或查看最新货架。</p>
    <template v-if="result">
      <p v-if="result.warning" class="tool-note">{{ result.warning }}</p>
      <div class="tool-actions paging">
        <button type="button" class="btn" :disabled="loading || page <= 1" @click="loadList(page - 1)">上一页</button>
        <span>{{ page }} / {{ totalPages }}</span>
        <button type="button" class="btn" :disabled="loading || page >= totalPages" @click="loadList(page + 1)">下一页</button>
      </div>
      <p v-if="!items.length" role="status">暂无条目</p>
      <button v-for="it in items" :key="it.gameId" type="button" class="tool-item" aria-haspopup="dialog" @click="openDetail(it)">
        <strong class="game-print">
          <img v-if="pyCover(it.cover)" :src="pyCover(it.cover)" alt="" loading="lazy" @error="$event.target.hidden = true" />
          {{ it.name || it.gameId }}
        </strong>
        <span v-if="it.oriPrice" class="tool-value">Steam 原价 <PriceText v-bind="pyPriceProps(it.oriPrice)" /></span>
        <span class="tool-value"><span>CDK 参考 <b v-if="pyOff(it)">-{{ pyOff(it) }}%</b></span><PriceText v-bind="pyPriceProps(it.keyPrice)" /></span>
        <span class="tool-link">查看挂单 ›</span>
      </button>
    </template>
    <MarketDetail v-if="detail || detailBusy" @close="closeDetail">
        <div v-if="detailBusy && !detail?.game?.name" class="muted">加载详情…</div>
        <template v-else-if="detail?.game">
          <h3>{{ detail.game.name }}</h3>
          <p class="muted">
            CDK <PriceText v-bind="pyPriceProps(detail.game.keyPrice)" />
            <template v-if="detail.game.oriPrice"> · 原价 <PriceText v-bind="pyPriceProps(detail.game.oriPrice)" /></template>
            <template v-if="pyOff(detail.game)"> · -{{ pyOff(detail.game) }}%</template>
          </p>
          <table v-if="detail.sales?.length" class="sales">
            <thead><tr><th>价格</th><th>库存</th><th>已售</th><th>卖家</th></tr></thead>
            <tbody>
              <tr v-for="s in detail.sales" :key="s.saleId">
                <td><PriceText v-bind="pyPriceProps(s.keyPrice)" /></td>
                <td>{{ s.stock }}</td>
                <td>{{ s.sold }}</td>
                <td>{{ s.steamName || '—' }}</td>
              </tr>
            </tbody>
          </table>
          <p v-else class="muted">{{ detailBusy ? '加载挂单…' : '暂无挂单' }}</p>
          <div class="tool-actions">
            <button v-if="detail.game.steamUrl" type="button" class="btn" @click="openUrl(detail.game.steamUrl)">Steam 商店</button>
            <button v-if="pyDetailUrl(detail.game.gameId)" type="button" class="btn" @click="openUrl(pyDetailUrl(detail.game.gameId))">SteamPy 页面</button>
          </div>
        </template>
    </MarketDetail>
  </MiniToolFrame>
</template>

<style scoped>
.search-actions, .tool-link { margin-top: 8px; }
.paging { justify-content: space-between; }
.game-print, .tool-link { display: block; }
.game-print:has(img:not([hidden])) {
  width: min(86%, 360px);
  margin: 4px auto 12px;
  padding: 6px;
  text-align: center;
  background: var(--paper);
  border: 1px solid var(--line);
  box-shadow: 0 2px 4px var(--line);
  transform: rotate(-1.5deg);
}
.game-print img:not([hidden]) { display: block; width: 100%; aspect-ratio: 2.7; object-fit: cover; margin-bottom: 4px; }
.tool-value b { color: var(--pine); }
.muted { margin-block: 8px; }
</style>
