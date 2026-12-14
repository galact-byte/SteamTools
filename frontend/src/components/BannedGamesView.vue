<script setup>
import { computed, ref, watch, onMounted } from 'vue'
import { useInfiniteScroll } from '../composables/useInfiniteScroll.js'
import { GetBannedGameDetail, GetBannedGames, PeekBannedGameDetail, PeekBannedGames } from '../../wailsjs/go/main/App'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import AppIdLink from './AppIdLink.vue'
import { useAppConfirm } from '../composables/useAppConfirm.js'
import { egg, setAdultAck, setLabNav } from '../utils/egg.js'
import { formatUpdatedAgo } from '../utils/queryCache.js'

const emit = defineEmits(['leave', 'toast'])
const confirm = useAppConfirm()

const PAGE = 48
const STATUSES = [
  { id: '', label: '全部', countKey: 'total' },
  { id: 'removed', label: '已移除', countKey: 'removed' },
  { id: 'unreleased', label: '未发行', countKey: 'unreleased' },
  { id: 'unpublished', label: '未发布', countKey: 'unpublished' },
  { id: 'delisted', label: '已下架', countKey: 'delisted' },
  { id: 'available', label: '仍在架', countKey: 'available' },
]
const STATUS_LABEL = {
  removed: '已移除',
  unreleased: '未发行',
  unpublished: '未发布',
  delisted: '已下架',
  available: '仍在架',
}

const result = ref(null)
const loading = ref(false)
const error = ref('')
const ready = ref(false)
const search = ref('')
const status = ref('')
const year = ref('')
const oldestFirst = ref(false)
const visibleLimit = ref(PAGE)
const detail = ref(null)
const detailBusy = ref(false)
const listSeq = ref(0)
const detailSeq = ref(0)
const preview = ref('')

const items = computed(() => result.value?.items || [])
const years = computed(() => {
  const set = new Set()
  for (const it of items.value) {
    const y = yearOf(it.date)
    if (y) set.add(y)
  }
  return [...set].sort((a, b) => b.localeCompare(a))
})
const filtered = computed(() => {
  let list = items.value
  const st = status.value
  if (st) list = list.filter(it => it.status === st)
  const y = year.value
  if (y) list = list.filter(it => yearOf(it.date) === y)
  const q = search.value.trim().toLowerCase()
  if (q) {
    list = list.filter(it => searchBlob(it).includes(q))
  }
  const dir = oldestFirst.value ? 1 : -1
  return [...list].sort((a, b) => (dateNum(a.date) - dateNum(b.date)) * dir)
})
const visible = computed(() => filtered.value.slice(0, visibleLimit.value))
const groups = computed(() => groupByDate(visible.value))
const hasMore = computed(() => visibleLimit.value < filtered.value.length)
const moreBusy = computed(() => false)

function cacheHint() {
  return formatUpdatedAgo(result.value?.cachedAt)
}
function statusLabel(s) {
  return STATUS_LABEL[s] || s || '未知'
}
function statusCount(key) {
  if (key === 'total') return result.value?.total || items.value.length || 0
  return Number(result.value?.[key]) || 0
}
function yearOf(d) {
  const m = String(d || '').match(/^(\d{4})-/)
  return m ? m[1] : ''
}
function dateNum(d) {
  const m = String(d || '').match(/^(\d{4})-(\d{2})-(\d{2})$/)
  if (!m) return 0
  return Number(m[1]) * 10000 + Number(m[2]) * 100 + Number(m[3])
}
function formatDate(d) {
  const m = String(d || '').match(/^(\d{4})-(\d{2})-(\d{2})$/)
  if (!m) return d || '更早'
  return `${m[1]}年${Number(m[2])}月${Number(m[3])}日`
}
function searchBlob(it) {
  return [
    it.name, it.developer, it.publisher, it.appId, it.notes,
    ...(it.altNames || []),
  ].join(' ').toLowerCase()
}
function groupByDate(rows) {
  const out = []
  let cur = null
  for (const it of rows) {
    const d = it.date || '更早'
    if (!cur || cur.date !== d) {
      cur = { date: d, items: [] }
      out.push(cur)
    }
    cur.items.push(it)
  }
  return out
}
function openUrl(url) {
  if (url) BrowserOpenURL(url)
}
function closeDetail() {
  detailSeq.value += 1
  detail.value = null
  detailBusy.value = false
  preview.value = ''
}
function hideBroken(e) {
  if (e?.target) e.target.style.display = 'none'
}
function httpLinks(list) {
  return (list || []).filter(u => /^https?:\/\//i.test(u) && !u.endsWith('.mpd') && !u.endsWith('.mp4'))
}
function mp4Videos(list) {
  return (list || []).filter(u => /\.mp4(\?|$)/i.test(u))
}

async function loadList(force) {
  const seq = ++listSeq.value
  closeDetail()
  loading.value = true
  error.value = ''
  try {
    if (!force) {
      const peek = await PeekBannedGames()
      if (seq !== listSeq.value) return
      if (peek?.items?.length) {
        result.value = peek
        error.value = ''
        if (!peek.cacheExpired) return
      }
    }
    const data = await GetBannedGames()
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

function loadNextPage() {
  if (!hasMore.value || loading.value) return
  visibleLimit.value += PAGE
}

const { sentinel } = useInfiniteScroll(loadNextPage, { hasMore, busy: moreBusy, disabled: loading })

async function openDetail(item) {
  const id = item?.id || (item?.appId ? String(item.appId) : '')
  if (!id) return
  const seq = ++detailSeq.value
  detailBusy.value = true
  detail.value = { ...item }
  preview.value = ''
  try {
    const peek = await PeekBannedGameDetail(id)
    if (seq !== detailSeq.value) return
    if (peek?.name && !peek.cacheExpired) {
      detail.value = peek
      return
    }
    if (peek?.name) detail.value = peek
    const data = await GetBannedGameDetail(id)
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

watch([search, status, year, oldestFirst], () => {
  visibleLimit.value = PAGE
})

onMounted(async () => {
  if (!egg.adultUnlock) {
    emit('leave')
    return
  }
  if (!egg.adultAck) {
    const ok = await confirm({
      title: '成人内容确认',
      message: '该分区读取 Steam 封禁下架公开目录（bannedgames.netlify.app），含被封禁、移除、下架游戏的截图与资料，仅限年满 18 岁。\n不会登录你的账号。确认后才会加载。',
    })
    if (!ok) {
      setLabNav('bannedgames', false)
      emit('leave')
      return
    }
    setAdultAck(true)
  }
  ready.value = true
  try {
    await loadList(false)
  } catch (e) {
    error.value = e?.message || String(e)
  }
})
</script>

<template>
  <div v-if="ready" class="shop-list">
    <div class="lab-list">
      <div class="tools">
        <input
          v-model="search"
          class="inp"
          type="search"
          aria-label="搜索名称、开发商、AppID"
          placeholder="搜索名称、开发商、AppID"
          :disabled="loading && !result"
        />
        <select aria-label="年份" class="sel" :value="year" :disabled="loading && !result" @change="year = $event.target.value">
          <option value="">全部年份</option>
          <option v-for="y in years" :key="y" :value="y">{{ y }}</option>
        </select>
        <button
          type="button"
          class="tab"
          :aria-pressed="oldestFirst"
          :disabled="loading && !result"
          @click="oldestFirst = !oldestFirst"
        >{{ oldestFirst ? '最早优先' : '最新优先' }}</button>
        <button type="button" class="btn primary" :disabled="loading" @click="loadList(true)">刷新</button>
        <span v-if="cacheHint()" class="muted">{{ cacheHint() }}</span>
      </div>
      <div class="choices">
        <button
          v-for="s in STATUSES"
          :key="s.id || 'all'"
          type="button"
          class="tab"
          :aria-pressed="status === s.id"
          :disabled="loading && !result"
          @click="status = s.id"
        >{{ s.label }} {{ statusCount(s.countKey) }}</button>
      </div>
    <p class="note-line">该分区含成人截图与资料，仅限年满 18 岁。无需账号，数据来自第三方爱好者站点，无官方接口。已下架游戏的商店页可能打不开。</p>
    <p v-if="loading" role="status">{{ result ? '正在刷新最新数据…' : '加载目录…' }}</p>
    <p v-if="error" role="alert">{{ error }}</p>
    <template v-if="result">
      <p v-if="result.warning" class="hint">{{ result.warning }}</p>
      <p class="hint">显示 {{ visible.length }} / {{ filtered.length }} 条<template v-if="filtered.length !== items.length">（已筛选）</template></p>
      <div v-if="!filtered.length" class="empty">没有匹配的条目</div>
      <div v-else class="groups">
        <section v-for="g in groups" :key="g.date" class="group">
          <h3>{{ formatDate(g.date) }}</h3>
          <div>
            <button type="button"
              v-for="it in g.items"
              :key="it.id"
              class="record"
              :class="'st-' + (it.status || 'unknown')"
              @click="openDetail(it)"
            >
              <img v-if="it.headerImage" :src="it.headerImage" alt="" loading="lazy" @error="hideBroken" />
              <span class="body">
                <strong>{{ it.name || it.appId || it.id }}</strong>
                <span class="meta">
                  <span class="badge">{{ statusLabel(it.status) }}</span>
                  <span v-if="it.developer">{{ it.developer }}</span>
                  <span v-if="it.appId">#{{ it.appId }}</span>
                </span>
              </span>
            </button>
          </div>
        </section>
      </div>
      <div v-if="hasMore" ref="sentinel" class="more">
        <span class="muted">还有 {{ filtered.length - visible.length }} 条</span>
      </div>
    </template>
    </div>
    <dialog v-if="detail || detailBusy" class="detail" aria-label="游戏详情" closedby="closerequest" @vue:mounted="v => v.el.show()" @close="closeDetail">
      <div class="detail-body">
        <form method="dialog"><button class="btn ghost">返回列表</button></form>
        <div v-if="detailBusy && !detail?.name" class="muted">加载详情…</div>
        <template v-else-if="detail">
          <h3>{{ detail.name }}</h3>
          <p v-if="detail.altNames?.length" class="muted">{{ detail.altNames.join(' · ') }}</p>
          <p class="muted">
            <span class="badge">{{ statusLabel(detail.status) }}</span>
            <span v-if="detail.date"> · {{ formatDate(detail.date) }}</span>
            <span v-if="detail.appId">
              · AppID
              <AppIdLink :id="detail.appId" @copied="emit('toast', '已复制游戏编号')" />
            </span>
          </p>
          <p v-if="detail.developer || detail.publisher" class="muted">
            <span v-if="detail.developer">开发 {{ detail.developer }}</span>
            <span v-if="detail.publisher && detail.publisher !== detail.developer"> · 发行 {{ detail.publisher }}</span>
          </p>
          <p v-if="detail.notes" class="intro">{{ detail.notes }}</p>
          <div v-if="detail.screenshots?.length" class="shots">
            <button v-for="(s, i) in detail.screenshots.slice(0, 12)" :key="s" type="button" :aria-label="`放大截图 ${i + 1}`" @click="preview = s">
              <img :src="s" alt="" loading="lazy" @error="$event.target.parentElement.hidden = true" />
            </button>
          </div>
          <div class="actions">
            <button v-if="detail.sourceUrl" type="button" class="btn" @click="openUrl(detail.sourceUrl)">打开原站条目</button>
            <button v-if="detail.steamUrl" type="button" class="btn primary" @click="openUrl(detail.steamUrl)">Steam 商店</button>
            <button
              v-for="u in httpLinks(detail.links)"
              :key="u"
              type="button"
              class="btn"
              @click="openUrl(u)"
            >{{ u.includes('steamdb.info') ? 'SteamDB' : (u.includes('steamcommunity.com') ? '社区中心' : '链接') }}</button>
            <button
              v-for="u in mp4Videos(detail.videos)"
              :key="u"
              type="button"
              class="btn"
              @click="openUrl(u)"
            >预告片</button>
          </div>
        </template>
      </div>
    </dialog>
    <dialog v-if="preview" class="preview" aria-label="截图预览" closedby="any" @vue:mounted="v => v.el.showModal()" @close="preview = ''">
      <form method="dialog"><button aria-label="关闭预览"><img :src="preview" alt="" /></button></form>
    </dialog>
  </div>
</template>

<style scoped>
.shop-list { --accent: color-mix(in srgb,var(--pine) 60%,var(--black)); --accent-hover: var(--black); color: var(--ink); overflow-wrap: anywhere; line-height: 1.55; font-size: 13px; }
.tools, .choices, .meta, .actions { display: flex; align-items: center; gap: 4px 8px; flex-wrap: wrap; }
.tab { padding: 0 4px; min-height: 44px; color: var(--pine); font-size: 12px; }
.tab[aria-pressed=true] { font-weight: bold; border-bottom: 2px solid var(--page-accent); }
.inp { min-width: 0; flex: 1 1 176px; }
.sel, .inp { max-width: 100%; background: var(--paper); color: var(--ink); border: 1px solid var(--line); }
.note-line { margin: 8px 0; padding: 8px; border-left: 3px solid var(--page-accent); background: color-mix(in srgb,var(--marker,var(--page-accent)) 32%,transparent); font-size: 12px; }
.choices { display: grid; grid-template-columns: repeat(auto-fit,minmax(84px,1fr)); }
.group h3 { margin: 12px 0 0; color: var(--pine); font-size: 13px; }
.record { display: flex; width: 100%; gap: 12px; align-items: center; padding: 12px 4px; border-bottom: 1px solid var(--line); white-space: normal; text-align: left; color: inherit; line-height: 1.5; }
.record:hover, .record:focus-visible, .tab:hover { background: var(--hover); }
.record img { width: 32%; aspect-ratio: 460/215; object-fit: cover; }
.body { flex: 1; min-width: 0; }
strong, h3 { font: bold 16px/1.4 var(--title); }
.meta, .muted, .hint { font-size: 12px; font-weight: 400; color: var(--pine); }
.badge { font-weight: bold; }
.st-removed .badge, [role=alert] { color: var(--page-accent); }
.st-available .badge { color: var(--success); }
.more { padding: 8px; text-align: center; }
.shop-list { height: 100%; }
.lab-list { height: 100%; overflow: auto; }
.shop-list:has(> .detail[open]) > .lab-list { display: none; }
.detail { position: static; width: 100%; height: 100%; overflow: auto; margin: 0; padding: 0; border: 0; background: transparent; color: inherit; }
.detail-body { display: grid; gap: 8px; grid-template-columns: minmax(0,1fr); }
.shots { display: grid; grid-template-columns: repeat(auto-fill, minmax(140px, 1fr)); gap: 8px; }
.shots button, .preview button { padding: 0; }
.shots img { width: 100%; aspect-ratio: 16 / 9; object-fit: cover; cursor: zoom-in; }
.preview { margin: auto; width: fit-content; max-height: 92vh; background: var(--paper); color: var(--ink); border: 1px solid var(--line); padding: 0; }
.preview img { max-width: 92vw; max-height: 90vh; object-fit: contain; cursor: zoom-out; }
</style>
