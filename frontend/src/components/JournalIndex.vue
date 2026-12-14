<script setup>
import { computed } from 'vue'
import Icon from './Icon.vue'
import { displayAppName } from '../utils/storePrices.js'
import { formatPlaytime } from '../utils/libraryStats.js'

const props = defineProps({ page: String, games: Array, items: Array, accounts: Array })
const emit = defineEmits(['open', 'record', 'credit', 'compare'])
const comparisons = { library: '游戏库', wishlist: '愿望单', achievement: '成就', friends: '好友', playtime: '游玩时长' }
const pages = {
  tools: ['工具目录', '实用工具'],
  stats: ['游玩统计', '时长排行'], duel: ['多账号比对', '本地账号'],
}
const played = computed(() => props.games.filter(g => g.playtimeForever > 0).sort((a,b) => b.playtimeForever - a.playtimeForever))
const total = computed(() => played.value.reduce((n,g) => n + g.playtimeForever, 0))
const tools = computed(() => props.items.filter(i => !['achievements','minitools'].includes(i.id)))
function links(side) {
  return side ? tools.value.slice(3) : tools.value.slice(0,3)
}
</script>

<template>
  <section v-for="(title, side) in pages[page]" :key="title" class="paper chapter insert" :class="side ? 'right-page' : 'left-page'">
    <div class="paperhead"><component :is="side ? 'h2' : 'h1'">{{ title }}</component></div>
    <div class="note">
      <template v-if="page === 'stats' && !side">
        <div class="ticket"><div><span>累计游玩</span><strong>{{ formatPlaytime(total) }}</strong></div></div>
        <div class="entryline">玩过 {{ played.length }} 款 · 未游玩 {{ games.length - played.length }} 款</div>
        <div class="index-lines">
          <button @click="emit('open', 'gamestats')"><Icon name="bar-chart" /><span>详细统计与游戏库估值</span><Icon name="arrow-right" /></button>
          <button @click="emit('open', 'achievements')"><Icon name="trophy" /><span>游戏成就</span><Icon name="arrow-right" /></button>
        </div>
      </template>
      <div v-else-if="page === 'stats'" class="index-lines">
        <p v-if="!played.length">暂无游玩记录</p>
        <button v-for="(g,i) in played.slice(0,10)" :key="g.appId" @click="emit('record',g.appId)">
          <i>{{ i+1 }}</i><span :title="displayAppName(g)">{{ displayAppName(g) }}</span>{{ formatPlaytime(g.playtimeForever) }}
        </button>
      </div>
      <div v-else-if="page === 'duel' && !side" class="index-lines">
        <button v-for="(name, kind) in comparisons" :key="kind" @click="emit('compare',kind)"><Icon name="compare" /><span>{{ name }}比对</span><Icon name="arrow-right" /></button>
      </div>
      <template v-else-if="page === 'duel'">
        <p v-if="accounts.length < 2">添加至少两个账号后即可比对。</p>
        <div class="entryline" v-for="account in accounts" :key="account.id"><span>{{ account.steamName || account.label || account.steamId }}</span>{{ account.region }}</div>
      </template>
      <div v-else class="index-lines">
        <button v-for="item in links(side)" :key="item.id" @click="emit('open',item.id)"><Icon :name="item.icon" /><span>{{ item.label }}</span><Icon name="arrow-right" /></button>
      </div>
    </div>
    <footer>
      <button v-if="page === 'tools' && !side" class="credit" @click="emit('credit')">Galact</button>
      <button v-if="page === 'duel'" @click="emit('open',side ? 'accounts' : 'inspect')">{{ side ? '管理账号' : '账号检查' }} <Icon name="arrow-right" /></button>
    </footer>
  </section>
</template>
