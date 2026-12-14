<script setup>
import { computed } from 'vue'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import { loadedCover } from '../utils/toolReader.js'
import ToolReader from './ToolReader.vue'
import ToolTableFilters from './ToolTableFilters.vue'
import { useDataTable } from '../composables/useDataTable.js'

const props = defineProps({ result: Object, loading: Boolean, error: String })
const emit = defineEmits(['refresh', 'toast'])
const rows = computed(() => props.result?.items || [])
const columns = [
  { key: 'date', label: '发布时间' },
  { key: 'title', label: '标题' },
  { key: 'summary', label: '摘要' },
  { key: 'feedName', label: '来源', accessor: r => r.feedName || r.author || 'Steam' },
]
const table = useDataTable(rows, columns)
const { filteredRows, search } = table
</script>

<template>
  <ToolReader kind="news" title="Steam 新闻" :rows="filteredRows" :image="row => loadedCover(row.image)"
    :loading="loading" :error="error" :warning="result?.warning" :filtered="!!search" @refresh="emit('refresh')">
    <template #filters>
      <ToolTableFilters :table="table" :columns="columns" file="steam_news" :updated="result?.cachedAt"
        placeholder="搜索标题、摘要、来源或时间" @toast="emit('toast', $event)" />
    </template>
    <template #default="{ row }">
      <h3>{{ row.title }}</h3>
      <small>{{ row.feedName || row.author || 'Steam' }} · {{ row.date }}</small>
      <p>{{ row.summary }}</p>
      <button v-if="row.url" class="outlet" @click="BrowserOpenURL(row.url)">阅读原文 ↗</button>
    </template>
  </ToolReader>
</template>
