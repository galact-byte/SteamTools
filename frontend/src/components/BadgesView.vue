<script setup>
import { computed, ref } from 'vue'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import { isPrivateError } from '../utils/errorMapper.js'
import {
  ownedBadgeNames, isGameBadge, badgeHref, badgeIcon, badgeDisplayName,
  badgeTags, levelProgress, formatXP,
} from '../utils/badgeMeta.js'
import { useDataTable } from '../composables/useDataTable.js'
import { useInfiniteScroll } from '../composables/useInfiniteScroll.js'
import EmptyState from './EmptyState.vue'
import ExportPicker from './ExportPicker.vue'
import Icon from './Icon.vue'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
  steamId: { type: String, default: '' },
})
const emit = defineEmits(['toast'])
const badges = computed(() => props.result?.badges || [])
const owned = computed(() => ownedBadgeNames(props.steamId))
const gameBadgeCount = computed(() => badges.value.some(isGameBadge) ? badges.value.filter(isGameBadge).length : null)
const progress = computed(() => levelProgress(props.result))
const tableRows = computed(() => badges.value.map((b, i) => ({
  ...b,
  _key: `${b.appId || 0}-${b.badgeId}-${b.level}-${i}`,
  name: badgeDisplayName(b, owned.value.names),
  icon: badgeIcon(b, owned.value.icons),
  href: badgeHref(b, props.steamId),
  tags: badgeTags(b),
  subtitle: isGameBadge(b) ? `游戏编号 ${b.appId}` : (b.badgeId ? `徽章 ID ${b.badgeId}` : ''),
})))
const columns = [
  { key: 'name', label: '徽章' },
  { key: 'level', label: '等级' },
  { key: 'xp', label: '经验', accessor: r => Number(r.xp) || 0 },
  { key: 'completionTime', label: '获得时间' },
]
const exportOpen = ref(false)
const {
  search, sortKey, sortDir, filteredRows, visibleRows, hasMore, remaining,
  loadMore, toggleSort, exportCSV, exportJSON,
} = useDataTable(tableRows, columns, { sortKey: 'completionTime', sortDir: 'desc', pageSize: 200 })
const { sentinel } = useInfiniteScroll(loadMore, { hasMore })

function openBadge(row) {
  if (row?.href) BrowserOpenURL(row.href)
}
</script>

<template>
  <div class="collection">
    <template v-if="loading && !result">
      <div v-for="i in 4" :key="i" class="skeleton" />
    </template>
    <EmptyState v-else-if="error && !result" title="查询失败" :description="error" :private="isPrivateError(error)" />
    <EmptyState v-else-if="!result" title="尚未查询" description="点击「查询」获取 Steam 等级与徽章" />
    <template v-else>
      <div v-if="result.warning" class="info-banner">{{ result.warning }}</div>
      <div v-if="loading" role="status">正在刷新最新数据…</div>
      <div class="level"><span>等级 {{ progress.level }}</span><strong>{{ formatXP(progress.totalXP) }} XP</strong></div>
      <progress aria-label="等级进度" :value="progress.pct" max="100" :title="progress.pct + '%'" />
      <div class="summary">
        <span>徽章 {{ result.count ?? badges.length }} 枚 · 游戏徽章 {{ gameBadgeCount ?? '—' }}</span>
        <span :title="`下一等级所需：${formatXP(progress.nextNeed)} XP`">还差 {{ formatXP(progress.remain) }} XP 升级</span>
      </div>
      <small v-if="badges.length && gameBadgeCount == null">刷新后可区分游戏和活动徽章</small>
      <EmptyState v-if="!badges.length" title="暂无徽章数据" />
      <template v-else>
        <details>
          <summary>搜索、排序与导出</summary>
          <div class="tools">
            <input v-model="search" class="sm" type="search" aria-label="搜索徽章" placeholder="搜索徽章" />
            <button v-for="col in columns.slice(1)" :key="col.key" type="button" class="btn sm" @click="toggleSort(col.key)">
              {{ col.label }}{{ sortKey === col.key ? (sortDir === 'asc' ? ' ↑' : ' ↓') : '' }}
            </button>
          </div>
          <div class="tools">
            <button type="button" class="btn sm" :disabled="!filteredRows.length" @click="exportCSV('steam-badges')">导出 CSV</button>
            <button type="button" class="btn sm" :disabled="!filteredRows.length" @click="exportJSON('steam-badges')">导出 JSON</button>
            <button type="button" class="btn sm" :disabled="!filteredRows.length" @click="exportOpen = true">导出 Excel</button>
          </div>
        </details>
        <p v-if="!filteredRows.length" role="status">无匹配徽章</p>
        <ul v-else>
          <li v-for="row in visibleRows" :key="row._key">
            <button type="button" class="badge" :title="'打开 ' + row.name" @click="openBadge(row)">
              <span class="seal">
                <img v-if="row.icon" :key="row.icon" :src="row.icon" alt="" loading="lazy" @error="$event.target.hidden = true" />
                <Icon :name="row.appId ? 'gamepad' : 'award'" :size="28" />
              </span>
              <strong>{{ row.name }}</strong>
              <span>{{ formatXP(row.xp) }} XP</span>
            </button>
            <details>
              <summary>Lv.{{ row.level }}</summary>
              <div>{{ row.subtitle }}</div>
              <div>{{ row.completionTime || '—' }}</div>
              <span v-for="t in row.tags" :key="t.id">{{ t.label }} </span>
            </details>
          </li>
        </ul>
        <div v-if="hasMore" ref="sentinel">还有 {{ remaining }} 枚</div>
        <ExportPicker :open="exportOpen" file-name="steam-badges" :fields="columns" :rows="filteredRows"
          @close="exportOpen = false" @toast="emit('toast', $event)" />
      </template>
    </template>
  </div>
</template>

<style scoped>
.collection { color:var(--ink); font-size:clamp(15px, calc(var(--unit) * 1.42), 19px); overflow-wrap:anywhere; }
.skeleton { height:48px; margin-bottom:10px; }
.level,.summary,.tools { display:flex; gap:6px; flex-wrap:wrap; align-items:center; justify-content:space-between; }
progress { display:block; width:100%; height:8px; margin:10px 0; accent-color:var(--pine); }
.summary,details { font-size:clamp(13.5px, calc(var(--unit) * 1.26), 16px); }
summary { cursor:pointer; color:var(--pine); padding:5px 0; }
.tools { justify-content:flex-start; margin:5px 0; }
.tools input { flex:1 1 90px; min-width:0; }
ul { display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); list-style:none; gap:14px 8px; margin:8px 0; padding:0; }
li { text-align:center; }
.badge { width:100%; display:flex; flex-direction:column; align-items:center; gap:4px; border:none; background:none; color:inherit; font-size:clamp(14px, calc(var(--unit) * 1.3), 17px); cursor:pointer; padding:0; }
.badge:hover strong,summary:hover { text-decoration:underline; }
.seal { display:grid; place-items:center; width:52px; height:52px; border:4px double currentColor; border-radius:50%; color:var(--pine); }
li:nth-child(odd) .seal { color:var(--page-accent); }
.seal img { width:36px; height:36px; object-fit:cover; border-radius:50%; }
.seal img:not([hidden]) + * { display:none; }
li details { border-bottom:1px solid var(--line); }
</style>
