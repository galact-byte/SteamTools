<script setup>
import { computed, ref, watch } from 'vue'
import { GetHumbleBundleDetail, PeekHumbleBundleDetail } from '../../wailsjs/go/main/App'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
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
const selected = ref('')
const bundle = computed(() => items.value.find(b => b.path === selected.value) || items.value[0])
const detail = ref(null)
const detailBusy = ref(false)
const detailSeq = ref(0)
watch(() => bundle.value?.path, closeDetail, { flush: 'sync' })

function humbleCurrency(detail) {
  return (detail?.tiers || []).find(t => t.currency)?.currency || ''
}

function fmtWhen(s) {
  return String(s || '').replace('T', ' ')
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
  <div class="bundle-page" :aria-busy="loading || detailBusy">
    <div class="actions">
      <button type="button" class="btn sm" :disabled="loading" @click="emit('refresh')">{{ loading ? '正在刷新…' : '刷新捆绑' }}</button>
      <span>{{ formatUpdatedAgo(result?.cachedAt) }}</span>
    </div>
    <p v-if="error" role="alert">{{ error }}</p>
    <p v-if="result?.warning" role="status">{{ result.warning }}</p>
    <p v-if="!result && !loading && !error">无需账号与 Web API Key。刷新可查看 Humble 当前游戏捆绑，价格跟随站点地区。</p>
    <p v-if="result && !bundle">暂无游戏捆绑</p>
    <template v-if="bundle">
      <label>捆绑
        <select :value="bundle.path" @change="selected = $event.target.value">
          <option v-for="b in items" :key="b.machineName || b.path" :value="b.path">{{ b.name }}</option>
        </select>
      </label>
      <h3>{{ detail?.name || bundle.name }}</h3>
      <div class="actions">
        <button v-if="detail || detailBusy" type="button" class="btn sm" @click="closeDetail">收起档位</button>
        <button v-else type="button" class="btn sm" :disabled="!bundle.path" @click="openDetail(bundle)">查看档位</button>
        <button v-if="detail?.url" type="button" class="btn sm" @click="BrowserOpenURL(detail.url)">外部浏览器打开</button>
      </div>
      <p v-if="detailBusy" role="status">加载档位…</p>
      <p v-if="detail?.warning" role="status">{{ detail.warning }}</p>
      <dl>
        <div v-if="detail?.minPrice"><dt>最低价</dt><dd><PriceText v-bind="fxPriceProps(detail.minPrice, humbleCurrency(detail))" /></dd></div>
        <div v-if="detail?.msrp"><dt>总值</dt><dd><PriceText v-bind="fxPriceProps(detail.msrp, humbleCurrency(detail))" /></dd></div>
        <div v-if="detail?.endAt || bundle.endAt"><dt>截止</dt><dd>{{ fmtWhen(detail?.endAt || bundle.endAt) }}</dd></div>
        <div v-if="bundle.sold"><dt>已售</dt><dd>{{ bundle.sold }}</dd></div>
      </dl>
      <p v-if="detail && !detailBusy && !detail.tiers?.length">暂无档位信息</p>
      <section v-for="t in detail?.tiers" :key="t.id">
        <h4>
          <PriceText v-if="t.price" v-bind="fxPriceProps(t.price, t.currency || humbleCurrency(detail))" />
          {{ t.header }}
        </h4>
        <ul><li v-for="g in t.items" :key="g.machineName">{{ g.name }}</li></ul>
      </section>
      <p v-if="bundle.highlights?.length" class="highlights">{{ bundle.highlights.join(' · ') }}</p>
      <p v-if="bundle.blurb">{{ bundle.blurb }}</p>
      <img v-if="bundle.image" :key="bundle.image" :src="bundle.image" :alt="bundle.name" loading="lazy" @error="$event.target.hidden = true" />
    </template>
  </div>
</template>

<style scoped>
.bundle-page { color: var(--ink); overflow-wrap: anywhere; }
.actions, label, dl div { display: flex; align-items: center; gap: 8px; padding-block: 8px; }
.actions { flex-wrap: wrap; font-size: 12px; }
label, dl div, li { border-bottom: 1px solid var(--line); }
select { margin-left: auto; min-width: 0; width: 64%; text-overflow: ellipsis; color: var(--ink); background: var(--paper); border-color: var(--line); }
h3, h4 { margin: 12px 0 4px; }
h4 { color: var(--page-accent); }
h4 :deep(.price-text) { display: inline-flex; }
dl, ul { list-style: none; margin: 0; padding: 0; }
dt { flex: none; }
dd { margin-left: auto; text-align: right; font-weight: 600; }
li { padding-block: 10px; }
p { line-height: 1.6; margin-block: 8px; }
.highlights { color: var(--pine); font-weight: 600; }
img { width: 100%; aspect-ratio: 616 / 353; object-fit: contain; }
</style>
