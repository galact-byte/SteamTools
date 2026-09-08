<script setup>
import { computed } from 'vue'

const props = defineProps({
  items: { type: Array, default: () => [] },
  maxBars: { type: Number, default: 10 },
})
const emit = defineEmits(['select'])

const rows = computed(() => {
  const list = (props.items || []).slice(0, props.maxBars)
  const max = Math.max(1, ...list.map(i => Number(i.value) || 0))
  return list.map(i => ({
    ...i,
    pct: Math.max(2, Math.round(((Number(i.value) || 0) / max) * 100)),
  }))
})
</script>

<template>
  <div class="hbar">
    <button
      v-for="row in rows"
      :key="row.appId || row.id || row.label"
      type="button"
      class="row"
      :title="row.title || `${row.name || row.label} · ${row.text || row.value}`"
      @click="emit('select', row)"
    >
      <span class="lab">{{ row.name || row.label }}</span>
      <span class="track">
        <span class="fill" :style="{ width: row.pct + '%' }" />
      </span>
      <span class="val">{{ row.text || row.percent || row.value }}</span>
    </button>
  </div>
</template>

<style scoped>
.hbar { display: flex; flex-direction: column; gap: 8px; }
.row {
  display: grid;
  grid-template-columns: minmax(80px, 160px) 1fr auto;
  gap: 10px;
  align-items: center;
  text-align: left;
  padding: 0;
  background: none;
  color: inherit;
}
.lab {
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.lab:hover { color: var(--accent); }
.track {
  height: 10px;
  background: var(--surface-2);
  border-radius: 999px;
  overflow: hidden;
}
.fill {
  display: block;
  height: 100%;
  background: var(--accent);
  border-radius: 999px;
}
.val { font-size: 11px; color: var(--muted); font-variant-numeric: tabular-nums; white-space: nowrap; }
</style>
