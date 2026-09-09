<script setup>
import { computed, ref, onMounted } from 'vue'
import { useInfiniteScroll } from '../composables/useInfiniteScroll.js'
import { GetSteamGalDetail, GetSteamGalList, PeekSteamGalDetail, PeekSteamGalList } from '../../wailsjs/go/main/App'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import ToolShell from './ToolShell.vue'
import PriceText from './PriceText.vue'
import { fxPriceProps } from '../utils/storePrices.js'
import { useAppConfirm } from '../composables/useAppConfirm.js'
import { egg, setAdultAck, setLabNav } from '../utils/egg.js'
import { formatUpdatedAgo } from '../utils/queryCache.js'

const emit = defineEmits(['leave', 'toast'])
const { confirm } = useAppConfirm()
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
  <ToolShell
    v-if="ready"
    :loading="loading"
    :error="error"
    :has-result="!!result"
    empty-icon="gamepad"
    empty-title="Steam 中文 Galgame"
    empty-description="无需账号。读取 SteamGalgame 首页 / 折扣中 / 免费目录。"
    hint="数据来自第三方公开页面，无官方接口，可能变更或限流。不含评论与补丁。"
  >
    <template #toolbar>
      <div class="tools">
        <div class="tabs">
          <button
            v-for="k in KINDS"
            :key="k.id"
            type="button"
            class="tab"
            :class="{ on: kind === k.id }"
            :disabled="loading"
            @click="enterKind(k.id, 1, false)"
          >{{ k.label }}</button>
        </div>
        <button type="button" class="btn primary" :disabled="loading" @click="enterKind(kind, 1, false)">刷新</button>
        <span v-if="cacheHint()" class="muted">{{ cacheHint() }}</span>
      </div>
    </template>
    <template v-if="result">
      <p v-if="result.warning" class="hint">{{ result.warning }}</p>
      <div v-if="!items.length" class="empty">暂无条目</div>
      <div v-else class="grid">
        <article v-for="it in items" :key="it.slug" class="card" @click="openDetail(it)">
          <img v-if="it.image" :src="it.image" :alt="it.name" loading="lazy" />
          <div class="body">
            <div class="name">{{ it.name }}</div>
            <div class="meta">
              <span v-if="it.discount">{{ it.discount }}</span>
              <span v-if="it.price"><PriceText v-bind="fxPriceProps(it.price)" /></span>
              <span v-if="it.original && it.discount" class="orig">
                <PriceText v-bind="fxPriceProps(it.original)" />
              </span>
              <span v-if="showReview(it.review)">好评 {{ it.review }}</span>
              <span v-if="it.maker">{{ it.maker }}</span>
            </div>
          </div>
        </article>
      </div>
      <div v-if="hasMore" ref="sentinel" class="more">
        <span class="muted">{{ moreBusy ? '加载更多…' : '还有更多' }}</span>
      </div>
    </template>
    <div v-if="detail || detailBusy" class="mask" @click.self="closeDetail">
      <div class="dlg">
        <button type="button" class="dlg-close" aria-label="关闭" @click="closeDetail">×</button>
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
    </div>
  </ToolShell>
</template>

<style scoped>
.tools { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; padding: 0 4px; }
.tabs { display: flex; gap: 6px; }
.tab { padding: 6px 12px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 12px; }
.tab.on { background: var(--accent); border-color: var(--accent); color: #fff; }
.btn { padding: 8px 14px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 12px; }
.btn.primary { background: var(--accent); border-color: var(--accent); color: #fff; }
.btn:disabled, .tab:disabled { opacity: 0.55; }
.muted { font-size: 12px; color: var(--muted); }
.hint { margin: 0 16px; font-size: 12px; color: var(--muted); }
.empty { padding: 40px 16px; text-align: center; color: var(--muted); }
.grid { display: grid; gap: 12px; padding: 12px 16px 16px; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); }
.card { border: 1px solid var(--border); border-radius: 10px; background: var(--surface); overflow: hidden; cursor: pointer; }
.card:hover { box-shadow: var(--shadow); }
.card img { width: 100%; aspect-ratio: 460 / 215; object-fit: cover; display: block; background: var(--surface-2); }
.body { padding: 10px 12px 12px; display: flex; flex-direction: column; gap: 6px; }
.name { font-size: 14px; font-weight: 600; }
.meta { font-size: 12px; color: var(--muted); display: flex; gap: 10px; flex-wrap: wrap; }
.meta :deep(.price-text), .muted :deep(.price-text) { display: inline-flex; }
.orig { text-decoration: line-through; }
.orig :deep(.now) { font-weight: 400; }
.more { padding: 8px 16px 16px; text-align: center; }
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
