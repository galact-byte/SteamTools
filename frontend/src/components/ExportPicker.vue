<script setup>
import { ref, watch } from 'vue'
import { ExportTableCSV, ExportTableXLSX } from '../../wailsjs/go/main/App'
import { useEscapeTick } from '../composables/useAppConfirm.js'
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
const escapeTick = useEscapeTick()

watch(escapeTick, () => {
  if (props.open) emit('close')
})

watch(() => props.open, (v) => {
  if (v) selected.value = props.fields.map(f => f.key)
})

function toggle(key) {
  const i = selected.value.indexOf(key)
  if (i >= 0) selected.value.splice(i, 1)
  else selected.value.push(key)
}

function pickedFields() {
  return props.fields.filter(f => selected.value.includes(f.key))
}

function cellOf(row, field) {
  if (field.accessor) return field.accessor(row)
  const v = row?.[field.key]
  return v == null ? '' : v
}

function payload() {
  const cols = pickedFields()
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
  if (!pickedFields().length || !props.rows.length) return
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
  <Teleport to="body">
    <div v-if="open" class="modal-backdrop" @click.self="emit('close')">
      <div class="modal">
        <header class="modal-head">
          <h3>{{ title }}</h3>
          <button type="button" class="close-btn" @click="emit('close')">×</button>
        </header>
        <p class="hint">勾选要导出的列，再选择 CSV 或 Excel。</p>
        <ul class="field-list">
          <li v-for="f in fields" :key="f.key">
            <label>
              <input type="checkbox" :checked="selected.includes(f.key)" @change="toggle(f.key)" />
              {{ f.label }}
            </label>
          </li>
        </ul>
        <footer class="modal-foot">
          <button type="button" class="btn" @click="emit('close')">取消</button>
          <button type="button" class="btn" :disabled="busy || !selected.length" @click="doExport('csv')">导出 CSV</button>
          <button type="button" class="btn primary" :disabled="busy || !selected.length" @click="doExport('xlsx')">导出 Excel</button>
        </footer>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.45);
  display: grid;
  place-items: center;
  z-index: 110;
}
.modal {
  width: min(420px, 92vw);
  background: var(--surface);
  border-radius: 12px;
  box-shadow: var(--shadow);
  border: 1px solid var(--border);
}
.modal-head { display: flex; justify-content: space-between; align-items: center; padding: 16px 18px 8px; }
.modal-head h3 { font-size: 16px; }
.close-btn { font-size: 22px; opacity: 0.6; }
.hint { padding: 0 18px 8px; font-size: 12px; color: var(--muted); }
.field-list { list-style: none; padding: 0 18px 12px; max-height: 240px; overflow: auto; }
.field-list label { display: flex; gap: 8px; align-items: center; font-size: 13px; padding: 4px 0; cursor: pointer; }
.modal-foot { display: flex; justify-content: flex-end; gap: 8px; padding: 14px 18px; border-top: 1px solid var(--border); }
.btn { padding: 8px 14px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 13px; }
.btn.primary { background: var(--accent); border-color: var(--accent); color: #fff; }
.btn:disabled { opacity: 0.5; cursor: not-allowed; }
</style>
