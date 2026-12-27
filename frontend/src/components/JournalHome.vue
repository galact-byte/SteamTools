<script setup>
import { computed, ref, useId, watch } from 'vue'
import { displayAppName } from '../utils/storePrices.js'
import Icon from './Icon.vue'
import JournalArt from './JournalArt.vue'

const props = defineProps({
  games: { type: Array, default: () => [] },
  account: Object,
  profile: Object,
  sheet: { type: Number, default: 0 },
  busy: Boolean,
  error: String,
  loaded: Boolean,
})
const emit = defineEmits(['turn', 'record', 'query', 'open'])
const arc = useId()
const player = computed(() => {
  const profile = props.profile?.profile
  return (props.account && profile?.steamId === props.account.steamId && profile?.personaName)
    || props.account?.steamName || props.account?.label || props.account?.steamId || '尚未添加账号'
})
const avatarUrl = computed(() => {
  const profile = props.profile?.profile
  if (!props.account || profile?.steamId !== props.account.steamId) return ''
  return String(profile?.avatarFull || '').trim()
})
const avatarFailed = ref(false)
watch(avatarUrl, () => { avatarFailed.value = false })
const ready = computed(() => props.account && props.loaded)
const played = computed(() => ready.value ? props.games.filter(game => game.playtimeForever > 0) : [])
const minutes = computed(() => played.value.reduce((sum, game) => sum + game.playtimeForever, 0))
const last = computed(() => Math.max(0, Math.ceil((played.value.length - 2) / 4)))
const page = computed(() => Math.min(last.value, Math.max(0, props.sheet)))
const pages = computed(() => {
  const start = page.value * 4
  return [page.value ? played.value.slice(start - 2, start) : null, played.value.slice(start, start + 2)]
})
const personalLinks = { dashboard: '账号概览', badges: '徽章', friends: '好友', bans: '封禁' }
const number = n => String(n).padStart(2, '0')
const hours = n => (n / 60).toLocaleString('zh-CN', { minimumFractionDigits: 1, maximumFractionDigits: 1 })
function when(timestamp) {
  if (!(timestamp > 0)) return '日期未知'
  const date = new Date(timestamp * 1000)
  const today = new Date()
  const day = d => Date.UTC(d.getFullYear(), d.getMonth(), d.getDate())
  const days = (day(today) - day(date)) / 86400000
  if (days === 0) return '今天'
  if (days === 1) return '昨天'
  return days > 1 && days < 30 ? `${days} 天前` : date.toLocaleDateString('zh-CN')
}
</script>

<template>
  <template v-for="(entries, side) in pages" :key="side">
    <section v-if="!entries" class="paper left-page profile">
      <div class="paperhead">
        <h1>玩家档案</h1>
        <button v-if="account" type="button" @click="emit('open', 'profile')">个人资料 <Icon name="arrow-right" /></button>
      </div>
      <div class="identity">
        <div class="portrait">
          <img
            v-if="avatarUrl && !avatarFailed"
            :src="avatarUrl"
            :alt="player"
            class="mount avatar-photo"
            decoding="async"
            @error="avatarFailed = true"
          />
          <svg v-else viewBox="0 0 160 146" class="mount" aria-hidden="true">
            <path fill="var(--gold)" d="M0 0h160v146H0z" />
            <circle cx="111" cy="48" r="32" fill="var(--bone)" />
            <path fill="var(--orange)" d="m0 49 31 19 21-7 25 21 42-26 41 25v65H0Z" />
            <path fill="var(--pine)" d="m0 97 59-72 78 97 23-1v25H0Z" />
            <path fill="var(--bone)" d="M59 25 22 70 46 58 36 77 62 51 75 65 70 52 94 69Z" />
            <path fill="var(--navy)" d="M0 97 59 25 40 77 78 61 138 128 0 146Z" opacity=".23" />
            <path fill="var(--navy)" d="M0 122 14 110 34 119 64 92 87 99 123 77 160 58v88H0Z" />
            <path fill="var(--navy)" d="m17 87-8 20h4l-9 13h25l-9-13h4zm25 16-7 15h4l-8 10h21l-8-10h4zm93-58-11 26h5l-13 18h37l-14-18h5z" />
            <path stroke="var(--navy)" d="m79 24 5 2 4-4m8 12 4 2 4-4m-7-14 4 2 4-4" fill="none" stroke-width="2" />
          </svg>
        </div>
        <div class="player">
          <button v-if="account" type="button" class="player-name" :title="`管理账号：${player}`" @click="emit('open', 'accounts')">
            <strong>{{ player }}</strong>
          </button>
          <strong v-else>{{ player }}</strong>
          <div v-if="account">{{ [account.region, account.level > 0 && `等级 ${account.level}`].filter(Boolean).join('　/　') }}</div>
          <button v-if="account" type="button" @click="emit('open', 'list')">
            <Icon name="gamepad" /> {{ ready ? `${games.length} 款游戏` : '游戏清单' }} <Icon name="arrow-right" />
          </button>
          <button v-else type="button" @click="emit('open', 'accounts')">添加账号 <Icon name="arrow-right" /></button>
        </div>
      </div>
      <div class="ticket">
        <div>
          <span>累计游玩</span>
          <strong>{{ ready ? hours(minutes) : '—' }}<small> 小时</small></strong>
          <button v-if="account" type="button" @click="emit('open', 'stats')">游戏统计 <Icon name="arrow-right" /></button>
        </div>
        <div class="stub" aria-hidden="true">
          <svg class="stamp" viewBox="0 0 120 120">
            <g stroke="currentColor" fill="none">
              <circle cx="60" cy="60" r="55" stroke-width="3" />
              <circle cx="60" cy="60" r="50" stroke-dasharray="2 3" stroke-width="4" />
              <circle cx="60" cy="60" r="36" />
              <path :id="arc" d="M19 60a41 41 0 1 1 82 0 41 41 0 1 1 -82 0" stroke="none" />
            </g>
            <g fill="currentColor">
              <text font-size="9.2" font-weight="700" letter-spacing="1.5">
                <textPath :href="`#${arc}`">{{ account ? Array.from(player).slice(0, 7).join('') + ' · ' : '' }}STEAMTOOLS · PLAYER ·</textPath>
              </text>
              <path d="M60 27 66 52 86 60 66 67 60 93 54 67 34 60 54 52ZM39 39l16 8-6 6zm42 0L71 53l-6-6zM39 81l10-14 6 6zm42 0-16-8 6-6Z" />
            </g>
          </svg>
          <div class="barcode"></div>
        </div>
      </div>
      <footer>
        <template v-if="account">
          <button v-for="(label, id) in personalLinks" :key="id" type="button" @click="emit('open', id)">{{ label }}</button>
        </template>
        <span v-else>支持从本机 Steam 导入或手动添加</span>
      </footer>
    </section>
    <section v-else class="paper diary" :class="side ? 'right-page recto' : 'left-page verso'">
      <div class="paperhead">
        <h2>{{ !side ? '游玩足迹' : page && !entries.length ? '照片索引' : '最近游玩' }}</h2>
        <span v-if="!side" class="signature">{{ player }}</span>
        <button v-else-if="account" type="button" @click="emit('open', 'recent')">近两周 <Icon name="arrow-right" /></button>
      </div>
      <div v-if="entries.length" class="snaps" :class="{ solo: entries.length === 1 }">
        <div v-for="game in entries" :key="game.appId" class="entry">
          <button class="snap" type="button" :title="displayAppName(game)" @click="emit('record', game.appId)">
            <JournalArt :game="game" />
            <strong>{{ displayAppName(game) }}</strong>
          </button>
          <div class="caption">
            <b>{{ when(game.rtimeLastPlayed) }}</b>
            <p>累计 {{ game.playtimeForever < 60 ? `${game.playtimeForever} 分钟` : `${hours(game.playtimeForever)} 小时` }}</p>
            <svg viewBox="0 0 109 42" aria-hidden="true"><path d="M101 5Q71 46 11 22M25 35 9 22 27 16" /></svg>
          </div>
        </div>
      </div>
      <div v-else-if="page" class="prints">
        <button v-for="game in played.slice(0, 6)" :key="game.appId" type="button" :title="displayAppName(game)" :aria-label="displayAppName(game)" @click="emit('record', game.appId)">
          <JournalArt :game="game" />
        </button>
      </div>
      <div v-else class="library-state" role="status">
        <p v-if="!account">添加账号后，在这里查看游玩记录。</p>
        <p v-else-if="busy">正在查询游戏库…</p>
        <template v-else>
          <p v-if="error">{{ error }}</p>
          <p v-else-if="!loaded">查询游戏库后即可查看游玩记录。</p>
          <p v-else>{{ games.length ? '暂无游玩记录' : '游戏库为空' }}</p>
          <button type="button" class="query-library" @click="emit('query')">{{ error ? '重试' : loaded ? '刷新游戏库' : '查询游戏库' }}</button>
        </template>
      </div>
      <footer>
        <button v-if="!side" type="button" @click="emit('turn', -1)">上一页</button>
        <template v-else>
          <span>{{ number(page + 1) }}　/　{{ number(last + 1) }}</span>
          <button v-if="page < last" type="button" @click="emit('turn', 1)">下一页 <Icon name="arrow-right" /></button>
          <button v-else-if="ready && games.length" type="button" @click="emit('open', 'list')">游戏清单 <Icon name="arrow-right" /></button>
        </template>
      </footer>
      <button v-if="!side || page < last" type="button" class="fold" :class="side ? 'more' : 'back'" :aria-label="side ? '下一页' : '上一页'" @click="emit('turn', side ? 1 : -1)"></button>
    </section>
  </template>
</template>

<style scoped>
.player, .prints button, .snaps, .entry, .snap { min-width: 0; }
.portrait { flex-shrink: 0; }
.avatar-photo { aspect-ratio: 1 / 1; object-fit: cover; filter: contrast(0.98) saturate(0.94); }
.identity .player-name { max-width: 100%; text-decoration: none; }
.player strong, .signature, .snap strong { display: block; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.signature { max-width: 48%; }
.library-state { display: grid; justify-items: center; align-content: center; gap: 12px; overflow-wrap: anywhere; text-align: center; min-height: 0; }
.library-state p { max-height: 25vh; overflow: auto; }
.query-library { color: var(--page-accent); font-weight: bold; }
.snap :deep(.art-fallback) { height: clamp(68px, min(14vh, 10.9vw), 220px); }
.solo .snap :deep(.art-fallback) { height: min(21vh, 15vw); }
.prints :deep(img), .prints :deep(.art-fallback) { width: 100%; height: min(15vh, 10vw); object-fit: cover; }
@media (max-height: 690px) {
  .snaps:not(.solo) .snap :deep(.art-fallback) { height: min(12vh, 9.4vw); }
}
</style>
