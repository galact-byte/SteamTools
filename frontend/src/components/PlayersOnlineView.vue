<script setup>
import { computed, ref } from 'vue'
import AppIdLink from './AppIdLink.vue'
import ExportPicker from './ExportPicker.vue'
import { useDataTable } from '../composables/useDataTable.js'
import { formatUpdatedAgo } from '../utils/queryCache.js'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
})
const emit = defineEmits(['refresh', 'toast'])
const tab = ref('')
const boards = computed(() => props.result?.boards || [])
const currentBoard = computed(() => boards.value.find(b => b.id === tab.value) || boards.value[0])
const rows = computed(() => currentBoard.value?.items || [])
const columns = [
  { key: 'rank', label: '排名' },
  { key: 'name', label: '游戏名称' },
  { key: 'currentPlayers', label: '当前在线人数', accessor: r => formatCount(r.hasCurrent, r.currentPlayers) },
  { key: 'peakPlayers', label: '峰值在线', accessor: r => formatCount(r.hasPeak, r.peakPlayers) },
  { key: 'tags', label: '标签' },
]
const { search, sortKey, sortDir, filteredRows, toggleSort, exportCSV, exportJSON } = useDataTable(rows, columns)
const exportOpen = ref(false)
const selected = ref(null)
const heading = ref(null)
const game = computed(() => filteredRows.value.find(r => r === selected.value) || filteredRows.value[0])

function showGame(row) {
  selected.value = row
  heading.value?.focus({ preventScroll: true })
  heading.value?.scrollIntoView({ block: 'start' })
}

function formatCount(has, n) {
  return has ? Number(n || 0).toLocaleString('zh-CN') : ''
}

function validAppId(appId) {
  const id = Number(appId)
  return Number.isInteger(id) && id > 0 ? id : 0
}
</script>

<template>
  <div class="chart-page" :aria-busy="loading">
    <div class="actions">
      <button type="button" class="btn sm" :disabled="loading" @click="emit('refresh')">{{ loading ? '正在刷新…' : '刷新榜单' }}</button>
      <span>{{ formatUpdatedAgo(result?.cachedAt) }}</span>
    </div>
    <p v-if="error" role="alert">{{ error }}</p>
    <p v-if="result?.warning" role="status">{{ result.warning }}</p>
    <p v-if="!result && !loading && !error">无需账号与 Web API Key，刷新即可查看 Steam 官方公开榜单。</p>
    <p v-if="result && !boards.length">暂无榜单数据，请稍后刷新重试</p>
    <template v-if="currentBoard">
      <label>榜单
        <select :value="currentBoard.id" @change="tab = $event.target.value; search = ''; selected = null">
          <option v-for="b in boards" :key="b.id" :value="b.id">{{ b.title }}（{{ b.items?.length || 0 }}）</option>
        </select>
      </label>
      <label v-if="game">条目
        <select :value="filteredRows.indexOf(game)" @change="selected = filteredRows[$event.target.value]">
          <option v-for="(row, i) in filteredRows" :key="i" :value="i">{{ row.name }}</option>
        </select>
      </label>
      <template v-if="game">
        <h3 ref="heading" tabindex="-1">
          <AppIdLink v-if="validAppId(game.appId)" plain :id="game.appId" @copied="emit('toast', `已复制游戏编号 ${$event}`)">{{ game.name }}</AppIdLink>
          <template v-else>{{ game.name }}</template>
        </h3>
        <dl>
          <div><dt>排名</dt><dd>{{ game.rank }}</dd></div>
          <div><dt>在线玩家</dt><dd>{{ formatCount(game.hasCurrent, game.currentPlayers) || '—' }}</dd></div>
          <div><dt>峰值在线</dt><dd>{{ formatCount(game.hasPeak, game.peakPlayers) || '—' }}</dd></div>
          <div v-if="game.tags"><dt>标签</dt><dd>{{ game.tags }}</dd></div>
        </dl>
      </template>
      <p v-else role="status">{{ rows.length ? '没有匹配的游戏' : '当前分类暂无榜单数据' }}</p>
      <details v-if="rows.length">
        <summary>筛选、排序与导出（{{ filteredRows.length }}）</summary>
        <input v-model="search" type="search" aria-label="搜索榜单" placeholder="搜索游戏、标签或人数" />
        <div class="actions">
          <button v-for="c in columns" :key="c.key" class="btn sm" :aria-pressed="sortKey === c.key" @click="toggleSort(c.key)">{{ c.label }}{{ sortKey === c.key ? (sortDir === 'asc' ? '↑' : '↓') : '' }}</button>
        </div>
        <div class="actions">
          <button class="btn sm" :disabled="!game" @click="exportCSV('steam_charts')">导出 CSV</button>
          <button class="btn sm" :disabled="!game" @click="exportJSON('steam_charts')">导出 JSON</button>
          <button class="btn sm" :disabled="!game" @click="exportOpen = true">导出 Excel</button>
        </div>
      </details>
      <div class="ranking">
        <button v-for="(row, i) in filteredRows" :key="i" type="button" :aria-pressed="row === game" @click="showGame(row)">
          <b>{{ row.rank }}</b> {{ row.name }}
        </button>
      </div>
      <ExportPicker :open="exportOpen" file-name="steam_charts" :fields="columns" :rows="filteredRows" @close="exportOpen = false" @toast="emit('toast', $event)" />
    </template>
  </div>
</template>

<style scoped>
.chart-page { color: var(--ink); overflow-wrap: anywhere; }
.actions, label, dl div { display: flex; align-items: center; gap: 8px; padding-block: 8px; }
.actions { flex-wrap: wrap; font-size: 12px; }
label, dl div, details { border-bottom: 1px solid var(--line); }
select { margin-left: auto; min-width: 0; width: 64%; text-overflow: ellipsis; }
input { width: 100%; }
select, input { color: var(--ink); background: var(--paper); border-color: var(--line); }
h3 { margin: 12px 0 4px; }
h3 a { color: var(--pine); }
dl { margin: 0; }
dt { flex: none; }
dd { margin-left: auto; text-align: right; font-weight: 600; font-variant-numeric: tabular-nums; }
summary, .ranking button { cursor: pointer; padding-block: 12px; color: var(--page-accent); font-weight: 600; }
.ranking { display: flex; gap: 0 12px; flex-wrap: wrap; }
.ranking button { text-align: left; max-width: 100%; }
.ranking b { font-variant-numeric: tabular-nums; margin-right: 4px; }
summary:hover, .ranking button:hover, .ranking [aria-pressed=true] { text-decoration: underline; }
</style>
