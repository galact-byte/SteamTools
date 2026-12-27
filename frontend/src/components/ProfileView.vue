<script setup>
import { computed, watch, onMounted } from 'vue'
import { ClipboardSetText } from '../../wailsjs/runtime/runtime'
import { isPrivateError } from '../utils/errorMapper.js'
import { ownedGenreJob, ensureGenreHooks, peekGenreCache } from '../utils/genreEnrich.js'
import {
  ownedGamesOf, hoursCardText, accountAgeText, playerLevelOf, wishlistCountOf,
  collectAchievements, recentPlayed, topPlaytimeRows, topTagRows, friendBoard,
} from '../utils/profileBoard.js'
import EmptyState from './EmptyState.vue'
import JournalArt from './JournalArt.vue'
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
const favorite = computed(() => topPlay.value.length && games.value.find(g => g.appId === topPlay.value[0].appId))
const tags = computed(() => topTagRows(games.value, ownedGenreJob.map, 5))
const recent = computed(() => recentPlayed(games.value, 3))
const social = computed(() => friendBoard(props.steamId, props.accounts))
const achieveAppId = computed(() => Number(recent.value[0]?.appId) || Number(topPlay.value[0]?.appId) || 0)

function go(page, extra) {
  emit('navigate', page, extra)
}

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
  <div class="profile-log">
    <template v-if="loading && !result">
      <div v-for="i in 5" :key="i" class="skeleton" />
    </template>
    <EmptyState v-else-if="error && !result" title="查询失败" :description="error" :private="isPrivateError(error)"
      hint="请在 Steam 隐私设置中将「我的个人资料」设为公开" />
    <EmptyState v-else-if="!profile?.steamId && !result?.warning" title="尚未查询" description="选择账号后点击「查询」获取用户资料" />
    <template v-else>
      <div v-if="loading" role="status">正在刷新实时数据…</div>
      <div v-if="result.warning" class="info-banner">{{ result.warning }}</div>
      <template v-if="profile?.steamId">
        <figure v-if="favorite">
          <JournalArt class="photo" :game="favorite" />
          <figcaption>游玩最久 · {{ topPlay[0].name }}</figcaption>
        </figure>
        <dl>
          <div>
            <dt>昵称</dt>
            <dd>
              <img v-if="profile.avatarFull" :key="profile.avatarFull" :src="profile.avatarFull" alt="" @error="$event.target.hidden = true" />
              <button type="button" title="点击复制昵称" @click="copyText(profile.personaName, '已复制昵称')">{{ profile.personaName || '未知' }}</button>
            </dd>
          </div>
          <div><dt>个人资料</dt><dd>{{ profile.onlineState || '未知' }} · {{ profile.isPublic ? '公开' : '未公开' }}</dd></div>
          <div><dt>注册时间</dt><dd>{{ profile.timeCreated || '—' }}</dd></div>
          <div><dt>SteamID64</dt><dd><button type="button" title="复制 SteamID" @click="copyText(profile.steamId, '已复制 SteamID')"><code>{{ profile.steamId }}</code> 复制</button></dd></div>
          <div v-if="age"><dt>账号年龄</dt><dd>{{ age }}</dd></div>
          <div><dt>区服</dt><dd>{{ region || 'CN' }}<template v-if="level != null"> · Lv.{{ level }}</template></dd></div>
        </dl>
      </template>
      <section v-if="hasOwned || wishCount != null || ach" class="links">
        <button type="button" @click="go('owned')">拥有游戏 <b>{{ hasOwned ? games.length + ' 款' : '暂无游戏库缓存' }}</b></button>
        <button type="button" @click="go('gamestats')">总游戏时长 <b>{{ hasOwned ? hoursCardText(totalMinutes) : '暂无游戏库缓存' }}</b></button>
        <button v-if="ach" type="button" :disabled="!achieveAppId" @click="go('achievements', achieveAppId)">已解锁成就 <b>{{ ach.unlocked }} / {{ ach.total }}</b></button>
        <button type="button" @click="go('wishlist')">愿望单 <b>{{ wishCount == null ? '暂无愿望单缓存' : wishCount + ' 款' }}</b></button>
      </section>
      <template v-if="hasOwned">
        <h3>游玩时长排行</h3>
        <ol v-if="topPlay.length">
          <li v-for="(g, i) in topPlay" :key="g.appId">
            <span>{{ i + 1 }}</span>
            <StoreGameName :app-id="g.appId" :name="g.name" @copied="emit('toast', `已复制游戏编号 ${$event}`)" />
            <small>{{ g.text }}</small>
          </li>
        </ol>
        <p v-else>暂无时长数据</p>
        <h3>游戏类型占比</h3>
        <StatsHBarChart v-if="tags.length" :items="tags" :max-bars="5" />
        <p v-else>暂无标签数据</p>
      </template>
      <section v-if="ach">
        <h3>成就概览</h3>
        <span>总完成率 {{ ach.rate }}% · 已查询 {{ ach.gameCount }} 款游戏</span>
        <progress aria-label="成就总完成率" :value="ach.rate" max="100" />
        <ul v-if="ach.recent.length">
          <li v-for="(a, i) in ach.recent" :key="i">
            <strong>{{ a.name }}</strong>
            <div><StoreGameName :app-id="a.appId" :name="a.game" @copied="emit('toast', `已复制游戏编号 ${$event}`)" /> · {{ a.at }}</div>
          </li>
        </ul>
        <p v-else>暂无已解锁记录</p>
      </section>
      <section v-if="recent.length">
        <h3>最近活动</h3>
        <ul>
          <li v-for="g in recent" :key="g.appId">
            <StoreGameName :app-id="g.appId" :name="g.name" @copied="emit('toast', `已复制游戏编号 ${$event}`)" />
            <div>上次游玩 {{ g.lastPlayed || '—' }}</div>
          </li>
        </ul>
      </section>
      <section v-if="social">
        <h3>社交概览</h3>
        <button type="button" title="打开好友列表" @click="go('friends')">好友总数 {{ social.count }}</button>
        <template v-if="social.mutual != null"> · 共同好友 {{ social.mutual }}</template>
        <div class="faces">
          <img v-for="f in social.avatars" :key="f.steamId" :src="f.avatarFull" :title="f.personaName || f.steamId" alt="" @error="$event.target.hidden = true" />
        </div>
      </section>
    </template>
  </div>
</template>

<style scoped>
.profile-log { color:var(--ink); font-size:clamp(15px, calc(var(--unit) * 1.42), 19px); line-height:1.5; overflow-wrap:anywhere; }
.skeleton { height:38px; margin-bottom:10px; }
figure { width:86%; max-width:360px; margin:10px auto; padding:6px; background:var(--paper); box-shadow:0 2px 6px var(--line); transform:rotate(-2deg); }
.photo { width:100%; aspect-ratio:2.8; object-fit:cover; }
dd img { width:24px; height:24px; margin-right:6px; vertical-align:middle; }
figcaption { font-size:14px; text-align:center; margin-top:5px; }
dl,ol,ul { margin:0; padding:0; list-style:none; }
dl div,.links button { display:flex; align-items:baseline; justify-content:space-between; gap:8px; width:100%; border-bottom:1px solid var(--line); padding:11px 0; }
dt { flex:none; }
dd { text-align:right; font-weight:700; margin:0; }
button { padding:0; background:none; border:0; font:inherit; color:var(--pine); cursor:pointer; }
button:enabled:hover { text-decoration:underline; }
button:disabled { cursor:default; color:var(--ink); }
h3 { margin:18px 0 6px; font-size:clamp(16px, calc(var(--unit) * 1.5), 20px); }
li { padding:6px 0; }
ol li { display:grid; grid-template-columns:18px minmax(0,1fr) auto; gap:6px; align-items:center; }
progress { width:100%; accent-color:var(--pine); }
.faces { display:flex; flex-wrap:wrap; gap:6px; margin-top:8px; }
.faces img { width:32px; height:32px; border-radius:50%; }
</style>
