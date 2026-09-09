import { ref, computed, unref, watch } from 'vue'
import { logExport } from '../utils/errorLog.js'

export function useDataTable(rows, columns, options = {}) {
  const search = ref('')
  const sortKey = ref(options.sortKey || '')
  const sortDir = ref(options.sortDir || 'asc')
  const pageSize = computed(() => {
    const n = Number(unref(options.pageSize) || 0)
    return n > 0 ? n : 0
  })
  const visibleLimit = ref(pageSize.value || 0)

  function colList() {
    return unref(columns) || []
  }

  function getCell(row, col) {
    if (col.accessor) return col.accessor(row)
    return row[col.key]
  }

  const filteredRows = computed(() => {
    let list = rows.value || []
    const cols = colList()
    const q = search.value.trim().toLowerCase()
    if (q) {
      list = list.filter(row =>
        cols.some(col => {
          const v = getCell(row, col)
          return v != null && String(v).toLowerCase().includes(q)
        })
      )
    }
    if (sortKey.value) {
      const col = cols.find(c => c.key === sortKey.value)
      if (col) {
        const dir = sortDir.value === 'asc' ? 1 : -1
        list = [...list].sort((a, b) => {
          const va = getCell(a, col)
          const vb = getCell(b, col)
          if (va == null && vb == null) return 0
          if (va == null) return 1
          if (vb == null) return -1
          if (typeof va === 'number' && typeof vb === 'number') return (va - vb) * dir
          return String(va).localeCompare(String(vb), 'zh-CN') * dir
        })
      }
    }
    return list
  })

  const visibleRows = computed(() => {
    const cap = pageSize.value
    if (!cap) return filteredRows.value
    return filteredRows.value.slice(0, visibleLimit.value || cap)
  })
  const hasMore = computed(() => {
    const cap = pageSize.value
    return cap > 0 && filteredRows.value.length > (visibleLimit.value || cap)
  })
  const remaining = computed(() => {
    const cap = pageSize.value
    if (!cap) return 0
    const shown = visibleLimit.value || cap
    return Math.max(0, filteredRows.value.length - shown)
  })

  function loadMore() {
    const cap = pageSize.value
    if (!cap) return
    visibleLimit.value = (visibleLimit.value || cap) + cap
  }

  watch(
    [search, sortKey, sortDir, pageSize, () => unref(rows)],
    () => {
      const cap = pageSize.value
      if (cap) visibleLimit.value = cap
    },
  )

  function toggleSort(key) {
    if (sortKey.value === key) {
      sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
    } else {
      sortKey.value = key
      sortDir.value = 'asc'
    }
  }

  function exportCSV(filename) {
    const cols = colList().filter(c => c.key !== '_actions')
    const header = cols.map(c => c.label).join(',')
    const lines = filteredRows.value.map(row =>
      cols.map(col => {
        const v = getCell(row, col)
        const s = v == null ? '' : String(v)
        return s.includes(',') || s.includes('"') ? `"${s.replace(/"/g, '""')}"` : s
      }).join(',')
    )
    downloadBlob([header, ...lines].join('\n'), filename + '.csv', 'text/csv;charset=utf-8')
    logExport(filename || 'export', 'CSV', true)
  }

  function exportJSON(filename) {
    const cols = colList()
    const data = filteredRows.value.map(row => {
      const obj = {}
      cols.forEach(col => {
        if (col.key !== '_actions') obj[col.key] = getCell(row, col)
      })
      return obj
    })
    downloadBlob(JSON.stringify(data, null, 2), filename + '.json', 'application/json')
    logExport(filename || 'export', 'JSON', true)
  }

  return {
    search, sortKey, sortDir, filteredRows, visibleRows, hasMore, remaining, visibleLimit,
    loadMore, toggleSort, exportCSV, exportJSON,
  }
}

function downloadBlob(content, filename, mime) {
  const blob = new Blob(['\ufeff' + content], { type: mime })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  URL.revokeObjectURL(url)
}
