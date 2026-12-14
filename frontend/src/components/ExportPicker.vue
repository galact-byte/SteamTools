<script setup>
import { computed, ref, watch } from 'vue'
import { ExportTableCSV, ExportTableXLSX } from '../../wailsjs/go/main/App'
import JournalInsert from './JournalInsert.vue'
import { logExport } from '../utils/errorLog.js'

const props = defineProps({
  open: { type: Boolean, default: false },
  title: { type: String, default: '选择导出字段' },
  fields: { type: Array, default: () => [] },
  rows: { type: Array, default: () => [] },
  fileName: { type: String, default: 'export' },
  summaryItems: { type: Array, default: () => [] },
})

const emit = defineEmits(['close', 'toast'])
const selected = ref([])
const busy = ref(false)

watch(() => props.open, (v) => {
  if (v) selected.value = props.fields.map(f => f.key)
}, { immediate: true })

const pickedFields = computed(() => props.fields.filter(f => selected.value.includes(f.key)))

function cellOf(row, field) {
  if (field.accessor) return field.accessor(row)
  const v = row?.[field.key]
  return v == null ? '' : v
}

function payload() {
  const cols = pickedFields.value
  const n = Math.max(2, cols.length)
  const pad = (arr) => {
    const row = arr.map(v => String(v ?? ''))
    while (row.length < n) row.push('')
    return row.slice(0, n)
  }
  const extra = []
  if (props.summaryItems?.length) {
    extra.push(pad(['汇总项', '数值']))
    for (const s of props.summaryItems) extra.push(pad([s.label, s.value]))
    extra.push(pad([]))
  }
  return {
    fileName: props.fileName,
    headers: cols.map(c => c.label),
    rows: [...extra, ...props.rows.map(row => pad(cols.map(c => cellOf(row, c))))],
  }
}

async function doExport(kind) {
  if (busy.value || !pickedFields.value.length || !props.rows.length) return
  busy.value = true
  try {
    const path = kind === 'xlsx' ? await ExportTableXLSX(payload()) : await ExportTableCSV(payload())
    const kindLabel = kind === 'xlsx' ? 'Excel' : 'CSV'
    if (path) {
      logExport(props.fileName || 'export', kindLabel, true)
      emit('toast', `已保存：${path}`)
    }
    emit('close')
  } catch (e) {
    logExport(props.fileName || 'export', kind === 'xlsx' ? 'Excel' : 'CSV', false, e)
    emit('toast', e?.message || String(e))
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <JournalInsert v-if="open" full-page :title="title" @close="emit('close')">
    <p aria-live="polite">共 {{ rows.length }} 条记录 · 已选 {{ pickedFields.length }} / {{ fields.length }} 列<span v-if="rows.length > 10"> · 预览前 10 条</span></p>
    <div class="export-layout">
      <ul class="field-list">
        <li v-for="(f, index) in fields" :key="f.key">
          <label>
            <input v-model="selected" type="checkbox" :value="f.key" :autofocus="index === 0" />
            {{ f.label }}
          </label>
        </li>
      </ul>
      <div class="export-preview" tabindex="0" role="region" aria-label="所选列预览，最多展示前 10 条">
        <p v-if="!pickedFields.length">请至少选择一列。</p>
        <p v-else-if="!rows.length">暂无可导出的记录。</p>
        <table v-else>
          <thead><tr><th v-for="field in pickedFields" :key="field.key" scope="col">{{ field.label }}</th></tr></thead>
          <tbody>
            <tr v-for="(row, i) in rows.slice(0, 10)" :key="i">
              <td v-for="field in pickedFields" :key="field.key">{{ cellOf(row, field) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
    <template #actions>
      <button type="button" class="btn" @click="emit('close')">取消</button>
      <button type="button" class="btn" :disabled="busy || !selected.length || !rows.length" @click="doExport('csv')">导出 CSV</button>
      <button type="button" class="btn primary" :disabled="busy || !selected.length || !rows.length" @click="doExport('xlsx')">导出 Excel</button>
    </template>
  </JournalInsert>
</template>

<style scoped>
.export-layout { display: grid; grid-template-columns: minmax(155px, 24%) minmax(0, 1fr); height: calc(100% - 2.4em); gap: 18px; margin-top: 8px; }
.field-list, .export-preview { list-style: none; overflow: auto; scrollbar-width: thin; }
.export-preview table { width: 100%; border-collapse: collapse; text-align: left; }
.export-preview th { position: sticky; top: 0; background: var(--paper); color: var(--pine); }
.export-preview :is(th,td) { white-space: nowrap; padding: 9px 12px; border-bottom: 1px dashed var(--rule); max-width: 26em; overflow: hidden; text-overflow: ellipsis; }
.field-list label { display: flex; gap: 8px; align-items: center; min-height: 44px; padding: 4px; border-bottom: 1px dashed var(--rule); cursor: pointer; }
.field-list label:focus-within { outline: 2px solid var(--pine); outline-offset: -2px; }
</style>
