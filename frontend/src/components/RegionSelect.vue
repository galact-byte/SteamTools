<script setup>
import { computed, ref, watch } from 'vue'
import { REGION_PRESETS, normalizeRegion, isPresetRegion } from '../utils/regions.js'

const props = defineProps({
  modelValue: { type: String, default: 'CN' },
  compact: { type: Boolean, default: false },
})
const emit = defineEmits(['update:modelValue'])

const otherMode = ref(!isPresetRegion(props.modelValue) && !!props.modelValue)
const selectValue = computed(() => (otherMode.value ? 'OTHER' : normalizeRegion(props.modelValue)))

watch(() => props.modelValue, (v) => {
  const s = String(v || '').trim().toUpperCase()
  if (/^[A-Z]{2}$/.test(s) && isPresetRegion(s)) otherMode.value = false
  else if (s && !isPresetRegion(s)) otherMode.value = true
})

function onSelect(e) {
  const v = e.target.value
  if (v === 'OTHER') {
    otherMode.value = true
    emit('update:modelValue', '')
    return
  }
  otherMode.value = false
  emit('update:modelValue', v)
}

function onCustom(e) {
  const raw = String(e.target.value || '').toUpperCase().replace(/[^A-Z]/g, '').slice(0, 2)
  emit('update:modelValue', raw)
}
</script>

<template>
  <div class="region-select" :class="{ compact }">
    <label v-if="!compact">所属区服</label>
    <div class="row">
      <select :value="selectValue" @change="onSelect">
        <option v-for="r in REGION_PRESETS" :key="r.code" :value="r.code">{{ r.label }}</option>
        <option value="OTHER">其他国家代码</option>
      </select>
      <input
        v-if="otherMode"
        :value="props.modelValue"
        type="text"
        maxlength="2"
        placeholder="如 GB"
        class="custom"
        @input="onCustom"
      />
    </div>
  </div>
</template>

<style scoped>
/* 与全局 .field 保持同一排版，插入表单时不会出现间距参差 */
.region-select { display: flex; flex-direction: column; gap: var(--sp-2); }
.region-select.compact { min-width: 160px; }
label { font-size: 12px; font-weight: 600; color: var(--muted); }
.row { display: flex; gap: 8px; align-items: center; }

select { flex: 1; min-width: 140px; }
.custom { width: 72px; font-family: var(--mono); text-transform: uppercase; }
</style>
