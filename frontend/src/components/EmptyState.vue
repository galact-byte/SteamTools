<script setup>
import Icon from './Icon.vue'
defineProps({
  icon: { type: String, default: 'inbox' },
  title: { type: String, default: '暂无数据' },
  description: { type: String, default: '' },
  hint: { type: String, default: '' },
  private: { type: Boolean, default: false },
})
</script>

<template>
  <div class="empty-state" :class="{ private: private }">
    <span class="empty-icon"><Icon :name="private ? 'lock' : icon" :size="36" :stroke="1.5" /></span>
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
  display: inline-flex;
  margin-bottom: 4px;
  color: var(--muted);
  opacity: 0.7;
}
.empty-state.private .empty-icon { color: var(--warn); opacity: 0.85; }

.empty-state strong {
  color: var(--text);
  font-size: 16.5px;
}

.empty-state p {
  font-size: 14.5px;
  line-height: 1.55;
  max-width: 440px;
}

.empty-hint {
  font-size: 13.5px;
  opacity: 0.85;
}
</style>
