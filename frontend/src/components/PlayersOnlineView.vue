<script setup>
import { computed, ref } from 'vue'
import { loadedCover } from '../utils/toolReader.js'
import AppIdLink from './AppIdLink.vue'
import ToolReader from './ToolReader.vue'
import ToolTableFilters from './ToolTableFilters.vue'
import { useDataTable } from '../composables/useDataTable.js'

const props = defineProps({ result: Object, loading: Boolean, error: String })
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
const table = useDataTable(rows, columns)
const { filteredRows, search } = table
function formatCount(has, n) {
  return has ? Number(n || 0).toLocaleString('zh-CN') : ''
}
const validAppId = id => Number.isInteger(id) && id > 0
function cover({ appId, headerImage }) {
  return loadedCover(headerImage) || (validAppId(appId) ? loadedCover(`https://cdn.akamai.steamstatic.com/steam/apps/${appId}/header.jpg`) : '')
}
</script>

<template>
  <ToolReader kind="players" title="Steam 榜单" :rows="filteredRows" :image="cover" :loading="loading"
    :error="error" :warning="result?.warning" :filtered="!!search" @refresh="emit('refresh')">
    <template #modes>
      <div v-if="boards.length" class="choices" aria-label="榜单分类">
        <button v-for="b in boards" :key="b.id" :aria-pressed="currentBoard.id === b.id" @click="tab = b.id; search = ''">{{ b.title }}</button>
      </div>
    </template>
    <template #filters>
      <ToolTableFilters :table="table" :columns="columns" file="steam_charts" :updated="result?.cachedAt"
        placeholder="搜索游戏、标签或人数" @toast="emit('toast', $event)" />
    </template>
    <template #default="{ row }">
      <h3>#{{ row.rank }}　<AppIdLink v-if="validAppId(row.appId)" plain :id="row.appId" @copied="emit('toast', `已复制游戏编号 ${$event}`)">{{ row.name }}</AppIdLink><template v-else>{{ row.name }}</template></h3>
      <small v-if="row.tags">{{ row.tags }}</small>
      <div class="numbers">在线玩家 <b>{{ formatCount(row.hasCurrent, row.currentPlayers) || '—' }}</b></div>
      <div class="numbers">峰值在线 <b>{{ formatCount(row.hasPeak, row.peakPlayers) || '—' }}</b></div>
    </template>
    <template #after="{ select, index }">
      <div class="ranking">
        <button v-for="(row, i) in filteredRows" :key="i" :aria-pressed="i === index" @click="select(i)"><b>{{ row.rank }}</b>{{ row.name }}</button>
      </div>
    </template>
  </ToolReader>
</template>
