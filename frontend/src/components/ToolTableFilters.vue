<script setup>
import { ref } from 'vue'
import ExportPicker from './ExportPicker.vue'
import { formatUpdatedAgo } from '../utils/queryCache.js'

const props = defineProps({ table: Object, columns: Array, file: String, updated: String, placeholder: String })
const emit = defineEmits(['toast'])
const { search, sortKey, sortDir, filteredRows, toggleSort, exportCSV, exportJSON } = props.table
const exporting = ref(false)
</script>

<template>
  <input v-model="search" type="search" :aria-label="placeholder" :placeholder="placeholder" />
  <div class="choices" aria-label="排序">
    <button v-for="c in columns" :key="c.key" :aria-pressed="sortKey === c.key" @click="toggleSort(c.key)">{{ c.label }}{{ sortKey === c.key ? (sortDir === 'asc' ? '↑' : '↓') : '' }}</button>
  </div>
  <div class="tool-actions">
    <button class="btn sm" :disabled="!filteredRows.length" @click="exportCSV(file)">导出 CSV</button>
    <button class="btn sm" :disabled="!filteredRows.length" @click="exportJSON(file)">导出 JSON</button>
    <button class="btn sm" :disabled="!filteredRows.length" @click="exporting = true">导出 Excel</button>
    <small>{{ formatUpdatedAgo(updated) }}</small>
  </div>
  <ExportPicker :open="exporting" :file-name="file" :fields="columns" :rows="filteredRows" @close="exporting = false" @toast="emit('toast', $event)" />
</template>
