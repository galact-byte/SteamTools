<script setup>
import { computed, ref } from 'vue'
import { GetHumbleBundleDetail, PeekHumbleBundleDetail } from '../../wailsjs/go/main/App'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import ToolReader from './ToolReader.vue'
import PriceText from './PriceText.vue'
import { bundleTiers } from '../utils/toolReader.js'
import { fxPriceProps } from '../utils/storePrices.js'
import { formatUpdatedAgo } from '../utils/queryCache.js'

const props = defineProps({ result: Object, loading: Boolean, error: String })
const emit = defineEmits(['refresh', 'toast'])
const search = ref('')
const items = computed(() => {
  const q = search.value.trim().toLowerCase()
  return (props.result?.items || []).filter(b => !q || [b.name, b.blurb, ...(b.highlights || [])].some(s => s?.toLowerCase().includes(q)))
})
const detail = ref(null)
const busy = ref(false)
const failure = ref('')
const tier = ref(0)
const tiers = computed(() => bundleTiers(detail.value?.tiers))
const currency = computed(() => tiers.value.find(t => t.currency)?.currency || '')
function deadline(value) {
  const time = new Date(value)
  return Number.isNaN(time.getTime()) ? value : time.toLocaleString('zh-CN', { dateStyle: 'medium', timeStyle: 'short' })
}
let detailSeq = 0
async function openDetail(item) {
  const seq = ++detailSeq
  const path = item?.path
  tier.value = 0
  failure.value = ''
  detail.value = null
  busy.value = !!path
  if (!path) return
  try {
    const peek = await PeekHumbleBundleDetail(path)
    if (seq !== detailSeq) return
    if (peek?.tiers?.length) {
      detail.value = peek
      if (!peek.cacheExpired) return
    }
    const data = await GetHumbleBundleDetail(path)
    if (seq !== detailSeq) return
    detail.value = data
    if (tier.value >= tiers.value.length) tier.value = 0
  } catch (e) {
    if (seq === detailSeq) failure.value = e?.message || String(e)
  } finally {
    if (seq === detailSeq) busy.value = false
  }
}
</script>

<template>
  <ToolReader kind="humble" title="Humble 捆绑" :rows="items" :image="row => row.image" :loading="loading"
    :error="error" :warning="result?.warning" :filtered="!!search" @select="openDetail" @refresh="emit('refresh')">
    <template #filters>
      <input v-model="search" type="search" aria-label="搜索捆绑" placeholder="搜索捆绑或游戏" />
      <small>{{ formatUpdatedAgo(result?.cachedAt) }} · 价格跟随站点地区</small>
    </template>
    <template #default="{ row }">
      <h3>{{ detail?.name || row.name }}</h3>
      <div class="market-caption">
        <small>购买档位 {{ currency }}</small>
        <small v-if="detail?.endAt || row.endAt">截止 {{ deadline(detail?.endAt || row.endAt) }}</small>
      </div>
      <p v-if="busy" role="status">加载档位…</p>
      <p v-if="failure" role="alert">{{ failure }} <button class="outlet" @click="openDetail(row)">重试</button></p>
      <p v-if="detail?.warning" role="status">{{ detail.warning }}</p>
      <p v-if="!tiers.length && !busy && !failure">暂无档位信息</p>
      <div class="choices tiers" role="group" aria-label="购买档位及总项数">
        <button v-for="(t, i) in tiers" :key="t.id || i" :aria-pressed="tier === i" @click="tier = i">
          <PriceText v-if="t.price" v-bind="fxPriceProps(t.price, t.currency || currency)" />
          <template v-else>{{ t.header }}</template> · {{ t.games.length }} 项
        </button>
      </div>
      <div aria-live="polite">
        <p v-for="g in tiers[tier]?.games" :key="g.machineName || g.name" class="bundle-line">
          {{ g.name }}<span v-if="g.added" class="tier-new" title="比上一档新增">新增</span>
        </p>
      </div>
      <div v-if="detail?.msrp" class="numbers">总值 <PriceText v-bind="fxPriceProps(detail.msrp, currency)" /></div>
      <div v-if="detail?.minPrice" class="numbers">最低价 <PriceText v-bind="fxPriceProps(detail.minPrice, currency)" /></div>
      <div v-if="row.sold" class="numbers">已售 <b>{{ row.sold }}</b></div>
      <p v-if="row.highlights?.length">{{ row.highlights.join(' · ') }}</p>
      <p>{{ row.blurb }}</p>
      <button v-if="detail?.url || row.url" class="outlet" @click="BrowserOpenURL(detail?.url || row.url)">Humble 商店 ↗</button>
    </template>
  </ToolReader>
</template>
