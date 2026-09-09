<script setup>
import { computed, watch, onMounted } from 'vue'
import { ClipboardSetText } from '../../wailsjs/runtime/runtime'
import { isPrivateError } from '../utils/errorMapper.js'
import { ownedGenreJob, ensureGenreHooks, peekGenreCache } from '../utils/genreEnrich.js'
import {
  ownedGamesOf,
  hoursCardText,
  accountAgeText,
  playerLevelOf,
  wishlistCountOf,
  collectAchievements,
  recentPlayed,
  topPlaytimeRows,
  topTagRows,
  friendBoard,
} from '../utils/profileBoard.js'
import EmptyState from './EmptyState.vue'
import StoreGameName from './StoreGameName.vue'
import StatsHBarChart from './StatsHBarChart.vue'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
  steamId: { type: String, default: '' },
  accounts: { type: Array, default: () => [] },
  region: { type: String, default: 'CN' },
  ownedResult: { type: Object, default: null },
  wishlistResult: { type: Object, default: null },
})
const emit = defineEmits(['toast', 'navigate'])

const profile = computed(() => props.result?.profile || null)
const games = computed(() => ownedGamesOf(props.steamId, props.ownedResult))
const hasOwned = computed(() => games.value.length > 0)
const totalMinutes = computed(() => games.value.reduce((s, g) => s + (g.playtimeForever || 0), 0))
const wishCount = computed(() => wishlistCountOf(props.steamId, props.wishlistResult))
const level = computed(() => playerLevelOf(props.steamId, props.accounts))
const age = computed(() => accountAgeText(profile.value?.timeCreated))
const ach = computed(() => collectAchievements(props.steamId))
const topPlay = computed(() => topPlaytimeRows(games.value, 5))
const tags = computed(() => {
  void ownedGenreJob.map
  return topTagRows(games.value, ownedGenreJob.map, 5)
})
const recent = computed(() => recentPlayed(games.value, 3))
const social = computed(() => friendBoard(props.steamId, props.accounts))
const showOverview = computed(() => hasOwned.value || wishCount.value != null || !!ach.value)
const showLib = computed(() => hasOwned.value)
const showAchieveRow = computed(() => !!ach.value || recent.value.length > 0)
const achieveAppId = computed(() => {
  const last = Number(recent.value[0]?.appId) || 0
  if (last > 0) return last
  const top = Number(topPlay.value[0]?.appId) || 0
  return top > 0 ? top : 0
})

function go(page, extra) {
  emit('navigate', page, extra)
}

function onTileKey(e, page, extra) {
  if (e.key !== 'Enter' && e.key !== ' ') return
  e.preventDefault()
  go(page, extra)
}

const onlineClass = computed(() => {
  const s = profile.value?.onlineState || ''
  if (s === '在线' || s === '想交易' || s === '想玩游戏') return 'online'
  if (s === '忙碌' || s === '离开' || s === '打盹') return 'away'
  return 'offline'
})

async function copyText(text, okMsg) {
  const v = String(text || '').trim()
  if (!v) return
  try {
    await ClipboardSetText(v)
    emit('toast', okMsg)
  } catch {
    emit('toast', '复制失败')
  }
}

watch(() => [props.steamId, games.value.length], () => {
  const ids = games.value.map(g => g.appId).filter(id => id > 0)
  if (ids.length) peekGenreCache(ids, props.region || 'CN')
})

onMounted(() => ensureGenreHooks())
</script>

<template>
  <div class="panel">
    <div v-if="loading && !result" class="loading-wrap">
      <div class="skeleton avatar-skeleton" />
      <div v-for="i in 4" :key="i" class="skeleton-row skeleton" />
    </div>
    <EmptyState
      v-else-if="error && !result"
      title="查询失败"
      :description="error"
      :private="isPrivateError(error)"
      hint="请在 Steam 隐私设置中将「我的个人资料」设为公开"
    />
    <EmptyState
      v-else-if="!profile?.steamId && !result?.warning"
      title="尚未查询"
      description="选择账号后点击「查询」获取用户资料"
    />
    <template v-else>
      <div v-if="loading" class="refresh-hint">正在刷新实时数据…</div>
      <div v-if="result.warning" class="info-banner">{{ result.warning }}</div>

      <div v-if="profile?.steamId" class="banner">
        <img v-if="profile.avatarFull" class="avatar" :src="profile.avatarFull" alt="" />
        <div v-else class="avatar ph" />
        <div class="banner-info">
          <div class="name-row">
            <h2
              class="name"
              title="点击复制昵称"
              @click="copyText(profile.personaName, '已复制昵称')"
            >{{ profile.personaName || '未知' }}</h2>
            <span class="state-tag" :class="onlineClass">{{ profile.onlineState || '未知' }}</span>
            <span class="state-tag" :class="profile.isPublic ? 'ok' : 'private'">
              {{ profile.isPublic ? '资料公开' : '资料未公开' }}
            </span>
          </div>
          <p class="meta">
            SteamID64：<code>{{ profile.steamId }}</code>
            <button type="button" class="link" @click="copyText(profile.steamId, '已复制 SteamID')">复制</button>
          </p>
          <p class="meta">
            创建时间：{{ profile.timeCreated || '—' }}
            <template v-if="age">  ·  账号年龄：{{ age }}</template>
          </p>
          <p class="meta">
            区服：{{ region || 'CN' }}
            <template v-if="level != null">  ·  当前等级：Lv.{{ level }}</template>
          </p>
        </div>
      </div>

      <div v-if="showOverview" class="cards">
        <div
          class="tile clickable"
          role="button"
          tabindex="0"
          title="打开拥有游戏"
          @click="go('owned')"
          @keydown="onTileKey($event, 'owned')"
        >
          <div class="num">{{ hasOwned ? games.length + ' 款' : '—' }}</div>
          <div class="lab">拥有游戏</div>
          <div v-if="!hasOwned" class="hint">暂无游戏库缓存</div>
        </div>
        <div
          class="tile clickable"
          role="button"
          tabindex="0"
          title="打开游戏统计"
          @click="go('gamestats')"
          @keydown="onTileKey($event, 'gamestats')"
        >
          <div class="num">{{ hasOwned ? hoursCardText(totalMinutes) : '—' }}</div>
          <div class="lab">总游戏时长</div>
          <div v-if="!hasOwned" class="hint">暂无游戏库缓存</div>
        </div>
        <div
          v-if="ach"
          class="tile"
          :class="{ clickable: !!achieveAppId }"
          :role="achieveAppId ? 'button' : undefined"
          :tabindex="achieveAppId ? 0 : undefined"
          :title="achieveAppId ? '打开该游戏成就' : undefined"
          @click="achieveAppId && go('achievements', achieveAppId)"
          @keydown="achieveAppId && onTileKey($event, 'achievements', achieveAppId)"
        >
          <div class="num">{{ ach.unlocked }} / {{ ach.total }}</div>
          <div class="lab">已解锁成就</div>
          <div class="hint">完成率 {{ ach.rate }}% · 已查询 {{ ach.gameCount }} 款</div>
        </div>
        <div
          class="tile clickable"
          role="button"
          tabindex="0"
          title="打开愿望单"
          @click="go('wishlist')"
          @keydown="onTileKey($event, 'wishlist')"
        >
          <div class="num">{{ wishCount == null ? '—' : wishCount + ' 款' }}</div>
          <div class="lab">愿望单</div>
          <div v-if="wishCount == null" class="hint">暂无愿望单缓存</div>
        </div>
      </div>

      <div v-if="showLib" class="split">
        <section class="box">
          <h3>游玩时长排行</h3>
          <ol v-if="topPlay.length" class="rank">
            <li v-for="(g, i) in topPlay" :key="g.appId">
              <span class="idx">{{ i + 1 }}</span>
              <StoreGameName :app-id="g.appId" :name="g.name" @copied="emit('toast', `已复制游戏编号 ${$event}`)" />
              <span class="val">{{ g.text }}</span>
            </li>
          </ol>
          <p v-else class="empty">暂无时长数据</p>
        </section>
        <section class="box">
          <h3>游戏类型占比</h3>
          <StatsHBarChart v-if="tags.length" :items="tags" :max-bars="5" />
          <p v-else class="empty">暂无标签数据</p>
        </section>
      </div>

      <div v-if="showAchieveRow" class="split">
        <section v-if="ach" class="box">
          <h3>成就概览</h3>
          <div class="rate-row">
            <span>总完成率 {{ ach.rate }}%</span>
            <span class="muted">已查询 {{ ach.gameCount }} 款游戏</span>
          </div>
          <div class="bar"><i :style="{ width: ach.rate + '%' }" /></div>
          <ul v-if="ach.recent.length" class="list">
            <li v-for="(a, i) in ach.recent" :key="i">
              <div class="t">{{ a.name }}</div>
              <div class="s">
                <StoreGameName :app-id="a.appId" :name="a.game" @copied="emit('toast', `已复制游戏编号 ${$event}`)" />
                · {{ a.at }}
              </div>
            </li>
          </ul>
          <p v-else class="empty">暂无已解锁记录</p>
        </section>
        <section v-if="recent.length" class="box">
          <h3>最近活动</h3>
          <ul class="list">
            <li v-for="g in recent" :key="g.appId">
              <StoreGameName :app-id="g.appId" :name="g.name" @copied="emit('toast', `已复制游戏编号 ${$event}`)" />
              <div class="s">上次游玩 {{ g.lastPlayed || '—' }}</div>
            </li>
          </ul>
        </section>
      </div>

      <section v-if="social" class="box social">
        <h3>社交概览</h3>
        <p class="meta">
          <span
            class="jump"
            role="button"
            tabindex="0"
            title="打开好友列表"
            @click="go('friends')"
            @keydown="onTileKey($event, 'friends')"
          >好友总数 {{ social.count }}</span>
          <template v-if="social.mutual != null">  ·  共同好友 {{ social.mutual }}</template>
        </p>
        <div v-if="social.avatars.length" class="faces">
          <img
            v-for="f in social.avatars"
            :key="f.steamId"
            :src="f.avatarFull"
            :title="f.personaName || f.steamId"
            alt=""
          />
        </div>
      </section>
    </template>
  </div>
</template>

<style scoped>
.panel {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  overflow: auto;
  padding: 16px;
}
.banner {
  display: flex;
  gap: 20px;
  align-items: flex-start;
  padding: 20px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface-2);
}
.avatar {
  width: 120px;
  height: 120px;
  border-radius: 12px;
  object-fit: cover;
  flex-shrink: 0;
}
.avatar.ph { background: var(--surface); border: 1px solid var(--border); }
.banner-info { flex: 1; min-width: 0; }
.name-row { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; margin-bottom: 10px; }
.name { font-size: 22px; margin: 0; cursor: pointer; }
.name:hover { color: var(--accent); }
.state-tag {
  font-size: 11px;
  padding: 3px 8px;
  border-radius: 999px;
  background: var(--surface);
  color: var(--muted);
}
.state-tag.online { background: var(--success-soft); color: var(--success); }
.state-tag.away { background: var(--warn-soft); color: var(--warn); }
.state-tag.offline { background: var(--surface); color: var(--muted); }
.state-tag.ok { background: var(--success-soft); color: var(--success); }
.state-tag.private { background: var(--danger-soft); color: var(--danger); }
.meta { font-size: 13px; color: var(--muted); margin: 0 0 6px; line-height: 1.5; }
.meta code { font-family: var(--mono); font-size: 12px; color: var(--text); }
.link {
  margin-left: 8px;
  border: 0;
  background: none;
  color: var(--accent);
  cursor: pointer;
  font-size: 12px;
}
.link:hover { text-decoration: underline; }
.jump { color: var(--accent); cursor: pointer; }
.jump:hover { text-decoration: underline; }
.cards {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
  gap: 10px;
}
.tile {
  padding: 14px 16px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-2);
}
.tile.clickable { cursor: pointer; }
.tile.clickable:hover { border-color: var(--accent); }
.num { font-size: 22px; font-weight: 700; line-height: 1.3; }
.lab { font-size: 12px; color: var(--muted); margin-top: 4px; }
.hint { font-size: 11px; color: var(--muted); margin-top: 2px; }
.split { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
@media (max-width: 900px) {
  .split { grid-template-columns: 1fr; }
}
.box {
  padding: 14px 16px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-2);
  min-width: 0;
}
.box h3 { font-size: 14px; margin: 0 0 12px; }
.rank { list-style: none; display: flex; flex-direction: column; gap: 8px; }
.rank li {
  display: grid;
  grid-template-columns: 24px 1fr auto;
  gap: 8px;
  align-items: center;
  font-size: 13px;
}
.idx { color: var(--muted); font-variant-numeric: tabular-nums; }
.val { color: var(--muted); font-size: 12px; white-space: nowrap; }
.list { list-style: none; display: flex; flex-direction: column; gap: 10px; }
.list .t { font-size: 13px; font-weight: 600; }
.list .s { font-size: 12px; color: var(--muted); margin-top: 2px; }
.empty { font-size: 12px; color: var(--muted); margin: 0; }
.rate-row { display: flex; justify-content: space-between; gap: 8px; font-size: 12px; margin-bottom: 6px; }
.muted { color: var(--muted); }
.bar {
  height: 8px;
  background: var(--surface);
  border-radius: 999px;
  overflow: hidden;
  margin-bottom: 12px;
}
.bar i { display: block; height: 100%; background: var(--accent); border-radius: 999px; }
.social .faces { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 10px; }
.social .faces img {
  width: 36px;
  height: 36px;
  border-radius: 8px;
  object-fit: cover;
  border: 1px solid var(--border);
}
.loading-wrap { display: flex; flex-direction: column; gap: 10px; }
.avatar-skeleton { width: 120px; height: 120px; border-radius: 12px; }
.skeleton-row { height: 24px; max-width: 400px; }
.refresh-hint { font-size: 12px; color: var(--accent); }
.info-banner { font-size: 12px; color: var(--muted); }
</style>
