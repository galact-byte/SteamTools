<script setup>
import { computed, ref, onMounted } from 'vue'
import { useInfiniteScroll } from '../composables/useInfiniteScroll.js'
import { GetDlsiteList, GetDlsiteProduct, PeekDlsiteList, PeekDlsiteProduct } from '../../wailsjs/go/main/App'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import ToolShell from './ToolShell.vue'
import PriceText from './PriceText.vue'
import { fxPriceProps } from '../utils/storePrices.js'
import { useAppConfirm } from '../composables/useAppConfirm.js'
import { egg, setAdultAck, setLabNav } from '../utils/egg.js'
import { formatUpdatedAgo } from '../utils/queryCache.js'

const emit = defineEmits(['leave', 'toast'])
const { confirm } = useAppConfirm()

const SITES = [
  { id: 'maniax', label: '成人同人' },
  { id: 'home', label: '全年龄同人' },
  { id: 'pro', label: '商业' },
  { id: 'books', label: '电子书' },
  { id: 'girls', label: '女性向' },
  { id: 'soft', label: '全年龄游戏' },
]
const KINDS = [
  { id: 'new', label: '新作' },
  { id: 'ranking', label: '排行' },
  { id: 'search', label: '搜索' },
  { id: 'lookup', label: '查号' },
]
const RANKS = [
  { id: 'day', label: '日榜' },
  { id: 'week', label: '周榜' },
  { id: 'month', label: '月榜' },
  { id: 'total', label: '总榜' },
]
const ORDERS = [
  { id: 'release', label: '发售' },
  { id: 'dl_d', label: '热销' },
  { id: 'rate', label: '评分' },
  { id: 'price', label: '价格' },
]

const site = ref('maniax')
const kind = ref('new')
const rankTerm = ref('week')
const order = ref('release')
const keyword = ref('')
const lookup = ref('')
const circleId = ref('')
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
const kindTabs = computed(() => circleId.value
  ? [...KINDS, { id: 'circle', label: '社团' }]
  : KINDS)
const hasMore = computed(() => {
  if (!result.value) return false
  if (kind.value === 'lookup') return false
  return (result.value.page || 1) < (result.value.pages || 1)
})

function cacheHint() {
  return formatUpdatedAgo(result.value?.cachedAt)
}
function openUrl(url) {
  if (url) BrowserOpenURL(url)
}
function closeDetail() {
  detailSeq.value += 1
  detail.value = null
  detailBusy.value = false
}
function switchKind(id) {
  kind.value = id
  result.value = null
  error.value = ''
  closeDetail()
}
function queryOf(page) {
  const q = { kind: kind.value, site: site.value, term: '', order: '', page: page || 1 }
  if (kind.value === 'ranking') q.term = rankTerm.value
  if (kind.value === 'search') {
    q.term = keyword.value.trim()
    q.order = order.value
  }
  if (kind.value === 'circle') q.term = circleId.value
  if (kind.value === 'lookup') q.term = lookup.value.trim()
  return q
}
function mergeItems(prev, next) {
  const seen = new Set((prev || []).map(i => i.workNo))
  const extra = (next || []).filter(i => i.workNo && !seen.has(i.workNo))
  return [...(prev || []), ...extra]
}
function mergeList(prev, data) {
  return {
    ...data,
    items: mergeItems(prev?.items, data.items),
    cachedAt: prev?.cachedAt || data.cachedAt,
  }
}

async function enterList(nextKind, page, append) {
  if (nextKind) kind.value = nextKind
  const q = queryOf(page)
  if (q.kind === 'search' && !q.term) {
    emit('toast', '请输入搜索关键词')
    return
  }
  if (q.kind === 'lookup' && !q.term) {
    emit('toast', '请输入 RJ / VJ / BJ 番号')
    return
  }
  if (q.kind === 'circle' && !q.term) {
    emit('toast', '缺少社团 ID')
    return
  }
  const seq = ++listSeq.value
  if (!append) {
    closeDetail()
    loading.value = true
    error.value = ''
  } else {
    moreBusy.value = true
  }
  try {
    if (!append && page === 1) {
      const peek = await PeekDlsiteList(q)
      if (seq !== listSeq.value) return
      if (peek?.items?.length) {
        result.value = peek
        error.value = ''
        if (!peek.cacheExpired) return
      }
    }
    if (append) {
      const peek = await PeekDlsiteList(q)
      if (seq !== listSeq.value) return
      if (peek?.items?.length && !peek.cacheExpired) {
        result.value = mergeList(result.value, peek)
        return
      }
    }
    const data = await GetDlsiteList(q)
    if (seq !== listSeq.value) return
    if (append && result.value) result.value = mergeList(result.value, data)
    else result.value = data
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
  return enterList(kind.value, (result.value?.page || 1) + 1, true)
}
const { sentinel } = useInfiniteScroll(loadNextPage, { hasMore, busy: moreBusy, disabled: loading })

async function changeSite(id) {
  site.value = id
  if (kind.value === 'search' && !keyword.value.trim()) {
    result.value = null
    return
  }
  if (kind.value === 'lookup' && !lookup.value.trim()) {
    result.value = null
    return
  }
  await enterList(kind.value, 1, false)
}

async function openDetail(item) {
  const workNo = item?.workNo
  if (!workNo) return
  const seq = ++detailSeq.value
  detailBusy.value = true
  detail.value = { ...item }
  try {
    const peek = await PeekDlsiteProduct(workNo)
    if (seq !== detailSeq.value) return
    if (peek?.name && !peek.cacheExpired) {
      detail.value = peek
      return
    }
    if (peek?.name) detail.value = peek
    const data = await GetDlsiteProduct(workNo)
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

async function openCircle(makerId) {
  const id = String(makerId || '').trim()
  if (!id) return
  closeDetail()
  kind.value = 'circle'
  circleId.value = id
  await enterList('circle', 1, false)
}

function joinNames(arr) {
  return (arr || []).filter(Boolean).join('、')
}

onMounted(async () => {
  if (!egg.adultUnlock) {
    emit('leave')
    return
  }
  if (!egg.adultAck) {
    const ok = await confirm({
      title: '成人内容确认',
      message: '该分区读取 DLsite 公开商品页（默认成人同人 maniax），仅限年满 18 岁。\n不会登录你的账号，不含已购列表。确认后才会加载。',
    })
    if (!ok) {
      setLabNav('dlsite', false)
      emit('leave')
      return
    }
    setAdultAck(true)
  }
  ready.value = true
  try {
    await enterList('new', 1, false)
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
    empty-icon="inbox"
    empty-title="DLsite"
    empty-description="无需账号。浏览新作、排行、搜索与番号查询。不含登录与已购。"
    hint="数据来自 DLsite 公开页面与内部 JSON，无官方接口，可能变更或限流。"
  >
    <template #toolbar>
      <div class="tools">
        <select class="sel" :disabled="loading" :value="site" @change="changeSite($event.target.value)">
          <option v-for="s in SITES" :key="s.id" :value="s.id">{{ s.label }}</option>
        </select>
        <div class="tabs">
          <button
            v-for="k in kindTabs"
            :key="k.id"
            type="button"
            class="tab"
            :class="{ on: kind === k.id }"
            :disabled="loading"
            @click="k.id === 'search' || k.id === 'lookup' ? switchKind(k.id) : enterList(k.id, 1, false)"
          >{{ k.label }}</button>
        </div>
        <div v-if="kind === 'ranking'" class="tabs">
          <button
            v-for="r in RANKS"
            :key="r.id"
            type="button"
            class="tab"
            :class="{ on: rankTerm === r.id }"
            :disabled="loading"
            @click="rankTerm = r.id; enterList('ranking', 1, false)"
          >{{ r.label }}</button>
        </div>
        <form v-if="kind === 'search'" class="row" @submit.prevent="enterList('search', 1, false)">
          <input v-model="keyword" class="inp" type="search" placeholder="关键词" />
          <select v-model="order" class="sel">
            <option v-for="o in ORDERS" :key="o.id" :value="o.id">{{ o.label }}</option>
          </select>
          <button type="submit" class="btn primary" :disabled="loading">搜索</button>
        </form>
        <form v-if="kind === 'lookup'" class="row" @submit.prevent="enterList('lookup', 1, false)">
          <input v-model="lookup" class="inp" placeholder="RJ01234567，可逗号分隔" />
          <button type="submit" class="btn primary" :disabled="loading">查询</button>
        </form>
        <button
          v-if="kind === 'new' || kind === 'ranking' || kind === 'circle'"
          type="button"
          class="btn primary"
          :disabled="loading"
          @click="enterList(kind, 1, false)"
        >刷新</button>
        <span v-if="kind === 'circle' && circleId" class="muted">社团 {{ circleId }}</span>
        <span v-if="cacheHint()" class="muted">{{ cacheHint() }}</span>
      </div>
    </template>
    <template v-if="result">
      <p v-if="result.warning" class="hint">{{ result.warning }}</p>
      <div v-if="!items.length" class="empty">暂无条目</div>
      <div v-else class="grid">
        <article v-for="it in items" :key="it.workNo" class="card" @click="openDetail(it)">
          <img v-if="it.image" :src="it.image" :alt="it.name || it.workNo" loading="lazy" />
          <div class="body">
            <div class="name">{{ it.name || it.workNo }}</div>
            <div class="meta">
              <span v-if="it.rank">#{{ it.rank }}</span>
              <span v-if="it.discount" class="sale">{{ it.discount }}</span>
              <span v-if="it.price"><PriceText v-bind="fxPriceProps(it.price, 'JPY')" /></span>
              <span v-if="it.original && it.discount" class="orig">
                <PriceText v-bind="fxPriceProps(it.original, 'JPY')" />
              </span>
              <span v-if="it.rating">★ {{ it.rating }}</span>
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
          <img v-if="detail.image" class="cover" :src="detail.image" :alt="detail.name" />
          <h3>{{ detail.name || detail.workNo }}</h3>
          <p class="muted">{{ detail.workNo }}<template v-if="detail.workType"> · {{ detail.workType }}</template><template v-if="detail.age"> · {{ detail.age }}</template></p>
          <p class="muted">
            <span v-if="detail.price">现价 <PriceText v-bind="fxPriceProps(detail.price, 'JPY')" /></span>
            <span v-if="detail.original"> · 原价 <PriceText v-bind="fxPriceProps(detail.original, 'JPY')" /></span>
            <span v-if="detail.discount"> · {{ detail.discount }}</span>
            <span v-if="detail.rating"> · ★ {{ detail.rating }}<template v-if="detail.rateCount">（{{ detail.rateCount }}）</template></span>
            <span v-if="detail.dlCount"> · 下载 {{ detail.dlCount }}</span>
            <span v-if="detail.release"> · {{ detail.release }}</span>
          </p>
          <p v-if="detail.maker" class="muted">
            社团 {{ detail.maker }}
            <button v-if="detail.makerId" type="button" class="link" @click="openCircle(detail.makerId)">查看作品</button>
          </p>
          <p v-if="joinNames(detail.voiceBy)" class="muted">CV {{ joinNames(detail.voiceBy) }}</p>
          <p v-if="joinNames(detail.illustBy)" class="muted">插画 {{ joinNames(detail.illustBy) }}</p>
          <p v-if="joinNames(detail.scenarioBy)" class="muted">剧本 {{ joinNames(detail.scenarioBy) }}</p>
          <div v-if="detail.genres?.length" class="chips">
            <span v-for="g in detail.genres" :key="g" class="chip">{{ g }}</span>
          </div>
          <p v-if="detail.intro" class="intro">{{ detail.intro }}</p>
          <div v-if="detail.samples?.length" class="samples">
            <img v-for="s in detail.samples.slice(0, 6)" :key="s" :src="s" alt="" loading="lazy" />
          </div>
          <div class="actions">
            <button type="button" class="btn primary" @click="openUrl(detail.url)">打开 DLsite</button>
          </div>
        </template>
      </div>
    </div>
  </ToolShell>
</template>

<style scoped>
.tools { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; padding: 0 4px; }
.tabs { display: flex; gap: 6px; }
.row { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.tab { padding: 6px 12px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 12px; }
.tab.on { background: var(--accent); border-color: var(--accent); color: #fff; }
.btn { padding: 8px 14px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 12px; }
.btn.primary { background: var(--accent); border-color: var(--accent); color: #fff; }
.btn:disabled, .tab:disabled, .sel:disabled { opacity: 0.55; }
.sel, .inp { padding: 7px 10px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 12px; color: var(--text); }
.inp { min-width: 180px; }
.muted { font-size: 12px; color: var(--muted); }
.hint { margin: 0 16px; font-size: 12px; color: var(--muted); }
.empty { padding: 40px 16px; text-align: center; color: var(--muted); }
.grid { display: grid; gap: 12px; padding: 12px 16px 16px; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); }
.card { border: 1px solid var(--border); border-radius: 10px; background: var(--surface); overflow: hidden; cursor: pointer; }
.card:hover { box-shadow: var(--shadow); }
.card img { width: 100%; aspect-ratio: 1; object-fit: cover; display: block; background: var(--surface-2); }
.body { padding: 10px 12px 12px; display: flex; flex-direction: column; gap: 6px; }
.name { font-size: 13px; font-weight: 600; line-height: 1.35; display: -webkit-box; -webkit-line-clamp: 2; line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.meta { font-size: 12px; color: var(--muted); display: flex; gap: 8px; flex-wrap: wrap; }
.meta :deep(.price-text), .muted :deep(.price-text) { display: inline-flex; }
.orig { text-decoration: line-through; }
.orig :deep(.now) { font-weight: 400; }
.sale { color: var(--danger); font-weight: 600; }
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
.cover { width: 160px; height: 160px; object-fit: cover; border-radius: 8px; }
.intro { margin: 0; font-size: 13px; line-height: 1.55; }
.chips { display: flex; flex-wrap: wrap; gap: 6px; }
.chip { font-size: 11px; padding: 2px 8px; border-radius: 999px; border: 1px solid var(--border); color: var(--muted); }
.samples { display: grid; grid-template-columns: repeat(3, 1fr); gap: 6px; }
.samples img { width: 100%; aspect-ratio: 1; object-fit: cover; border-radius: 6px; background: var(--surface-2); }
.actions { display: flex; gap: 8px; flex-wrap: wrap; }
.link { border: none; background: none; color: var(--accent); padding: 0 4px; cursor: pointer; font-size: 12px; }
</style>
