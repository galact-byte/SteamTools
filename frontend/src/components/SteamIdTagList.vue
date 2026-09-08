<script setup>
/**
 * @typedef {import('../types/compare').SteamIdToken} SteamIdToken
 */

defineProps({
  tokens: { type: Array, default: () => [] },
  readonly: { type: Boolean, default: false },
})

const emit = defineEmits(['remove'])
</script>

<template>
  <div v-if="tokens.length" class="tag-list">
    <span
      v-for="t in tokens"
      :key="t.steamId"
      class="id-tag"
      :class="{ invalid: !t.valid }"
      :title="t.valid ? t.steamId : t.error"
    >
      <span class="tag-name">{{ t.label || '未保存' }}</span>
      <code>{{ t.steamId }}</code>
      <button
        v-if="!readonly"
        type="button"
        class="tag-close"
        :title="t.valid ? '移除' : (t.error || '移除无效 ID')"
        @click="emit('remove', t.steamId)"
      >×</button>
    </span>
  </div>
</template>

<style scoped>
.tag-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.id-tag {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
  padding: 4px 6px 4px 10px;
  border-radius: 999px;
  background: var(--accent-soft);
  border: 1px solid #b8dcf5;
  font-size: 12px;
}

.id-tag.invalid {
  background: var(--danger-soft);
  border-color: var(--danger-border);
  color: var(--danger);
}

.tag-name {
  font-weight: 600;
  max-width: 120px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.id-tag code {
  font-family: var(--mono);
  font-size: 11px;
  color: var(--muted);
}

.id-tag.invalid code { color: var(--danger); }

.tag-close {
  width: 18px;
  height: 18px;
  border-radius: 50%;
  line-height: 1;
  font-size: 14px;
  color: var(--muted);
}

.tag-close:hover { background: rgba(0,0,0,0.08); color: var(--text); }
</style>
