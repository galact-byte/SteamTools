<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import { posterUrl, heroUrl, headerUrl, storePageUrl, hoursText, playedWhen } from '../utils/steamMedia.js'
import { familySharedGames } from '../utils/familyLibrary.js'
import { storeItemOf, reviewItemOf } from '../utils/ownedEnrich.js'
import { realAppName } from '../utils/storePrices.js'
import { storeCC } from '../utils/regions.js'
import OwnedGamesView from './OwnedGamesView.vue'
import EmptyState from './EmptyState.vue'
import Icon from './Icon.vue'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
  steamId: { type: String, default: '' },
  accountId: { type: String, default: '' },
  region: { type: String, default: 'CN' },
  accounts: { type: Array, default: () => [] },
  familyMode: { type: Boolean, default: false },
  searchQuery: { type: String, default: '' },
  focus: { type: Object, default: null },
})

const emit = defineEmits(['query', 'toast', 'open-game', 'open-achievements', 'ambient-change', 'open-accounts'])

const filterMode = ref('all')
const sortMode = ref('hours')
const viewMode = ref('poster')
const selectedAppId = ref(0)
const brokenPosters = ref(new Set())
const brokenHeroes = ref(new Set())
const ctxMenu = ref(null)

const cc = computed(() => storeCC(props.region || 'CN'))
const activeAccLabel = computed(() => {
  const acc = props.accounts.find(a => a.id === props.accountId)
  return acc?.label || acc?.steamName || '当前账号'
})

const ownedGames = computed(() => {
  const raw = props.result?.games || []
  return raw.map(g => {
    const id = Number(g.appId)
    const store = storeItemOf(id, cc.value)
    const review = reviewItemOf(id)
    const displayName = realAppName(store?.name) || g.name || `App ${id}`
    return {
      ...g,
      appId: id,
      displayName,
      subName: g.name && displayName !== g.name ? g.name : '',
      priceText: store?.isFree ? '免费' : (store?.price || ''),
      discountPercent: Number(store?.discountPercent || 0),
      reviewScore: review?.reviewScoreDesc || '',
      reviewPct: review?.totalPositive && review?.totalReviews
        ? `${Math.round((review.totalPositive / review.totalReviews) * 100)}%`
        : '',
      sharedFrom: '',
      owners: [activeAccLabel.value],
    }
  })
})

const mergedGames = computed(() => {
  if (!props.familyMode) return ownedGames.value
  const shared = familySharedGames(props.accountId, props.result?.games || [], props.accounts).map(g => {
    const id = Number(g.appId)
    const store = storeItemOf(id, cc.value)
    const review = reviewItemOf(id)
    const displayName = realAppName(store?.name) || g.name || `App ${id}`
    const ownerLabels = (g.owners || []).map(o => o.label || o.steamId).filter(Boolean)
    return {
      ...g,
      appId: id,
      displayName,
      subName: g.name && displayName !== g.name ? g.name : '',
      priceText: store?.isFree ? '免费' : (store?.price || ''),
      discountPercent: Number(store?.discountPercent || 0),
      reviewScore: review?.reviewScoreDesc || '',
      reviewPct: review?.totalPositive && review?.totalReviews
        ? `${Math.round((review.totalPositive / review.totalReviews) * 100)}%`
        : '',
      sharedFrom: ownerLabels[0] || '家庭共享',
      owners: ownerLabels,
    }
  })
  return [...ownedGames.value, ...shared]
})

const filterCounts = computed(() => {
  const list = mergedGames.value
  const nowSec = Date.now() / 1000
  return {
    all: list.length,
    recent: list.filter(g => (Number(g.playtime2Weeks) || 0) > 0 || (g.rtimeLastPlayed && nowSec - g.rtimeLastPlayed < 30 * 86400)).length,
    zero: list.filter(g => !(Number(g.playtimeForever) > 0)).length,
    discount: list.filter(g => g.discountPercent > 0).length,
  }
})

const statsLine = computed(() => {
  const list = mergedGames.value
  const totalH = (list.reduce((s, g) => s + (Number(g.playtimeForever) || 0), 0) / 60).toFixed(1)
  const played = list.filter(g => Number(g.playtimeForever) > 0).length
  const zero = list.length - played
  return { totalH, played, zero }
})

const visibleGames = computed(() => {
  const q = props.searchQuery.trim().toLowerCase()
  const nowSec = Date.now() / 1000
  const list = mergedGames.value.filter(g => {
    if (filterMode.value === 'recent' && !((Number(g.playtime2Weeks) || 0) > 0 || (g.rtimeLastPlayed && nowSec - g.rtimeLastPlayed < 30 * 86400))) return false
    if (filterMode.value === 'zero' && Number(g.playtimeForever) > 0) return false
    if (filterMode.value === 'discount' && !(g.discountPercent > 0)) return false
    if (q) {
      const hit = g.displayName.toLowerCase().includes(q)
        || (g.name || '').toLowerCase().includes(q)
        || String(g.appId).includes(q)
      if (!hit) return false
    }
    return true
  })
  if (sortMode.value === 'hours') list.sort((a, b) => (b.playtimeForever || 0) - (a.playtimeForever || 0))
  else if (sortMode.value === 'recent') list.sort((a, b) => (b.rtimeLastPlayed || 0) - (a.rtimeLastPlayed || 0))
  else if (sortMode.value === 'discount') list.sort((a, b) => (b.discountPercent || 0) - (a.discountPercent || 0) || (b.playtimeForever || 0) - (a.playtimeForever || 0))
  return list
})

const displayCap = ref(72)
const pagedGames = computed(() => visibleGames.value.slice(0, displayCap.value))
const spotlightGame = computed(() => visibleGames.value.find(g => g.appId === selectedAppId.value) || visibleGames.value[0] || null)

watch(visibleGames, list => {
  displayCap.value = 72
  if (list.length && !list.some(g => g.appId === selectedAppId.value)) {
    selectedAppId.value = list[0].appId
  }
}, { immediate: true })

watch(spotlightGame, g => {
  const url = g ? (brokenHeroes.value.has(g.appId) ? headerUrl(g.appId) : heroUrl(g.appId)) : ''
  emit('ambient-change', url)
}, { immediate: true })

watch(() => props.focus, f => {
  if (f) viewMode.value = 'table'
})

function onPosterErr(appId, e) {
  const img = e.target
  if (!img.dataset.triedHeader) {
    img.dataset.triedHeader = '1'
    img.src = headerUrl(appId)
    return
  }
  const next = new Set(brokenPosters.value)
  next.add(appId)
  brokenPosters.value = next
}

function spotBgStyle(g) {
  if (!g) return {}
  const url = brokenHeroes.value.has(g.appId) ? headerUrl(g.appId) : heroUrl(g.appId)
  return { backgroundImage: `url('${url}'), url('${headerUrl(g.appId)}')` }
}

function onCardClick(g) {
  ctxMenu.value = null
  if (selectedAppId.value === g.appId) {
    emit('open-game', g)
  } else {
    selectedAppId.value = g.appId
  }
}

function onCardContext(e, g) {
  e.preventDefault()
  selectedAppId.value = g.appId
  ctxMenu.value = {
    game: g,
    x: Math.min(e.clientX, window.innerWidth - 210),
    y: Math.min(e.clientY, window.innerHeight - 170),
  }
}

function openStore(appId) {
  const url = storePageUrl(appId)
  try { BrowserOpenURL(url) } catch { window.open(url, '_blank', 'noopener,noreferrer') }
}

function copyAppId(appId) {
  navigator.clipboard?.writeText(String(appId)).then(() => emit('toast', `已复制 AppID ${appId}`)).catch(() => {})
}

function onGlobalClick() {
  ctxMenu.value = null
}

function onKeydown(e) {
  if (e.key === 'Escape') ctxMenu.value = null
  if (viewMode.value === 'table') return
  const tag = document.activeElement?.tagName
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return
  if (e.key === 'ArrowRight' || e.key === 'ArrowLeft') {
    const list = pagedGames.value
    const idx = list.findIndex(g => g.appId === selectedAppId.value)
    if (idx >= 0) {
      const next = (idx + (e.key === 'ArrowRight' ? 1 : -1) + list.length) % list.length
      selectedAppId.value = list[next].appId
    }
  }
}

onMounted(() => {
  window.addEventListener('click', onGlobalClick)
  window.addEventListener('keydown', onKeydown)
})
onUnmounted(() => {
  window.removeEventListener('click', onGlobalClick)
  window.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <!-- 尚未添加账号或尚未拉取库时的清晰引导 -->
  <div v-if="!accounts.length" class="d-panel" style="align-items: center; padding: 54px 24px; text-align: center">
    <h2 style="font-size: 20px; color: var(--d-text-strong)">欢迎来到 SteamTools</h2>
    <p style="color: var(--d-text-muted); max-width: 440px">
      添加你的 Steam 账号（支持一键扫描本机 Steam 客户端导入），即可在这里浏览高清封面游戏库、跨区比价与多账号对照。
    </p>
    <button class="btn primary" style="margin-top: 8px" @click="emit('open-accounts')">添加或导入 Steam 账号</button>
  </div>

  <template v-else>
    <!-- 焦点舞台（海报 / 宽图模式展示） -->
    <section v-if="spotlightGame && viewMode !== 'table'" class="d-spotlight">
      <div class="d-spot-bg" :style="spotBgStyle(spotlightGame)" />
      <div class="d-spot-scrim" />
      <div class="d-spot-inner">
        <div class="d-spot-left">
          <div class="d-spot-meta">
            <span class="d-spot-chip">{{ playedWhen(spotlightGame.rtimeLastPlayed) }}</span>
            <span
              v-for="o in spotlightGame.owners"
              :key="o"
              class="d-spot-chip"
              :class="{ shared: !!spotlightGame.sharedFrom }"
            >
              {{ spotlightGame.sharedFrom ? `共享自 ${o}` : o }}
            </span>
            <span class="mono">APP {{ spotlightGame.appId }}</span>
          </div>
          <div class="d-spot-title">{{ spotlightGame.displayName }}</div>
          <div class="d-spot-sub">
            <span v-if="spotlightGame.subName">{{ spotlightGame.subName }}</span>
            <span v-if="spotlightGame.reviewScore">{{ spotlightGame.reviewScore }} {{ spotlightGame.reviewPct }}</span>
          </div>
          <div class="d-spot-prices">
            <span class="d-spot-kv">累计 <strong>{{ hoursText(spotlightGame.playtimeForever) }}</strong></span>
            <span v-if="spotlightGame.priceText" class="d-spot-kv">
              商店价 <strong :class="{ deal: spotlightGame.discountPercent > 0 }">{{ spotlightGame.priceText }}</strong>
              <span v-if="spotlightGame.discountPercent > 0" class="d-spot-disc">-{{ spotlightGame.discountPercent }}%</span>
            </span>
          </div>
        </div>
        <div class="d-spot-actions">
          <button class="d-btn-spot-primary" @click="emit('open-game', spotlightGame)">
            <Icon name="search" :size="15" />
            详情与跨区比价
          </button>
          <button class="d-btn-spot-ghost" @click="emit('open-achievements', spotlightGame.appId)">
            查看成就
          </button>
        </div>
      </div>
    </section>

    <!-- 筛选与视图轻控条 -->
    <section class="d-space-top">
      <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
        <div v-if="viewMode !== 'table'" class="d-sub-tabs">
          <button class="d-sub-tab" :class="{ on: filterMode === 'all' }" @click="filterMode = 'all'">
            全部 <span class="mono" style="opacity: 0.72">{{ filterCounts.all }}</span>
          </button>
          <button class="d-sub-tab" :class="{ on: filterMode === 'recent' }" @click="filterMode = 'recent'">
            近期常玩 <span class="mono" style="opacity: 0.72">{{ filterCounts.recent }}</span>
          </button>
          <button class="d-sub-tab" :class="{ on: filterMode === 'zero' }" @click="filterMode = 'zero'">
            未游玩 <span class="mono" style="opacity: 0.72">{{ filterCounts.zero }}</span>
          </button>
          <button class="d-sub-tab" :class="{ on: filterMode === 'discount' }" @click="filterMode = 'discount'">
            折扣中 <span class="mono" style="opacity: 0.72">{{ filterCounts.discount }}</span>
          </button>
        </div>
        <span style="font-size: 13px; color: var(--d-text-muted)">
          {{ familyMode ? '合并去重 ' : '' }}<b class="mono" style="color: var(--d-text-strong)">{{ statsLine.totalH }}h</b> 累计 ·
          <b class="mono" style="color: var(--d-text-strong)">{{ statsLine.played }}</b> 已玩 ·
          <b class="mono" style="color: var(--d-text-strong)">{{ statsLine.zero }}</b> 未玩
        </span>
      </div>

      <div style="display: flex; align-items: center; gap: 8px">
        <select v-if="viewMode !== 'table'" v-model="sortMode" class="d-sort-sel" aria-label="排序方式">
          <option value="hours">按游玩时长</option>
          <option value="recent">按最近游玩</option>
          <option value="discount">按折扣力度</option>
        </select>
        <div class="d-sub-tabs">
          <button class="d-sub-tab" :class="{ on: viewMode === 'poster' }" @click="viewMode = 'poster'">海报</button>
          <button class="d-sub-tab" :class="{ on: viewMode === 'wide' }" @click="viewMode = 'wide'">宽图</button>
          <button class="d-sub-tab" :class="{ on: viewMode === 'table' }" @click="viewMode = 'table'">专业表格</button>
        </div>
      </div>
    </section>

    <!-- 专业数据表视图：直接挂载完整 OwnedGamesView，保留全部补全/批量比价/快照/导出能力 -->
    <div v-if="viewMode === 'table'" class="d-embed-wrap">
      <OwnedGamesView
        :result="result"
        :loading="loading"
        :error="error"
        :steam-id="steamId"
        :account-id="accountId"
        :region="region"
        :focus="focus"
        :accounts="accounts"
        @toast="emit('toast', $event)"
      >
        <template #query>
          <button class="btn ghost" :disabled="loading" @click="emit('query')">
            {{ loading ? '查询中' : '刷新游戏库' }}
          </button>
        </template>
      </OwnedGamesView>
    </div>

    <!-- 空库 / 报错提示 -->
    <div v-else-if="!mergedGames.length" class="d-panel" style="align-items: center; padding: 48px 24px">
      <EmptyState
        :title="loading ? '正在读取 Steam 游戏库…' : (error || '还没有本地游戏库缓存')"
        :desc="loading ? '请稍候，首次查询会自动拉取本账号全部已购游戏。' : '点击右上角「刷新库」即可拉取并展示 2:3 典藏海报墙。'"
      />
      <button v-if="!loading" class="btn primary" @click="emit('query')">立即查询游戏库</button>
    </div>

    <!-- 2:3 竖版典藏海报墙 -->
    <template v-else-if="viewMode === 'poster'">
      <section class="d-poster-grid">
        <button
          v-for="g in pagedGames"
          :key="g.appId"
          class="d-poster-card"
          :class="{ selected: g.appId === spotlightGame?.appId }"
          @click="onCardClick(g)"
          @dblclick="emit('open-game', g)"
          @contextmenu="onCardContext($event, g)"
        >
          <div class="d-poster-frame">
            <img
              v-if="!brokenPosters.has(g.appId)"
              :src="posterUrl(g.appId)"
              :alt="g.displayName"
              loading="lazy"
              @error="onPosterErr(g.appId, $event)"
            />
            <div v-else class="d-poster-fallback">{{ g.displayName }}</div>
            <div class="d-poster-top">
              <span v-if="g.sharedFrom" class="d-tag-shared">共享</span>
              <span v-if="g.discountPercent > 0" class="d-tag-disc">-{{ g.discountPercent }}%</span>
            </div>
            <div class="d-poster-bottom">
              <span class="d-poster-hours">{{ hoursText(g.playtimeForever) }}</span>
              <span v-if="g.reviewPct" class="mono" style="font-size: 11px; color: #7dd3fc">{{ g.reviewPct }}</span>
            </div>
          </div>
          <div class="d-poster-caption">
            <div class="d-poster-name">{{ g.displayName }}</div>
            <div class="d-poster-sub">
              <span>{{ g.subName || playedWhen(g.rtimeLastPlayed) }}</span>
              <span v-if="g.priceText" class="mono" :style="{ color: g.discountPercent > 0 ? 'var(--d-deal)' : 'var(--d-text-strong)', fontWeight: 700 }">{{ g.priceText }}</span>
            </div>
          </div>
        </button>
      </section>
      <div v-if="visibleGames.length > displayCap" style="text-align: center; padding-top: 4px">
        <button class="d-head-btn" @click="displayCap += 72">加载更多（已显示 {{ pagedGames.length }} / {{ visibleGames.length }} 款）</button>
      </div>
    </template>

    <!-- 横版宽图视图 -->
    <template v-else>
      <section class="d-wide-grid">
        <button
          v-for="g in pagedGames"
          :key="g.appId"
          class="d-wide-card"
          :class="{ selected: g.appId === spotlightGame?.appId }"
          @click="onCardClick(g)"
          @dblclick="emit('open-game', g)"
          @contextmenu="onCardContext($event, g)"
        >
          <div class="d-wide-cover">
            <img :src="headerUrl(g.appId)" :alt="g.displayName" loading="lazy" />
            <div class="d-poster-top">
              <span v-if="g.sharedFrom" class="d-tag-shared">共享</span>
              <span v-if="g.discountPercent > 0" class="d-tag-disc">-{{ g.discountPercent }}%</span>
            </div>
          </div>
          <div class="d-wide-body">
            <div class="d-poster-name">{{ g.displayName }}</div>
            <div class="d-poster-sub">
              <span>{{ hoursText(g.playtimeForever) }} · {{ playedWhen(g.rtimeLastPlayed) }}</span>
              <span v-if="g.priceText" class="mono" :style="{ color: g.discountPercent > 0 ? 'var(--d-deal)' : 'var(--d-text-strong)', fontWeight: 700 }">{{ g.priceText }}</span>
            </div>
          </div>
        </button>
      </section>
      <div v-if="visibleGames.length > displayCap" style="text-align: center; padding-top: 4px">
        <button class="d-head-btn" @click="displayCap += 72">加载更多（已显示 {{ pagedGames.length }} / {{ visibleGames.length }} 款）</button>
      </div>
    </template>

    <!-- 右键快捷菜单 -->
    <Teleport to="body">
      <div v-if="ctxMenu" class="d-ctx-menu" :style="{ left: ctxMenu.x + 'px', top: ctxMenu.y + 'px' }" @click.stop>
        <button class="d-ctx-item" @click="emit('open-game', ctxMenu.game); ctxMenu = null">
          <span>详情与跨区比价</span>
        </button>
        <button class="d-ctx-item" @click="emit('open-achievements', ctxMenu.game.appId); ctxMenu = null">
          <span>查询本游戏成就</span>
        </button>
        <div class="d-ctx-sep" />
        <button class="d-ctx-item" @click="copyAppId(ctxMenu.game.appId); ctxMenu = null">
          <span>复制 AppID ({{ ctxMenu.game.appId }})</span>
        </button>
        <button class="d-ctx-item" @click="openStore(ctxMenu.game.appId); ctxMenu = null">
          <span>在浏览器打开 Steam 商店</span>
        </button>
      </div>
    </Teleport>
  </template>
</template>
