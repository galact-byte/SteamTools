<script setup>
import { computed } from 'vue'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import ToolShell from './ToolShell.vue'
import DataTable from './DataTable.vue'
import { formatUpdatedAgo } from '../utils/queryCache.js'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
})

const emit = defineEmits(['refresh', 'toast'])

const rows = computed(() => props.result?.items || [])
const hasItems = computed(() => rows.value.length > 0)

const columns = [
  { key: 'date', label: '发布时间', width: '160px' },
  { key: 'title', label: '标题' },
  { key: 'summary', label: '摘要' },
  { key: 'feedName', label: '来源', width: '140px', accessor: r => r.feedName || r.author || 'Steam' },
]

function cacheHint() {
  return formatUpdatedAgo(props.result?.cachedAt)
}

function openUrl(url) {
  if (url) BrowserOpenURL(url)
}
</script>

<template>
  <ToolShell
    :loading="loading"
    :error="error"
    :has-result="!!result"
    empty-icon="newspaper"
    empty-title="Steam 官方公开新闻"
    empty-description="无需账号与 Web API Key，获取 Steam 官方公开平台新闻，支持刷新。"
    hint="无需账号与 Web API Key，获取 Steam 官方公开平台新闻，支持刷新。"
  >
    <template #toolbar>
      <div class="news-tools">
        <button type="button" class="btn primary" :disabled="loading" @click="emit('refresh')">
          刷新新闻
        </button>
        <span v-if="cacheHint()" class="muted">{{ cacheHint() }}</span>
      </div>
    </template>

    <template v-if="result">
      <div v-if="result.warning" class="info-banner inner">{{ result.warning }}</div>
      <div v-if="!hasItems" class="empty-inline">暂无新闻数据，请稍后刷新重试</div>
      <div v-else class="table-box">
        <DataTable
          :columns="columns"
          :rows="rows"
          export-name="steam_news"
          empty-title="暂无新闻数据"
          @toast="emit('toast', $event)"
        >
          <template #cell-title="{ row }">
            <button
              v-if="row.url"
              type="button"
              class="title-link"
              :title="row.title"
              @click="openUrl(row.url)"
            >{{ row.title }}</button>
            <span v-else>{{ row.title }}</span>
          </template>
          <template #cell-summary="{ row }">
            <span class="summary" :title="row.summary">{{ row.summary }}</span>
          </template>
        </DataTable>
      </div>
    </template>
  </ToolShell>
</template>

<style scoped>
.news-tools {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.btn {
  padding: 8px 14px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface);
  font-size: 13px;
}
.btn.primary { background: var(--accent); border-color: var(--accent); color: #fff; }
.btn:disabled { opacity: 0.55; }
.muted { font-size: 12px; color: var(--muted); }
.inner { margin: 12px 16px 0; }
.table-box {
  flex: 1;
  min-height: 0;
  padding: 12px 16px 16px;
  display: flex;
  flex-direction: column;
}
.empty-inline {
  padding: 40px 20px;
  text-align: center;
  color: var(--muted);
  font-size: 13px;
}
.title-link {
  font-size: 13px;
  font-weight: 600;
  color: var(--accent);
  background: none;
  border: none;
  padding: 0;
  text-align: left;
  cursor: pointer;
  text-decoration: none;
}
.title-link:hover { text-decoration: underline; }
.summary {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  font-size: 12px;
  color: var(--muted);
  line-height: 1.5;
}
</style>
