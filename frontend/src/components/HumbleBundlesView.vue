<script setup>
import { computed, ref } from 'vue'
import { GetHumbleBundleDetail, PeekHumbleBundleDetail } from '../../wailsjs/go/main/App'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import ToolShell from './ToolShell.vue'
import PriceText from './PriceText.vue'
import { fxPriceProps } from '../utils/storePrices.js'
import { formatUpdatedAgo } from '../utils/queryCache.js'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
})
const emit = defineEmits(['refresh', 'toast'])

const items = computed(() => props.result?.items || [])
const detail = ref(null)
const detailBusy = ref(false)
const detailSeq = ref(0)

function cacheHint() {
  return formatUpdatedAgo(props.result?.cachedAt)
}

function humbleCurrency(detail) {
  return (detail?.tiers || []).find(t => t.currency)?.currency || ''
}

function fmtWhen(s) {
  return String(s || '').replace('T', ' ')
}

function openUrl(url) {
  if (url) BrowserOpenURL(url)
}

function closeDetail() {
  detailSeq.value += 1
  detail.value = null
  detailBusy.value = false
}

async function openDetail(item) {
  const path = item?.path
  if (!path) return
  const seq = ++detailSeq.value
  detailBusy.value = true
  detail.value = { name: item.name, path }
  try {
    const peek = await PeekHumbleBundleDetail(path)
    if (seq !== detailSeq.value) return
    if (peek?.tiers?.length && !peek.cacheExpired) {
      detail.value = peek
      return
    }
    if (peek?.name) detail.value = peek
    const data = await GetHumbleBundleDetail(path)
    if (seq !== detailSeq.value) return
    detail.value = data
  } catch (e) {
    if (seq !== detailSeq.value) return
    emit('toast', e?.message || String(e))
    if (!detail.value?.tiers?.length) detail.value = null
  } finally {
    if (seq === detailSeq.value) detailBusy.value = false
  }
}
</script>

<template>
  <ToolShell
    :loading="loading"
    :error="error"
    :has-result="!!result"
    empty-icon="gift"
    empty-title="Humble 游戏捆绑"
    empty-description="无需账号与 Web API Key。读取 Humble 当前 /games 捆绑，价格跟随站点地区。"
  >
    <template #toolbar>
      <div class="tools">
        <button type="button" class="btn primary" :disabled="loading" @click="emit('refresh')">刷新捆绑</button>
        <span v-if="cacheHint()" class="muted">{{ cacheHint() }}</span>
      </div>
    </template>
    <template v-if="result">
      <p v-if="result.warning" class="hint">{{ result.warning }}</p>
      <div v-if="!items.length" class="empty">暂无游戏捆绑</div>
      <div v-else class="grid">
        <article v-for="b in items" :key="b.machineName || b.path" class="card" @click="openDetail(b)">
          <img v-if="b.image" :src="b.image" :alt="b.name" loading="lazy" />
          <div class="body">
            <div class="name">{{ b.name }}</div>
            <div v-if="b.highlights?.length" class="chips">
              <span v-for="h in b.highlights" :key="h" class="chip">{{ h }}</span>
            </div>
            <div class="meta">
              <span v-if="b.endAt">截止 {{ fmtWhen(b.endAt) }}</span>
              <span v-if="b.sold">已售 {{ b.sold }}</span>
            </div>
            <p v-if="b.blurb" class="blurb">{{ b.blurb }}</p>
          </div>
        </article>
      </div>
    </template>
    <div v-if="detail || detailBusy" class="mask" @click.self="closeDetail">
      <div class="dlg">
        <button type="button" class="dlg-close" aria-label="关闭" @click="closeDetail">×</button>
        <div v-if="detailBusy && !detail?.tiers?.length" class="muted">加载档位…</div>
        <template v-else-if="detail">
          <h3>{{ detail.name }}</h3>
          <p class="muted">
            <span v-if="detail.minPrice">最低 <PriceText v-bind="fxPriceProps(detail.minPrice, humbleCurrency(detail))" /></span>
            <span v-if="detail.msrp"> · 总值 <PriceText v-bind="fxPriceProps(detail.msrp, humbleCurrency(detail))" /></span>
            <span v-if="detail.endAt"> · 截止 {{ fmtWhen(detail.endAt) }}</span>
          </p>
          <section v-for="t in detail.tiers" :key="t.id" class="tier">
            <h4>
              <PriceText v-if="t.price" v-bind="fxPriceProps(t.price, t.currency || humbleCurrency(detail))" />
              <template v-else>{{ t.header }}</template>
              <span v-if="t.header && t.price" class="muted"> {{ t.header }}</span>
            </h4>
            <ul>
              <li v-for="g in t.items" :key="g.machineName">{{ g.name }}</li>
            </ul>
          </section>
          <button type="button" class="btn" @click="openUrl(detail.url)">外部浏览器打开</button>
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
.muted :deep(.price-text), h4 :deep(.price-text) { display: inline-flex; }
.hint { margin: 0 16px; font-size: 12px; color: var(--muted); }
.empty { padding: 40px 16px; text-align: center; color: var(--muted); }
.grid { display: grid; gap: 12px; padding: 12px 16px 16px; grid-template-columns: repeat(auto-fill, minmax(240px, 1fr)); }
.card { border: 1px solid var(--border); border-radius: 10px; background: var(--surface); overflow: hidden; cursor: pointer; }
.card:hover { box-shadow: var(--shadow); }
.card img { width: 100%; aspect-ratio: 616 / 353; object-fit: cover; display: block; background: var(--surface-2); }
.body { padding: 10px 12px 12px; display: flex; flex-direction: column; gap: 6px; }
.name { font-size: 14px; font-weight: 600; }
.chips { display: flex; flex-wrap: wrap; gap: 6px; }
.chip { font-size: 11px; padding: 2px 8px; border-radius: 999px; border: 1px solid var(--border); color: var(--muted); }
.meta { font-size: 12px; color: var(--muted); display: flex; gap: 10px; flex-wrap: wrap; }
.blurb { margin: 0; font-size: 12px; color: var(--muted); line-height: 1.45; display: -webkit-box; -webkit-line-clamp: 3; line-clamp: 3; -webkit-box-orient: vertical; overflow: hidden; }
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
.tier h4 { margin: 0 0 6px; font-size: 13px; }
.tier ul { margin: 0; padding-left: 18px; font-size: 13px; }
</style>
