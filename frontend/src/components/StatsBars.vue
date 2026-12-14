<script setup>
defineProps({ items: { type: Array, required: true }, total: Number })
const emit = defineEmits(['select'])
</script>

<template>
  <div v-for="item in items" :key="item.id || item.appId" class="metric">
    <button type="button" @click="emit('select', item)">
      <span>{{ item.name || item.label }}</span>
      <strong>{{ item.text || `${item.count} 款` }}</strong>
      <span class="track" aria-hidden="true"><span :style="{ width: `${Math.min(100, item.value / (total || 1) * 100)}%` }" /></span>
    </button>
    <slot :item="item" />
  </div>
</template>

<style scoped>
.metric button { display: grid; width: 100%; min-height: 56px; grid-template-columns: minmax(0, 1fr) auto; gap: 8px; align-content: center; text-align: left; color: var(--ink); overflow-wrap: anywhere; }
.metric button:hover { color: var(--page-accent); }
.track { grid-column: 1 / -1; height: 5px; background: var(--line); }
.track span { display: block; height: 100%; background: var(--pine); }
</style>
