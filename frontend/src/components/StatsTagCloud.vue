<script setup>
import { computed } from 'vue'

const props = defineProps({
  items: { type: Array, default: () => [] },
})
const emit = defineEmits(['select'])

const tags = computed(() => {
  const list = props.items || []
  const max = Math.max(1, ...list.map(i => i.count || 0))
  const min = Math.min(max, ...list.map(i => i.count || 0))
  return list.map(i => {
    const t = max === min ? 1 : ((i.count || 0) - min) / (max - min)
    return {
      ...i,
      size: Math.round(12 + t * 16),
      weight: t > 0.6 ? 700 : 500,
    }
  })
})
</script>

<template>
  <div class="cloud">
    <button
      v-for="t in tags"
      :key="t.label"
      type="button"
      class="tag"
      :style="{ fontSize: t.size + 'px', fontWeight: t.weight }"
      @click="emit('select', t)"
    >
      {{ t.label }}
      <small>{{ t.count }}</small>
    </button>
  </div>
</template>

<style scoped>
.cloud { display: flex; flex-wrap: wrap; gap: 8px 12px; align-items: center; }
.tag {
  background: var(--surface-2);
  border: 1px solid var(--border);
  border-radius: 999px;
  padding: 4px 10px;
  color: var(--accent);
  line-height: 1.2;
}
.tag:hover { border-color: var(--accent); }
small { margin-left: 6px; font-size: 11px; color: var(--muted); font-weight: 500; }
</style>
