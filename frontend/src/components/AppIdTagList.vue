<script setup>
/**
 * @typedef {import('../types/tools').AppIdToken} AppIdToken
 */

defineProps({
  tokens: { type: Array, default: () => [] },
})

const emit = defineEmits(['remove'])
</script>

<template>
  <div v-if="tokens.length" class="tag-list">
    <span
      v-for="t in tokens"
      :key="t.appId"
      class="chip accent id-tag"
      :class="{ invalid: !t.valid }"
      :title="t.valid ? t.appId : t.error"
    >
      <code>{{ t.appId }}</code>
      <button
        type="button"
        class="tag-close"
        :title="t.valid ? '移除' : (t.error || '移除无效 ID')"
        @click="emit('remove', t.appId)"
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

/* 右侧留出关闭按钮的位置，属布局特例 */
.id-tag {
  padding: 3px 6px 3px 10px;
  font-size: var(--fs-sm);
}

.id-tag.invalid {
  background: var(--danger-soft);
  border-color: var(--danger-border);
  color: var(--danger);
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
