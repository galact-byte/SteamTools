<script setup>
import { computed } from 'vue'

const props = defineProps({
  current: { type: Number, default: 0 },
  total: { type: Number, default: 0 },
  message: { type: String, default: '' },
  indeterminate: { type: Boolean, default: false },
})

const pct = computed(() => {
  if (props.indeterminate || !props.total) return null
  return Math.min(100, Math.round((props.current / props.total) * 100))
})

const label = computed(() => {
  if (props.message) return props.message
  if (props.total > 0) return `正在查询 ${props.current}/${props.total} 账号`
  return '正在请求 Steam…'
})
</script>

<template>
  <div class="progress-wrap">
    <div class="progress-head">
      <span>{{ label }}</span>
      <span v-if="pct != null" class="pct">{{ pct }}%</span>
    </div>
    <div class="progress-track">
      <div
        class="progress-fill"
        :class="{ indeterminate }"
        :style="pct != null ? { width: pct + '%' } : {}"
      />
    </div>
  </div>
</template>

<style scoped>
.progress-wrap {
  margin-bottom: 14px;
  padding: 12px 14px;
  background: var(--accent-soft);
  border: 1px solid var(--border);
  border-radius: var(--radius);
}

.progress-head {
  display: flex;
  justify-content: space-between;
  font-size: 13px;
  margin-bottom: 8px;
  color: var(--text);
}

.pct {
  font-weight: 600;
}

.progress-track {
  height: 6px;
  background: color-mix(in srgb, var(--accent) 18%, transparent);
  border-radius: 999px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: var(--accent);
  border-radius: 999px;
  transition: width 0.25s ease;
}

.progress-fill.indeterminate {
  width: 40% !important;
  animation: slide 1.2s ease-in-out infinite;
}

@keyframes slide {
  0% { transform: translateX(-100%); }
  100% { transform: translateX(350%); }
}
</style>
