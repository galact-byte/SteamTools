<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import {
  PeekStoreBrowseFeatured,
  GetStoreBrowseFeatured,
  SearchStoreBrowse,
  GetStoreBrowseDetails,
} from '../../wailsjs/go/main/App'
import { BrowserOpenURL, ClipboardSetText } from '../../wailsjs/runtime/runtime'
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
const TAGS = [
  { id: 19, name: '动作' }, { id: 21, name: '冒险' }, { id: 492, name: '独立' },
  { id: 122, name: '角色扮演' }, { id: 9, name: '策略' }, { id: 599, name: '模拟' },
  { id: 597, name: '休闲' }, { id: 4182, name: '单人' }, { id: 3859, name: '多人' },
]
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
const tagId = ref(0)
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
const listMode = computed(() => !!(search.value.trim() || tagId.value))
const cards = computed(() => {
  if (listMode.value) return list.value
  return featured.value?.[tab.value] || []
})
const emptyText = computed(() => (error.value ? '' : '没有找到游戏'))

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
    const data = await SearchStoreBrowse(search.value.trim(), cc.value, lang.value, start.value, tagId.value)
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

function submitSearch() {
  tagId.value = 0
  if (!search.value.trim()) {
    list.value = []
    return
  }
  runSearch(true)
}

function pickTag(id) {
  search.value = ''
  tagId.value = tagId.value === id ? 0 : id
  if (!tagId.value) {
    list.value = []
    return
  }
  runSearch(true)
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

onMounted(() => {
  loadFeatured()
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
    <div class="warn">⚠️ 实验性功能，商店接口存在限流、不稳定风险，仅供探索</div>
    <div class="toolbar">
      <select v-model="cc" class="ctl">
        <option v-for="c in CCS" :key="c" :value="c">{{ c }}</option>
      </select>
      <select v-model="lang" class="ctl">
        <option value="schinese">schinese</option>
        <option value="english">english</option>
      </select>
      <input v-model="search" class="search" placeholder="搜索游戏名称" @keydown.enter="submitSearch" />
      <button type="button" class="btn" @click="submitSearch">搜索</button>
      <button type="button" class="btn" :disabled="loading" @click="onRefresh">刷新</button>
    </div>
    <div v-if="!listMode" class="tabs">
      <button v-for="t in TABS" :key="t.id" class="tab" :class="{ on: tab === t.id }" @click="tab = t.id">{{ t.label }}</button>
    </div>
    <div class="tags">
      <button v-for="t in TAGS" :key="t.id" class="chip" :class="{ on: tagId === t.id }" @click="pickTag(t.id)">{{ t.name }}</button>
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
  margin: 0; padding: 8px 12px; font-size: 12px; color: #5b6b7c;
  background: #e8eaed; border-radius: 8px;
}
.toolbar, .tabs, .tags { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; }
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
