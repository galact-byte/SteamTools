<script setup>
import { ref, computed, watch } from 'vue'
import { ClipboardSetText } from '../../wailsjs/runtime/runtime'
import StatsLeaves from './StatsLeaves.vue'
import JournalArt from './JournalArt.vue'
import AppIdInput from './AppIdInput.vue'
import AppIdLink from './AppIdLink.vue'
import ExportPicker from './ExportPicker.vue'
import { ownedGamesOf } from '../utils/profileBoard.js'
import { realAppName, unnamedAppLabel } from '../utils/storePrices.js'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
  initialAppId: { type: String, default: '' },
  steamId: { type: String, default: '' },
  ownedResult: { type: Object, default: null },
})
const emit = defineEmits(['navigate', 'query-app', 'toast'])
const tab = ref('all')
const tabs = [['all', '全部'], ['unlocked', '已解锁'], ['locked', '未解锁']]
const search = ref('')
const exportOpen = ref(false)
const libQ = ref('')
const pickedId = ref('')
const fillId = ref('')
const exportFields = [
  { key: 'displayName', label: '成就名称', accessor: r => r.displayName || r.apiName },
  { key: 'description', label: '描述' },
  { key: 'achieved', label: '状态', accessor: r => r.achieved ? '已解锁' : '未解锁' },
  { key: 'unlockTime', label: '解锁时间' },
]
const games = computed(() => {
  const list = [...(ownedGamesOf(props.steamId, props.ownedResult) || [])]
  return list.sort((a, b) => {
    const pt = (Number(b.playtimeForever) || 0) - (Number(a.playtimeForever) || 0)
    return pt || String(a.name || '').localeCompare(String(b.name || ''), 'zh-CN')
  })
})
const filteredGames = computed(() => {
  const q = libQ.value.trim().toLowerCase()
  const list = q ? games.value.filter(g => String(g.name || '').toLowerCase().includes(q) || String(g.appId).includes(q)) : games.value
  return list.slice(0, 400)
})
const currentGame = computed(() => {
  const id = Number(props.result?.appId)
  if (!id) return null
  return games.value.find(g => Number(g.appId) === id) || { appId: id, name: props.result.gameName }
})
const title = computed(() => realAppName(props.result?.gameName) || realAppName(currentGame.value?.name) || unnamedAppLabel(props.result?.appId) || '游戏成就')
watch(() => props.steamId, () => {
  fillId.value = ''
  libQ.value = ''
  pickedId.value = ''
  resetFilters()
})
watch(() => props.result?.appId, id => {
  if (id) pickedId.value = String(id)
  resetFilters()
}, { immediate: true })
function resetFilters() {
  tab.value = 'all'
  search.value = ''
  exportOpen.value = false
}
const list = computed(() => props.result?.achievements || [])
const total = computed(() => props.result?.totalCount || list.value.length)
const unlocked = computed(() => props.result?.unlockedCount || 0)
const rate = computed(() => total.value ? `${Math.round((unlocked.value / total.value) * 100)}%` : '0%')
const latestUnlock = computed(() => {
  let latest = ''
  for (const a of list.value) {
    if (a.achieved && a.unlockTime && a.unlockTime > latest) latest = a.unlockTime
  }
  return latest || '—'
})
const shown = computed(() => {
  const q = search.value.trim().toLowerCase()
  return list.value.filter(a => {
    if (tab.value === 'locked' && a.achieved) return false
    if (tab.value === 'unlocked' && !a.achieved) return false
    if (!q) return true
    return String(a.displayName || a.apiName || '').toLowerCase().includes(q) || String(a.description || '').toLowerCase().includes(q)
  })
})
function query(id) {
  if (!id || props.loading) return
  pickedId.value = String(id)
  fillId.value = String(id)
  emit('query-app', Number(id))
}
async function copySummary() {
  const text = `${title.value}\n总成就 ${total.value} · 已解锁 ${unlocked.value} · 解锁率 ${rate.value} · 最近解锁 ${latestUnlock.value}`
  try {
    await ClipboardSetText(text)
    emit('toast', '已复制成就概要')
  } catch {
    emit('toast', '复制失败')
  }
}
</script>

<template>
  <StatsLeaves achievements :steam-id="steamId" :count="games.length" @navigate="emit('navigate', $event)">
    <template #default>
      <input v-if="games.length > 80" v-model="libQ" type="search" aria-label="筛选游戏库" placeholder="筛选游戏名 / 游戏编号" />
      <label v-if="games.length" class="picker">游戏
        <select :value="filteredGames.some(g => String(g.appId) === pickedId) ? pickedId : ''" :disabled="loading" @change="query($event.target.value)">
          <option value="" disabled>已缓存 {{ games.length }} 款，按时长排序</option>
          <option v-for="g in filteredGames" :key="g.appId" :value="String(g.appId)">{{ realAppName(g.name) || unnamedAppLabel(g.appId) }} ({{ g.appId }})</option>
        </select>
      </label>
      <p v-if="!games.length">暂无本账号游戏库缓存，可先在清单中刷新游戏库，或手动输入游戏编号。</p>
      <p v-else-if="libQ && !filteredGames.length">没有匹配的缓存游戏。</p>
      <details :open="!games.length || (!result && !loading)">
        <summary>手动输入游戏编号</summary>
        <AppIdInput :key="steamId" :loading="loading" :initial-text="fillId || initialAppId" :external-text="fillId"
          button-text="查询成就" placeholder="例如 730" @submit="query($event[0])" @toast="(msg, ms) => emit('toast', msg, ms)" />
      </details>
      <p v-if="loading" role="status">正在查询成就…</p>
      <p v-if="error" role="alert">{{ error }}</p>
      <template v-if="result">
        <p v-if="result.warning">{{ result.warning }}</p>
        <figure>
          <JournalArt v-if="currentGame" :game="currentGame" />
          <figcaption>{{ title }} <AppIdLink v-if="result.appId" :id="result.appId" /></figcaption>
        </figure>
        <div class="progress-label">已解锁 <strong>{{ unlocked }} / {{ total }} · {{ rate }}</strong></div>
        <div class="track"><span :style="{ width: rate }" /></div>
        <p>最近解锁：{{ latestUnlock }}</p>
        <div class="filters">
          <button v-for="[id, label] in tabs" :key="id" class="btn sm" type="button" :aria-pressed="tab === id" @click="tab = id">{{ label }}</button>
          <input v-model="search" type="search" aria-label="搜索成就" placeholder="按名称 / 描述搜索" />
        </div>
        <p v-if="!shown.length">{{ list.length ? '没有匹配的成就' : '暂无成就' }}</p>
        <ul v-else>
          <li v-for="a in shown" :key="a.apiName">
            <img v-if="a.icon || a.iconGray" :src="a.achieved ? (a.icon || a.iconGray) : (a.iconGray || a.icon)" alt="" loading="lazy" width="32" height="32" @error="$event.target.hidden = true" />
            <div class="entry">
              <strong>{{ a.displayName || a.apiName }}</strong>
              <span v-if="a.hidden && !a.achieved"> · 隐藏</span>
              <p v-if="a.description">{{ a.description }}</p>
              <time v-if="a.unlockTime">{{ a.unlockTime }}</time>
            </div>
            <strong :class="{ unlocked: a.achieved }">{{ a.achieved ? '已解锁' : '未解锁' }}</strong>
          </li>
        </ul>
      </template>
      <ExportPicker :open="exportOpen" file-name="achievements" :fields="exportFields" :rows="shown"
        @close="exportOpen = false" @toast="emit('toast', $event)" />
    </template>
    <template #footer>
      <button type="button" class="btn" :disabled="!result" @click="copySummary">复制概要</button>
      <button type="button" class="btn" :disabled="!shown.length" @click="exportOpen = true">导出 Excel</button>
    </template>
  </StatsLeaves>
</template>

<style scoped>
.picker, .progress-label, .filters, li { display: flex; align-items: center; gap: 8px; }
.picker, .progress-label { justify-content: space-between; min-height: 44px; }
select { width: 68%; min-width: 0; }
input { width: 100%; min-width: 0; }
summary { color: var(--page-accent); cursor: pointer; padding: 8px 0; }
figure { margin: 8px auto; padding: 6px; width: 86%; transform: rotate(-2deg); background: var(--paper); box-shadow: 1px 3px 5px var(--line); }
figure > :first-child:not(figcaption) { width: 100%; height: clamp(80px, 15vh, 180px); object-fit: contain; }
figcaption { text-align: center; font-weight: bold; overflow-wrap: anywhere; }
.track { height: 5px; background: var(--line); }
.track span { display: block; height: 100%; background: var(--pine); }
.filters { flex-wrap: wrap; }
.filters input { flex: 1 1 150px; }
.filters [aria-pressed=true] { font-weight: bold; border-color: var(--page-accent); text-decoration: underline; }
ul { margin: 8px 0; padding: 0; }
li { min-height: 44px; padding: 8px 0; border-bottom: 1px solid var(--line); }
.entry { flex: 1; min-width: 0; overflow-wrap: anywhere; }
.unlocked { color: var(--pine); }
p, time { font-size: var(--fs-sm); overflow-wrap: anywhere; }
p { margin: 8px 0; }
</style>
