<script setup>
import { computed } from 'vue'

const props = defineProps({
  items: { type: Array, default: () => [] },
})
const emit = defineEmits(['select'])

const PALETTE = [
  'var(--accent)',
  'var(--success)',
  '#7c6af7',
  'var(--warn)',
  '#e05a9c',
  '#2bb3a8',
  '#5b8def',
  '#c47a10',
]

const bars = computed(() => {
  const list = props.items || []
  const max = Math.max(1, ...list.map(i => Number(i.value) || 0))
  return list.map((i, idx) => ({
    ...i,
    h: Math.max(i.value > 0 ? 8 : 0, Math.round(((Number(i.value) || 0) / max) * 140)),
    color: PALETTE[idx % PALETTE.length],
  }))
})
</script>

<template>
  <div class="vbar">
    <div class="cols">
      <button
        v-for="b in bars"
        :key="b.id || b.label"
        type="button"
        class="col"
        :title="`${b.label} · ${b.value}`"
        @click="emit('select', b)"
      >
        <span class="num">{{ b.value }}</span>
        <span class="bar" :style="{ height: b.h + 'px', background: b.color }" />
        <span class="lab">{{ b.label }}</span>
      </button>
    </div>
  </div>
</template>

<style scoped>
.vbar { overflow-x: auto; }
.cols { display: flex; align-items: flex-end; gap: 12px; min-height: 190px; padding-top: 8px; }
.col {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  min-width: 56px;
  background: none;
  color: inherit;
  padding: 0;
}
.num { font-size: 11px; color: var(--muted); font-variant-numeric: tabular-nums; }
.bar { width: 28px; border-radius: 6px 6px 0 0; }
.lab { font-size: 11px; color: var(--text); text-align: center; line-height: 1.3; max-width: 72px; }
.col:hover .lab { color: var(--accent); }
</style>
