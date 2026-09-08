<script setup>
import { computed, ref } from 'vue'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import ToolShell from './ToolShell.vue'
import DataTable from './DataTable.vue'
import { formatUpdatedAgo } from '../utils/queryCache.js'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
})

const emit = defineEmits(['refresh', 'toast', 'open-game'])
const tab = ref('')

const boards = computed(() => props.result?.boards || [])
const currentBoard = computed(() => {
  if (!boards.value.length) return null
  const hit = boards.value.find(b => b.id === tab.value)
  return hit || boards.value[0]
})
const rows = computed(() => currentBoard.value?.items || [])
const hasItems = computed(() => boards.value.some(b => (b.items || []).length > 0))

const columns = [
  { key: 'rank', label: '排名', width: '72px' },
  { key: 'appId', label: 'AppID', width: '100px' },
  { key: 'name', label: '游戏名称' },
  { key: 'currentPlayers', label: '当前在线人数', width: '140px', accessor: r => formatCount(r.hasCurrent, r.currentPlayers) },
  { key: 'peakPlayers', label: '峰值在线', width: '120px', accessor: r => formatCount(r.hasPeak, r.peakPlayers) },
  { key: 'tags', label: '标签' },
]

function formatCount(has, n) {
  if (!has) return ''
  return Number(n || 0).toLocaleString('zh-CN')
}

function cacheHint() {
  return formatUpdatedAgo(props.result?.cachedAt)
}

function selectTab(id) {
  tab.value = id
}

function openGame(appId) {
  if (!appId) return
  emit('open-game', appId)
}

function validAppId(appId) {
  const id = Number(appId)
  return Number.isInteger(id) && id > 0 ? id : 0
}

function openStore(appId) {
  const id = validAppId(appId)
  if (!id) return
  BrowserOpenURL(`https://store.steampowered.com/app/${id}/`)
}
</script>

<template>
  <ToolShell
    :loading="loading"
    :error="error"
    :has-result="!!result"
    empty-icon="trending-up"
    empty-title="Steam 官方公开榜单"
    empty-description="无需账号与 Web API Key，获取 Steam 官方公开榜单数据，支持刷新。"
    hint="无需账号与 Web API Key，获取 Steam 官方公开榜单数据，支持刷新。"
  >
    <template #toolbar>
      <div class="chart-tools">
        <button type="button" class="btn primary" :disabled="loading" @click="emit('refresh')">
          刷新榜单
        </button>
        <span v-if="cacheHint()" class="muted">{{ cacheHint() }}</span>
      </div>
    </template>

    <template v-if="result">
      <div v-if="result.warning" class="info-banner inner">{{ result.warning }}</div>
      <div v-if="!hasItems" class="empty-inline">暂无榜单数据，请稍后刷新重试</div>
      <template v-else>
        <div class="tabs">
          <button
            v-for="b in boards"
            :key="b.id"
            type="button"
            class="tab"
            :class="{ active: (currentBoard && currentBoard.id) === b.id }"
            @click="selectTab(b.id)"
          >
            {{ b.title }}
            <span class="badge">{{ (b.items || []).length }}</span>
          </button>
        </div>
        <div class="table-box">
          <DataTable
            :columns="columns"
            :rows="rows"
            export-name="steam_charts"
            empty-title="当前分类暂无榜单数据"
            @toast="emit('toast', $event)"
          >
            <template #cell-appId="{ row }">
              <button type="button" class="appid-link" :title="'在拥有游戏中查看 AppID ' + row.appId" @click="openGame(row.appId)">
                {{ row.appId }}
              </button>
            </template>
            <template #cell-name="{ row }">
              <a
                v-if="validAppId(row.appId)"
                class="name-link"
                href="#"
                title="打开 Steam 商店页面"
                @click.prevent="openStore(row.appId)"
              >{{ row.name }}</a>
              <span v-else>{{ row.name }}</span>
            </template>
          </DataTable>
        </div>
      </template>
    </template>
  </ToolShell>
</template>

<style scoped>
.chart-tools {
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
.tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  padding: 12px 16px 0;
}
.tab {
  padding: 6px 12px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface);
  font-size: 12px;
  color: var(--muted);
}
.tab.active {
  background: rgba(26, 159, 255, 0.12);
  border-color: var(--accent);
  color: var(--accent);
  font-weight: 600;
}
.badge { margin-left: 4px; opacity: 0.75; }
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
.appid-link {
  font-family: var(--mono);
  font-size: 12px;
  color: var(--accent);
  background: none;
  border: none;
  padding: 0;
  cursor: pointer;
  text-decoration: none;
}
.appid-link:hover { text-decoration: underline; }
.name-link {
  color: var(--accent);
  text-decoration: none;
  cursor: pointer;
}
.name-link:hover { text-decoration: underline; }
</style>
