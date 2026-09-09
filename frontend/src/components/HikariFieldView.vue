<script setup>
import { computed, ref, onMounted } from 'vue'
import { GetHikariShopDetail, GetHikariShops, PeekHikariShopDetail, PeekHikariShops } from '../../wailsjs/go/main/App'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import ToolShell from './ToolShell.vue'
import PriceText from './PriceText.vue'
import { fxPriceProps } from '../utils/storePrices.js'
import { useAppConfirm } from '../composables/useAppConfirm.js'
import { egg, setAdultAck, setLabNav } from '../utils/egg.js'
import { formatUpdatedAgo } from '../utils/queryCache.js'

const emit = defineEmits(['leave', 'toast'])
const { confirm } = useAppConfirm()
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
  <ToolShell
    v-if="ready"
    :loading="loading"
    :error="error"
    :has-result="!!result"
    empty-icon="star"
    empty-title="Hikari Field 视觉小说"
    empty-description="无需账号。读取官网 /shops 货架，价格为人民币标价。"
    hint="数据来自 Hikari Field 站点公开页面，无官方文档，可能变更或限流。"
  >
    <template #toolbar>
      <div class="tools">
        <button type="button" class="btn primary" :disabled="loading" @click="refresh">刷新货架</button>
        <span v-if="cacheHint()" class="muted">{{ cacheHint() }}</span>
      </div>
    </template>
    <template v-if="result">
      <p v-if="result.warning" class="hint">{{ result.warning }}</p>
      <div v-if="!items.length" class="empty">暂无货架</div>
      <div v-else class="grid">
        <article v-for="it in items" :key="it.slug" class="card" @click="openDetail(it)">
          <img v-if="it.image" :src="it.image" :alt="it.status || brandOf(it) || '游戏'" loading="lazy" />
          <div class="body">
            <div class="meta">
              <span v-if="it.status">{{ it.status }}</span>
              <span v-if="it.price"><PriceText v-bind="fxPriceProps(it.price, 'CNY')" /></span>
              <span v-if="brandOf(it)" :title="brandTip(it)">{{ brandOf(it) }}</span>
            </div>
          </div>
        </article>
      </div>
    </template>
    <div v-if="detail || detailBusy" class="mask" @click.self="closeDetail">
      <div class="dlg">
        <button type="button" class="dlg-close" aria-label="关闭" @click="closeDetail">×</button>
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
    </div>
  </ToolShell>
</template>

<style scoped>
.tools { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; padding: 0 4px; }
.btn { padding: 8px 14px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 12px; }
.btn.primary { background: var(--accent); border-color: var(--accent); color: #fff; }
.btn:disabled { opacity: 0.55; }
.muted { font-size: 12px; color: var(--muted); }
.hint { margin: 0 16px; font-size: 12px; color: var(--muted); }
.empty { padding: 40px 16px; text-align: center; color: var(--muted); }
.grid { display: grid; gap: 12px; padding: 12px 16px 16px; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); }
.card { border: 1px solid var(--border); border-radius: 10px; background: var(--surface); overflow: hidden; cursor: pointer; }
.card:hover { box-shadow: var(--shadow); }
.card img { width: 100%; aspect-ratio: 16 / 9; object-fit: cover; display: block; background: var(--surface-2); }
.body { padding: 10px 12px 12px; display: flex; flex-direction: column; gap: 6px; }
.meta { font-size: 12px; color: var(--muted); display: flex; gap: 10px; flex-wrap: wrap; }
.meta :deep(.price-text), .muted :deep(.price-text) { display: inline-flex; }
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
.intro { margin: 0; font-size: 13px; line-height: 1.55; }
.actions { display: flex; gap: 8px; flex-wrap: wrap; }
</style>
