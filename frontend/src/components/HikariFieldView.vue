<script setup>
import { computed, ref, onMounted } from 'vue'
import { GetHikariShopDetail, GetHikariShops, PeekHikariShopDetail, PeekHikariShops } from '../../wailsjs/go/main/App'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import PriceText from './PriceText.vue'
import { fxPriceProps } from '../utils/storePrices.js'
import { useAppConfirm } from '../composables/useAppConfirm.js'
import { egg, setAdultAck, setLabNav } from '../utils/egg.js'
import { formatUpdatedAgo } from '../utils/queryCache.js'

const emit = defineEmits(['leave', 'toast'])
const confirm = useAppConfirm()
const result = ref(null)
const loading = ref(false)
const error = ref('')
const ready = ref(false)
const detail = ref(null)
const detailBusy = ref(false)
const detailSeq = ref(0)
const names = ref({})

const items = computed(() => result.value?.items || [])
const BRAND = {
  'hikari-field': 'Hikari Field',
  'hikari-pulse': 'Hikari Pulse',
  'hikari-spark': 'Hikari Spark',
}
const BRAND_TIP = {
  'hikari-field': 'Hikari Field 主品牌货架',
  'hikari-pulse': 'Hikari Pulse 厂牌货架',
  'hikari-spark': 'Hikari Spark 厂牌货架',
}

function cacheHint() {
  return formatUpdatedAgo(result.value?.cachedAt)
}
function brandOf(it) {
  return BRAND[it?.brand] || ''
}
function brandTip(it) {
  return BRAND_TIP[it?.brand] || ''
}
function titleOf(it) {
  return (it?.name || names.value[it?.slug] || '').trim()
}
function openUrl(url) {
  if (url) BrowserOpenURL(url)
}
function closeDetail() {
  detailSeq.value += 1
  detail.value = null
  detailBusy.value = false
}

async function enterPage() {
  const peek = await PeekHikariShops()
  if (peek?.items?.length) {
    result.value = peek
    error.value = ''
    if (!peek.cacheExpired) return
  }
  await refresh()
}

async function refresh() {
  loading.value = true
  error.value = ''
  try {
    result.value = await GetHikariShops()
    if (result.value?.warning) emit('toast', result.value.warning)
  } catch (e) {
    error.value = e?.message || String(e)
    emit('toast', error.value)
  } finally {
    loading.value = false
  }
}

async function openDetail(item) {
  const slug = item?.slug
  if (!slug) return
  const seq = ++detailSeq.value
  detailBusy.value = true
  detail.value = { name: titleOf(item), slug, image: item.image, price: item.price, status: item.status }
  try {
    const peek = await PeekHikariShopDetail(slug)
    if (seq !== detailSeq.value) return
    if (peek?.name && !peek.cacheExpired) {
      applyDetail(peek)
      return
    }
    if (peek?.name) detail.value = peek
    const data = await GetHikariShopDetail(slug)
    if (seq !== detailSeq.value) return
    applyDetail(data)
  } catch (e) {
    if (seq !== detailSeq.value) return
    emit('toast', e?.message || String(e))
    if (!detail.value?.name) detail.value = null
  } finally {
    if (seq === detailSeq.value) detailBusy.value = false
  }
}

function applyDetail(data) {
  detail.value = data
  if (data?.slug && data?.name) {
    names.value = { ...names.value, [data.slug]: data.name }
    const row = result.value?.items?.find(x => x.slug === data.slug)
    if (row) row.name = data.name
  }
}

onMounted(async () => {
  if (!egg.adultAck) {
    const ok = await confirm({
      title: '成人内容确认',
      message: '该分区读取 Hikari Field 官网公开货架，仅限年满 18 岁。\n不会登录你的账号。确认后才会加载。',
    })
    if (!ok) {
      setLabNav('hikari', false)
      emit('leave')
      return
    }
    setAdultAck(true)
  }
  ready.value = true
  try {
    await enterPage()
  } catch (e) {
    error.value = e?.message || String(e)
  }
})
</script>

<template>
  <div v-if="ready" class="shop-list">
    <div class="lab-list">
      <div class="tools">
        <button type="button" class="btn primary" :disabled="loading" @click="refresh">刷新货架</button>
        <span v-if="cacheHint()" class="muted">{{ cacheHint() }}</span>
      </div>
    <p class="note-line">无需账号。读取 Hikari Field 官网 /shops 公开货架，价格为人民币标价。无官方文档，可能变更或限流。</p>
    <p v-if="loading" role="status">{{ result ? '正在刷新最新数据…' : '加载货架…' }}</p>
    <p v-if="error" role="alert">{{ error }}</p>
    <template v-if="result">
      <p v-if="result.warning" class="hint">{{ result.warning }}</p>
      <div v-if="!items.length" class="empty">暂无货架</div>
      <div v-else class="records">
        <button v-for="it in items" :key="it.slug" type="button" class="record" @click="openDetail(it)">
          <img v-if="it.image" :src="it.image" alt="" loading="lazy" @error="$event.target.hidden = true" />
          <span class="body">
            <strong>{{ titleOf(it) || it.slug }}</strong>
            <span class="meta">
              <span v-if="it.status">{{ it.status }}</span>
              <span v-if="it.price"><PriceText v-bind="fxPriceProps(it.price, 'CNY')" /></span>
              <span v-if="brandOf(it)" :title="brandTip(it)">{{ brandOf(it) }}</span>
            </span>
          </span>
        </button>
      </div>
    </template>
    </div>
    <dialog v-if="detail || detailBusy" class="detail" aria-label="游戏详情" closedby="closerequest" @vue:mounted="v => v.el.show()" @close="closeDetail">
      <div class="detail-body">
        <form method="dialog"><button class="btn ghost">返回列表</button></form>
        <div v-if="detailBusy && !detail?.intro && !detail?.genre" class="muted">加载详情…</div>
        <template v-else-if="detail">
          <h3>{{ detail.name || titleOf(detail) }}</h3>
          <p class="muted">
            <span v-if="detail.status">{{ detail.status }}</span>
            <span v-if="detail.price"> · <PriceText v-bind="fxPriceProps(detail.price, 'CNY')" /></span>
            <span v-if="detail.release"> · {{ detail.release }}</span>
          </p>
          <p v-if="detail.genre || detail.maker" class="muted">
            <span v-if="detail.genre">{{ detail.genre }}</span>
            <span v-if="detail.maker"> · {{ detail.maker }}</span>
            <span v-if="detail.publisher"> · {{ detail.publisher }}</span>
          </p>
          <p v-if="detail.intro" class="intro">{{ detail.intro }}</p>
          <div class="actions">
            <button type="button" class="btn" @click="openUrl(detail.url)">打开商店页</button>
            <button v-if="detail.officialUrl" type="button" class="btn" @click="openUrl(detail.officialUrl)">中文官网</button>
          </div>
        </template>
      </div>
    </dialog>
  </div>
</template>

<style scoped>
.shop-list { --accent: color-mix(in srgb,var(--pine) 60%,var(--black)); --accent-hover: var(--black); color: var(--ink); overflow-wrap: anywhere; line-height: 1.55; font-size: 13px; }
.tools, .meta, .actions { display: flex; align-items: center; gap: 4px 8px; flex-wrap: wrap; }
.note-line { margin: 8px 0; padding: 8px; border-left: 3px solid var(--page-accent); background: color-mix(in srgb,var(--marker,var(--page-accent)) 32%,transparent); font-size: 12px; }
.record:first-child { margin-block: 12px; padding: 16px 12px; background: var(--memo); box-shadow: 1px 3px 4px var(--line); }
.record:first-child :deep(.now) { font: bold 22px var(--title); }
.record { display: flex; width: 100%; gap: 12px; align-items: center; padding: 12px 4px; border-bottom: 1px solid var(--line); white-space: normal; text-align: left; color: inherit; line-height: 1.5; }
.record:hover, .record:focus-visible { background: var(--hover); }
.record img { width: 32%; aspect-ratio: 16/9; object-fit: cover; }
.body { flex: 1; min-width: 0; }
strong, h3 { font: bold 16px/1.4 var(--title); }
.meta, .muted { font-size: 12px; font-weight: 400; color: var(--pine); }
.meta :deep(.now), [role=alert] { color: var(--page-accent); font-size: 16px; }
.shop-list { height: 100%; }
.lab-list { height: 100%; overflow: auto; }
.shop-list:has(> .detail[open]) > .lab-list { display: none; }
.detail { position: static; width: 100%; height: 100%; overflow: auto; margin: 0; padding: 0; border: 0; background: transparent; color: inherit; }
.detail-body { display: grid; gap: 8px; grid-template-columns: minmax(0,1fr); }
</style>
