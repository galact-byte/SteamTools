<script setup>
import { computed, ref, onMounted } from 'vue'
import { useInfiniteScroll } from '../composables/useInfiniteScroll.js'
import { GetSteamGalDetail, GetSteamGalList, PeekSteamGalDetail, PeekSteamGalList } from '../../wailsjs/go/main/App'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import PriceText from './PriceText.vue'
import { fxPriceProps } from '../utils/storePrices.js'
import { useAppConfirm } from '../composables/useAppConfirm.js'
import { egg, setAdultAck, setLabNav } from '../utils/egg.js'
import { formatUpdatedAgo } from '../utils/queryCache.js'

const emit = defineEmits(['leave', 'toast'])
const confirm = useAppConfirm()
const KINDS = [
  { id: 'home', label: '首页' },
  { id: 'discount', label: '折扣中' },
  { id: 'free', label: '免费' },
]
const kind = ref('home')
const result = ref(null)
const loading = ref(false)
const moreBusy = ref(false)
const error = ref('')
const ready = ref(false)
const detail = ref(null)
const detailBusy = ref(false)
const listSeq = ref(0)
const detailSeq = ref(0)

const items = computed(() => result.value?.items || [])
const hasMore = computed(() => (result.value?.page || 1) < (result.value?.pages || 1))

function cacheHint() {
  return formatUpdatedAgo(result.value?.cachedAt)
}
function steamUrl(it) {
  if (it?.steamUrl) return it.steamUrl
  if (it?.appId) return `https://store.steampowered.com/app/${it.appId}`
  return ''
}
function openUrl(url) {
  if (url) BrowserOpenURL(url)
}
function closeDetail() {
  detailSeq.value += 1
  detail.value = null
  detailBusy.value = false
}
function mergeItems(prev, next) {
  const seen = new Set((prev || []).map(i => i.slug))
  const extra = (next || []).filter(i => i.slug && !seen.has(i.slug))
  return [...(prev || []), ...extra]
}
function mergeList(prev, data) {
  return {
    ...data,
    items: mergeItems(prev?.items, data.items),
    cachedAt: prev?.cachedAt || data.cachedAt,
  }
}

function showReview(s) {
  const v = String(s || '').trim()
  return v && v !== '未知'
}

async function enterKind(nextKind, page, append) {
  const seq = ++listSeq.value
  if (nextKind) kind.value = nextKind
  if (!append) {
    closeDetail()
    if (result.value?.kind && result.value.kind !== kind.value) result.value = null
    loading.value = true
    error.value = ''
  } else {
    moreBusy.value = true
  }
  try {
    if (append) {
      const peek = await PeekSteamGalList(kind.value, page)
      if (seq !== listSeq.value) return
      if (peek?.items?.length && !peek.cacheExpired) {
        result.value = mergeList(result.value, peek)
        return
      }
    }
    if (!append && page === 1) {
      const peek = await PeekSteamGalList(kind.value, 1)
      if (seq !== listSeq.value) return
      if (peek?.items?.length) {
        result.value = peek
        error.value = ''
        if (!peek.cacheExpired) return
      }
    }
    const data = await GetSteamGalList(kind.value, page)
    if (seq !== listSeq.value) return
    if (append && result.value) {
      result.value = mergeList(result.value, data)
    } else {
      result.value = data
    }
    if (data?.warning) emit('toast', data.warning)
  } catch (e) {
    if (seq !== listSeq.value) return
    error.value = e?.message || String(e)
    emit('toast', error.value)
  } finally {
    if (seq === listSeq.value) {
      loading.value = false
      moreBusy.value = false
    }
  }
}

function loadNextPage() {
  if (!hasMore.value || loading.value || moreBusy.value) return
  return enterKind(kind.value, (result.value?.page || 1) + 1, true)
}
const { sentinel } = useInfiniteScroll(loadNextPage, { hasMore, busy: moreBusy, disabled: loading })

async function openDetail(item) {
  const slug = item?.slug
  if (!slug) return
  const seq = ++detailSeq.value
  detailBusy.value = true
  detail.value = { ...item }
  try {
    const peek = await PeekSteamGalDetail(slug)
    if (seq !== detailSeq.value) return
    if (peek?.name && !peek.cacheExpired) {
      detail.value = peek
      return
    }
    if (peek?.name) detail.value = peek
    const data = await GetSteamGalDetail(slug)
    if (seq !== detailSeq.value) return
    detail.value = data
  } catch (e) {
    if (seq !== detailSeq.value) return
    emit('toast', e?.message || String(e))
    if (!detail.value?.name) detail.value = null
  } finally {
    if (seq === detailSeq.value) detailBusy.value = false
  }
}

onMounted(async () => {
  if (!egg.adultAck) {
    const ok = await confirm({
      title: '成人内容确认',
      message: '该分区读取 SteamGalgame 公开目录（Steam 上的中文 Galgame 索引），仅限年满 18 岁。\n不会登录你的账号。确认后才会加载。',
    })
    if (!ok) {
      setLabNav('steamgal', false)
      emit('leave')
      return
    }
    setAdultAck(true)
  }
  ready.value = true
  try {
    await enterKind('home', 1, false)
  } catch (e) {
    error.value = e?.message || String(e)
  }
})
</script>

<template>
  <div v-if="ready" class="shop-list">
    <div class="lab-list">
      <div class="tools">
        <div class="choices">
          <button
            v-for="k in KINDS"
            :key="k.id"
            type="button"
            class="tab"
            :aria-pressed="kind === k.id"
            :disabled="loading"
            @click="enterKind(k.id, 1, false)"
          >{{ k.label }}</button>
        </div>
        <button type="button" class="btn primary" :disabled="loading" @click="enterKind(kind, 1, false)">刷新</button>
        <span v-if="cacheHint()" class="muted">{{ cacheHint() }}</span>
      </div>
    <p class="note-line">无需账号。读取 SteamGalgame 第三方公开目录，不含评论与补丁。无官方接口，可能变更或限流。</p>
    <p v-if="loading" role="status">{{ result ? '正在刷新最新数据…' : '加载目录…' }}</p>
    <p v-if="error" role="alert">{{ error }}</p>
    <template v-if="result">
      <p v-if="result.warning" class="hint">{{ result.warning }}</p>
      <div v-if="!items.length" class="empty">暂无条目</div>
      <div v-else>
        <button v-for="it in items" :key="it.slug" type="button" class="record" @click="openDetail(it)">
          <img v-if="it.image" :src="it.image" alt="" loading="lazy" @error="$event.target.hidden = true" />
          <span class="body">
            <strong>{{ it.name || it.slug }}</strong>
            <span class="meta">
              <span v-if="it.discount">{{ it.discount }}</span>
              <span v-if="it.price"><PriceText v-bind="fxPriceProps(it.price)" /></span>
              <span v-if="it.original && it.discount" class="orig">
                <PriceText v-bind="fxPriceProps(it.original)" />
              </span>
              <span v-if="showReview(it.review)">好评 {{ it.review }}</span>
              <span v-if="it.maker">{{ it.maker }}</span>
            </span>
          </span>
        </button>
      </div>
      <div v-if="hasMore" ref="sentinel" class="more">
        <span class="muted">{{ moreBusy ? '加载更多…' : '还有更多' }}</span>
      </div>
    </template>
    </div>
    <dialog v-if="detail || detailBusy" class="detail" aria-label="游戏详情" closedby="closerequest" @vue:mounted="v => v.el.show()" @close="closeDetail">
      <div class="detail-body">
        <form method="dialog"><button class="btn ghost">返回列表</button></form>
        <div v-if="detailBusy && !detail?.intro && !detail?.price" class="muted">加载详情…</div>
        <template v-else-if="detail">
          <h3>{{ detail.name }}</h3>
          <p class="muted">
            <span v-if="detail.price">当前 <PriceText v-bind="fxPriceProps(detail.price)" /></span>
            <span v-if="detail.lowest"> · 史低 <PriceText v-bind="fxPriceProps(detail.lowest)" /></span>
            <span v-if="showReview(detail.review)"> · 好评 {{ detail.review }}</span>
          </p>
          <p v-if="detail.maker || detail.alias" class="muted">
            <span v-if="detail.maker">{{ detail.maker }}</span>
            <span v-if="detail.alias"> · 别名 {{ detail.alias }}</span>
          </p>
          <p v-if="detail.intro" class="intro">{{ detail.intro }}</p>
          <div class="actions">
            <button type="button" class="btn" @click="openUrl(detail.url)">打开站点页</button>
            <button v-if="steamUrl(detail)" type="button" class="btn primary" @click="openUrl(steamUrl(detail))">Steam 商店</button>
          </div>
        </template>
      </div>
    </dialog>
  </div>
</template>

<style scoped>
.shop-list { --accent: color-mix(in srgb,var(--pine) 60%,var(--black)); --accent-hover: var(--black); color: var(--ink); overflow-wrap: anywhere; line-height: 1.55; font-size: 13px; }
.tools, .choices, .meta, .actions { display: flex; align-items: center; gap: 4px 8px; flex-wrap: wrap; }
.tab { padding: 0 6px; min-height: 44px; color: var(--pine); }
.tab[aria-pressed=true] { font-weight: bold; border-bottom: 2px solid var(--page-accent); }
.note-line { margin: 8px 0; padding: 8px; border-left: 3px solid var(--page-accent); background: color-mix(in srgb,var(--marker,var(--page-accent)) 32%,transparent); font-size: 12px; }
.record:first-child { margin-block: 12px; padding: 16px 12px; background: var(--memo); box-shadow: 1px 3px 4px var(--line); }
.record:first-child .meta > span:not(.orig) :deep(.now) { font: bold 22px var(--title); }
.record { display: flex; width: 100%; gap: 12px; align-items: center; padding: 12px 4px; border-bottom: 1px solid var(--line); white-space: normal; text-align: left; color: inherit; line-height: 1.5; }
.record:hover, .record:focus-visible, .tab:hover { background: var(--hover); }
.record img { width: 32%; aspect-ratio: 460/215; object-fit: cover; }
.body { flex: 1; min-width: 0; }
strong, h3 { font: bold 16px/1.4 var(--title); }
.meta, .muted { font-size: 12px; font-weight: 400; color: var(--pine); }
.meta > span:not(.orig) :deep(.now), [role=alert] { color: var(--page-accent); font-size: 16px; }
.orig { text-decoration: line-through; }
.more { padding: 8px; text-align: center; }
.shop-list { height: 100%; }
.lab-list { height: 100%; overflow: auto; }
.shop-list:has(> .detail[open]) > .lab-list { display: none; }
.detail { position: static; width: 100%; height: 100%; overflow: auto; margin: 0; padding: 0; border: 0; background: transparent; color: inherit; }
.detail-body { display: grid; gap: 8px; grid-template-columns: minmax(0,1fr); }
</style>
