<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useVirtualList } from '../composables/useVirtualList.js'
import { genresOf } from '../utils/genreEnrich.js'
import { formatPlaytime, lastPlayedText, pct } from '../utils/libraryStats.js'
import { displayAppName } from '../utils/storePrices.js'
import Icon from './Icon.vue'
import JournalArt from './JournalArt.vue'

const props = defineProps({
  games: { type: Array, required: true },
  selected: Number,
  state: { type: Object, required: true },
})
const emit = defineEmits(['select', 'shelf', 'batch'])
const search = ref(null)
const query = computed(() => props.state.query.trim().toLowerCase())
const minutes = g => g.playtimeForever || 0
const total = computed(() => props.games.reduce((sum, g) => sum + minutes(g), 0))
const collator = new Intl.Collator('zh-CN')
const ordered = computed(() => {
  const sort = props.state.sort
  return [...props.games].sort((a, b) => {
    if (sort === 'name') return collator.compare(displayAppName(a), displayAppName(b))
    if (sort === 'recent') return (b.rtimeLastPlayed || 0) - (a.rtimeLastPlayed || 0)
    return minutes(b) - minutes(a)
  })
})
const matches = computed(() => {
  const q = query.value
  if (!q) return ordered.value
  const list = ordered.value.filter(g => String(g.appId).includes(q) || displayAppName(g).toLowerCase().includes(q))
  const exact = list.findIndex(g => String(g.appId) === q)
  if (exact > 0) list.unshift(...list.splice(exact, 1))
  return list
})
const results = computed(() => {
  const list = matches.value
  switch (props.state.filter) {
    case 'played': return list.filter(g => minutes(g) > 0)
    case 'zero': return list.filter(g => !minutes(g))
    case 'recent': {
      const cutoff = Math.floor(Date.now() / 1000) - 14 * 86400
      return list.filter(g => g.rtimeLastPlayed >= cutoff)
    }
    default: return list
  }
})
const blocked = computed(() => !results.value.length && query.value && matches.value.length > 0)
const index = computed(() => Math.max(0, results.value.findIndex(g => g.appId === props.selected)))
const record = computed(() => results.value[index.value])
const genres = computed(() => record.value ? genresOf(record.value.appId).join('　·　') : '')

const rowHeight = 56
const { scrollRef, slice, start, padTop, onScroll, measure } = useVirtualList(results, { rowHeight })
function rememberScroll() {
  props.state.scroll = scrollRef.value.scrollTop
  onScroll()
}
function reveal(i) {
  const el = scrollRef.value
  if (!el) return
  const top = i * rowHeight
  if (top < el.scrollTop) el.scrollTop = top
  else if (top + rowHeight > el.scrollTop + el.clientHeight) el.scrollTop = top + rowHeight - el.clientHeight
  props.state.scroll = el.scrollTop
  measure()
}
function restore() {
  const el = scrollRef.value
  if (!el) return
  el.scrollTop = props.state.scroll
  if (props.state.scroll > 0) measure()
  else reveal(index.value)
  if (record.value && record.value.appId !== props.selected) emit('select', record.value.appId)
}
watch([() => props.state, query, () => props.state.filter, () => props.state.sort, () => props.selected],
  ([state, q, filter, sort], [previous, oldQuery, oldFilter, oldSort]) => {
    if (state !== previous) return restore()
    if (q === oldQuery && filter === oldFilter && sort === oldSort) return reveal(index.value)
    const first = results.value[0]
    const game = first && String(first.appId) === q ? first : record.value
    if (game && game.appId !== props.selected) emit('select', game.appId)
    if (scrollRef.value) scrollRef.value.scrollTop = 0
    reveal(game === first ? 0 : index.value)
  }, { flush: 'post' })

async function move(event, i) {
  const last = results.value.length - 1
  const target = { ArrowDown: Math.min(i + 1, last), ArrowUp: Math.max(0, i - 1), Home: 0, End: last }[event.key]
  if (target == null) return
  event.preventDefault()
  emit('select', results.value[target].appId)
  reveal(target)
  await nextTick()
  scrollRef.value?.querySelector(`[data-index="${target}"]`)?.focus({ preventScroll: true })
}
function shortcut(event) {
  if (event.defaultPrevented || event.isComposing || event.ctrlKey || event.metaKey || event.altKey) return
  if (event.key !== '/' || event.target.closest?.('input, textarea, select, [contenteditable], [role="dialog"]')) return
  if (!search.value?.getClientRects().length || search.value.closest('[inert], [aria-hidden="true"]')) return
  event.preventDefault()
  search.value.focus()
  search.value.select()
}
function clear(event) {
  if (event.isComposing || !props.state.query) return
  event.preventDefault()
  event.stopPropagation()
  props.state.query = ''
}
onMounted(() => {
  restore()
  document.addEventListener('keydown', shortcut)
})
onUnmounted(() => document.removeEventListener('keydown', shortcut))

function reset() {
  Object.assign(props.state, { query: '', filter: 'all', sort: 'hours' })
  reveal(index.value)
}
function batch() {
  const { query, filter, sort } = props.state
  emit('batch', {
    search: query.trim(), minPlaytime: filter === 'played' ? 1 : 0,
    maxPlaytime: filter === 'zero' ? 1 : null,
    recentlyPlayedDays: filter === 'recent' ? 14 : 0,
    sortKey: { hours: 'playtimeForever', recent: 'rtimeLastPlayed', name: 'name' }[sort],
    sortDir: sort === 'name' ? 'asc' : 'desc',
  })
}
</script>

<template>
  <section class="paper chapter left-page">
    <div class="paperhead"><h1>游戏清单</h1><span id="count" role="status">{{ results.length }} / {{ games.length }} 款</span></div>
    <div class="catalog">
      <div class="query">
        <label><Icon name="search" /><input ref="search" v-model="state.query" type="search" aria-keyshortcuts="/"
          aria-label="搜索游戏名或 AppID" placeholder="游戏名 / AppID" @keydown.esc="clear" /></label>
        <select v-model="state.filter" aria-label="筛选">
          <option value="all">全部</option><option value="recent">近两周</option>
          <option value="played">玩过</option><option value="zero">未游玩</option>
        </select>
        <select v-model="state.sort" aria-label="排序">
          <option value="hours">时长</option><option value="recent">最近</option><option value="name">名称</option>
        </select>
      </div>
      <div ref="scrollRef" class="rows" role="group" aria-label="游戏清单" @scroll="rememberScroll">
        <!-- 回收末尾的焦点行时保持总高度，避免浏览器在更新间隙夹断滚动位置。 -->
        <div v-if="results.length" class="window" :style="{ height: results.length * rowHeight + 'px', paddingTop: padTop + 'px' }">
          <button v-for="(game, i) in slice" :key="game.appId" :data-index="start + i" :style="{ height: rowHeight + 'px' }"
            :title="displayAppName(game)" :aria-current="game.appId === record.appId ? 'true' : undefined"
            @click="emit('select', game.appId)" @keydown="move($event, start + i)">
            <JournalArt :game="game" /><b>{{ displayAppName(game) }}</b><strong>{{ (minutes(game) / 60).toFixed(1) }} h</strong>
          </button>
        </div>
        <template v-else>
          <p role="status">{{ blocked ? '当前筛选下没有匹配的游戏' : '没有匹配的游戏' }}</p>
          <button v-if="blocked" data-act="searchAll" @click="state.filter = 'all'; search.focus()">在全部游戏中查找<Icon name="arrow-right" /></button>
        </template>
      </div>
    </div>
    <footer>
      <button @click="reset">重置筛选</button>
      <button @click="batch">筛选、批量与导出<Icon name="arrow-right" /></button>
    </footer>
  </section>
  <section id="record" class="paper chapter right-page">
    <div class="paperhead"><h2>游玩记录</h2><span v-if="record" class="appid">AppID {{ record.appId }}</span></div>
    <template v-if="record">
      <div class="data">
        <figure class="print">
          <JournalArt :game="record" />
          <figcaption :title="displayAppName(record)">{{ displayAppName(record) }}</figcaption>
        </figure>
        <p v-if="genres" class="genres" :title="genres">{{ genres }}</p>
        <dl>
          <div><dt>累计游玩</dt><dd>{{ formatPlaytime(minutes(record)) }}</dd></div>
          <div><dt>上次游玩</dt><dd>{{ lastPlayedText(record) }}</dd></div>
          <div><dt>总时长占比</dt><dd>{{ pct(minutes(record), total) }}</dd></div>
        </dl>
      </div>
      <footer><button @click="emit('shelf', record.appId)">在展架中查看<Icon name="arrow-right" /></button></footer>
    </template>
    <div v-else class="blank"><Icon name="search" /><p>{{ blocked ? `全部游戏中有 ${matches.length} 款匹配` : '请核对游戏名或 AppID' }}</p></div>
  </section>
</template>

<style scoped>
.rows { overflow-anchor: none; }
.window { box-sizing: border-box; }
.rows button[data-index] { display: flex; box-sizing: border-box; white-space: nowrap; }
.rows :deep(img), .rows :deep(.art-fallback) {
  width: calc(7 * var(--unit)); height: 40px; object-fit: contain; flex: none; overflow: hidden;
}
.print, .print :deep(.art-fallback) { min-width: 0; min-height: 0; }
figcaption, .genres { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.right-page footer { justify-content: flex-end; }
</style>
