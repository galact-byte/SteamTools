<script setup>
import { computed, ref } from 'vue'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import ExportPicker from './ExportPicker.vue'
import { useDataTable } from '../composables/useDataTable.js'
import { formatUpdatedAgo } from '../utils/queryCache.js'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
})
const emit = defineEmits(['refresh', 'toast'])
const rows = computed(() => props.result?.items || [])
const columns = [
  { key: 'date', label: '发布时间' },
  { key: 'title', label: '标题' },
  { key: 'summary', label: '摘要' },
  { key: 'feedName', label: '来源', accessor: r => r.feedName || r.author || 'Steam' },
]
const { search, sortKey, sortDir, filteredRows, toggleSort, exportCSV, exportJSON } = useDataTable(rows, columns)
const exportOpen = ref(false)
const selected = ref(null)
const article = computed(() => filteredRows.value.find(r => r === selected.value) || filteredRows.value[0])
</script>

<template>
  <div class="news-page" :aria-busy="loading">
    <div class="actions">
      <button type="button" class="btn sm" :disabled="loading" @click="emit('refresh')">{{ loading ? '正在刷新…' : '刷新新闻' }}</button>
      <span>{{ formatUpdatedAgo(result?.cachedAt) }}</span>
    </div>
    <p v-if="error" role="alert">{{ error }}</p>
    <p v-if="result?.warning" role="status">{{ result.warning }}</p>
    <p v-if="!result && !loading && !error">无需账号与 Web API Key，刷新即可查看 Steam 官方公开新闻。</p>
    <p v-if="result && !rows.length">暂无新闻数据，请稍后刷新重试</p>
    <template v-if="rows.length">
      <label>文章
        <select :value="filteredRows.indexOf(article)" :disabled="!article" @change="selected = filteredRows[$event.target.value]">
          <option v-for="(row, i) in filteredRows" :key="i" :value="i">{{ row.title || row.date }}</option>
        </select>
      </label>
      <article v-if="article">
        <h3>{{ article.title }}</h3>
        <div class="byline">{{ article.feedName || article.author || 'Steam' }} · {{ article.date }}</div>
        <p v-if="article.summary" class="excerpt">{{ article.summary }}</p>
        <button v-if="article.url" type="button" class="original" @click="BrowserOpenURL(article.url)">阅读原文</button>
      </article>
      <p v-else role="status">没有匹配的新闻</p>
      <details>
        <summary>筛选、排序与导出（{{ filteredRows.length }}）</summary>
        <input v-model="search" type="search" aria-label="搜索新闻" placeholder="搜索标题、摘要、来源或时间" />
        <div class="actions">
          <button v-for="c in columns" :key="c.key" class="btn sm" :aria-pressed="sortKey === c.key" @click="toggleSort(c.key)">{{ c.label }}{{ sortKey === c.key ? (sortDir === 'asc' ? '↑' : '↓') : '' }}</button>
        </div>
        <div class="actions">
          <button class="btn sm" :disabled="!article" @click="exportCSV('steam_news')">导出 CSV</button>
          <button class="btn sm" :disabled="!article" @click="exportJSON('steam_news')">导出 JSON</button>
          <button class="btn sm" :disabled="!article" @click="exportOpen = true">导出 Excel</button>
        </div>
      </details>
      <ExportPicker :open="exportOpen" file-name="steam_news" :fields="columns" :rows="filteredRows" @close="exportOpen = false" @toast="emit('toast', $event)" />
    </template>
  </div>
</template>

<style scoped>
.news-page { color: var(--ink); overflow-wrap: anywhere; }
.actions, label { display: flex; align-items: center; gap: 8px; padding-block: 8px; }
.actions { flex-wrap: wrap; font-size: 12px; }
label, article { border-bottom: 1px solid var(--line); }
select { margin-left: auto; min-width: 0; width: 64%; text-overflow: ellipsis; }
input { width: 100%; }
select, input { color: var(--ink); background: var(--paper); border-color: var(--line); }
h3 { margin: 12px 0 4px; line-height: 1.4; }
.byline { font-size: 12px; color: var(--pine); }
.excerpt { margin: 12px 0; padding: 12px; line-height: 1.65; border-left: 3px solid var(--page-accent); background: color-mix(in srgb, var(--page-accent) 10%, var(--paper)); }
summary, .original { cursor: pointer; padding-block: 12px; color: var(--page-accent); font-weight: 600; }
summary:hover, .original:hover { text-decoration: underline; }
</style>
