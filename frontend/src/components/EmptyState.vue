<script setup>
defineProps({
  icon: { type: String, default: '📭' },
  title: { type: String, default: '暂无数据' },
  description: { type: String, default: '' },
  hint: { type: String, default: '' },
  private: { type: Boolean, default: false },
})
</script>

<template>
  <div class="empty-state" :class="{ private: private }">
    <span class="empty-icon">{{ private ? '🔒' : icon }}</span>
    <strong>{{ private ? '账号资料私有，无法获取数据' : title }}</strong>
    <p v-if="description">{{ description }}</p>
    <p v-if="hint" class="empty-hint">{{ hint }}</p>
    <slot />
  </div>
</template>

<style scoped>
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 48px 24px;
  color: var(--muted);
  text-align: center;
  gap: 8px;
  flex: 1;
}

.empty-state.private {
  background: var(--warn-soft);
  border-radius: var(--radius);
  margin: 12px;
}

.empty-icon {
  font-size: 32px;
  margin-bottom: 4px;
}

.empty-state strong {
  color: var(--text);
  font-size: 15px;
}

.empty-state p {
  font-size: 13px;
  line-height: 1.5;
  max-width: 420px;
}

.empty-hint {
  font-size: 12px;
  opacity: 0.85;
}
</style>
