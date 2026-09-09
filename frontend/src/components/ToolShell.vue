<script setup>
import { useSlots } from 'vue'
import EmptyState from './EmptyState.vue'
import ErrorSummary from './ErrorSummary.vue'
import Icon from './Icon.vue'

const slots = useSlots()

defineProps({
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
  hasResult: { type: Boolean, default: false },
  failures: { type: Array, default: () => [] },
  hint: { type: String, default: '' },
  warn: { type: String, default: '' },
  emptyTitle: { type: String, default: '尚未查询' },
  emptyDescription: { type: String, default: '' },
  emptyIcon: { type: String, default: 'search' },
  skeleton: { type: String, default: 'rows' },
  skeletonCount: { type: Number, default: 6 },
})
</script>

<template>
  <div class="panel">
    <div v-if="slots.toolbar" class="toolbar">
      <slot name="toolbar" />
    </div>

    <div v-if="warn" class="warn-banner sticky-warn"><Icon name="alert" :size="15" class="warn-ico" /><span>{{ warn }}</span></div>
    <div v-if="hint" class="hint-bar">{{ hint }}</div>

    <div v-if="loading && hasResult" class="refresh-hint">正在刷新最新数据…</div>
    <div v-if="loading && !hasResult" class="loading-wrap" :class="skeleton">
      <div v-if="skeleton === 'hero'" class="skeleton-hero skeleton" />
      <template v-else-if="skeleton === 'cards'">
        <div v-for="i in skeletonCount" :key="i" class="skeleton-card skeleton" />
      </template>
      <div v-else v-for="i in skeletonCount" :key="i" class="skeleton-row skeleton" />
    </div>

    <template v-if="!loading || hasResult">
      <div v-if="error && !hasResult" class="error-bar">{{ error }}</div>
      <ErrorSummary :items="failures" />
      <div v-if="hasResult" class="result-slot">
        <slot />
      </div>
      <EmptyState
        v-else-if="!error && !loading"
        :icon="emptyIcon"
        :title="emptyTitle"
        :description="emptyDescription"
      />
    </template>
  </div>
</template>

<style scoped>
.panel {
  display: flex;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
  height: 100%;
  max-height: 100%;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  overflow: hidden;
}

.toolbar {
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
}

.sticky-warn {
  margin: 0;
  border-radius: 0;
  border-left: none;
  border-right: none;
  border-top: none;
}

.hint-bar {
  padding: 8px 16px;
  font-size: 12px;
  color: var(--muted);
  line-height: 1.5;
  border-bottom: 1px solid var(--border);
  background: var(--surface-2);
}

.error-bar {
  margin: 12px 16px 0;
  padding: 10px 14px;
  border-radius: 8px;
  background: var(--danger-soft);
  border: 1px solid var(--danger-border);
  color: var(--danger);
  font-size: 13px;
  line-height: 1.5;
}

.loading-wrap {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.loading-wrap.cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
}

.skeleton-row { height: 40px; }
.skeleton-card { height: 180px; }
.skeleton-hero { height: 180px; border-radius: var(--radius); }

.refresh-hint {
  padding: 8px 16px;
  font-size: 12px;
  color: var(--accent);
  border-bottom: 1px solid var(--border);
}

.result-slot {
  flex: 1;
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
  overflow: auto;
}
</style>
