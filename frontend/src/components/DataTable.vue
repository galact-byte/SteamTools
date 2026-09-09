<script setup>
import { ref, toRef, computed } from 'vue'
import { useDataTable } from '../composables/useDataTable.js'
import { useInfiniteScroll } from '../composables/useInfiniteScroll.js'
import ExportPicker from './ExportPicker.vue'

const props = defineProps({
  columns: { type: Array, required: true },
  rows: { type: Array, default: () => [] },
  exportName: { type: String, default: 'export' },
  searchable: { type: Boolean, default: true },
  zebra: { type: Boolean, default: true },
  emptyTitle: { type: String, default: '无匹配数据' },
  initialSortKey: { type: String, default: '' },
  initialSortDir: { type: String, default: 'asc' },
  summaryItems: { type: Array, default: () => [] },
  pageSize: { type: Number, default: 200 },
})
const emit = defineEmits(['toast'])
const exportOpen = ref(false)
const columnsRef = toRef(props, 'columns')
const rowsRef = toRef(props, 'rows')
const pageSizeRef = toRef(props, 'pageSize')
const {
  search, sortKey, sortDir, filteredRows, visibleRows, hasMore, remaining,
  loadMore, toggleSort, exportCSV, exportJSON,
} = useDataTable(rowsRef, columnsRef, {
  sortKey: props.initialSortKey,
  sortDir: props.initialSortDir,
  pageSize: pageSizeRef,
})
const { sentinel } = useInfiniteScroll(loadMore, { hasMore })
const exportFields = computed(() => (props.columns || []).filter(c => c.key !== '_actions').map(c => ({
  key: c.key,
  label: c.label,
  accessor: c.accessor,
})))
</script>

<template>
  <div class="data-table-wrap">
    <div v-if="searchable || exportName" class="table-toolbar">
      <input
        v-if="searchable"
        v-model="search"
        type="search"
        class="search-input"
        placeholder="搜索"
      />
      <div v-if="exportName" class="export-btns">
        <button type="button" class="btn sm" :disabled="!filteredRows.length" @click="exportCSV(exportName)">导出 CSV</button>
        <button type="button" class="btn sm" :disabled="!filteredRows.length" @click="exportJSON(exportName)">导出 JSON</button>
        <button type="button" class="btn sm" :disabled="!filteredRows.length" @click="exportOpen = true">导出 Excel</button>
      </div>
    </div>

    <div v-if="!filteredRows.length" class="table-empty">{{ emptyTitle }}</div>

    <div v-else class="table-scroll">
      <table class="data-table" :class="{ zebra }">
        <thead>
          <tr>
            <th
              v-for="col in columns"
              :key="col.key"
              :style="col.width ? { width: col.width } : {}"
              :class="{ sortable: col.sortable !== false, active: sortKey === col.key }"
              @click="col.sortable !== false && toggleSort(col.key)"
            >
              {{ col.label }}
              <span v-if="sortKey === col.key" class="sort-arrow">{{ sortDir === 'asc' ? '↑' : '↓' }}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(row, ri) in visibleRows" :key="ri">
              <td v-for="col in columns" :key="col.key">
              <slot :name="'cell-' + col.key" :row="row" :value="col.accessor ? col.accessor(row) : row[col.key]">
                {{ col.accessor ? col.accessor(row) : row[col.key] }}
              </slot>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="hasMore" ref="sentinel" class="load-more">还有 {{ remaining }} 条</div>
    </div>
    <ExportPicker
      :open="exportOpen"
      :file-name="exportName"
      :fields="exportFields"
      :rows="filteredRows"
      :summary-items="summaryItems"
      @close="exportOpen = false"
      @toast="emit('toast', $event)"
    />
  </div>
</template>

<style scoped>
.data-table-wrap {
  display: flex;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
  flex: 1;
}

.table-toolbar {
  display: flex;
  gap: 10px;
  align-items: center;
  margin-bottom: 10px;
  flex-wrap: wrap;
}

.search-input {
  flex: 1;
  min-width: 160px;
  max-width: 320px;
  padding: 6px 10px;
  border: 1px solid var(--border);
  border-radius: 8px;
  font-size: 12px;
}

.export-btns {
  display: flex;
  gap: 6px;
  margin-left: auto;
}

.btn.sm {
  padding: 6px 12px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface);
  font-size: 12px;
}

.btn.sm:hover:not(:disabled) {
  background: var(--surface-2);
}

.btn.sm:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.table-scroll {
  flex: 1;
  min-height: 0;
  min-width: 0;
  width: 100%;
  max-width: 100%;
  overflow: auto;
  border: 1px solid var(--border);
  border-radius: 8px;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}

.data-table th,
.data-table td {
  padding: 10px 12px;
  text-align: left;
  border-bottom: 1px solid var(--border);
}

.data-table th {
  background: var(--thead-bg);
  font-weight: 600;
  color: var(--muted);
  position: sticky;
  top: 0;
  z-index: 1;
  user-select: none;
  border-bottom: 2px solid rgba(102, 192, 244, 0.35);
}

.data-table th.sortable {
  cursor: pointer;
}

.data-table th.sortable:hover {
  color: var(--text);
}

.data-table th.active {
  color: var(--accent);
}

.sort-arrow {
  margin-left: 4px;
  font-size: 11px;
}

.data-table.zebra tbody tr:nth-child(even) {
  background: var(--surface-2);
}

.data-table tbody tr:hover {
  background: var(--row-hover);
}

.table-empty {
  padding: 32px;
  text-align: center;
  color: var(--muted);
  font-size: 13px;
}

.load-more {
  display: flex;
  justify-content: center;
  padding: 12px 16px 16px;
  font-size: 12px;
  color: var(--muted);
}
</style>
