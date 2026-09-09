<script setup>
import { computed } from 'vue'
import { fxEnabled, fxUnify, toCNY, formatCNY, rateMissing } from '../composables/useFx.js'
import { REQUEST_LABEL } from '../utils/failKind.js'

const props = defineProps({
  price: { type: String, default: '' },
  priceCents: { type: Number, default: 0 },
  currency: { type: String, default: '' },
  isFree: { type: Boolean, default: false },
  failed: { type: Boolean, default: false },
  unqueried: { type: Boolean, default: false },
  low: { type: Boolean, default: false },
  unify: { type: Boolean, default: false },
})

const cur = computed(() => String(props.currency || '').toUpperCase())
const alreadyCny = computed(() => !cur.value || cur.value === 'CNY' || cur.value === 'RMB')
const cny = computed(() => toCNY(props.priceCents, props.currency))
const fxMissing = computed(() => fxEnabled.value && !props.isFree && !props.unqueried && !props.failed && rateMissing(props.currency))
const showFx = computed(() => fxEnabled.value && !props.isFree && !props.unqueried && !fxMissing.value && !alreadyCny.value && cny.value > 0)
const showUnify = computed(() => (props.unify || fxUnify.value) && showFx.value)
const original = computed(() => {
  if (props.unqueried) return '未查询'
  if (props.isFree) return '免费'
  if (props.failed) return REQUEST_LABEL
  return props.price || '—'
})
</script>

<template>
  <span class="price-text" :class="{ low, fail: failed && !unqueried }">
    <template v-if="unqueried">
      <span class="muted">未查询</span>
    </template>
    <template v-else-if="isFree">免费</template>
    <template v-else-if="failed">
      <span class="fail-msg">{{ REQUEST_LABEL }}</span>
    </template>
    <template v-else-if="fxMissing">
      <span class="now">{{ original }}</span>
      <span class="fail-msg">汇率获取失败，请手动填写汇率</span>
    </template>
    <template v-else-if="showUnify">
      <span class="now">{{ formatCNY(cny) }}</span>
      <span v-if="price" class="orig">{{ price }}</span>
    </template>
    <template v-else>
      <span class="now">{{ original }}</span>
      <span v-if="showFx" class="cny">≈ {{ formatCNY(cny) }}</span>
    </template>
  </span>
</template>

<style scoped>
.price-text { display: inline-flex; align-items: baseline; gap: 6px; flex-wrap: wrap; }
.now { font-weight: 600; }
.orig, .cny { font-size: 12px; color: var(--muted); }
.low .now { color: var(--success); font-weight: 700; }
.fail-msg { font-size: 12px; color: var(--danger); font-weight: 500; }
.muted { color: var(--muted); font-weight: 400; }
</style>
