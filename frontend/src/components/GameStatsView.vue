<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { ExportTableSheetsXLSX } from '../../wailsjs/go/main/App'
import { useQueryHotkey } from '../composables/useAppConfirm.js'
import { readQueryCache } from '../utils/queryCache.js'
import { missingGenreIdsFromMap } from '../utils/genreCache.js'
import { ownedGenreJob, ensureGenreHooks, peekGenreCache, failedGenreIds, peekGenreFallbacks } from '../utils/genreEnrich.js'
import { fxEnabled, fxUnify } from '../composables/useFx.js'
import { logExport } from '../utils/errorLog.js'
import {
  ensureOwnedEnrichHooks, overlayOwnedGame, peekStoreCache, peekReviewCache,
  peekStoreFallbacks, peekReviewFallbacks, failedStoreIds, failedReviewIds, storeItemOf, reviewItemOf,
} from '../utils/ownedEnrich.js'
import { accountExtraCcs } from '../utils/familyLibrary.js'
import { storeCC } from '../utils/regions.js'
import { enqueueStoreTask, enqueueReviewTask, enqueueGenreTask } from '../utils/enrichTasks.js'
import { computeLibraryStats, buildStatsSheets, matchLastPlayed, LAST_PLAYED_BUCKETS, SLEEPING_BUCKET_ID } from '../utils/libraryStats.js'
import { displayAppName, realAppName } from '../utils/storePrices.js'
import AppIdLink from './AppIdLink.vue'
import StatsLeaves from './StatsLeaves.vue'
import StatsBars from './StatsBars.vue'
import StatsTagCloud from './StatsTagCloud.vue'
import AccountSelect from './AccountSelect.vue'

const props = defineProps({
  ownedResult: { type: Object, default: null },
  ownedLoading: { type: Boolean, default: false },
  ownedError: { type: String, default: '' },
  accounts: { type: Array, default: () => [] },
  activeId: { type: String, default: '' },
  steamId: { type: String, default: '' },
  region: { type: String, default: 'CN' },
  singleResult: { type: Object, default: null },
  singleLoading: { type: Boolean, default: false },
  singleError: { type: String, default: '' },
  initialAppId: { type: String, default: '' },
})
const emit = defineEmits(['navigate', 'change-account', 'refresh-owned', 'query-single', 'open-owned', 'toast'])
const appId = ref(props.initialAppId)
const singleInput = ref(null)
watch(() => props.steamId, () => { appId.value = props.initialAppId })
watch(() => props.initialAppId, id => { if (!appId.value) appId.value = id })
watch(useQueryHotkey(), () => { if (singleInput.value) submitSingle() })
function submitSingle() {
  const id = Number(appId.value)
  if (!props.singleLoading && Number.isSafeInteger(id) && id > 0) emit('query-single', id)
}

const computing = ref(false)
const cc = computed(() => storeCC(props.region || 'CN'))
const rawGames = computed(() => props.ownedResult?.games || readQueryCache('owned', props.steamId)?.data?.games || [])
const ids = computed(() => rawGames.value.map(g => g.appId))
const games = computed(() => rawGames.value.map(g => overlayOwnedGame(g, true, true, cc.value)))
const stats = computed(() => computeLibraryStats(games.value, ownedGenreJob.map, { fxOn: fxEnabled.value, unify: fxUnify.value }))
const sleepingLabel = LAST_PLAYED_BUCKETS.find(b => b.id === SLEEPING_BUCKET_ID)?.label || '半年以上'
const activity = computed(() => stats.value.lastPlayed.map(bucket => {
  const examples = []
  for (const game of games.value) {
    if (matchLastPlayed(game, bucket)) examples.push(game)
    if (examples.length === Math.min(8, bucket.count)) break
  }
  return { ...bucket, examples }
}))

let peekSeq = 0
async function peekAll() {
  const seq = ++peekSeq
  const list = ids.value
  const region = cc.value
  computing.value = list.length >= 1000
  if (!list.length) return
  const extra = accountExtraCcs(props.accounts)
  try {
    await Promise.all([peekStoreCache(list, region), peekReviewCache(list, region), peekGenreCache(list, region)])
    if (seq !== peekSeq) return
    await peekStoreFallbacks(list, extra, region)
    await peekReviewFallbacks(list, extra, region)
    await peekGenreFallbacks(list, extra, region)
    if (seq === peekSeq) return true
  } catch (error) {
    if (seq === peekSeq) emit('toast', error?.message || String(error))
  } finally {
    if (seq === peekSeq) computing.value = false
  }
}
watch([() => props.steamId, ids, cc], peekAll, { immediate: true })
onMounted(() => {
  ensureOwnedEnrichHooks()
  ensureGenreHooks()
})
async function recomputeFromCache() {
  if (await peekAll()) emit('toast', '已按本地缓存重新计算统计')
}

const store = computed(() => ({
  label: '商店信息（含标签）',
  ready: ids.value.filter(id => {
    const it = storeItemOf(id, cc.value)
    return it && !it.priceFailed && !it.pending
  }).length,
  failed: failedStoreIds(ids.value, cc.value).length,
  enqueue: enqueueStoreTask,
}))
const reviews = computed(() => ({
  label: '评测数据',
  ready: ids.value.filter(id => {
    const it = reviewItemOf(id, cc.value)
    return it && !it.reviewFailed && !it.pending
  }).length,
  failed: failedReviewIds(ids.value, cc.value).length,
  enqueue: enqueueReviewTask,
}))
const tags = computed(() => ({
  label: '商店信息（含标签）', ready: stats.value.tagged,
  missing: missingGenreIdsFromMap(ids.value, ownedGenreJob.map).length,
  failed: failedGenreIds(ids.value).length, enqueue: enqueueStoreTask, retry: enqueueGenreTask,
}))
function coverage(section) {
  if (section === 'value') return store.value
  if (section === 'reviews') return reviews.value
  if (section === 'tags') return tags.value
}
function enrich(info, failedOnly = false) {
  const enqueue = failedOnly && info.retry ? info.retry : info.enqueue
  if (!failedOnly && ids.value.length >= 500) emit('toast', '游戏数量较多，补全预计耗时1-2分钟，请耐心等待')
  const ccById = {}
  for (const id of ids.value) if (Number(id) > 0) ccById[id] = cc.value
  return enqueue(props.activeId, ids.value.slice(), props.region || 'CN', {
    extraCcs: accountExtraCcs(props.accounts), accounts: props.accounts, ccById, failedOnly,
  })
}
function openOwned(filter) {
  emit('open-owned', filter)
}
function openGame(appId, extra = {}) {
  openOwned({ ...extra, appId, search: String(appId) })
}
function openGenre(item) {
  openOwned({ genre: item.label || item.id })
}
async function exportReport() {
  if (!rawGames.value.length) return
  try {
    const path = await ExportTableSheetsXLSX({
      fileName: 'library_stats.xlsx',
      sheets: buildStatsSheets(stats.value, {
        account: props.accounts.find(a => a.id === props.activeId)?.label || '',
        region: props.region || 'CN', exportedAt: new Date().toISOString(),
      }),
    })
    if (path) {
      logExport('gamestats', 'Excel', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('gamestats', 'Excel', false, e)
    emit('toast', e?.message || String(e))
  }
}
</script>

<template>
  <StatsLeaves :steam-id="steamId" :count="rawGames.length" @navigate="emit('navigate', $event)">
    <template #actions>
      <button class="btn" :disabled="ownedLoading || computing || !rawGames.length" @click="recomputeFromCache">按缓存重算</button>
      <button class="btn" :disabled="ownedLoading || !activeId" @click="emit('refresh-owned')">{{ ownedLoading ? '刷新中…' : '从 Steam 刷新游戏库' }}</button>
    </template>
    <template #default="{ section }">
      <template v-if="section === 'single'">
        <form @submit.prevent="submitSingle">
          <label for="stats-id">游戏编号</label>
          <input id="stats-id" ref="singleInput" v-model.trim="appId" inputmode="numeric" pattern="[0-9]+" placeholder="例如 730" required />
          <button class="btn primary" :disabled="singleLoading || !(Number(appId) > 0)">查询统计</button>
        </form>
        <p>部分游戏未开放统计 API，可能无法查询。</p>
        <p v-if="singleLoading" role="status">正在查询…</p>
        <p v-else-if="singleError" role="alert">查询失败：{{ singleError }}</p>
        <p v-else-if="!singleResult">输入游戏编号后查询该游戏的官方统计项。</p>
        <template v-else>
          <p v-if="singleResult.warning">{{ singleResult.warning }}</p>
          <h3><AppIdLink :id="singleResult.appId" /> · {{ realAppName(singleResult.gameName) || '游戏统计' }} · {{ singleResult.count }} 项</h3>
          <p v-if="!singleResult.stats?.length">无统计数据</p>
          <div v-for="s in singleResult.stats" :key="s.name" class="line"><code>{{ s.name }}</code><strong>{{ s.value }}</strong></div>
        </template>
      </template>
      <p v-else-if="!accounts.length">暂无账号，请先在账号管理中添加账号。</p>
      <p v-else-if="ownedLoading && !rawGames.length" role="status">正在加载游戏库…</p>
      <p v-else-if="!rawGames.length && ownedError" role="alert">游戏库加载失败：{{ ownedError }}</p>
      <p v-else-if="!rawGames.length">暂无游戏库数据，点击「从 Steam 刷新游戏库」加载当前账号的游戏。</p>
      <p v-else-if="computing" role="status">正在计算 {{ rawGames.length }} 款游戏的统计…</p>
      <template v-else>
        <p v-if="ownedError" role="alert">刷新失败，显示缓存数据：{{ ownedError }}</p>
        <template v-for="info in [coverage(section)]" :key="section">
          <div v-if="info && (info.ready < ids.length || info.failed || info.missing)" class="enrich">
            <span v-if="section === 'tags'">还有 {{ info.missing }} 款缺少标签</span>
            <span v-else>已补全 {{ info.ready }} / {{ ids.length }}</span>
            <button class="btn primary" @click="enrich(info)">{{ info.ready ? '继续补全' : `补全${info.label}` }}</button>
            <button v-if="info.failed" class="btn" @click="enrich(info, true)">重试失败项（{{ info.failed }}）</button>
          </div>
        </template>
        <template v-if="section === 'value' && stats.value.storeReady">
          <div class="estimate">当前折后合计<strong>{{ stats.value.currentText }}</strong>{{ stats.value.currentHint }}</div>
          <div class="line">原价合计<strong>{{ stats.value.initialText }} <small>{{ stats.value.initialHint }}</small></strong></div>
          <div class="line">平均单款价格<strong>{{ stats.value.avgText }} <small>{{ stats.value.avgHint || '按已补全条目计算' }}</small></strong></div>
          <button class="line" @click="openOwned({ discountOnly: true, showStore: true })">折扣游戏<strong>{{ stats.value.discountCount }} 款 · {{ stats.value.discountPct }}</strong></button>
          <p class="notice">估值仅供参考，实际以 Steam 结算为准。</p>
        </template>
        <p v-else-if="section === 'value'">暂无可用于估值的价格数据。</p>
        <template v-else-if="section === 'tags' && stats.tagged">
          <StatsBars :items="stats.typeBars" :total="rawGames.length" @select="openGenre" />
          <h3>热门标签 Top 15</h3>
          <StatsTagCloud :items="stats.tagCloud" @select="openGenre" />
        </template>
        <template v-else-if="section === 'activity'">
          <StatsBars :items="activity" :total="rawGames.length" @select="openOwned({ lastPlayedBucket: $event.id })">
            <template #default="{ item }">
              <div class="examples">
                <button v-for="game in item.examples" :key="game.appId" @click="openGame(game.appId)">{{ displayAppName(game) }}</button>
              </div>
            </template>
          </StatsBars>
          <h3>沉睡游戏 Top 10</h3>
          <p>{{ sleepingLabel }}未游玩，按时长从高到低</p>
          <p v-if="!stats.sleeping.length">没有符合条件的游戏。</p>
          <div v-for="g in stats.sleeping" :key="g.appId" class="line">
            <AppIdLink plain :id="g.appId" @copied="emit('toast', `已复制游戏编号 ${$event}`)">{{ g.name }}</AppIdLink>
            <button @click="openGame(g.appId, { lastPlayedBucket: SLEEPING_BUCKET_ID })">{{ g.lastPlayed }} · {{ g.text }}</button>
          </div>
          <button class="line" @click="openOwned({ unplayedFree: true, showStore: true })">未玩过的免费游戏（按商店信息）<strong>{{ stats.gifts.zeroFree }}</strong></button>
          <button class="line" @click="openOwned({ unplayedPaid: true, showStore: true })">未玩过的付费游戏<strong>{{ stats.gifts.zeroPaid }}</strong></button>
          <button class="line" @click="openOwned({ maxPlaytime: 1 })">未玩过占比<strong>{{ stats.gifts.zeroPct }} · {{ stats.gifts.zeroCount }} 款</strong></button>
        </template>
        <template v-else-if="section === 'reviews' && reviews.ready">
          <StatsBars :items="stats.reviewTiers" :total="stats.reviewed" @select="openOwned({ reviewTier: $event.label, showReviews: true })" />
          <h3>好评率 Top 10</h3>
          <StatsBars :items="stats.reviewRateTop.map(r => ({ ...r, text: r.percent }))" :total="100" @select="openGame($event.appId)" />
          <h3>评测总数 Top 10</h3>
          <StatsBars :items="stats.reviewCountTop.map(r => ({ ...r, text: String(r.reviews) }))" :total="stats.reviewCountTop[0]?.reviews" @select="openGame($event.appId)" />
        </template>
        <template v-else-if="section === 'overview'">
          <AccountSelect :accounts="accounts" :model-value="activeId" @change="emit('change-account', $event)" />
          <div class="line">游戏总数<strong>{{ stats.overview.total }}</strong></div>
          <div class="line">总游玩时长<strong>{{ stats.overview.totalPlaytimeText }}</strong></div>
          <div class="line">平均单款时长<strong>{{ stats.overview.avgPlaytimeText }}</strong></div>
          <button class="line" @click="openOwned({ dlcOnly: true })">追加内容<strong>{{ stats.overview.dlcCount }}</strong></button>
          <button class="line" @click="openOwned({ maxPlaytime: 1 })">未玩过<strong>{{ stats.overview.zeroCount }} 款 · {{ stats.overview.zeroPct }}</strong></button>
          <button class="line" @click="openOwned({ lastPlayedBucket: 'lp-7d' })">近 7 天游玩数<strong>{{ stats.overview.recent7 }}</strong></button>
        </template>
        <template v-else-if="section === 'hours'">
          <h3>游玩时长 Top 10</h3>
          <StatsBars :items="stats.topPlaytime.map(r => ({ ...r, text: `${r.text} · ${r.share}` }))" :total="stats.overview.totalMinutes" @select="openGame($event.appId)" />
          <h3>时长区间分布</h3>
          <StatsBars :items="stats.playtimeBuckets" :total="rawGames.length" @select="openOwned({ minPlaytime: $event.min, maxPlaytime: $event.max === Infinity ? 0 : $event.max })" />
        </template>
      </template>
    </template>
    <template #footer>
      <button class="btn primary" :disabled="computing || !rawGames.length" @click="exportReport">导出统计报告</button>
    </template>
  </StatsLeaves>
</template>

<style scoped>
.line, .enrich, form, .examples { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.line { width: 100%; min-height: 44px; justify-content: space-between; border-bottom: 1px solid var(--line); color: var(--ink); }
.line > *, .estimate, p, .examples button, h3 { min-width: 0; max-width: 100%; overflow-wrap: anywhere; }
.line small { display: block; font-weight: normal; text-align: right; }
button.line:hover, .line button, .examples button { color: var(--page-accent); }
.examples button { min-height: 44px; font-weight: bold; }
.examples button:hover, .line button:hover { text-decoration: underline; }
.enrich, form { margin-block: 8px; }
form input { flex: 1; min-width: 80px; }
h3 { margin: 16px 0 8px; font-size: 1em; }
p { margin: 12px 0; }
.estimate, .notice { padding: 16px; background: color-mix(in srgb, var(--gold) 36%, var(--paper)); color: var(--ink); }
.estimate { margin: 16px 8px; text-align: center; transform: rotate(-1.5deg); box-shadow: 1px 3px 5px var(--line); }
.estimate strong { display: block; font: bold clamp(22px, 3vw, 36px)/1.5 var(--title); color: var(--page-accent); }
.notice { border-left: 3px solid var(--gold); }
</style>
