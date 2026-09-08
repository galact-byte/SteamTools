<script setup>
defineProps({
  items: { type: Array, default: () => [] },
})
</script>

<template>
  <div v-if="items.length" class="sum-grid">
    <div v-for="it in items" :key="it.label" class="sum-card">
      <div class="num">{{ it.value }}</div>
      <div class="lab">{{ it.label }}</div>
    </div>
  </div>
</template>

<style scoped>
.sum-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
  gap: 8px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
}
.sum-card {
  padding: 12px 14px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-2);
  min-width: 0;
}
.num { font-size: 18px; font-weight: 700; color: var(--text); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.lab { font-size: 12px; color: var(--muted); margin-top: 4px; }
</style>
