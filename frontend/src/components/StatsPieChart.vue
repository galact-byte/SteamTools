<script setup>
import { computed } from 'vue'

const props = defineProps({
  items: { type: Array, default: () => [] },
  center: { type: String, default: '' },
  size: { type: Number, default: 220 },
})

const emit = defineEmits(['select'])

const PALETTE = [
  'var(--accent)',
  'var(--success)',
  'var(--warn)',
  '#7c6af7',
  '#e05a9c',
  '#2bb3a8',
  '#c47a10',
  '#5b8def',
]

const slices = computed(() => {
  const total = props.items.reduce((s, it) => s + (Number(it.value) || 0), 0)
  if (!total) return []
  const r = 80
  const cx = 100
  const cy = 100
  let angle = -Math.PI / 2
  return props.items.map((it, i) => {
    const v = Number(it.value) || 0
    const frac = v / total
    const delta = frac * Math.PI * 2
    const start = angle
    const end = angle + delta
    angle = end
    const large = delta > Math.PI ? 1 : 0
    const x1 = cx + r * Math.cos(start)
    const y1 = cy + r * Math.sin(start)
    const x2 = cx + r * Math.cos(end)
    const y2 = cy + r * Math.sin(end)
    const d = v === 0
      ? ''
      : (frac >= 0.999
        ? `M ${cx} ${cy - r} A ${r} ${r} 0 1 1 ${cx - 0.01} ${cy - r} Z`
        : `M ${cx} ${cy} L ${x1} ${y1} A ${r} ${r} 0 ${large} 1 ${x2} ${y2} Z`)
    return {
      ...it,
      d,
      color: PALETTE[i % PALETTE.length],
      frac,
    }
  }).filter(s => s.value > 0)
})
</script>

<template>
  <div class="pie-wrap">
    <svg :width="size" :height="size" viewBox="0 0 200 200" role="img">
      <path
        v-for="s in slices"
        :key="s.id || s.label"
        :d="s.d"
        :fill="s.color"
        class="slice"
        @click="emit('select', s)"
      >
        <title>{{ s.label }} · {{ s.value }}</title>
      </path>
      <circle cx="100" cy="100" r="46" fill="var(--surface)" />
      <text x="100" y="96" text-anchor="middle" class="center-num">{{ center }}</text>
      <text x="100" y="114" text-anchor="middle" class="center-lab">游戏</text>
    </svg>
    <ul class="legend">
      <li v-for="s in slices" :key="'l'+ (s.id || s.label)" @click="emit('select', s)">
        <span class="dot" :style="{ background: s.color }" />
        <span>{{ s.label }}</span>
        <b>{{ s.value }}</b>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.pie-wrap { display: flex; gap: 16px; align-items: center; flex-wrap: wrap; }
.slice { cursor: pointer; stroke: var(--surface); stroke-width: 1.5; }
.slice:hover { opacity: 0.88; }
.center-num { font-size: 16px; font-weight: 700; fill: var(--text); }
.center-lab { font-size: 10px; fill: var(--muted); }
.legend { list-style: none; font-size: 12px; display: flex; flex-direction: column; gap: 6px; min-width: 140px; }
.legend li { display: flex; align-items: center; gap: 8px; cursor: pointer; color: var(--text); }
.legend li:hover { color: var(--accent); }
.dot { width: 10px; height: 10px; border-radius: 2px; flex-shrink: 0; }
.legend b { margin-left: auto; font-variant-numeric: tabular-nums; }
</style>
