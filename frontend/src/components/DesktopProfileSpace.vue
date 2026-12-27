<script setup>
import { computed } from 'vue'
import GameStatsView from './GameStatsView.vue'
import RecentGamesView from './RecentGamesView.vue'
import AchievementsView from './AchievementsView.vue'
import ProfileView from './ProfileView.vue'
import BadgesView from './BadgesView.vue'
import BansView from './BansView.vue'
import FriendsView from './FriendsView.vue'
import DashboardView from './DashboardView.vue'

const tab = defineModel('tab', { type: String, default: 'gamestats' })

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  activeId: { type: String, default: '' },
  steamId: { type: String, default: '' },
  region: { type: String, default: 'CN' },
  results: { type: Object, required: true },
  loading: { type: Object, required: true },
  errors: { type: Object, required: true },
  lastAppIdMap: { type: Object, default: () => ({}) },
})

const emit = defineEmits([
  'change-account',
  'refresh-owned',
  'query-page',
  'query-achievements',
  'query-single-stats',
  'open-owned',
  'open-profile',
  'navigate',
  'cancel-dashboard',
  'toast',
])

const TABS = [
  { id: 'gamestats', label: '时长与统计' },
  { id: 'recent', label: '最近游玩' },
  { id: 'achievements', label: '游戏成就' },
  { id: 'profile', label: '个人资料' },
  { id: 'badges', label: '等级徽章' },
  { id: 'friends', label: '好友列表' },
  { id: 'bans', label: '封禁状态' },
  { id: 'dashboard', label: '账号总览' },
]

const activeAcc = computed(() => props.accounts.find(a => a.id === props.activeId) || null)
const avatar = computed(() => {
  const p = props.results?.profile
  if (p?.steamId && p.steamId === props.steamId && (p.avatarFull || p.avatar)) {
    return p.avatarFull || p.avatar
  }
  return ''
})
const summary = computed(() => {
  const games = props.results?.owned?.games || []
  const mins = games.reduce((s, g) => s + (Number(g.playtimeForever) || 0), 0)
  const played = games.filter(g => Number(g.playtimeForever) > 0).length
  const pct = games.length ? Math.round((played / games.length) * 100) : 0
  return {
    hours: (mins / 60).toFixed(1),
    count: games.length || activeAcc.value?.gameCount || 0,
    playedPct: pct,
  }
})
</script>

<template>
  <div class="d-space-top">
    <div class="d-space-head">
      <h1>游玩统计与玩家档案</h1>
      <p>查看时长排行、吃灰比例、最近游玩、成就进度、个人徽章、好友与封禁档案。</p>
    </div>
    <div class="d-sub-tabs">
      <button
        v-for="t in TABS"
        :key="t.id"
        class="d-sub-tab"
        :class="{ on: tab === t.id }"
        @click="tab = t.id"
      >
        {{ t.label }}
      </button>
    </div>
  </div>

  <!-- 玩家身份名片横幅 -->
  <section v-if="activeAcc" class="d-panel" style="flex-direction: row; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 16px">
    <div style="display: flex; align-items: center; gap: 14px">
      <span class="d-acc-orb" style="width: 52px; height: 52px; border-radius: 13px; font-size: 20px">
        <img v-if="avatar" :src="avatar" alt="" />
        <span v-else>{{ (activeAcc.label || activeAcc.steamName || 'S').slice(0, 1).toUpperCase() }}</span>
      </span>
      <div>
        <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
          <strong style="font-size: 18px; color: var(--d-text-strong)">{{ activeAcc.label || activeAcc.steamName || activeAcc.steamId }}</strong>
          <span v-if="activeAcc.level" class="d-pill mono">Lv.{{ activeAcc.level }}</span>
          <span class="d-pill">{{ activeAcc.region || 'CN' }}</span>
        </div>
        <div class="mono" style="font-size: 12.5px; color: var(--d-text-muted); margin-top: 2px">
          SteamID {{ activeAcc.steamId }}
        </div>
      </div>
    </div>
    <div style="display: flex; align-items: center; gap: 22px; flex-wrap: wrap">
      <div><strong class="mono" style="display: block; font-size: 19px; color: var(--d-text-strong)">{{ summary.hours }}h</strong><span style="font-size: 12px; color: var(--d-text-muted)">累计游玩时长</span></div>
      <div><strong class="mono" style="display: block; font-size: 19px; color: var(--d-text-strong)">{{ summary.count }}</strong><span style="font-size: 12px; color: var(--d-text-muted)">库内游戏数</span></div>
      <div><strong class="mono" style="display: block; font-size: 19px; color: var(--d-text-strong)">{{ summary.playedPct }}%</strong><span style="font-size: 12px; color: var(--d-text-muted)">已游玩比例</span></div>
      <button
        v-if="['recent', 'profile', 'badges', 'friends', 'bans', 'dashboard'].includes(tab)"
        class="d-head-btn"
        :disabled="!!loading[tab]"
        @click="emit('query-page', tab)"
      >
        {{ loading[tab] ? '查询中…' : '刷新本页数据' }}
      </button>
    </div>
  </section>

  <div class="d-embed-wrap">
    <GameStatsView
      v-if="tab === 'gamestats'"
      :owned-result="results.owned"
      :owned-loading="loading.owned"
      :owned-error="errors.owned"
      :accounts="accounts"
      :active-id="activeId"
      :steam-id="steamId"
      :region="region"
      :single-result="results.gamestats"
      :single-loading="loading.gamestats"
      :single-error="errors.gamestats"
      :initial-app-id="lastAppIdMap.gamestats || ''"
      @change-account="emit('change-account', $event)"
      @refresh-owned="emit('refresh-owned')"
      @navigate="emit('navigate', $event)"
      @query-single="emit('query-single-stats', $event)"
      @open-owned="emit('open-owned', $event)"
      @toast="emit('toast', $event)"
    />
    <RecentGamesView
      v-else-if="tab === 'recent'"
      :result="results.recent"
      :loading="loading.recent"
      :error="errors.recent"
    />
    <AchievementsView
      v-else-if="tab === 'achievements'"
      :result="results.achievements"
      :loading="loading.achievements"
      :error="errors.achievements"
      :initial-app-id="lastAppIdMap.achievements || ''"
      :steam-id="steamId"
      :owned-result="results.owned"
      @navigate="emit('navigate', $event)"
      @query-app="emit('query-achievements', $event)"
      @toast="emit('toast', $event)"
    />
    <ProfileView
      v-else-if="tab === 'profile'"
      :result="results.profile"
      :owned-result="results.owned"
      :wishlist-result="results.wishlist"
      :steam-id="steamId"
      :accounts="accounts"
      :region="region"
      :loading="loading.profile"
      :error="errors.profile"
      @toast="emit('toast', $event)"
      @navigate="emit('navigate', $event)"
    />
    <BadgesView
      v-else-if="tab === 'badges'"
      :result="results.badges"
      :loading="loading.badges"
      :error="errors.badges"
      :steam-id="steamId"
      @toast="emit('toast', $event)"
    />
    <FriendsView
      v-else-if="tab === 'friends'"
      :result="results.friends"
      :loading="loading.friends"
      :error="errors.friends"
      @toast="emit('toast', $event)"
    />
    <BansView
      v-else-if="tab === 'bans'"
      :result="results.bans"
      :loading="loading.bans"
      :error="errors.bans"
      :steam-name="activeAcc?.steamName || ''"
    />
    <DashboardView
      v-else
      :accounts="accounts"
      :result="results.dashboard"
      :loading="loading.dashboard"
      :error="errors.dashboard"
      @open-profile="emit('open-profile', $event)"
      @navigate="emit('navigate', $event)"
      @refresh="emit('query-page', 'dashboard')"
      @cancel="emit('cancel-dashboard')"
    />
  </div>
</template>
