<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import Icon from './Icon.vue'
import { readerWindow } from '../utils/toolReader.js'

const props = defineProps({
  title: String, kind: String, rows: Array, image: Function, loading: Boolean, error: String,
  warning: String, empty: String, filtered: Boolean,
})
const emit = defineEmits(['refresh', 'select'])
const index = ref(0)
const root = ref(null)
const reader = ref(null)
const filters = ref(null)
const searching = ref(false)
const failed = ref(new Set())
const selected = computed(() => props.rows[index.value])
const thumbnails = computed(() => readerWindow(props.rows, index.value))
const label = row => row.name || row.title || row.hashName || String(row.gameId || row.appId || '')
function art(row) {
  const src = props.image(row)
  return failed.value.has(src) ? '' : src
}
watch(() => props.rows, () => { index.value = 0 }, { flush: 'sync' })
watch(selected, row => {
  emit('select', row)
  if (reader.value) reader.value.scrollTop = 0
}, { immediate: true })
function slide(delta) {
  const n = props.rows.length
  if (n > 1) index.value = (index.value + n + delta) % n
}
function keys(e) {
  if (!root.value?.getClientRects().length || e.defaultPrevented || e.isComposing || e.altKey || e.ctrlKey || e.metaKey) return
  if (e.target.closest?.('input,textarea,select,[contenteditable]') || document.querySelector('dialog[open],[aria-modal=true]')) return
  if (e.key === 'Escape' && searching.value) return toggleFilter()
  if (e.key === 'ArrowRight' || e.key === 'ArrowLeft') {
    e.preventDefault()
    slide(e.key === 'ArrowRight' ? 1 : -1)
  }
}
onMounted(() => document.addEventListener('keydown', keys))
onUnmounted(() => document.removeEventListener('keydown', keys))
let start
function begin(e) {
  start = null
  if (e.button || !e.isPrimary || e.target.closest('a,button,input,select,summary')) return
  start = { x: e.clientX, y: e.clientY, id: e.pointerId }
  reader.value.setPointerCapture(e.pointerId)
}
function end(e) {
  if (start?.id !== e.pointerId) return
  const dx = e.clientX - start.x, dy = e.clientY - start.y
  start = null
  if (Math.abs(dx) > Math.max(42, Math.abs(dy) * 1.5)) slide(dx < 0 ? 1 : -1)
}
async function toggleFilter() {
  searching.value = !searching.value
  await nextTick()
  filters.value?.querySelector('input')?.focus()
}
</script>

<template>
  <section id="tool-reader" ref="root" class="paper chapter insert folio right-page inline" :class="kind" :aria-label="title" :aria-busy="loading">
    <div class="paperhead">
      <h2>{{ title }}</h2>
      <div class="actions">
        <small role="status">{{ selected ? index + 1 : 0 }} / {{ rows.length }}</small>
        <button class="tool-filter" aria-label="搜索与筛选" title="搜索与筛选" :aria-expanded="searching" :aria-pressed="filtered || searching" @click="toggleFilter"><Icon name="search" /></button>
        <button aria-label="刷新" title="刷新" :disabled="loading" @click="emit('refresh')"><Icon name="refresh" /></button>
      </div>
    </div>
    <div class="stream">
      <slot name="modes" />
      <div v-show="searching" ref="filters" class="filters" @keydown.esc.stop.prevent="toggleFilter"><slot name="filters" /></div>
      <article ref="reader" class="reader" tabindex="0" :aria-label="selected ? label(selected) : title"
        @pointerdown="begin" @pointerup="end" @pointercancel="start = null" @dragstart.prevent>
        <p v-if="error" role="alert">{{ error }}</p>
        <p v-if="warning" role="status">{{ warning }}</p>
        <p v-if="loading" role="status">正在加载…</p>
        <template v-if="selected">
          <img v-if="art(selected)" :key="art(selected)" class="focus-art" :src="art(selected)" alt="" referrerpolicy="no-referrer" @error="failed.add($event.target.getAttribute('src'))" />
          <div v-else class="art-title" aria-hidden="true"><Icon name="newspaper" />{{ title }}</div>
          <slot :row="selected" />
        </template>
        <p v-else-if="!loading && !error" role="status">{{ empty || '没有匹配的内容，请调整筛选或刷新。' }}</p>
        <slot name="after" :select="i => index = i" :index="index" />
      </article>
    </div>
    <footer class="tray" aria-label="翻阅当前工具的内容">
      <button class="prev-item" title="上一条（←）" aria-label="上一条" :disabled="rows.length < 2" @click="slide(-1)"><Icon name="arrow-right" :size="22" /></button>
      <div class="strip">
        <button v-for="t in thumbnails" :key="t.index" class="thumb" :title="label(t.row)" :aria-label="label(t.row)" :aria-pressed="t.index === index" @click="index = t.index">
          <img v-if="art(t.row)" :key="art(t.row)" :src="art(t.row)" alt="" referrerpolicy="no-referrer" @error="failed.add($event.target.getAttribute('src'))" />
          <span v-else>{{ t.row.rank ?? t.index + 1 }}</span>
          <b v-if="t.row.rank && art(t.row)">{{ t.row.rank }}</b>
        </button>
      </div>
      <button class="next-item" title="下一条（→）" aria-label="下一条" :disabled="rows.length < 2" @click="slide(1)"><Icon name="arrow-right" :size="22" /></button>
    </footer>
    <slot name="insert" />
  </section>
</template>
