<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import {
  PeekStoreBrowseFeatured,
  GetStoreBrowseFeatured,
  PeekStoreBrowseTags,
  GetStoreBrowseTags,
  SearchStoreBrowse,
  GetStoreBrowseDetails,
} from '../../wailsjs/go/main/App'
import { BrowserOpenURL, ClipboardSetText } from '../../wailsjs/runtime/runtime'
import Icon from './Icon.vue'
import { ownedGamesFromCache } from '../utils/familyLibrary.js'
import { currencyForRegion } from '../utils/regions.js'
import { fxEnabled, toCNY, formatCNY, rateMissing } from '../composables/useFx.js'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  activeId: { type: String, default: '' },
  region: { type: String, default: 'CN' },
})
const emit = defineEmits(['toast'])

const TABS = [
  { id: 'topSellers', label: '热销榜' },
  { id: 'newReleases', label: '新品上市' },
  { id: 'comingSoon', label: '即将发售' },
  { id: 'specials', label: '特惠打折' },
]
const QUICK_IDS = [19, 21, 492, 122, 9, 599, 597, 4182, 3859]
const CCS = ['CN', 'US', 'EU', 'JP', 'HK', 'RU', 'IN', 'TR', 'AR']
function initCC(r) {
  const s = String(r || 'CN').toUpperCase()
  if (s === 'DE') return 'EU'
  return CCS.includes(s) ? s : 'CN'
}

const cc = ref(initCC(props.region))
const lang = ref('schinese')
const tab = ref('topSellers')
const search = ref('')
const tagInput = ref('')
const tagCSV = ref('')
const catalog = ref([])
const featured = ref(null)
const list = ref([])
const total = ref(0)
const start = ref(0)
const loading = ref(false)
const loadingMore = ref(false)
const error = ref('')
const warning = ref('')
const detail = ref(null)
const detailBusy = ref(false)
const menu = ref(null)
const sentinel = ref(null)
const observer = new IntersectionObserver(onScrollEnd, { rootMargin: '120px' })

const steamId = computed(() => props.accounts.find(a => a.id === props.activeId)?.steamId || '')
const owned = computed(() => new Set(ownedGamesFromCache(steamId.value).map(g => Number(g.appId))))
const hasSearch = computed(() => !!search.value.trim())
const listMode = computed(() => !!(hasSearch.value || tagCSV.value))
const quickTags = computed(() => {
  const byId = new Map(catalog.value.map(t => [t.id, t]))
  return QUICK_IDS.map(id => byId.get(id)).filter(t => t && t.name)
})
const cards = computed(() => {
  if (listMode.value) return list.value
  return featured.value?.[tab.value] || []
})
const emptyText = computed(() => {
  if (error.value) return ''
  if (tagCSV.value) return '没有匹配标签的游戏'
  return '没有找到游戏'
})

function splitTags(s) {
  return String(s || '').split(',').map(t => t.trim()).filter(Boolean)
}

function sameName(a, b) {
  return String(a || '').trim().toLowerCase() === String(b || '').trim().toLowerCase()
}

function findTag(token) {
  const t = String(token || '').trim()
  return catalog.value.find(x => sameName(x.name, t) || sameName(x.nameEn, t))
}

function inputHasTag(t) {
  return splitTags(tagInput.value).some(x => sameName(x, t.name) || sameName(x, t.nameEn))
}

function cap(item) {
  return item.capsule || `https://cdn.akamai.steamstatic.com/steam/apps/${item.appId}/header.jpg`
}

function curOf(item) {
  return String(item?.currency || currencyForRegion(cc.value) || '').toUpperCase()
}

function freeOf(item) {
  if (item?.isFree) return true
  const p = String(item?.price || '')
  return p === '免费' || /free/i.test(p)
}

function parseDisplayCents(text, currency) {
  const m = String(text || '').replace(/,/g, '').match(/(\d+(?:\.\d+)?)/)
  if (!m) return 0
  const n = Number(m[1])
  if (!n) return 0
  const zero = /^(JPY|KRW|VND|CLP|ISK)$/.test(String(currency || '').toUpperCase())
  return zero ? Math.round(n) : Math.round(n * 100)
}

function centsOf(item, initial) {
  const n = Number(initial ? item?.initialCents : item?.priceCents) || 0
  if (n > 0) return n
  return parseDisplayCents(initial ? item?.initialPrice : item?.price, curOf(item))
}

function priceNow(item) {
  if (freeOf(item)) return '免费'
  if (item?.price) return item.price
  return '暂无价格'
}

function priceOrig(item) {
  if (freeOf(item) || !(item?.discountPercent > 0)) return ''
  return item.initialPrice || ''
}

function cnyOf(cents, currency) {
  if (!fxEnabled.value || !(cents > 0)) return ''
  const cur = String(currency || '').toUpperCase()
  if (!cur || cur === 'CNY' || cur === 'RMB' || rateMissing(cur)) return ''
  const n = toCNY(cents, cur)
  return n > 0 ? formatCNY(n) : ''
}

function priceCny(item) {
  if (freeOf(item) || priceNow(item) === '暂无价格') return ''
  return cnyOf(centsOf(item, false), curOf(item))
}

function origCny(item) {
  if (!priceCny(item) || !priceOrig(item)) return ''
  return cnyOf(centsOf(item, true), curOf(item))
}

async function loadFeatured() {
  loading.value = true
  error.value = ''
  warning.value = ''
  try {
    const peek = await PeekStoreBrowseFeatured(cc.value, lang.value)
    if ((peek.topSellers || []).length || (peek.specials || []).length) featured.value = peek
    const data = await GetStoreBrowseFeatured(cc.value, lang.value)
    featured.value = data
    warning.value = data.warning || ''
    if (data.cacheExpired && data.fromCache) warning.value = data.warning || '网络不可用，已显示过期缓存'
  } catch (e) {
    if (!featured.value) error.value = e?.message || String(e)
  } finally {
    loading.value = false
  }
}

async function runSearch(reset) {
  if (reset) {
    start.value = 0
    list.value = []
  }
  const busy = reset ? loading : loadingMore
  busy.value = true
  error.value = ''
  try {
    const data = await SearchStoreBrowse(search.value.trim(), cc.value, lang.value, start.value, tagCSV.value)
    warning.value = data.warning || ''
    list.value = reset ? (data.items || []) : [...list.value, ...(data.items || [])]
    total.value = data.total || list.value.length
    start.value = list.value.length
  } catch (e) {
    if (!list.value.length) error.value = e?.message || String(e)
  } finally {
    busy.value = false
  }
}

async function loadTags() {
  try {
    const peek = await PeekStoreBrowseTags()
    if (peek.tags?.length) catalog.value = peek.tags
    const data = await GetStoreBrowseTags()
    if (data.tags?.length) catalog.value = data.tags
  } catch { /* 拿不到则隐藏快速标签 */ }
}

function resolveTokens(tokens) {
  const ids = []
  const unknown = []
  const seen = new Set()
  for (const tok of tokens) {
    const hit = findTag(tok)
    if (!hit) { unknown.push(tok); continue }
    if (seen.has(hit.id)) continue
    seen.add(hit.id)
    ids.push(hit.id)
  }
  return { ids, unknown }
}

function bindTagCSV(tokens) {
  if (!tokens.length) { tagCSV.value = ''; return true }
  if (!catalog.value.length) { emit('toast', '标签列表不可用'); return false }
  const r = resolveTokens(tokens)
  if (r.unknown.length) { emit('toast', `未识别标签：${r.unknown.join(',')}`); return false }
  tagCSV.value = r.ids.join(',')
  return true
}

function applyFilter() {
  if (!bindTagCSV(splitTags(tagInput.value))) return
  if (!search.value.trim() && !tagCSV.value) {
    list.value = []
    total.value = 0
    return
  }
  runSearch(true)
}

function toggleQuick(t) {
  const tokens = splitTags(tagInput.value)
  const idx = tokens.findIndex(x => sameName(x, t.name) || sameName(x, t.nameEn))
  if (idx >= 0) tokens.splice(idx, 1)
  else tokens.push(t.name)
  tagInput.value = tokens.join(',')
  applyFilter()
}

function pickTab(id) {
  tab.value = id
  tagInput.value = ''
  tagCSV.value = ''
}

function onRefresh() {
  if (listMode.value) runSearch(true)
  else loadFeatured()
}

async function openDetail(item) {
  menu.value = null
  detailBusy.value = true
  detail.value = { name: item.name, appId: item.appId }
  try {
    detail.value = await GetStoreBrowseDetails(item.appId, cc.value, lang.value)
  } catch (e) {
    emit('toast', e?.message || String(e))
    detail.value = null
  } finally {
    detailBusy.value = false
  }
}

function openStore(id) {
  if (id) BrowserOpenURL(`https://store.steampowered.com/app/${id}`)
}

async function copyId(id) {
  menu.value = null
  try {
    await ClipboardSetText(String(id))
    emit('toast', `已复制 AppID ${id}`)
  } catch {
    emit('toast', '复制失败')
  }
}

function onCtx(e, item) {
  e.preventDefault()
  menu.value = { x: e.clientX, y: e.clientY, item }
}

function onScrollEnd(entries) {
  if (!listMode.value || loading.value || loadingMore.value) return
  if (!entries[0]?.isIntersecting) return
  if (total.value && list.value.length >= total.value) return
  runSearch(false)
}

watch([cc, lang], () => {
  featured.value = null
  if (listMode.value) runSearch(true)
  else loadFeatured()
})

watch(search, (v, prev) => {
  if (String(v || '').trim() || !String(prev || '').trim()) return
  applyFilter()
})

onMounted(() => {
  loadFeatured()
  loadTags()
  if (sentinel.value) observer.observe(sentinel.value)
})
onUnmounted(() => observer.disconnect())
watch(sentinel, (el, prev) => {
  if (prev) observer.unobserve(prev)
  if (el) observer.observe(el)
})
</script>

<template>
  <div class="browse" @click="menu = null">
    <div class="warn"><Icon name="alert" :size="14" class="warn-ico" /><span>实验性功能，商店接口存在限流、不稳定风险，仅供探索</span></div>
    <div class="toolbar">
      <select v-model="cc" class="ctl">
        <option v-for="c in CCS" :key="c" :value="c">{{ c }}</option>
      </select>
      <select v-model="lang" class="ctl">
        <option value="schinese">schinese</option>
        <option value="english">english</option>
      </select>
      <input v-model="search" class="search" placeholder="搜索游戏名称" @keydown.enter="applyFilter" />
      <button type="button" class="btn" @click="applyFilter">搜索</button>
      <button type="button" class="btn" :disabled="loading" @click="onRefresh">刷新</button>
    </div>
    <div v-if="!listMode" class="tabs">
      <button v-for="t in TABS" :key="t.id" class="tab" :class="{ on: tab === t.id }" @click="pickTab(t.id)">{{ t.label }}</button>
    </div>
    <div v-if="!hasSearch" class="tags">
      <button
        v-for="t in quickTags"
        :key="t.id"
        class="chip"
        :class="{ on: inputHasTag(t) }"
        @click="toggleQuick(t)"
      >{{ t.name }}</button>
      <input
        v-model="tagInput"
        class="search"
        placeholder="输入Steam标签筛选（如：开放世界,魂类）"
        @keydown.enter="applyFilter"
      />
    </div>
    <p v-if="warning" class="hint">{{ warning }}</p>
    <div v-if="loading && !cards.length" class="grid">
      <div v-for="i in 8" :key="i" class="card sk skeleton" />
    </div>
    <div v-else-if="error && !cards.length" class="empty">
      <p>{{ error }}</p>
      <button type="button" class="btn" @click="onRefresh">重试</button>
    </div>
    <div v-else-if="!cards.length" class="empty"><p>{{ emptyText }}</p></div>
    <div v-else class="grid">
      <article
        v-for="g in cards"
        :key="g.appId"
        class="card"
        @click="openDetail(g)"
        @contextmenu="onCtx($event, g)"
      >
        <span v-if="owned.has(g.appId)" class="own">已拥有</span>
        <img :src="cap(g)" :alt="g.name" loading="lazy" />
        <div class="name">{{ g.name }}</div>
        <div class="price">
          <span v-if="g.discountPercent" class="off">-{{ g.discountPercent }}%</span>
          <span class="now">{{ priceNow(g) }}</span>
          <span v-if="priceOrig(g)" class="was">（原价{{ priceOrig(g) }}）</span>
          <span v-if="priceCny(g)" class="cny">≈ {{ priceCny(g) }}<template v-if="origCny(g)">（原价{{ origCny(g) }}）</template></span>
        </div>
      </article>
    </div>
    <div ref="sentinel" class="sent" />
    <p v-if="loadingMore" class="hint">加载更多…</p>

    <div v-if="menu" class="menu" :style="{ left: menu.x + 'px', top: menu.y + 'px' }" @click.stop>
      <button type="button" @click="copyId(menu.item.appId)">复制 AppID</button>
      <button type="button" @click="openStore(menu.item.appId); menu = null">外部浏览器打开商店</button>
    </div>

    <div v-if="detail || detailBusy" class="mask" @click.self="detail = null">
      <div class="dlg">
        <div v-if="detailBusy && !detail?.summary" class="hint">加载中…</div>
        <template v-else-if="detail">
          <img v-if="detail.headerImage" class="hero" :src="detail.headerImage" alt="" />
          <h3>{{ detail.name }}</h3>
          <p class="sum">{{ detail.summary || '暂无简介' }}</p>
          <p v-if="detail.price" class="hint">
            {{ priceNow(detail) }}
            <span v-if="priceCny(detail)"> ≈ {{ priceCny(detail) }}</span>
          </p>
          <p v-if="detail.dlc?.length" class="hint">DLC {{ detail.dlc.length }} 项</p>
          <div v-if="detail.screenshots?.length" class="shots">
            <img v-for="s in detail.screenshots" :key="s" :src="s" alt="" />
          </div>
          <button type="button" class="btn" @click="openStore(detail.appId)">外部浏览器打开</button>
        </template>
      </div>
    </div>
  </div>
</template>

<style scoped>
.browse { display: flex; flex-direction: column; min-height: 0; gap: 10px; padding: 0 4px 16px; }
.warn {
  display: flex; align-items: center; gap: 7px;
  margin: 0; padding: 8px 12px; font-size: 12px; color: #5b6b7c;
  background: #e8eaed; border-radius: 8px;
}
.warn .warn-ico { flex: 0 0 auto; color: var(--warn); }
.toolbar, .tabs, .tags { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; }
.tags .search { flex: 1; min-width: 220px; }
.ctl, .search, .btn {
  padding: 7px 10px; border: 1px solid var(--border); border-radius: 8px;
  background: var(--surface); font-size: 12px;
}
.search { flex: 1; min-width: 160px; }
.tab, .chip {
  padding: 6px 12px; border-radius: 999px; border: 1px solid var(--border);
  background: var(--surface); font-size: 12px; color: var(--muted);
}
.tab.on, .chip.on { border-color: var(--accent); color: var(--accent); background: var(--accent-soft); }
.hint { margin: 0; font-size: 12px; color: var(--muted); }
.grid {
  display: grid; gap: 12px;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
}
.card {
  position: relative; border: 1px solid var(--border); border-radius: 10px;
  background: var(--surface); overflow: hidden; cursor: pointer;
  transition: transform 0.15s ease, box-shadow 0.15s ease;
}
.card:hover { transform: translateY(-2px); box-shadow: var(--shadow); }
.card img { width: 100%; aspect-ratio: 460 / 215; object-fit: cover; display: block; background: var(--surface-2); }
.card.sk { min-height: 180px; }
.name { padding: 8px 10px 0; font-size: 13px; font-weight: 600; min-height: 40px; }
.price { padding: 6px 10px 10px; display: flex; gap: 6px; align-items: baseline; font-size: 12px; flex-wrap: wrap; }
.off { color: #fff; background: #4c6b22; border-radius: 4px; padding: 1px 5px; font-weight: 700; }
.now { font-weight: 600; }
.was, .cny { color: var(--muted); }
.own {
  position: absolute; top: 8px; left: 8px; z-index: 1;
  font-size: 11px; color: #fff; background: rgba(180, 40, 40, 0.78);
  padding: 2px 6px; border-radius: 4px;
}
.empty { padding: 40px 16px; text-align: center; color: var(--muted); }
.sent { height: 1px; }
.menu {
  position: fixed; z-index: 90; min-width: 180px; padding: 6px;
  background: var(--surface); border: 1px solid var(--border); border-radius: 8px;
  box-shadow: var(--shadow); display: flex; flex-direction: column;
}
.menu button { text-align: left; padding: 8px 10px; font-size: 12px; border-radius: 6px; }
.menu button:hover { background: var(--surface-2); }
.mask {
  position: fixed; inset: 0; z-index: 95; background: rgba(0,0,0,.35);
  display: flex; align-items: center; justify-content: center; padding: 24px;
}
.dlg {
  width: min(640px, 100%); max-height: 80vh; overflow: auto;
  background: var(--surface); border-radius: 12px; padding: 16px;
  display: flex; flex-direction: column; gap: 10px;
}
.hero { width: 100%; border-radius: 8px; }
.sum { font-size: 13px; line-height: 1.55; margin: 0; }
.shots { display: grid; grid-template-columns: 1fr 1fr; gap: 6px; }
.shots img { width: 100%; border-radius: 6px; }
</style>
