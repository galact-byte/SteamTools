<script setup>
import { computed, onMounted, ref } from 'vue'
import { GetSteamPyDetail, GetSteamPyList, GetSteamPyStatus, MatchSteamPyByApp } from '../../wailsjs/go/main/App'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import ToolShell from './ToolShell.vue'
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
const emptyTitle = computed(() => hasToken.value ? 'SteamPy 国区 CDK' : '尚未填写 SteamPy token')
const emptyDescription = computed(() => hasToken.value
  ? '在账号管理填写 SteamPy token 后，可浏览货架、按名称或游戏编号搜索，查看最低 CDK 价与挂单。'
  : '请先在账号管理填写 SteamPy token')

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
  <ToolShell
    :loading="loading || booting"
    :error="error"
    :has-result="!!result"
    empty-icon="key"
    :empty-title="emptyTitle"
    :empty-description="emptyDescription"
    hint="非正式接口，不提供下单与取码。折扣按 CDK 价相对 Steam 原价计算。"
  >
    <template #toolbar>
      <div class="tools">
        <form class="row" @submit.prevent="loadList(1)">
          <input v-model="query" class="inp" type="search" placeholder="游戏名 / 游戏编号，留空为最新货架" />
          <button type="submit" class="btn primary" :disabled="loading">搜索</button>
        </form>
        <button type="button" class="btn" :disabled="loading" @click="query = ''; loadList(1)">最新</button>
        <button type="button" class="btn" :disabled="loading || page <= 1" @click="loadList(page - 1)">上一页</button>
        <span class="muted">{{ page }} / {{ totalPages }}</span>
        <button type="button" class="btn" :disabled="loading || page >= totalPages" @click="loadList(page + 1)">下一页</button>
      </div>
    </template>
    <template v-if="result">
      <p v-if="result.warning" class="hint">{{ result.warning }}</p>
      <div v-if="!items.length" class="empty">暂无条目</div>
      <div v-else class="grid">
        <article v-for="it in items" :key="it.gameId" class="card" @click="openDetail(it)">
          <img v-if="pyCover(it.cover)" :src="pyCover(it.cover)" :alt="it.name" loading="lazy" />
          <div class="body">
            <div class="name">{{ it.name }}</div>
            <div class="meta">
              <span v-if="it.keyPrice"><PriceText v-bind="pyPriceProps(it.keyPrice)" /></span>
              <span v-if="pyOff(it)" class="sale">-{{ pyOff(it) }}%</span>
              <span v-if="it.oriPrice" class="orig">原价 <PriceText v-bind="pyPriceProps(it.oriPrice)" /></span>
            </div>
          </div>
        </article>
      </div>
    </template>
    <div v-if="detail || detailBusy" class="mask" @click.self="closeDetail">
      <div class="dlg">
        <button type="button" class="dlg-close" aria-label="关闭" @click="closeDetail">×</button>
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
          <div class="row">
            <button v-if="detail.game.steamUrl" type="button" class="btn" @click="openUrl(detail.game.steamUrl)">Steam 商店</button>
            <button v-if="pyDetailUrl(detail.game.gameId)" type="button" class="btn" @click="openUrl(pyDetailUrl(detail.game.gameId))">SteamPy 页面</button>
          </div>
        </template>
      </div>
    </div>
  </ToolShell>
</template>

<style scoped>
.tools { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; padding: 0 4px; }
.row { display: flex; gap: 8px; flex-wrap: wrap; align-items: center; }
.inp { min-width: 200px; padding: 6px 10px; border: 1px solid var(--border); border-radius: 8px; font-size: 12px; }
.btn { padding: 8px 14px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 12px; }
.btn.primary { background: var(--accent); border-color: var(--accent); color: #fff; }
.btn:disabled { opacity: 0.55; }
.muted { font-size: 12px; color: var(--muted); }
.muted :deep(.price-text), .meta :deep(.price-text), .orig :deep(.price-text) { display: inline-flex; }
.hint { margin: 0 16px; font-size: 12px; color: var(--muted); }
.empty { padding: 40px 16px; text-align: center; color: var(--muted); }
.grid { display: grid; gap: 12px; padding: 12px 16px 16px; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); }
.card { border: 1px solid var(--border); border-radius: 10px; background: var(--surface); overflow: hidden; cursor: pointer; }
.card:hover { box-shadow: var(--shadow); }
.card img { width: 100%; aspect-ratio: 460 / 215; object-fit: cover; display: block; background: var(--surface-2); }
.body { padding: 10px 12px 12px; display: flex; flex-direction: column; gap: 6px; }
.name { font-size: 14px; font-weight: 600; }
.meta { font-size: 12px; color: var(--muted); display: flex; gap: 8px; flex-wrap: wrap; align-items: baseline; }
.sale { color: var(--success); font-weight: 700; }
.orig { color: var(--muted); }
.mask { position: fixed; inset: 0; z-index: 95; background: rgba(0,0,0,.35); display: flex; align-items: center; justify-content: center; padding: 24px; }
.dlg { position: relative; width: min(640px, 100%); max-height: 80vh; overflow: auto; background: var(--surface); border-radius: 12px; padding: 16px; display: flex; flex-direction: column; gap: 10px; }
.dlg h3 { padding-right: 32px; }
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
.sales { width: 100%; border-collapse: collapse; font-size: 13px; }
.sales th, .sales td { text-align: left; padding: 6px 8px; border-bottom: 1px solid var(--border); }
</style>
