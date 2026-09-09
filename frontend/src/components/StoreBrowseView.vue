<script setup>
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import {
  PeekStoreBrowseTags,
  GetStoreBrowseTags,
  SearchStoreBrowse,
  GetStoreBrowseDetails,
} from '../../wailsjs/go/main/App'
import { BrowserOpenURL, ClipboardSetText } from '../../wailsjs/runtime/runtime'
import Icon from './Icon.vue'
import { ownedGamesFromCache } from '../utils/familyLibrary.js'
import { currencyForRegion } from '../utils/regions.js'
import { fxEnabled, fxUnify } from '../composables/useFx.js'
import { useAppConfirm } from '../composables/useAppConfirm.js'
import { egg, setAdultAck, setLabNav } from '../utils/egg.js'
import PriceText from './PriceText.vue'
import {
  BROWSE_TYPES,
  defaultTypeState,
  category1Of,
  priceCapOf,
  priceStepOf,
  sliderMaxOf,
  isAnyPrice,
  formatNativePrice,
  formatCapCNY,
  parseDisplayCents,
  parseGameNumber,
  cardFromBrowseDetails,
  passesPriceCap,
  TAB_FILTER,
} from '../utils/storeBrowseFilter.js'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  activeId: { type: String, default: '' },
  region: { type: String, default: 'CN' },
  mode: { type: String, default: 'store' },
})
const emit = defineEmits(['toast', 'leave'])
const confirm = useAppConfirm()
const adultMode = computed(() => props.mode === 'adultonly')
const ready = ref(props.mode !== 'adultonly' || !!egg.adultAck)

const TABS = [
  { id: 'topSellers', label: '热销榜' },
  { id: 'newReleases', label: '新品上市' },
  { id: 'comingSoon', label: '即将发售' },
  { id: 'specials', label: '特惠打折' },
]
const QUICK_IDS = [19, 21, 492, 122, 9, 599, 597, 4182, 3859]
const CCS = [
  { code: 'CN', label: '国区' },
  { code: 'UA', label: '乌区' },
  { code: 'HK', label: '港区' },
  { code: 'RU', label: '俄区' },
  { code: 'IN', label: '印区' },
  { code: 'TR', label: '土区' },
  { code: 'AR', label: '阿区' },
  { code: 'US', label: '美区' },
  { code: 'JP', label: '日区' },
]
const LANGS = [
  { value: 'schinese', label: '简体中文' },
  { value: 'english', label: '英语' },
]
function initCC(r) {
  const s = String(r || 'CN').toUpperCase()
  return CCS.some(c => c.code === s) ? s : 'CN'
}

const cc = ref(initCC(props.region))
const lang = ref('schinese')
const tab = ref('topSellers')
const search = ref('')
const tagInput = ref('')
const tagCSV = ref('')
const catalog = ref([])
const featured = ref(null)
const featuredHold = ref(null)
const appIdLookup = ref(null)
const priceValue = ref(sliderMaxOf(cc.value))
const onlyDiscount = ref(false)
const hideFree = ref(false)
const chineseOnly = ref(false)
const typeState = ref(defaultTypeState())
let onlyDiscountWas = false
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
let reqSeq = 0
let reloadTimer = 0

const steamId = computed(() => props.accounts.find(a => a.id === props.activeId)?.steamId || '')
const owned = computed(() => new Set(ownedGamesFromCache(steamId.value).map(g => Number(g.appId))))
const hasSearch = computed(() => !!search.value.trim())
const listMode = computed(() => !!(hasSearch.value || tagCSV.value))
const specialsLocked = computed(() => !adultMode.value && tab.value === 'specials' && !listMode.value)
const onlyDiscountOn = computed(() => specialsLocked.value || onlyDiscount.value)
const priceCap = computed(() => priceCapOf(cc.value))
const priceStep = computed(() => priceStepOf(cc.value))
const sliderMax = computed(() => sliderMaxOf(cc.value))
const anyPrice = computed(() => isAnyPrice(priceValue.value, cc.value))
const unifyOn = computed(() => fxEnabled.value && fxUnify.value)
const priceLabel = computed(() => anyPrice.value ? '任意价格' : formatNativePrice(priceValue.value, cc.value))
const priceCnyHint = computed(() => {
  void fxEnabled.value
  return anyPrice.value ? '' : formatCapCNY(priceValue.value, cc.value)
})
const category1 = computed(() => category1Of(typeState.value))
const quickTags = computed(() => {
  const byId = new Map(catalog.value.map(t => [t.id, t]))
  return QUICK_IDS.map(id => byId.get(id)).filter(t => t && t.name)
})
const rawCards = computed(() => {
  if (listMode.value) return list.value
  return featured.value?.[tab.value] || list.value
})
const cards = computed(() => {
  let rows = rawCards.value || []
  if (hideFree.value) rows = rows.filter(g => !freeOf(g))
  if (onlyDiscountOn.value) rows = rows.filter(g => g.discountPercent > 0)
  if (!anyPrice.value) {
    const cap = Number(priceValue.value) || 0
    const unify = unifyOn.value
    rows = rows.filter(g => passesPriceCap({
      isFree: freeOf(g),
      cents: centsOf(g, false),
      currency: curOf(g),
    }, { cap, cc: cc.value, unify }))
  }
  const q = search.value.trim().toLowerCase()
  if (q) {
    const exact = rows.filter(g => String(g.appId) === q)
    if (exact.length) {
      const rest = rows.filter(g => String(g.appId) !== q)
      rows = [...exact, ...rest]
    }
  }
  return rows
})
const emptyText = computed(() => {
  if (error.value) return ''
  const id = parseGameNumber(search.value)
  const looked = appIdLookup.value
  const rawEmpty = !(rawCards.value || []).length
  if (id && rawEmpty && looked?.id === id) {
    if (looked.status === 'miss') return `未找到游戏编号 ${id}（已查询商店详情）`
    if (looked.status === 'error') return `未能查询游戏编号 ${id} 的商店详情`
  }
  return '没有找到符合条件的游戏'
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

function featuredItems() {
  const hold = featuredHold.value
  if (!hold) return []
  return ['topSellers', 'newReleases', 'comingSoon', 'specials'].flatMap(k => hold[k] || [])
}

function lookupMissStatus(err) {
  const msg = err?.message || String(err || '')
  if (/parse|无效|AppID/i.test(msg)) return 'miss'
  return 'error'
}

async function mergeAppIdHits(items, term) {
  const id = parseGameNumber(term)
  if (!id) {
    appIdLookup.value = null
    return items || []
  }
  const list = items || []
  if (list.some(g => g.appId === id)) {
    appIdLookup.value = { id, status: 'ok' }
    return list
  }
  const cached = featuredItems().find(g => g.appId === id)
  if (cached) {
    appIdLookup.value = { id, status: 'ok' }
    return [cached, ...list]
  }
  try {
    const detail = await GetStoreBrowseDetails(id, cc.value, lang.value)
    const card = cardFromBrowseDetails(detail, cc.value)
    if (card) {
      appIdLookup.value = { id, status: 'ok' }
      return [card, ...list]
    }
    appIdLookup.value = { id, status: 'miss' }
    return list
  } catch (e) {
    appIdLookup.value = { id, status: lookupMissStatus(e) }
    return list
  }
}

async function loadFeatured() {
  await runSearch(true)
}

function cacheAgeText(at) {
  const t = Date.parse(at)
  if (!t) return ''
  const m = Math.max(0, Math.round((Date.now() - t) / 60000))
  if (m < 1) return '刚刚更新'
  return `缓存于 ${m} 分钟前`
}

function maybeLoadMore() {
  if (loading.value || loadingMore.value) return
  if (total.value && list.value.length >= total.value) return
  const el = sentinel.value
  if (!el) return
  const r = el.getBoundingClientRect()
  if (r.top < window.innerHeight + 140) runSearch(false)
}

async function runSearch(reset, force) {
  if (adultMode.value && !ready.value) return
  if (!category1.value) {
    list.value = []
    total.value = 0
    featured.value = null
    loading.value = false
    loadingMore.value = false
    return
  }
  if (reset) {
    start.value = 0
    list.value = []
    if (!parseGameNumber(search.value.trim())) appIdLookup.value = null
  }
  const busy = reset ? loading : loadingMore
  busy.value = true
  error.value = ''
  const my = ++reqSeq
  let got = 0
  try {
    const data = await SearchStoreBrowse({
      term: search.value.trim(),
      cc: cc.value,
      lang: lang.value,
      start: start.value,
      tagIds: tagCSV.value,
      maxPrice: anyPrice.value ? '' : String(priceValue.value),
      specials: onlyDiscountOn.value,
      category1: category1.value,
      filter: listMode.value || adultMode.value ? '' : (TAB_FILTER[tab.value] || ''),
      adultOnly: adultMode.value,
      chineseOnly: chineseOnly.value,
      force: !!force && !!reset,
    })
    if (my !== reqSeq) return
    got = (data.items || []).length
    warning.value = data.warning || (data.fromCache ? cacheAgeText(data.cachedAt) : '')
    let items = data.items || []
    if (reset && search.value.trim()) items = await mergeAppIdHits(items, search.value.trim())
    if (my !== reqSeq) return
    list.value = reset ? items : [...list.value, ...(data.items || [])]
    total.value = Math.max(data.total || 0, list.value.length)
    start.value = list.value.length
    if (!search.value.trim()) {
      featuredHold.value = { ...(featuredHold.value || {}), [tab.value]: data.items || [] }
    }
    if (!listMode.value) featured.value = null
  } catch (e) {
    if (my !== reqSeq) return
    if (reset && parseGameNumber(search.value.trim())) {
      const items = await mergeAppIdHits([], search.value.trim())
      if (my !== reqSeq) return
      if (items.length) {
        list.value = items
        total.value = items.length
        start.value = items.length
        error.value = ''
        got = items.length
        return
      }
    }
    if (!list.value.length) error.value = e?.message || String(e)
  } finally {
    if (my === reqSeq) {
      busy.value = false
      if (reset || got > 0) {
        await nextTick()
        if (my === reqSeq) maybeLoadMore()
      }
    }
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
  if (tab.value === 'specials' && id !== 'specials') onlyDiscount.value = onlyDiscountWas
  if (id === 'specials') {
    onlyDiscountWas = onlyDiscount.value
    onlyDiscount.value = true
  }
  tab.value = id
  tagInput.value = ''
  tagCSV.value = ''
  runSearch(true)
}

function onRefresh() {
  runSearch(true, true)
}

function scheduleReload(ms) {
  clearTimeout(reloadTimer)
  reloadTimer = window.setTimeout(() => runSearch(true), ms == null ? 400 : ms)
}

function onPriceInput() {
  scheduleReload(500)
}

function onDiscountChange(e) {
  if (specialsLocked.value) {
    e.target.checked = true
    return
  }
  onlyDiscount.value = !!e.target.checked
  scheduleReload(250)
}

function syncPriceSlider(prevCC) {
  const wasAny = isAnyPrice(priceValue.value, prevCC || cc.value)
  if (wasAny) priceValue.value = sliderMax.value
  else if (priceValue.value > priceCap.value) priceValue.value = sliderMax.value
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
    emit('toast', `已复制游戏编号 ${id}`)
  } catch {
    emit('toast', '复制失败')
  }
}

function onCtx(e, item) {
  e.preventDefault()
  menu.value = { x: e.clientX, y: e.clientY, item }
}

function onScrollEnd(entries) {
  if (loading.value || loadingMore.value) return
  if (!entries[0]?.isIntersecting) return
  if (total.value && list.value.length >= total.value) return
  runSearch(false)
}

watch(() => props.region, (r) => {
  const next = initCC(r)
  if (cc.value !== next) cc.value = next
})
watch(() => props.mode, () => {
  featured.value = null
  featuredHold.value = null
  appIdLookup.value = null
})
watch(cc, (now, prev) => {
  syncPriceSlider(prev)
  featured.value = null
  featuredHold.value = null
  scheduleReload(200)
})
watch(lang, () => {
  featured.value = null
  featuredHold.value = null
  scheduleReload(200)
})

watch(search, (v, prev) => {
  if (String(v || '').trim() || !String(prev || '').trim()) return
  applyFilter()
})

function openAdultHub() {
  BrowserOpenURL('https://store.steampowered.com/adultonly/')
}

onMounted(async () => {
  if (adultMode.value && !egg.adultAck) {
    const ok = await confirm({
      title: '成人内容确认',
      message: '该分区对应 Steam 的成人内容商店，仅限年满 18 岁。\n列表来自商店公开检索，不会登录你的 Steam 账号。\n确认后才会加载。',
    })
    if (!ok) {
      setLabNav('adultonly', false)
      emit('leave')
      return
    }
    setAdultAck(true)
  }
  ready.value = true
  loadFeatured()
  loadTags()
  if (sentinel.value) observer.observe(sentinel.value)
})
onUnmounted(() => {
  clearTimeout(reloadTimer)
  observer.disconnect()
})
watch(sentinel, (el, prev) => {
  if (prev) observer.unobserve(prev)
  if (el) observer.observe(el)
})
</script>

<template>
  <div class="browse" @click="menu = null">
    <div class="warn"><Icon name="alert" :size="14" class="warn-ico" /><span>{{ adultMode ? '该分区对应 Steam 成人内容商店，仅限年满 18 岁。实验性功能，商店接口存在限流、不稳定风险。' : '实验性功能，商店接口存在限流、不稳定风险，仅供探索' }}</span></div>
    <div class="toolbar">
      <select v-model="cc" class="ctl">
        <option v-for="c in CCS" :key="c.code" :value="c.code">{{ c.label }}</option>
      </select>
      <select v-model="lang" class="ctl">
        <option v-for="l in LANGS" :key="l.value" :value="l.value">{{ l.label }}</option>
      </select>
      <input v-model="search" type="search" class="search search-input" placeholder="搜索游戏名 / 游戏编号" @keydown.enter="applyFilter" />
      <button type="button" class="btn" @click="applyFilter">搜索</button>
      <button type="button" class="btn" :disabled="loading" @click="onRefresh">刷新</button>
      <button v-if="adultMode" type="button" class="btn" @click="openAdultHub">Steam 官网分区</button>
    </div>
    <div class="filters">
      <div class="filter-price">
        <div class="price-readout">
          <span>{{ priceLabel }}</span>
          <span v-if="priceCnyHint" class="cny">≈ {{ priceCnyHint }}</span>
        </div>
        <input
          v-model.number="priceValue"
          class="price-range"
          type="range"
          min="0"
          :max="sliderMax"
          :step="priceStep"
          @input="onPriceInput"
        />
        <div class="filter-checks">
          <label class="check" :class="{ dim: specialsLocked }">
            <input type="checkbox" :checked="onlyDiscountOn" :disabled="specialsLocked" @change="onDiscountChange" />
            仅显示折扣商品
          </label>
          <label class="check">
            <input v-model="hideFree" type="checkbox" />
            隐藏免费游戏
          </label>
          <label class="check" title="简体或繁体中文均可">
            <input v-model="chineseOnly" type="checkbox" @change="scheduleReload(250)" />
            仅显示支持中文
          </label>
        </div>
      </div>
      <div class="filter-types">
        <label v-for="t in BROWSE_TYPES" :key="t.id" class="check">
          <input v-model="typeState[t.id]" type="checkbox" @change="scheduleReload(250)" />
          {{ t.label }}
        </label>
      </div>
    </div>
    <div v-if="!listMode && !adultMode" class="tabs">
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
        placeholder="输入标签筛选（如：开放世界,魂类）"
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
          <PriceText
            :price="priceNow(g) === '免费' ? g.price : priceNow(g)"
            :price-cents="centsOf(g, false)"
            :currency="curOf(g)"
            :is-free="freeOf(g)"
          />
          <span v-if="priceOrig(g)" class="was">（原价
            <PriceText :price="priceOrig(g)" :price-cents="centsOf(g, true)" :currency="curOf(g)" />
          ）</span>
        </div>
      </article>
    </div>
    <div ref="sentinel" class="sent" />
    <p v-if="loadingMore" class="hint">加载更多…</p>

    <div v-if="menu" class="menu" :style="{ left: menu.x + 'px', top: menu.y + 'px' }" @click.stop>
      <button type="button" @click="copyId(menu.item.appId)">复制游戏编号</button>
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
            <PriceText
              :price="priceNow(detail)"
              :price-cents="centsOf(detail, false)"
              :currency="curOf(detail)"
              :is-free="freeOf(detail)"
            />
          </p>
          <p v-if="detail.dlc?.length" class="hint">追加内容 {{ detail.dlc.length }} 项</p>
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
  margin: 0; padding: 8px 12px; font-size: 12px; color: var(--muted);
  background: var(--surface-2); border-radius: 8px;
}
.warn .warn-ico { flex: 0 0 auto; color: var(--warn); }
.toolbar, .tabs, .tags { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; }
.filters {
  display: flex; flex-wrap: wrap; gap: 20px 28px; align-items: stretch;
  padding: 12px 14px; border: 1px solid var(--border); border-radius: 10px;
  background: var(--surface);
}
.filter-price { flex: 1 1 240px; min-width: 220px; display: flex; flex-direction: column; gap: 8px; }
.filter-types {
  flex: 1.3 1 320px; display: flex; flex-wrap: wrap; gap: 8px 14px; align-items: center;
}
.price-readout { font-size: 12px; font-weight: 600; color: var(--text); display: flex; gap: 8px; align-items: baseline; }
.price-range { width: 100%; accent-color: var(--accent); }
.filter-checks { display: flex; flex-wrap: wrap; gap: 10px 16px; }
.check { display: flex; align-items: center; gap: 6px; font-size: 12px; color: var(--text); cursor: pointer; user-select: none; }
.check.dim { color: var(--muted); cursor: default; }
.tags .search { flex: 1; min-width: 220px; }
.ctl, .search {
  padding: 7px 10px; border: 1px solid var(--border); border-radius: 8px;
  background: var(--surface); font-size: 12px;
}
.search { flex: 1; min-width: 160px; }
.tab, .chip {
  padding: 0 var(--sp-3); height: var(--control-h-sm); display: inline-flex; align-items: center;
  border-radius: var(--radius-pill); border: 1px solid var(--border);
  background: var(--surface); font-size: var(--fs-sm); color: var(--muted);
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
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}
.card:hover { border-color: var(--border-strong); box-shadow: var(--shadow); }
.card img { width: 100%; aspect-ratio: 460 / 215; object-fit: cover; display: block; background: var(--surface-2); }
.card.sk { min-height: 180px; }
.name { padding: 8px 10px 0; font-size: 13px; font-weight: 600; min-height: 40px; }
.price { padding: 6px 10px 10px; display: flex; gap: 6px; align-items: baseline; font-size: 12px; flex-wrap: wrap; }
.off { color: #fff; background: #4c6b22; border-radius: 4px; padding: 1px 5px; font-weight: 700; }
.now { font-weight: 600; }
.was, .cny { color: var(--muted); }
.was :deep(.now) { font-weight: 400; }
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
