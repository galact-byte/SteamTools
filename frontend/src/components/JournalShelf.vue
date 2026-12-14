<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { formatPlaytime, lastPlayedText } from '../utils/libraryStats.js'
import { displayAppName } from '../utils/storePrices.js'
import JournalArt from './JournalArt.vue'

const props = defineProps({ games: { type: Array, required: true }, selected: Number })
const emit = defineEmits(['select', 'record', 'open'])
const minutes = game => game.playtimeForever || 0
const ordered = computed(() => [...props.games].sort((a, b) => minutes(b) - minutes(a)))
const count = computed(() => ordered.value.length)
const positions = computed(() => new Map(ordered.value.map((game, i) => [game.appId, i])))
const index = computed(() => positions.value.get(props.selected) ?? 0)
const current = computed(() => ordered.value[index.value])
const block = computed(() => Math.floor(index.value / 9) * 9)
const page = computed(() => ordered.value.slice(block.value, block.value + 9))
const folio = n => String(n).padStart(2, '0')
const wrap = n => (n + count.value) % count.value
const clamp = n => Math.max(-1, Math.min(1, n))

// 柱形图按排名分桶，滑块仍可逐款定位。
const bars = computed(() => {
  const size = Math.min(48, count.value)
  const peak = minutes(ordered.value[0]) || 1
  return Array.from({ length: size }, (_, i) => {
    const game = ordered.value[Math.ceil(i * count.value / size)]
    return `${Math.max(4, 40 * minutes(game) / peak)}px`
  })
})
const activeBar = computed(() => Math.floor(index.value * bars.value.length / count.value))
const fan = ref(null)
const offset = ref(0)
const slots = computed(() => {
  if (count.value === 1) return [0]
  if (count.value === 2) return [offset.value > 0 ? -1 : 1, 0]
  return [-2, 2, -1, 1, 0]
})
const cards = computed(() => slots.value.map(d => ({ d, game: ordered.value[wrap(index.value + d)] })))
const tape = computed(() => Math.max(0, 1 - 3 * Math.abs(offset.value - Math.round(offset.value))))
function cardStyle(slot) {
  if (!offset.value) return
  const d = slot + offset.value
  const a = Math.abs(d), side = Math.sign(d), s = Math.min(1, a)
  const x = side * (41 * s + 13 * Math.sin(Math.PI * s) + 10 * Math.max(0, a - 1))
  return {
    transform: `translate(${x}%,${2 * s}%) rotate(${side * 11 * s}deg) scale(${1 - .14 * s})`,
    opacity: Math.min(1, Math.max(0, 2 - a)), pointerEvents: a > 1 ? 'none' : '',
    zIndex: Math.round(100 - a * 40),
  }
}

let frame, swipe
const reduced = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches
function settle(from) {
  cancelAnimationFrame(frame)
  offset.value = reduced() ? 0 : from
  if (!offset.value) return
  const start = performance.now()
  function tick(now) {
    const t = Math.max(0, Math.min(1, (now - start) / 200))
    offset.value = from * (1 - t) ** 2 * (1 + t)
    if (t < 1) frame = requestAnimationFrame(tick)
  }
  frame = requestAnimationFrame(tick)
}
function select(i, step = 0, focus = true) {
  if (i === index.value) return
  if (!step) step = i === wrap(index.value + 1) ? 1 : i === wrap(index.value - 1) ? -1 : 0
  swipe = null
  settle(step ? clamp(step + offset.value) : 0)
  emit('select', ordered.value[i].appId)
  if (focus) fan.value.querySelector('.level0').focus({ preventScroll: true })
}
function move(step, focus = false) {
  select(wrap(index.value + step), step, focus)
}
function keydown(e) {
  if (e.defaultPrevented || e.altKey || e.ctrlKey || e.metaKey || e.target.type === 'range') return
  if (e.key === 'Escape' && swipe) return cancel()
  if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return
  e.preventDefault()
  e.stopPropagation()
  move(e.key === 'ArrowRight' ? 1 : -1, !e.target.closest('.mini'))
}
function unfocusedKeydown(e) {
  if (e.target === document.body && fan.value?.getClientRects().length &&
      !document.querySelector('dialog[open], [role="dialog"], [aria-modal="true"]')) keydown(e)
}
function startDrag(e) {
  if (swipe || e.button !== 0 || !e.isPrimary) return
  const card = fan.value.querySelector('.level0')
  swipe = { id: e.pointerId, x: e.clientX, width: Math.max(1, card.offsetWidth * .6) }
  // 先由按钮捕获以保留轻点，确定拖动后再转交给扇面，避免松手误开记录。
  const target = e.target.closest('.sleeve') || fan.value
  target.setPointerCapture(e.pointerId)
}
function drag(e) {
  if (swipe?.id !== e.pointerId) return
  const dx = e.clientX - swipe.x
  if (!swipe.moved) {
    if (Math.abs(dx) < 5) return
    fan.value.setPointerCapture(e.pointerId)
    cancelAnimationFrame(frame)
    swipe.moved = true
    swipe.from = offset.value
  }
  swipe.delta = clamp(dx / swipe.width)
  if (count.value > 1 && !reduced()) offset.value = swipe.from * (1 - Math.abs(swipe.delta)) + swipe.delta
}
function release(e) {
  if (swipe?.id !== e.pointerId) return
  if (e.type === 'lostpointercapture' && swipe.moved && e.target !== fan.value) return
  const { delta, moved } = swipe
  swipe = null
  if (!moved) return
  if (e.type === 'pointerup' && Math.abs(delta) >= .35) move(-Math.sign(delta), true)
  else settle(offset.value)
}
function cancel() {
  swipe = null
  settle(offset.value)
}
watch(ordered, () => { swipe = null; settle(0) })
onMounted(() => {
  window.addEventListener('blur', cancel)
  document.addEventListener('keydown', unfocusedKeydown)
})
onBeforeUnmount(() => {
  document.removeEventListener('keydown', unfocusedKeydown)
  window.removeEventListener('blur', cancel)
  cancelAnimationFrame(frame)
})
</script>

<template>
  <section class="paper left-page chapter" @keydown="keydown">
    <div class="paperhead">
      <h1>游戏展架</h1><span class="folio-no">{{ folio(index + 1) }}　/　{{ folio(count) }}</span>
    </div>
    <div class="collection">
      <div ref="fan" class="fan" :class="{ sliding: offset }" :style="{ '--tape': tape }"
           @dragstart.prevent @pointerdown.stop="startDrag" @pointermove="drag"
           @pointerup="release" @pointercancel="release" @lostpointercapture="release">
        <template v-for="{ d, game } in cards" :key="d">
          <div v-if="Math.abs(d) === 2" aria-hidden="true" :class="`sleeve buffer level${d}`" :style="cardStyle(d)">
            <JournalArt :game="game" />
          </div>
          <button v-else type="button" :class="`sleeve level${d}`" :style="cardStyle(d)"
                  :aria-label="(d ? '选择' : '查看') + displayAppName(game)"
                  @click="d ? move(d, true) : emit('record', game.appId)">
            <JournalArt :game="game" />
          </button>
        </template>
      </div>
      <div class="switch">
        <button type="button" class="mini" aria-label="上一款" :disabled="count === 1" @click="move(-1)">
          <svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m15 5-7 7 7 7" /></svg>
        </button>
        <div aria-live="polite" aria-atomic="true">
          <h3 :title="displayAppName(current)">{{ displayAppName(current) }}</h3>
          <p>{{ formatPlaytime(current.playtimeForever) }}　·　{{ lastPlayedText(current) }}</p>
        </div>
        <button type="button" class="mini" aria-label="下一款" :disabled="count === 1" @click="move(1)">
          <svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m9 5 7 7-7 7" /></svg>
        </button>
      </div>
      <div class="wave">
        <input aria-label="按时长定位游戏" :aria-valuetext="displayAppName(current)" type="range"
               min="0" :max="count - 1" :value="index" :disabled="count === 1"
               @input="select($event.target.valueAsNumber, 0, false)" />
        <i v-for="(height, i) in bars" :key="i" :class="{ selected: i === activeBar }" :style="{ '--height': height }" />
      </div>
    </div>
    <footer>
      <span>按游玩时长排列</span>
      <button type="button" @click="emit('record', current.appId)">查看记录<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m9 5 7 7-7 7" /></svg></button>
    </footer>
  </section>
  <section class="paper right-page chapter" @keydown="keydown">
    <div class="paperhead">
      <h2>封面索引</h2>
      <button type="button" @click="emit('open', 'wishlist')">愿望单<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m9 5 7 7-7 7" /></svg></button>
    </div>
    <div class="contact">
      <button v-for="(game, i) in page" :key="game.appId" type="button" :title="displayAppName(game)"
              :aria-label="displayAppName(game)" :aria-current="block + i === index ? 'true' : undefined"
              @click="select(block + i)">
        <JournalArt :game="game" />
        <span>{{ displayAppName(game) }}</span>
      </button>
    </div>
    <footer>
      <button v-if="block" type="button" @click="select(block - 9)"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m15 5-7 7 7 7" /></svg>上一组</button>
      <span v-else />
      <span class="folio-no">{{ folio(block / 9 + 1) }}　/　{{ folio(Math.ceil(count / 9)) }}</span>
      <button v-if="block + 9 < count" type="button" @click="select(block + 9)">下一组<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m9 5 7 7-7 7" /></svg></button>
      <span v-else />
    </footer>
  </section>
</template>

<style scoped>
.collection, .switch > div, .contact, .wave { min-width: 0; }
.switch .mini { flex-shrink: 0; }
.switch h3, .switch p, .contact button > span:last-child { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.wave input { height: 100%; }
.contact :deep(.art-fallback) { height: 100%; aspect-ratio: 2/3; min-height: 0; }
.contact button[aria-current] :deep(.art-fallback) { outline: 2px solid var(--accent); }
.sleeve :deep(.art-fallback) { width: 100%; height: 100%; }
</style>
