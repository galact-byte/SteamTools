<script setup>
import { computed, ref, reactive, watch, onBeforeUnmount, onMounted } from 'vue'
import JournalHome from './JournalHome.vue'
import JournalLibrary from './JournalLibrary.vue'
import JournalShelf from './JournalShelf.vue'
import JournalIndex from './JournalIndex.vue'
import JournalSearch from './JournalSearch.vue'
import EggLabPanel from './EggLabPanel.vue'
import TaskCenter from './TaskCenter.vue'
import { taskCenter, toggleTaskPanel } from '../utils/taskCenter.js'
import Icon from './Icon.vue'
import { chapters, newBookmark, openRecord, goBack, pushPage, resetTrail } from '../utils/journal.js'
import '../journal.css'

const page = defineModel({ type: String, required: true })
const props = defineProps({
  accounts: Array, activeId: String, results: Object, busy: Boolean, error: String,
  dark: Boolean, hint: String,
})
const emit = defineEmits(['query', 'batch', 'compare'])
const book = ref(null), search = ref(null)
const account = computed(() => props.accounts.find(a => a.id === props.activeId))
const bookmarks = reactive(new Map())
watch(() => props.activeId, (id, previous) => {
  if (bookmarks.has(previous)) resetTrail(bookmarks.get(previous))
  if (!bookmarks.has(id)) bookmarks.set(id, newBookmark())
  for (const key of bookmarks.keys()) if (key !== id && !props.accounts.some(a => a.id === key)) bookmarks.delete(key)
  search.value?.close(false)
  if (page.value in chapters) page.value = bookmarks.get(id).chapter
}, { immediate: true })
const mark = computed(() => bookmarks.get(props.activeId))
const games = computed(() => [...(props.results.owned?.games || [])].sort((a,b) => (b.rtimeLastPlayed || 0) - (a.rtimeLastPlayed || 0)))
const last = computed(() => Math.max(0, Math.ceil((games.value.filter(g => g.playtimeForever > 0).length - 2) / 4)))
watch(last, n => { mark.value.sheet = Math.min(n, mark.value.sheet) })
const insert = computed(() => !(page.value in chapters))
function isSetting(id) {
  return ['appearance', 'logs', 'about'].includes(id) || id?.startsWith('prefs-')
}
const empty = computed(() => !games.value.length && ['list','stats','shelf'].includes(page.value))
const origin = computed(() => mark.value.trail.at(-1))
const backLabel = computed(() => {
  const target = origin.value?.page
  if (target === 'accounts') return '账号管理'
  if (target === 'lab') return '实验室'
  return chapters[target] || (isSetting(target) ? '设置' : target ? '上一页' : '')
})
function open(id) {
  toggleTaskPanel(false)
  if (id in chapters) return chapter(id)
  page.value = id
}
let returningTo
function back() {
  returningTo = goBack(mark.value) || mark.value.chapter
  page.value = returningTo
}
function chapter(id) {
  if (page.value === id && !origin.value) return
  const direction = Object.keys(chapters).indexOf(id) - Object.keys(chapters).indexOf(mark.value.chapter)
  if (direction) flip(direction)
  resetTrail(mark.value)
  mark.value.chapter = id
  page.value = id
}
function record(appId, query) {
  openRecord(mark.value, page.value, appId, query)
  page.value = 'list'
}
function shelf(id) {
  if (origin.value?.page === 'shelf' && origin.value.shelf === id) return back()
  pushPage(mark.value, 'list')
  mark.value.shelf = id
  page.value = 'shelf'
}
watch(() => taskCenter.open, open => {
  if (open) search.value?.close(false)
})
watch(page, (id, prev) => {
  if (taskCenter.open) toggleTaskPanel(false)
  // 业务组件也能直接改变当前页，统一在此记录夹页来源。
  if (id !== returningTo) {
    if (!(id in chapters)) {
      // 设置目录只替换右页，返回时直接回到打开设置前的位置。
      if (!isSetting(id) || !isSetting(prev)) pushPage(mark.value, prev)
    }
    else if (origin.value?.page === id && !(prev in chapters)) goBack(mark.value)
  }
  returningTo = undefined
  search.value?.close(false)
})

// 仅复制当前可见纸页作为动画层，表格、表单和后台任务始终只有一份活实例。
let leaf, drag
function cleanup() {
  leaf?.remove()
  leaf = null
  drag = null
}
function startLeaf(direction) {
  cleanup()
  if (matchMedia('(prefers-reduced-motion: reduce)').matches) return
  const current = book.value.querySelector(direction > 0 ? ':scope > .right-page' : ':scope > .left-page')
  if (!current) return
  leaf = current.cloneNode(true)
  leaf.inert = true
  leaf.setAttribute('aria-hidden','true')
  leaf.classList.add('turn-leaf')
  leaf.querySelectorAll('[id]').forEach(node => node.removeAttribute('id'))
  book.value.appendChild(leaf)
}
function finishLeaf(direction, commit) {
  if (!leaf) return
  const node = leaf
  const angle = Math.sign(direction) * (commit ? -179 : 0)
  const animation = node.animate([{ transform: node.style.transform || 'perspective(1800px) rotateY(0)' },
    { transform: `perspective(1800px) rotateY(${angle}deg)` }], { duration: commit ? 390 : 170, easing: 'ease-out' })
  animation.onfinish = () => { node.remove(); if (node === leaf) leaf = null }
}
function flip(direction) {
  startLeaf(direction)
  finishLeaf(direction, true)
}
function canTurn(d) {
  return page.value === 'book' && mark.value.sheet + d >= 0 && mark.value.sheet + d <= last.value
}
function turn(d) {
  if (!canTurn(d)) return
  flip(d)
  mark.value.sheet += d
}
function down(event) {
  if (taskCenter.open || !event.isPrimary || event.button || page.value !== 'book' || event.target.closest('button:not(.fold),input,nav')) return
  const side = event.target.closest('.paper')
  if (!side) return
  const d = side.classList.contains('right-page') ? 1 : -1
  if (!canTurn(d)) return
  cleanup()
  drag = { x: event.clientX, id: event.pointerId, d, ratio: 0 }
}
function move(event) {
  if (!drag || event.pointerId !== drag.id) return
  const progress = Math.min(1, Math.max(0, (drag.x - event.clientX) * drag.d / book.value.clientWidth * 2))
  if (!drag.started && progress < .025) return
  if (!drag.started) {
    const active = drag
    startLeaf(active.d)
    drag = active
    drag.started = true
    book.value.setPointerCapture(event.pointerId)
  }
  drag.ratio = progress
  if (leaf) leaf.style.transform = `perspective(1800px) rotateY(${-140 * drag.d * progress}deg)`
}
function release(event) {
  if (!drag || event.pointerId !== drag.id) return
  const commit = event.type === 'pointerup' && drag.ratio > .2 && canTurn(drag.d)
  if (commit) mark.value.sheet += drag.d
  if (drag.started) finishLeaf(drag.d, commit)
  drag = null
}
function shortcuts(e) {
  if (e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey || e.isComposing || document.querySelector('[aria-modal="true"],dialog[open],#task-center-panel')) return
  if (e.key === 'Escape' && search.value?.open) return search.value.close()
  if (e.key === 'Escape' && page.value === 'lab') return back()
  if (e.target.closest?.('input,select,textarea,[contenteditable]')) return
  if (e.key === '/' && page.value !== 'list') {
    // 双页内的筛选用 Ctrl+F；仅跨页表格替代顶栏「找游戏」。
    const field = book.value.querySelector('.leaf-wide :is(.search-input, input[type=search])')
    if (field || search.value) {
      e.preventDefault()
      if (field) field.focus()
      else search.value.show()
    }
  }
  if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') turn(e.key === 'ArrowLeft' ? -1 : 1)
}
onMounted(() => document.addEventListener('keydown',shortcuts))
onBeforeUnmount(() => { document.removeEventListener('keydown',shortcuts); cleanup() })
</script>

<template>
  <div class="journal" :class="{ night: dark }">
    <div class="desktop">
      <header>
        <span class="brand"><svg viewBox="0 0 64 64" aria-hidden="true"><defs><linearGradient id="brand-ticket-bg" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#edf5f4" /><stop offset="100%" stop-color="#d5e6e4" /></linearGradient></defs><rect x="4" y="4" width="56" height="56" rx="14" fill="url(#brand-ticket-bg)" stroke="#acc7c4" stroke-width="1.4" /><g transform="rotate(-10 32 32)"><rect x="23" y="13" width="18" height="5" rx="1.2" fill="#a9d4bf" opacity="0.88" /><path d="M12 18h25a3 3 0 0 0 6 0h9a3 3 0 0 1 3 3v22a3 3 0 0 1-3 3h-9a3 3 0 0 0-6 0H12a3 3 0 0 1-3-3V21a3 3 0 0 1 3-3Z" fill="#fffcf4" stroke="#7aa397" stroke-width="1.5" /><line x1="40" y1="22" x2="40" y2="42" stroke="#99bbb0" stroke-width="1.3" stroke-dasharray="2.4 2.2" /><rect x="14" y="23.5" width="12" height="2.6" rx="1.2" fill="#93b3a8" /><rect x="14" y="29.5" width="19" height="4.5" rx="1.5" fill="#3a685b" /><rect x="14" y="37.5" width="14" height="2.6" rx="1.2" fill="#e59373" /><circle cx="47.5" cy="32" r="5.4" fill="none" stroke="#e28765" stroke-width="1.3" /><path d="M47.5 28.2l1.1 2.7 2.7 1.1-2.7 1.1-1.1 2.7-1.1-2.7-2.7-1.1 2.7-1.1Z" fill="#e28765" /></g></svg>SteamTools</span>
        <div class="rail">
          <button title="切换或管理账号" @click="open('accounts')"><Icon name="user" /><span id="player">{{ account?.steamName || account?.label || account?.steamId || '添加账号' }}</span></button>
          <button class="mini" aria-label="设置" @click="isSetting(page) ? back() : open('appearance')"><Icon name="settings" /></button>
          <TaskCenter :accounts="accounts" @open="open" />
          <span v-if="taskCenter.open" id="backlink"><button @click="toggleTaskPanel(false)">返回{{ insert ? '上一页' : chapters[mark.chapter] }}</button></span>
          <span v-else-if="backLabel || insert" id="backlink"><button @click="back">返回{{ backLabel || chapters[mark.chapter] }}</button></span>
          <JournalSearch v-if="!taskCenter.open && page !== 'list' && games.length" ref="search" :games="games" @record="record" @all="record(0,$event)" />
        </div>
      </header>
      <main ref="book" class="book" aria-label="玩家手账" :data-chapter="mark.chapter" :class="{ wide: insert && !taskCenter.open, 'tasks-open': taskCenter.open }"
        @pointerdown="down" @pointermove="move" @pointerup="release" @pointercancel="release">
        <JournalHome v-if="page === 'book'" :account="account" :profile="results.profile" :games="games" :sheet="mark.sheet"
          :loaded="!!results.owned" :busy="busy" :error="error" @open="open" @query="emit('query')" @record="record" @turn="turn" />
        <template v-else-if="empty">
          <section class="paper chapter left-page"><div class="paperhead"><h1>{{ chapters[page] }}</h1></div>
            <div class="library-empty"><p>{{ error || (busy ? '正在查询游戏库…' : !account ? '请先添加账号' : results.owned ? '游戏库为空' : '尚未查询游戏库') }}</p>
              <button :disabled="busy" @click="account ? emit('query') : open('accounts')">{{ account ? '查询游戏库' : '添加账号' }}</button></div>
          </section>
          <section class="paper chapter right-page"><div class="paperhead"><h2>相关功能</h2></div><div class="index-lines">
            <button v-if="page === 'shelf'" @click="open('wishlist')">愿望单</button>
            <button v-if="page === 'stats'" @click="open('achievements')">游戏成就</button>
            <button v-if="page === 'list'" @click="emit('batch', {})">批量清单与家庭共享</button>
          </div></section>
        </template>
        <JournalShelf v-else-if="page === 'shelf'" :games="games" :selected="mark.shelf" @select="mark.shelf = $event" @record="record" @open="open" />
        <JournalLibrary v-else-if="page === 'list'" :games="games" :state="mark.list" :selected="mark.selected" @select="mark.selected = $event" @shelf="shelf" @batch="emit('batch', $event)" />
        <EggLabPanel v-else-if="page === 'lab'" :accounts="accounts" />
        <slot v-else-if="page === 'tools'" name="tools" />
        <JournalIndex v-else-if="!insert" :page="page" :accounts="accounts" :games="games" @open="open" @record="record" @compare="emit('compare',$event)" />
        <slot v-else />
        <div id="task-pages"></div>
        <div class="rings" aria-hidden="true"><i v-for="n in 12" :key="n" /></div>
        <nav class="tabs" aria-label="手账章节">
          <button v-for="(label,id) in chapters" :key="id" :aria-current="mark.chapter === id ? 'page' : null" @click="toggleTaskPanel(false); chapter(id)">{{ label }}</button>
        </nav>
      </main>
      <div v-if="!taskCenter.open && insert" class="library-refresh"><slot name="notice" /></div>
      <div v-else-if="!taskCenter.open && account && ['book','list','stats','shelf'].includes(page) && games.length" class="library-refresh">
        <span role="status">{{ busy ? '正在刷新…' : error || hint }}</span>
        <button :disabled="busy" @click="emit('query')"><Icon name="refresh" :size="14" />刷新游戏库</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
#task-pages { display: contents; }
/* 保持来源页实例与滚动位置，任务结束后原位继续。 */
.journal .book.tasks-open > :deep(.paper), .journal .book.tasks-open > :deep(.content) { display: none; }
.journal .book.tasks-open .rings { display: flex; }
</style>
