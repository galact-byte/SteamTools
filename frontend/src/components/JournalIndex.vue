<script setup>
import { computed, ref } from 'vue'
import JournalArt from './JournalArt.vue'
import Icon from './Icon.vue'
import { displayAppName } from '../utils/storePrices.js'
import { formatPlaytime } from '../utils/libraryStats.js'

const props = defineProps({ page: String, games: Array, accounts: Array })
const emit = defineEmits(['open', 'record', 'compare'])
const comparisons = { library: '游戏库', wishlist: '愿望单', achievement: '成就', friends: '好友', playtime: '游玩时长' }
const pages = {
  stats: ['游戏统计', '时长排行'], duel: ['多账号比对', '本地账号'],
}
const played = computed(() => props.games.filter(g => g.playtimeForever > 0).sort((a,b) => b.playtimeForever - a.playtimeForever))
const total = computed(() => played.value.reduce((n,g) => n + g.playtimeForever, 0))
const favorite = computed(() => played.value[0])
const showHours = ref(false)
const hours = minutes => (minutes / 60).toLocaleString('zh-CN', { minimumFractionDigits: 1, maximumFractionDigits: 1 })
</script>

<template>
  <section v-for="(title, side) in pages[page]" :key="title" class="paper chapter insert" :class="side ? 'right-page' : 'left-page'">
    <div class="paperhead">
      <component :is="side ? 'h2' : 'h1'">{{ title }}</component>
      <template v-if="page === 'stats'">
        <button v-if="!side" title="详细统计与游戏库估值" @click="emit('open', 'gamestats')">详细统计 <Icon name="arrow-right" /></button>
        <button v-else-if="favorite" @click="showHours = !showHours">{{ showHours ? '显示占比' : '显示小时' }}</button>
      </template>
    </div>
    <div class="note">
      <template v-if="page === 'stats' && !side">
        <div class="ticket stats-ticket">
          <div>
            <span>累计游玩</span>
            <strong :title="formatPlaytime(total)">{{ hours(total) }}<small> 小时</small></strong>
            <small v-if="games.length">平均每款 {{ hours(total / games.length) }} 小时</small>
          </div>
          <div class="stub" aria-hidden="true">
            <svg class="stamp" viewBox="0 0 120 120">
              <g stroke="currentColor" fill="none">
                <circle cx="60" cy="60" r="55" stroke-width="3" />
                <circle cx="60" cy="60" r="48" stroke-dasharray="2 3" stroke-width="6" />
                <circle cx="60" cy="60" r="36" />
              </g>
              <path fill="currentColor" d="M60 27 66 52 86 60 66 67 60 93 54 67 34 60 54 52ZM39 39l16 8-6 6zm42 0L71 53l-6-6zM39 81l10-14 6 6zm42 0-16-8 6-6Z" />
            </svg>
            <div class="barcode"></div>
          </div>
        </div>
        <div v-if="favorite" class="favorite">
          <button class="snap" :title="displayAppName(favorite)" @click="emit('record', favorite.appId)">
            <JournalArt :game="favorite" />
            <strong>{{ displayAppName(favorite) }}</strong>
          </button>
          <div class="caption">
            <b>玩得最多</b>
            <p :title="formatPlaytime(favorite.playtimeForever)">累计 {{ hours(favorite.playtimeForever) }} 小时</p>
            <svg viewBox="0 0 109 42" aria-hidden="true"><path d="M101 5Q71 46 11 22M25 35 9 22 27 16" /></svg>
          </div>
        </div>
      </template>
      <div v-else-if="page === 'stats'" class="index-lines ranks">
        <p v-if="!played.length">暂无游玩记录</p>
        <button v-for="(g,i) in played.slice(0,10)" :key="g.appId" :title="`${displayAppName(g)} · ${formatPlaytime(g.playtimeForever)}`" @click="emit('record',g.appId)">
          <i>{{ String(i+1).padStart(2, '0') }}</i><span>{{ displayAppName(g) }}</span>
          <b class="rank-track" aria-hidden="true"><b :style="{ width: `${g.playtimeForever / favorite.playtimeForever * 100}%` }" /></b>
          <strong>{{ showHours ? `${hours(g.playtimeForever)} h` : `${(g.playtimeForever / total * 100).toFixed(1)}%` }}</strong>
        </button>
      </div>
      <div v-else-if="page === 'duel' && !side" class="index-lines">
        <button v-for="(name, kind) in comparisons" :key="kind" @click="emit('compare',kind)"><Icon name="compare" /><span>{{ name }}比对</span><Icon name="arrow-right" /></button>
      </div>
      <template v-else-if="page === 'duel'">
        <p v-if="accounts.length < 2">添加至少两个账号后即可比对。</p>
        <div class="entryline" v-for="account in accounts" :key="account.id"><span>{{ account.steamName || account.label || account.steamId }}</span>{{ account.region }}</div>
      </template>
    </div>
    <footer v-if="page !== 'stats' || !side">
      <template v-if="page === 'stats'">
        <span>玩过 {{ played.length }} 款 · 未游玩 {{ games.length - played.length }} 款</span>
        <button @click="emit('open', 'achievements')">游戏成就 <Icon name="arrow-right" /></button>
      </template>
      <button v-if="page === 'duel'" @click="emit('open',side ? 'accounts' : 'inspect')">{{ side ? '管理账号' : '账号检查' }} <Icon name="arrow-right" /></button>
    </footer>
  </section>
</template>

<style scoped>
.stats-ticket { height: clamp(120px, 24vh, 280px); margin-top: 0; }
.stats-ticket > div:first-child { width: 70%; overflow-wrap: anywhere; }
.stats-ticket .stub { grid-template-rows: minmax(0, 3fr) 1fr; }
.stats-ticket .stamp { max-height: 90%; }
.favorite { display: flex; align-items: center; justify-content: space-between; padding: 3vh 2% 2vh; }
.favorite .caption { transform: none; }
.favorite .snap :deep(img), .favorite .snap :deep(.art-fallback) {
  width: 100%; height: clamp(64px, min(12vh, 9.4vw), 192px); object-fit: cover;
}
.ranks.index-lines button { gap: 10px; min-height: clamp(44px, 7.5vh, 80px); }
.ranks strong { min-width: 5em; text-align: right; font-family: var(--num); }
.rank-track { width: 22%; height: 7px; border-radius: 999px; overflow: hidden; background: var(--rule); }
.rank-track b { display: block; height: 100%; border-radius: 999px; background: var(--pine); }
.ranks.index-lines button:first-of-type .rank-track b { background: var(--page-accent); }
</style>
