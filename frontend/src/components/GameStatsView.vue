<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { ExportTableSheetsXLSX } from '../../wailsjs/go/main/App'
import { useQueryHotkey } from '../composables/useAppConfirm.js'
import { readQueryCache } from '../utils/queryCache.js'
import { missingGenreIdsFromMap } from '../utils/genreCache.js'
import {
  ownedGenreJob,
  ensureGenreHooks,
  peekGenreCache,
  failedGenreIds,
} from '../utils/genreEnrich.js'
import { fxEnabled, fxUnify } from '../composables/useFx.js'
import { logExport } from '../utils/errorLog.js'
import {
  ensureOwnedEnrichHooks,
  overlayOwnedGame,
  peekStoreCache,
  peekReviewCache,
  peekStoreFallbacks,
  peekReviewFallbacks,
  failedStoreIds,
  failedReviewIds,
  storeItemOf,
  reviewItemOf,
} from '../utils/ownedEnrich.js'
import { peekGenreFallbacks } from '../utils/genreEnrich.js'
import { accountExtraCcs } from '../utils/familyLibrary.js'
import { storeCC } from '../utils/regions.js'
import { enqueueStoreTask, enqueueReviewTask, enqueueGenreTask } from '../utils/enrichTasks.js'
import {
  computeLibraryStats,
  buildStatsSheets,
  LAST_PLAYED_BUCKETS,
  SLEEPING_BUCKET_ID,
} from '../utils/libraryStats.js'
import EmptyState from './EmptyState.vue'
import AppIdLink from './AppIdLink.vue'
import { realAppName } from '../utils/storePrices.js'
import StatsPieChart from './StatsPieChart.vue'
import StatsHBarChart from './StatsHBarChart.vue'
import StatsVBarChart from './StatsVBarChart.vue'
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

const emit = defineEmits(['change-account', 'refresh-owned', 'query-single', 'open-owned', 'toast'])

const computing = ref(false)
const singleOpen = ref(false)
const appId = ref(props.initialAppId || '')
const queryTick = useQueryHotkey()
let peekSeq = 0

watch(() => props.initialAppId, (v) => {
  if (v && !appId.value) appId.value = v
}, { immediate: true })

watch(queryTick, () => {
  if (singleOpen.value) submitSingle()
})

const cachedOwned = computed(() => {
  const hit = readQueryCache('owned', props.steamId)
  return hit?.data || null
})
const rawGames = computed(() => props.ownedResult?.games || cachedOwned.value?.games || [])
const games = computed(() => rawGames.value.map(g => overlayOwnedGame(g, true, true, storeCC(props.region || 'CN'))))
const stats = computed(() => computeLibraryStats(games.value, ownedGenreJob.map, {
  fxOn: fxEnabled.value,
  unify: fxUnify.value,
}))
const missingTags = computed(() => missingGenreIdsFromMap(rawGames.value.map(g => g.appId), ownedGenreJob.map))
const storeCoverage = computed(() => {
  const cc = storeCC(props.region || 'CN')
  return rawGames.value.filter(g => {
    const it = storeItemOf(g.appId, cc)
    return it && !it.priceFailed && !it.pending
  }).length
})
const reviewCoverage = computed(() => {
  const cc = storeCC(props.region || 'CN')
  return rawGames.value.filter(g => {
    const it = reviewItemOf(g.appId, cc)
    return it && !it.reviewFailed && !it.pending
  }).length
})
const storeFailedCount = computed(() => failedStoreIds(rawGames.value.map(g => g.appId), storeCC(props.region || 'CN')).length)
const reviewFailedCount = computed(() => failedReviewIds(rawGames.value.map(g => g.appId), storeCC(props.region || 'CN')).length)
const genreFailedCount = computed(() => failedGenreIds(rawGames.value.map(g => g.appId)).length)
const needStore = computed(() => rawGames.value.length > 0 && storeCoverage.value === 0 && storeFailedCount.value === 0)
const needReviews = computed(() => rawGames.value.length > 0 && reviewCoverage.value === 0 && reviewFailedCount.value === 0)
const needTags = computed(() => rawGames.value.length > 0 && stats.value.tagged === 0 && genreFailedCount.value === 0)

async function peekAll() {
  const list = rawGames.value
  if (!list.length) return
  const seq = ++peekSeq
  computing.value = list.length >= 1000
  const ids = list.map(g => g.appId)
  const cc = storeCC(props.region || 'CN')
  await Promise.all([
    peekStoreCache(ids, cc),
    peekReviewCache(ids, cc),
    peekGenreCache(ids, cc),
  ])
  await peekFallbacks(ids, cc)
  if (list.length >= 1000) await new Promise(r => setTimeout(r, 40))
  if (seq === peekSeq) computing.value = false
}

watch(() => [props.steamId, props.ownedResult, rawGames.value.length], () => {
  peekAll()
}, { immediate: true })

onMounted(() => {
  ensureOwnedEnrichHooks()
  ensureGenreHooks()
})

function recomputeFromCache() {
  if (!rawGames.value.length) {
    emit('refresh-owned')
    return
  }
  peekAll()
  emit('toast', '已按本地缓存重新计算统计')
}

function refreshFromSteam() {
  emit('refresh-owned')
}

function statsEnrichOpts(extra = {}) {
  const cc = storeCC(props.region || 'CN')
  const ccById = {}
  for (const g of rawGames.value) {
    const id = Number(g.appId)
    if (id > 0) ccById[id] = cc
  }
  return { extraCcs: accountExtraCcs(props.accounts), accounts: props.accounts, ccById, ...extra }
}

async function peekFallbacks(ids, cc) {
  const extra = accountExtraCcs(props.accounts)
  await peekStoreFallbacks(ids, extra, cc)
  await peekReviewFallbacks(ids, extra, cc)
  await peekGenreFallbacks(ids, extra, cc)
}

async function enrichStore() {
  const ids = rawGames.value.map(g => g.appId)
  if (ids.length >= 500) emit('toast', '游戏数量较多，补全预计耗时1-2分钟，请耐心等待')
  await enqueueStoreTask(props.activeId, ids, props.region || 'CN', statsEnrichOpts())
}

async function enrichReviews() {
  const ids = rawGames.value.map(g => g.appId)
  if (ids.length >= 500) emit('toast', '游戏数量较多，补全预计耗时1-2分钟，请耐心等待')
  await enqueueReviewTask(props.activeId, ids, props.region || 'CN', statsEnrichOpts())
}

function retryStoreFailed() {
  enqueueStoreTask(props.activeId, rawGames.value.map(g => g.appId), props.region || 'CN', statsEnrichOpts({ failedOnly: true }))
}
function retryReviewFailed() {
  enqueueReviewTask(props.activeId, rawGames.value.map(g => g.appId), props.region || 'CN', statsEnrichOpts({ failedOnly: true }))
}
function retryGenreFailed() {
  enqueueGenreTask(props.activeId, rawGames.value.map(g => g.appId), props.region || 'CN', statsEnrichOpts({ failedOnly: true }))
}

const sleepingLabel = LAST_PLAYED_BUCKETS.find(b => b.id === SLEEPING_BUCKET_ID)?.label || '半年以上'

function onTileKey(e, fn) {
  if (e.key !== 'Enter' && e.key !== ' ') return
  e.preventDefault()
  fn()
}

function openOwned(filter) {
  emit('open-owned', filter)
}

function openGame(appId) {
  openOwned({ appId, search: String(appId) })
}

function openSleepingGame(appId) {
  openOwned({ lastPlayedBucket: SLEEPING_BUCKET_ID, appId, search: String(appId) })
}

function openPlaytimeBucket(item) {
  openOwned({ minPlaytime: item.min, maxPlaytime: item.max === Infinity ? 0 : item.max })
}

function openLastPlayed(item) {
  openOwned({ lastPlayedBucket: item.id })
}

function openGenre(item) {
  openOwned({ genre: item.label || item.id })
}

function openReviewTier(item) {
  openOwned({ reviewTier: item.label || item.id, showReviews: true })
}

function openUnplayedFree() {
  openOwned({ unplayedFree: true, showStore: true })
}

function openUnplayedPaid() {
  openOwned({ unplayedPaid: true, showStore: true })
}

async function exportReport() {
  if (!rawGames.value.length) return
  try {
    const path = await ExportTableSheetsXLSX({
      fileName: 'library_stats.xlsx',
      sheets: buildStatsSheets(stats.value, {
        account: props.accounts.find(a => a.id === props.activeId)?.label || '',
        region: props.region || 'CN',
        exportedAt: new Date().toISOString(),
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

function submitSingle() {
  const id = parseInt(String(appId.value).trim(), 10)
  if (id > 0) emit('query-single', id)
}
</script>

<template>
  <div class="panel">
    <div class="toolbar">
      <div class="field">
        <label>当前账号</label>
        <AccountSelect
          :accounts="accounts"
          :model-value="activeId"
          :disabled="!accounts.length"
          @change="id => emit('change-account', id)"
        />
      </div>
      <div class="actions">
        <button type="button" class="btn" :disabled="ownedLoading || !rawGames.length" @click="recomputeFromCache">
          按缓存重算
        </button>
        <button type="button" class="btn" :disabled="ownedLoading || !activeId" @click="refreshFromSteam">
          {{ ownedLoading ? '刷新中…' : '从 Steam 刷新游戏库' }}
        </button>
        <button type="button" class="btn primary" :disabled="!rawGames.length" @click="exportReport">
          导出统计报告
        </button>
      </div>
    </div>

    <div v-if="ownedLoading && !rawGames.length" class="loading-wrap">
      <div v-for="i in 8" :key="i" class="skeleton-row skeleton" />
    </div>
    <EmptyState
      v-else-if="!accounts.length"
      title="暂无账号"
      description="请先在账号管理中添加账号"
    />
    <EmptyState
      v-else-if="ownedError && !rawGames.length"
      title="游戏库加载失败"
      :description="ownedError"
    />
    <EmptyState
      v-else-if="!rawGames.length"
      title="暂无游戏库数据"
      description="点击「从 Steam 刷新游戏库」从当前账号加载游戏库"
    />

    <template v-else>
      <div v-if="computing" class="loading-wrap">
        <div v-for="i in 6" :key="'c'+i" class="skeleton-row skeleton" />
      </div>
      <template v-else>
        <section class="block">
          <h3>核心数据概览</h3>
          <div class="cards six">
            <div class="tile">
              <div class="num">{{ stats.overview.total }}</div>
              <div class="lab">游戏总数</div>
              <div class="hint">当前账号拥有的游戏</div>
            </div>
            <div class="tile">
              <div class="num">{{ stats.overview.totalPlaytimeText }}</div>
              <div class="lab">总游玩时长</div>
              <div class="hint">全部游戏累计</div>
            </div>
            <div class="tile">
              <div class="num">{{ stats.overview.avgPlaytimeText }}</div>
              <div class="lab">平均单款时长</div>
              <div class="hint">总时长 ÷ 游戏总数</div>
            </div>
            <div class="tile clickable" role="button" tabindex="0" @click="openOwned({ dlcOnly: true })" @keydown="onTileKey($event, () => openOwned({ dlcOnly: true }))">
              <div class="num">{{ stats.overview.dlcCount }}</div>
              <div class="lab">追加内容</div>
              <div class="hint">库中标记为追加内容的条目</div>
            </div>
            <div class="tile clickable" role="button" tabindex="0" @click="openOwned({ maxPlaytime: 1 })" @keydown="onTileKey($event, () => openOwned({ maxPlaytime: 1 }))">
              <div class="num">{{ stats.overview.zeroCount }}</div>
              <div class="lab">未玩过</div>
              <div class="hint">占比 {{ stats.overview.zeroPct }}</div>
            </div>
            <div class="tile clickable" role="button" tabindex="0" @click="openLastPlayed({ id: 'lp-7d' })" @keydown="onTileKey($event, () => openLastPlayed({ id: 'lp-7d' }))">
              <div class="num">{{ stats.overview.recent7 }}</div>
              <div class="lab">近7天游玩数</div>
              <div class="hint">最近 7 天启动过</div>
            </div>
          </div>
        </section>

        <section class="block">
          <h3>游玩时长深度分析</h3>
          <div class="split">
            <div class="box">
              <h4>游玩时长 Top10</h4>
              <StatsHBarChart
                :items="stats.topPlaytime.map(r => ({ ...r, title: `${r.name} · ${r.text} · 占总时长 ${r.share}` }))"
                @select="openGame($event.appId)"
              />
            </div>
            <div class="box">
              <h4>时长区间分布</h4>
              <StatsPieChart
                :items="stats.playtimeBuckets"
                :center="String(stats.overview.total)"
                @select="openPlaytimeBucket"
              />
            </div>
          </div>
        </section>

        <section class="block">
          <h3>游戏分类与标签分布</h3>
          <div v-if="needTags" class="cta">
            <p>请先补全商店信息（含标签）</p>
            <button type="button" class="btn primary" @click="enrichStore">
              一键补全商店信息（含标签）
            </button>
          </div>
          <template v-else>
            <div v-if="missingTags.length || genreFailedCount" class="mini-cta">
              <span>还有 {{ missingTags.length }} 款缺少标签<template v-if="genreFailedCount">，失败 {{ genreFailedCount }} 个</template></span>
              <button type="button" class="btn" @click="enrichStore">
                补全商店信息（含标签）
              </button>
              <button v-if="genreFailedCount" type="button" class="btn" @click="retryGenreFailed">重试失败项</button>
            </div>
            <div class="split">
              <div class="box">
                <h4>游戏类型分布</h4>
                <StatsVBarChart :items="stats.typeBars" @select="openGenre" />
              </div>
              <div class="box">
                <h4>热门标签 Top15</h4>
                <StatsTagCloud :items="stats.tagCloud" @select="openGenre" />
              </div>
            </div>
          </template>
        </section>

        <section class="block">
          <h3>游戏库价值估值</h3>
          <div v-if="needStore" class="cta">
            <p>请先补全商店信息（含标签）</p>
            <button type="button" class="btn primary" @click="enrichStore">
              一键补全商店信息（含标签）
            </button>
          </div>
          <template v-else>
            <div v-if="storeCoverage < rawGames.length || storeFailedCount" class="mini-cta">
              <span>已补全 {{ storeCoverage }} / {{ rawGames.length }}<template v-if="storeFailedCount">，失败 {{ storeFailedCount }} 个</template></span>
              <button type="button" class="btn" @click="enrichStore">继续补全</button>
              <button v-if="storeFailedCount" type="button" class="btn" @click="retryStoreFailed">重试失败项</button>
            </div>
            <div class="cards four">
              <div class="tile">
                <div class="num">{{ stats.value.initialText }}</div>
                <div class="lab">原价总估值</div>
                <div v-if="stats.value.initialHint" class="hint">{{ stats.value.initialHint }}</div>
              </div>
              <div class="tile">
                <div class="num">{{ stats.value.currentText }}</div>
                <div class="lab">当前价总估值</div>
                <div v-if="stats.value.currentHint" class="hint">{{ stats.value.currentHint }}</div>
              </div>
              <div class="tile">
                <div class="num">{{ stats.value.avgText }}</div>
                <div class="lab">平均单款价格</div>
                <div class="hint">{{ stats.value.avgHint || '按已补全条目计算' }}</div>
              </div>
              <div class="tile clickable" role="button" tabindex="0" @click="openOwned({ discountOnly: true, showStore: true })" @keydown="onTileKey($event, () => openOwned({ discountOnly: true, showStore: true }))">
                <div class="num">{{ stats.value.discountCount }}</div>
                <div class="lab">折扣游戏数量</div>
                <div class="hint">占比 {{ stats.value.discountPct }}</div>
              </div>
            </div>
            <p class="note">估值仅供参考，实际以 Steam 结算为准</p>
          </template>
        </section>

        <section class="block">
          <h3>游玩活跃度与沉淀分析</h3>
          <div class="split">
            <div class="box">
              <h4>上次游玩时间分布</h4>
              <StatsPieChart
                :items="stats.lastPlayed"
                :center="String(stats.overview.total)"
                @select="openLastPlayed"
              />
            </div>
            <div class="box">
              <h4>沉睡游戏 Top10</h4>
              <p class="note tight">{{ sleepingLabel }}未游玩，按时长从高到低</p>
              <table v-if="stats.sleeping.length" class="mini-table">
                <thead>
                  <tr><th>游戏</th><th>上次游玩</th><th>时长</th></tr>
                </thead>
                <tbody>
                  <tr v-for="g in stats.sleeping" :key="g.appId" class="clickable" role="button" tabindex="0" @click="openSleepingGame(g.appId)" @keydown="onTileKey($event, () => openSleepingGame(g.appId))">
                    <td @click.stop>
                      <AppIdLink plain :id="g.appId" @copied="emit('toast', `已复制游戏编号 ${$event}`)">{{ g.name }}</AppIdLink>
                    </td>
                    <td>{{ g.lastPlayed }}</td>
                    <td>{{ g.text }}</td>
                  </tr>
                </tbody>
              </table>
              <p v-else class="note">没有{{ sleepingLabel }}未游玩且有时长的游戏</p>
            </div>
          </div>
          <div class="cards three">
            <div class="tile clickable" role="button" tabindex="0" @click="openUnplayedFree" @keydown="onTileKey($event, openUnplayedFree)">
              <div class="num">{{ stats.gifts.zeroFree }}</div>
              <div class="lab">未玩过的免费游戏</div>
              <div class="hint">喜加一（需商店信息识别免费）</div>
            </div>
            <div class="tile clickable" role="button" tabindex="0" @click="openUnplayedPaid" @keydown="onTileKey($event, openUnplayedPaid)">
              <div class="num">{{ stats.gifts.zeroPaid }}</div>
              <div class="lab">未玩过的付费游戏</div>
              <div class="hint">买了还没玩</div>
            </div>
            <div class="tile clickable" role="button" tabindex="0" @click="openOwned({ maxPlaytime: 1 })" @keydown="onTileKey($event, () => openOwned({ maxPlaytime: 1 }))">
              <div class="num">{{ stats.gifts.zeroPct }}</div>
              <div class="lab">未玩过占比</div>
              <div class="hint">共 {{ stats.gifts.zeroCount }} 款</div>
            </div>
          </div>
        </section>

        <section class="block">
          <h3>评测数据统计</h3>
          <div v-if="needReviews" class="cta">
            <p>请先补全评测数据</p>
            <button type="button" class="btn primary" @click="enrichReviews">
              一键补全评测数据
            </button>
          </div>
          <template v-else>
            <div v-if="reviewCoverage < rawGames.length || reviewFailedCount" class="mini-cta">
              <span>已补全 {{ reviewCoverage }} / {{ rawGames.length }}<template v-if="reviewFailedCount">，失败 {{ reviewFailedCount }} 个</template></span>
              <button type="button" class="btn" @click="enrichReviews">继续补全</button>
              <button v-if="reviewFailedCount" type="button" class="btn" @click="retryReviewFailed">重试失败项</button>
            </div>
            <div class="box">
              <h4>好评等级分布</h4>
              <StatsVBarChart :items="stats.reviewTiers" @select="openReviewTier" />
            </div>
            <div class="split">
              <div class="box">
                <h4>好评率 Top10</h4>
                <StatsHBarChart
                  :items="stats.reviewRateTop.map(r => ({ ...r, text: r.percent }))"
                  @select="openGame($event.appId)"
                />
              </div>
              <div class="box">
                <h4>评测总数 Top10</h4>
                <StatsHBarChart
                  :items="stats.reviewCountTop.map(r => ({ ...r, text: String(r.reviews) }))"
                  @select="openGame($event.appId)"
                />
              </div>
            </div>
          </template>
        </section>
      </template>
    </template>

    <details class="fold" :open="singleOpen" @toggle="singleOpen = $event.target.open">
      <summary>单游戏详细统计查询（原功能）</summary>
      <div class="warn-banner">⚠️ 大量游戏不开放游戏统计 API，返回失败属于正常现象。</div>
      <div class="appid-bar">
        <label>游戏编号</label>
        <input v-model="appId" type="text" inputmode="numeric" placeholder="例如 730" />
        <button class="btn primary" :disabled="singleLoading || !String(appId).trim()" @click="submitSingle">查询统计</button>
      </div>
      <div v-if="singleLoading" class="loading-wrap"><div v-for="i in 4" :key="'s'+i" class="skeleton-row skeleton" /></div>
      <div v-else-if="singleError" class="empty-state"><strong>查询失败</strong><p>{{ singleError }}</p></div>
      <div v-else-if="!singleResult" class="empty-state"><strong>尚未查询</strong><p>输入游戏编号后查询该游戏的官方统计项</p></div>
      <template v-else>
        <div v-if="singleResult.warning" class="info-banner">{{ singleResult.warning }}</div>
        <div class="head"><AppIdLink :id="singleResult.appId" /> · {{ realAppName(singleResult.gameName) || '游戏统计' }} · {{ singleResult.count }} 项</div>
        <div v-if="!singleResult.stats?.length" class="empty-state"><p>无统计数据</p></div>
        <div v-else class="table-wrap">
          <table class="data-table">
            <thead><tr><th>统计项</th><th style="width:140px">数值</th></tr></thead>
            <tbody>
              <tr v-for="s in singleResult.stats" :key="s.name"><td><code>{{ s.name }}</code></td><td>{{ s.value }}</td></tr>
            </tbody>
          </table>
        </div>
      </template>
    </details>
  </div>
</template>

<style scoped>
.panel { display:flex; flex-direction:column; min-height:0; min-width:0; background:var(--surface); border:1px solid var(--border); border-radius:var(--radius); overflow:auto; }
.toolbar { display:flex; flex-wrap:wrap; align-items:flex-end; gap:12px; padding:12px 16px; border-bottom:1px solid var(--border); }
.field { display:flex; flex-direction:column; gap:6px; min-width:320px; flex:1; max-width:560px; }
.field label { font-size:12px; font-weight:600; color:var(--muted); }
.actions { margin-left:auto; display:flex; gap:8px; }
.btn { padding:8px 14px; border-radius:8px; border:1px solid var(--border); background:var(--surface); font-size:13px; }
.btn:disabled { opacity:.55; }
.btn.primary { background:var(--accent); border-color:var(--accent); color:#fff; }
.block { padding:16px; border-bottom:1px solid var(--border); }
.block h3 { font-size:15px; margin-bottom:12px; }
.block h4 { font-size:13px; margin-bottom:10px; color:var(--muted); }
.cards { display:grid; gap:10px; }
.cards.six { grid-template-columns:repeat(6, minmax(0, 1fr)); }
.cards.four { grid-template-columns:repeat(4, minmax(0, 1fr)); }
.cards.three { grid-template-columns:repeat(3, minmax(0, 1fr)); margin-top:12px; }
@media (max-width: 1100px) {
  .cards.six { grid-template-columns:repeat(3, minmax(0, 1fr)); }
  .cards.four { grid-template-columns:repeat(2, minmax(0, 1fr)); }
}
.tile { padding:12px 14px; border:1px solid var(--border); border-radius:8px; background:var(--surface-2); min-width:0; }
.tile.clickable { cursor: pointer; }
.tile.clickable:hover { border-color: var(--accent); }
.tile.clickable:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.num { font-size:18px; font-weight:700; line-height:1.3; word-break:break-word; }
.lab { font-size:12px; font-weight:600; margin-top:4px; }
.hint { font-size:11px; color:var(--muted); margin-top:2px; }
.split { display:grid; grid-template-columns:1fr 1fr; gap:16px; }
@media (max-width: 900px) { .split { grid-template-columns:1fr; } }
.box { min-width:0; }
.cta, .mini-cta {
  display:flex; align-items:center; gap:12px; flex-wrap:wrap;
  padding:12px 14px; border:1px dashed var(--border); border-radius:8px;
  background:var(--surface-2); margin-bottom:10px; font-size:13px; color:var(--muted);
}
.note { font-size:12px; color:var(--muted); margin-top:8px; }
.note.tight { margin:0 0 8px; }
.mini-table { width:100%; border-collapse:collapse; font-size:12px; }
.mini-table th, .mini-table td { padding:6px 8px; border-bottom:1px solid var(--border); text-align:left; }
.clickable { cursor:pointer; }
.clickable:hover { background:var(--row-hover); }
.clickable:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
.price-progress { margin-bottom:10px; display:flex; align-items:center; gap:10px; }
.price-progress :deep(.progress-wrap) { margin-bottom:0; flex:1; }
.fold { padding:8px 16px 16px; }
.fold summary { cursor:pointer; font-weight:600; padding:10px 0; }
.warn-banner { margin:0 0 8px; }
.warn-banner.enrich-banner { display:flex; align-items:center; justify-content:space-between; gap:10px; }
.warn-banner.enrich-banner.network { background: var(--danger-soft); border-color: var(--danger-border); color: var(--danger); }
.warn-banner.enrich-banner.ratelimit { background: var(--warn-soft); }
.warn-banner.enrich-banner.empty { background: var(--accent-soft); border-color: var(--border); color: var(--accent); }
.appid-bar { display:flex; align-items:center; gap:10px; padding:8px 0 12px; flex-wrap:wrap; }
.appid-bar label { font-size:12px; font-weight:600; color:var(--muted); }
.appid-bar input { width:120px; padding:8px 10px; border:1px solid var(--border); border-radius:8px; font-family:var(--mono); }
.head { padding:8px 0; font-weight:600; }
.table-wrap { overflow:auto; }
code { font-family:var(--mono); font-size:12px; }
.info-banner { margin:8px 0 0; }
.loading-wrap { padding:16px; display:flex; flex-direction:column; gap:10px; }
.skeleton-row { height:40px; }
.empty-state { padding:24px; text-align:center; color:var(--muted); }
.rate.good { color: var(--success); }
.rate.mid { color: var(--warn); }
.rate.bad { color: var(--danger); }
</style>
