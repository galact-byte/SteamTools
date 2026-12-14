<script setup>
import { ref, computed, onMounted, onBeforeUnmount, nextTick } from 'vue'
import JournalArt from './JournalArt.vue'
import Icon from './Icon.vue'
import { findGames } from '../utils/journal.js'
import { displayAppName } from '../utils/storePrices.js'
import { lastPlayedText } from '../utils/libraryStats.js'

const props = defineProps({ games: Array })
const emit = defineEmits(['record', 'all'])
const trigger = ref(null), quick = ref(null), input = ref(null)
const open = ref(false), query = ref('')
const matches = computed(() => findGames(props.games, query.value, displayAppName))
function show() {
  open.value = true
  nextTick(() => input.value?.focus())
}
function close(focus = true) {
  open.value = false
  query.value = ''
  if (focus) nextTick(() => trigger.value?.focus())
}
function choose(game) {
  if (game) emit('record', game.appId)
  else emit('all', query.value.trim())
  close(false)
}
function key(event) {
  if (event.isComposing) return
  const items = [...quick.value.querySelectorAll('.hits button')]
  if (event.key === 'Enter' && event.target === input.value) items[0]?.click()
  if (!items.length || !['ArrowUp','ArrowDown'].includes(event.key)) return
  event.preventDefault()
  const i = items.indexOf(event.target)
  const next = i + (event.key === 'ArrowUp' ? -1 : 1)
  if (i < 0 && next < 0) items.at(-1).focus()
  else (items[next] || input.value).focus()
}
function dismiss(event) {
  if (open.value && !quick.value?.contains(event.target)) close(false)
}
onMounted(() => {
  document.addEventListener('pointerdown', dismiss)
  document.addEventListener('focusin', dismiss)
})
onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', dismiss)
  document.removeEventListener('focusin', dismiss)
})
defineExpose({ show, close, open })
</script>

<template>
  <button ref="trigger" class="find" :aria-expanded="open" @click="show"><Icon name="search" />找游戏 <kbd>/</kbd></button>
  <section v-if="open" id="quick" ref="quick" aria-label="查找全部游戏" @keydown="key">
    <div class="lookup"><Icon name="search" />
      <input ref="input" v-model="query" type="search" autocomplete="off" aria-label="在全部游戏中搜索名称或 AppID" placeholder="搜索游戏名或 AppID" />
      <button class="mini" aria-label="关闭搜索" @click="close()">×</button>
    </div>
    <div class="slip">
      <p role="status">{{ query.trim() ? matches.length ? `找到 ${matches.length} 款` : '未找到游戏，请核对名称或 AppID' : matches.length ? '最近游玩' : '暂无游玩记录' }}</p>
      <div class="hits">
        <button v-for="game in matches.slice(0, 5)" :key="game.appId" @click="choose(game)">
          <JournalArt :game="game" /><span><b>{{ displayAppName(game) }}</b><small v-if="query.trim()">AppID {{ game.appId }}</small></span>
          <span>{{ lastPlayedText(game) }}</span>
        </button>
        <button v-if="query.trim() && matches.length" class="all-hits" @click="choose()">在清单中查看 {{ matches.length }} 款 <Icon name="arrow-right" /></button>
      </div>
    </div>
  </section>
</template>
