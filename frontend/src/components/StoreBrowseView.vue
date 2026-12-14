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
  steamMaxPriceOf,
  formatNativePrice,
  formatCapCNY,
  parseDisplayCents,
  parseGameNumber,
  cardFromBrowseDetails,
  passesPriceCap,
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
const search = ref('')
const catalog = ref([])
const appIdLookup = ref(null)
const preferences = [
  { key: 'onlyDiscount', label: '仅折扣' },
  { key: 'hideFree', label: '隐藏免费' },
  { key: 'chineseOnly', label: '支持中文', title: '简体或繁体中文均可' },
]
function defaultFilters() {
  return { price: sliderMaxOf(cc.value), onlyDiscount: false, hideFree: false, chineseOnly: false,
    types: defaultTypeState(), tags: '', tagIds: '' }
}
const filters = ref(defaultFilters())
const draft = ref(null)
const filterButton = ref(null)
const filterTitle = ref(null)
const BROWSE_PAGE = 50
const list = ref([])
const total = ref(0)
const start = ref(0)
const lastGot = ref(0)
const loading = ref(false)
const loadingMore = ref(false)
const error = ref('')
const warning = ref('')
const detail = ref(null)
const detailBusy = ref(false)
const menu = ref(null)
const sentinel = ref(null)
let observer = null
let reqSeq = 0
let reloadTimer = 0

const steamId = computed(() => props.accounts.find(a => a.id === props.activeId)?.steamId || '')
const owned = computed(() => new Set(ownedGamesFromCache(steamId.value).map(g => Number(g.appId))))
const priceCap = computed(() => priceCapOf(cc.value))
const priceStep = computed(() => priceStepOf(cc.value))
const sliderMax = computed(() => sliderMaxOf(cc.value))
const anyPrice = computed(() => isAnyPrice(filters.value.price, cc.value))
const unifyOn = computed(() => fxEnabled.value && fxUnify.value)
function priceLabel(price) {
  if (isAnyPrice(price, cc.value)) return '任意价格'
  return price === 0 ? '免费' : `≤ ${formatNativePrice(price, cc.value)}`
}
const priceCnyHint = computed(() => draft.value && !isAnyPrice(draft.value.price, cc.value)
  ? formatCapCNY(draft.value.price, cc.value) : '')
const category1 = computed(() => category1Of(filters.value.types))
const summary = computed(() => {
  const f = filters.value
  const types = BROWSE_TYPES.filter(t => f.types[t.id])
  return [types.length > 1 ? `${types.length} 种商品` : types[0]?.label, priceLabel(f.price),
    ...preferences.filter(p => f[p.key]).map(p => p.label), f.tags].filter(Boolean).join(' · ')
})
const quickTags = computed(() => {
  const byId = new Map(catalog.value.map(t => [t.id, t]))
  return QUICK_IDS.map(id => byId.get(id)).filter(t => t && t.name)
})
const cards = computed(() => {
  let rows = list.value || []
  if (!anyPrice.value) {
    const cap = Number(filters.value.price) || 0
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
  const rawEmpty = !(list.value || []).length
  if (id && rawEmpty && looked?.id === id) {
    if (looked.status === 'miss') return `未找到游戏编号 ${id}（已查询商店详情）`
    if (looked.status === 'error') return `未能查询游戏编号 ${id} 的商店详情`
  }
  if (!category1.value) return '请至少选择一种产品类型'
  return '没有找到符合条件的游戏'
})

const hasMorePages = computed(() => {
  if (!category1.value) return false
  if (lastGot.value === 0 && start.value > 0) return false
  if (total.value > 0) return start.value < total.value
  return lastGot.value > 0
})

function splitTags(s) {
  return String(s || '').split(/[,，]/).map(t => t.trim()).filter(Boolean)
}

function sameName(a, b) {
  return String(a || '').trim().toLowerCase() === String(b || '').trim().toLowerCase()
}

function findTag(token) {
  const t = String(token || '').trim()
  return catalog.value.find(x => sameName(x.name, t) || sameName(x.nameEn, t))
}

function inputHasTag(t) {
  return splitTags(draft.value.tags).some(x => sameName(x, t.name) || sameName(x, t.nameEn))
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

function mergeUnique(prev, items) {
  const seen = new Set((prev || []).map(g => g.appId))
  const extra = []
  for (const g of items || []) {
    const id = Number(g?.appId)
    if (!id || seen.has(id)) continue
    seen.add(id)
    extra.push(g)
  }
  return extra
}

function sentinelInView() {
  const el = sentinel.value
  if (!el?.getClientRects().length) return false
  const r = el.getBoundingClientRect()
  const root = el.closest('.lab-list')
  if (root) {
    const cr = root.getBoundingClientRect()
    return r.top < cr.bottom + 160
  }
  return r.top < window.innerHeight + 160
}

function maybeLoadMore() {
  if (!category1.value) return
  if (loading.value || loadingMore.value) return
  if (!hasMorePages.value) return
  if (sentinelInView()) runSearch(false)
}

function resetBrowsePaging() {
  start.value = 0
  lastGot.value = 0
  total.value = 0
  loading.value = false
  loadingMore.value = false
  if (list.value.length) list.value = []
}

async function runSearch(reset, force) {
  if (adultMode.value && !ready.value) return
  if (!category1.value) {
    reqSeq += 1
    resetBrowsePaging()
    return
  }
  const my = ++reqSeq
  if (reset) {
    start.value = 0
    list.value = []
    lastGot.value = 0
    loadingMore.value = false
    loading.value = true
    if (!parseGameNumber(search.value.trim())) appIdLookup.value = null
  } else {
    loadingMore.value = true
  }
  error.value = ''
  let got = 0
  try {
    const data = await SearchStoreBrowse({
      term: search.value.trim(),
      cc: cc.value,
      lang: lang.value,
      start: start.value,
      tagIds: filters.value.tagIds,
      maxPrice: steamMaxPriceOf(filters.value.price, cc.value),
      specials: filters.value.onlyDiscount,
      hideFree: filters.value.hideFree,
      category1: category1.value,
      filter: '',
      adultOnly: adultMode.value,
      chineseOnly: filters.value.chineseOnly,
      force: !!force && !!reset,
    })
    if (my !== reqSeq) return
    got = (data.items || []).length
    lastGot.value = got
    warning.value = data.warning || ''
    let items = data.items || []
    if (reset && search.value.trim()) items = await mergeAppIdHits(items, search.value.trim())
    if (my !== reqSeq) return
    list.value = reset ? mergeUnique([], items) : [...list.value, ...mergeUnique(list.value, data.items)]
    total.value = Number(data.total) || 0
    const pageSize = Number(data.count) > 0 ? Number(data.count) : BROWSE_PAGE
    const pageStart = Number.isFinite(Number(data.start)) ? Number(data.start) : start.value
    start.value = pageStart + pageSize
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
    if (!reset) lastGot.value = 0
  } finally {
    if (my === reqSeq) {
      loading.value = false
      loadingMore.value = false
      await nextTick()
      if (my === reqSeq) maybeLoadMore()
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
  const names = []
  const unknown = []
  const seen = new Set()
  for (const tok of tokens) {
    const hit = findTag(tok)
    if (!hit) { unknown.push(tok); continue }
    if (seen.has(hit.id)) continue
    seen.add(hit.id)
    ids.push(hit.id)
    names.push(hit.name || tok)
  }
  return { ids, names, unknown }
}

function openFilters() {
  draft.value = { ...filters.value, types: { ...filters.value.types } }
  nextTick(() => filterTitle.value?.focus())
}

function closeFilters() {
  draft.value = null
  nextTick(() => filterButton.value?.focus({ preventScroll: true }))
}

function resetFilters() {
  draft.value = defaultFilters()
}

function applyFilters() {
  const f = draft.value
  if (!category1Of(f.types)) return emit('toast', '请至少选择一种商品类型')
  const tokens = splitTags(f.tags)
  if (tokens.length && !catalog.value.length) return emit('toast', '标签列表不可用')
  const { ids, names, unknown } = resolveTokens(tokens)
  if (unknown.length) return emit('toast', `未识别标签：${unknown.join('、')}`)
  filters.value = { ...f, tagIds: ids.join(','), tags: names.join('，') }
  closeFilters()
  clearTimeout(reloadTimer)
  runSearch(true)
}

function toggleQuick(t) {
  const tokens = splitTags(draft.value.tags)
  draft.value.tags = (inputHasTag(t)
    ? tokens.filter(x => !sameName(x, t.name) && !sameName(x, t.nameEn))
    : [...tokens, t.name]).join('，')
}

function onRefresh() {
  runSearch(true, true)
}

function scheduleReload(ms) {
  clearTimeout(reloadTimer)
  reloadTimer = window.setTimeout(() => runSearch(true), ms == null ? 400 : ms)
}

function syncPriceSlider(prevCC) {
  for (const f of [filters.value, draft.value]) {
    if (f && (isAnyPrice(f.price, prevCC) || f.price > priceCap.value)) f.price = sliderMax.value
  }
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
  if (!entries[0]?.isIntersecting) return
  maybeLoadMore()
}

watch(cards, () => nextTick(maybeLoadMore))

watch(() => props.region, (r) => {
  const next = initCC(r)
  if (cc.value !== next) cc.value = next
})
watch(() => props.mode, () => {
  appIdLookup.value = null
})
watch(cc, (now, prev) => {
  syncPriceSlider(prev)
  scheduleReload(200)
})
watch(lang, () => {
  scheduleReload(200)
})

watch(search, (v, prev) => {
  if (String(v || '').trim() || !String(prev || '').trim()) return
  runSearch(true)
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
  observer = new IntersectionObserver(onScrollEnd, {
    root: sentinel.value?.closest('.lab-list') || null,
    rootMargin: '160px',
  })
  if (sentinel.value) observer.observe(sentinel.value)
})
onUnmounted(() => {
  clearTimeout(reloadTimer)
  observer?.disconnect()
  observer = null
})
watch(sentinel, (el, prev) => {
  if (prev) observer?.unobserve(prev)
  if (el) observer?.observe(el)
})
</script>

<template>
  <div v-if="ready" class="browse" @click="menu = null">
    <form v-if="draft" class="filter-sheet" aria-label="筛选条件" @submit.prevent="applyFilters" @keydown.esc.stop.prevent="closeFilters">
      <div class="filter-head">
        <h3 ref="filterTitle" tabindex="-1">筛选条件</h3>
        <button type="button" class="btn ghost" @click="resetFilters">重置</button>
      </div>
      <div class="filter-body">
        <div class="filter-price">
          <label for="browse-price">最高价格</label>
          <input id="browse-price" v-model.number="draft.price" type="range" min="0" :max="sliderMax" :step="priceStep" :aria-valuetext="priceLabel(draft.price)" />
          <output for="browse-price">{{ priceLabel(draft.price) }}<small v-if="priceCnyHint"> ≈ {{ priceCnyHint }}</small></output>
        </div>
        <fieldset>
          <legend>偏好</legend>
          <div class="choices">
            <button v-for="p in preferences" :key="p.key" type="button" class="btn" :title="p.title" :aria-pressed="draft[p.key]" @click="draft[p.key] = !draft[p.key]">
              <Icon v-if="draft[p.key]" name="check" :size="16" />{{ p.label }}
            </button>
          </div>
        </fieldset>
        <fieldset>
          <legend>商品类型</legend>
          <div class="choices">
            <button v-for="t in BROWSE_TYPES" :key="t.id" type="button" class="btn" :aria-pressed="draft.types[t.id]" @click="draft.types[t.id] = !draft.types[t.id]">
              <Icon v-if="draft.types[t.id]" name="check" :size="16" />{{ t.label }}
            </button>
          </div>
        </fieldset>
        <fieldset>
          <legend>游戏标签</legend>
          <input v-model="draft.tags" aria-label="标签筛选" type="search" class="search" placeholder="输入标签名称，多个标签用逗号分隔" />
          <div v-if="quickTags.length" class="quick-tags">
            <button v-for="t in quickTags" :key="t.id" type="button" class="btn sm ghost" :aria-pressed="inputHasTag(t)" @click="toggleQuick(t)">
              <Icon v-if="inputHasTag(t)" name="check" :size="16" />{{ t.name }}
            </button>
          </div>
        </fieldset>
      </div>
      <div class="filter-actions">
        <button type="button" class="btn ghost" @click="closeFilters">返回列表</button>
        <button type="submit" class="btn primary">应用筛选 <Icon name="arrow-right" :size="16" /></button>
      </div>
    </form>
    <div class="lab-list">
    <div class="warn"><Icon name="alert" :size="14" class="warn-ico" /><span>{{ adultMode ? '该分区对应 Steam 成人内容商店，仅限年满 18 岁。实验性功能，商店接口存在限流、不稳定风险。' : '实验性功能，商店接口存在限流、不稳定风险，仅供探索' }}</span></div>
    <div class="browse-tools">
      <select v-model="cc" aria-label="商店地区" class="ctl">
        <option v-for="c in CCS" :key="c.code" :value="c.code">{{ c.label }}</option>
      </select>
      <select v-model="lang" aria-label="商店语言" class="ctl">
        <option v-for="l in LANGS" :key="l.value" :value="l.value">{{ l.label }}</option>
      </select>
      <button v-if="adultMode" type="button" class="btn" @click="openAdultHub">Steam 官网分区</button>
      <div class="browse-search">
        <input v-model="search" aria-label="搜索游戏名或游戏编号" type="search" class="search" placeholder="游戏名或编号" @keydown.enter="runSearch(true)" />
        <button type="button" class="btn" @click="runSearch(true)">搜索</button>
        <button type="button" class="btn" :disabled="loading" @click="onRefresh">刷新</button>
      </div>
    </div>
    <button ref="filterButton" type="button" class="filter-summary" :disabled="detailBusy" :title="summary" @click="openFilters">
      <span>{{ summary }}</span><strong>筛选条件</strong><Icon name="arrow-right" :size="16" />
    </button>
    <p v-if="warning" class="hint">{{ warning }}</p>
    <p v-else-if="total && cards.length" class="hint">已加载 {{ cards.length }} / {{ total }}</p>
    <p v-if="loading && !cards.length" role="status">正在加载商店…</p>
    <div v-else-if="error && !cards.length" class="empty" role="alert">
      <p>{{ error }}</p>
      <button type="button" class="btn" @click="onRefresh">重试</button>
    </div>
    <div v-else-if="!cards.length && !loadingMore && !hasMorePages" class="empty"><p>{{ emptyText }}</p></div>
    <div v-else>
      <button type="button"
        v-for="g in cards"
        :key="g.appId"
        class="record"
        :aria-disabled="detailBusy"
        @click="!detailBusy && openDetail(g)"
        @contextmenu="onCtx($event, g)"
      >
        <img :src="cap(g)" alt="" loading="lazy" @error="$event.target.hidden = true" />
        <span class="body">
          <strong>{{ g.name || g.appId }}</strong>
          <span v-if="owned.has(g.appId)" class="own">已拥有</span>
          <span class="price">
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
            <span v-if="detailBusy && detail?.appId === g.appId" role="status">加载详情…</span>
          </span>
        </span>
      </button>
    </div>
    <div ref="sentinel" class="sent" />
    <p v-if="loadingMore" class="hint">加载更多…</p>

    <div v-if="menu" class="menu" popover @vue:mounted="v => v.el.showPopover()" @toggle="!$event.target.matches(':popover-open') && (menu = null)" :style="{ left: `min(${menu.x}px, 100vw - 208px)`, top: `min(${menu.y}px, 100vh - 108px)` }" @click.stop>
      <button type="button" autofocus @click="copyId(menu.item.appId)">复制游戏编号</button>
      <button type="button" @click="openStore(menu.item.appId); menu = null">外部浏览器打开商店</button>
    </div>

    </div>
    <dialog v-if="detail && !detailBusy" class="detail" aria-label="游戏详情" closedby="closerequest" @vue:mounted="v => v.el.show()" @close="detail = null">
      <div class="detail-body">
        <form method="dialog"><button class="btn ghost">返回列表</button></form>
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
          <div><button type="button" class="btn" @click="openStore(detail.appId)">外部浏览器打开</button></div>
      </div>
    </dialog>
  </div>
</template>

<style scoped>
.browse { height: 100%; color: var(--ink); overflow-wrap: anywhere; line-height: 1.55; font-size: 13px; }
.warn { display: flex; align-items: center; gap: 8px; padding: 8px; border-left: 3px solid var(--page-accent); background: color-mix(in srgb,var(--marker,var(--page-accent)) 32%,transparent); font-size: 12px; }
.warn-ico { flex: none; color: var(--page-accent); }
.browse-tools, .price { display: flex; align-items: center; flex-wrap: wrap; gap: 4px 8px; }
.ctl, .search { background: var(--paper); color: var(--ink); border: 1px solid var(--line); max-width: 100%; min-width: 0; }
.browse-search { display: flex; flex: 1 1 252px; min-width: 0; gap: 8px; }
.browse-search .search { flex: 1; }
.filter-summary { display: flex; align-items: center; gap: 4px; min-width: 0; min-height: var(--control-h); padding: 0 4px; color: var(--pine); border-block: 1px solid var(--rule); white-space: nowrap; }
.filter-summary:hover { background: var(--hover); }
.filter-summary span { flex: 1; overflow: hidden; text-overflow: ellipsis; text-align: left; margin-right: 4px; }
.filter-summary strong { color: var(--page-accent); }
.filter-sheet + .lab-list { display: none; }
.filter-sheet { --ghost-ink: var(--pine); height: 100%; display: grid; grid-template-rows: auto minmax(0, 1fr) auto; grid-template-columns: minmax(0, 1fr); }
.filter-head, .filter-actions, .filter-price { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.filter-head { border-bottom: 1px solid var(--rule); }
.filter-head h3 { margin: 0; font: bold 20px var(--title); }
.filter-head h3:focus-visible { outline: none; box-shadow: inset 0 -0.4em var(--marker); }
.filter-actions { border-top: 1px solid var(--rule); padding-top: 8px; }
.filter-body { overflow: auto; overscroll-behavior: contain; padding: 8px 4px; scrollbar-width: thin; }
.filter-price input { flex: 1; width: 0; padding: 0; margin: 0; accent-color: var(--pine); cursor: pointer; }
.filter-price output { font-weight: bold; color: var(--pine); }
.filter-body fieldset { min-width: 0; padding: 0; margin: clamp(8px, 1.5vh, 18px) 0 0; border: 0; }
.filter-body legend, .filter-price label { font: bold 15px var(--title); }
.filter-body legend { padding: 0; margin-bottom: 8px; }
.filter-body .search { width: 100%; }
.choices, .quick-tags { display: grid; grid-template-columns: repeat(3,minmax(0,1fr)); gap: 4px 8px; }
.choices { --sp-3: 4px; --surface: transparent; --border: var(--rule); --text: var(--quiet); }
.quick-tags { margin-top: 8px; --sp-2: 4px; }
.quick-tags button { white-space: normal; height: auto; min-height: var(--control-h-sm); line-height: 1.3; }
.filter-body button[aria-pressed=true] { background: var(--marker); color: var(--ink); border-color: transparent; font-weight: bold; }
.filter-body button[aria-pressed=true]:hover { background: var(--memo); }
.filter-body :deep(.icon) { width: 16px; height: 16px; }
.hint { margin: 0; font-size: 12px; color: var(--pine); }
.record:first-child { margin-block: 12px; padding: 16px 12px; background: var(--memo); box-shadow: 1px 3px 4px var(--line); }
.record:first-child .price > :deep(.price-text) { font: bold 22px var(--title); }
.record[aria-disabled=true] { cursor: progress; opacity: .65; }
.record { display: flex; width: 100%; gap: 12px; align-items: center; padding: 12px 4px; border-bottom: 1px solid var(--line); white-space: normal; text-align: left; color: inherit; line-height: 1.5; }
.record:hover, .record:focus-visible, .menu button:hover { background: var(--hover); }
.record img { width: 32%; aspect-ratio: 460/215; object-fit: cover; }
.body { flex: 1; min-width: 0; }
strong, h3 { font: bold 16px/1.4 var(--title); }
.price { color: var(--page-accent); font-size: 16px; }
.was, .own, .off { color: var(--pine); font-size: 12px; }
.own { margin-left: 8px; }
.sent { height: 1px; }
.menu { position: fixed; margin: 0; inset: auto; width: 200px; padding: 4px; background: var(--paper); color: var(--ink); border: 1px solid var(--line); }
.menu button { width: 100%; text-align: left; min-height: 44px; font-size: 13px; }
.lab-list { height: 100%; overflow: auto; display: grid; grid-template-columns: minmax(0,1fr); align-content: start; gap: 8px; }
.browse:has(> .detail[open]) > .lab-list { display: none; }
.detail { position: static; width: 100%; height: 100%; overflow: auto; margin: 0; padding: 0; border: 0; background: transparent; color: inherit; }
.detail-body { display: grid; gap: 8px; grid-template-columns: minmax(0,1fr); }
.hero, .shots img { width: 100%; }
.shots { display: grid; grid-template-columns: repeat(2,minmax(0,1fr)); gap: 8px; }
</style>
