<script setup>
import { computed } from 'vue'
import { isPrivateError } from '../utils/errorMapper.js'
import EmptyState from './EmptyState.vue'
import AppIdLink from './AppIdLink.vue'
import { realAppName, unnamedAppLabel } from '../utils/storePrices.js'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
})

const games = computed(() => props.result?.games || [])

function formatPlaytime(minutes) {
  if (!minutes) return '0 分钟'
  const h = Math.floor(minutes / 60)
  const m = minutes % 60
  if (h === 0) return `${m} 分钟`
  return `${h} 小时 ${m} 分钟`
}

function iconURL(appId, hash) {
  if (!hash) return ''
  return `https://media.steampowered.com/steamcommunity/public/images/apps/${appId}/${hash}.jpg`
}
</script>

<template>
  <div class="panel">
    <div v-if="loading && !result" class="loading-wrap">
      <div v-for="i in 6" :key="i" class="skeleton-row skeleton" />
    </div>
    <EmptyState v-else-if="error && !result" title="查询失败" :description="error" :private="isPrivateError(error)" />
    <EmptyState v-else-if="!result" title="尚未查询" description="选择账号后点击「查询」" />
    <template v-else>
      <div v-if="result.warning" class="info-banner">{{ result.warning }}</div>
      <div class="panel-head">共 {{ result.count }} 款最近游玩</div>
      <EmptyState v-if="!games.length" title="无数据" />
      <div v-else class="table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th style="width:48px"></th>
              <th>名称</th>
              <th style="width:120px">近2周时长</th>
              <th style="width:120px">总时长</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="g in games" :key="g.appId">
              <td><img v-if="g.imgIconUrl" class="game-icon" :src="iconURL(g.appId, g.imgIconUrl)" alt="" /></td>
              <td>
                <AppIdLink plain :id="g.appId">
                  {{ realAppName(g.name) || unnamedAppLabel(g.appId) }}
                </AppIdLink>
              </td>
              <td>{{ formatPlaytime(g.playtime2Weeks) }}</td>
              <td>{{ formatPlaytime(g.playtimeForever) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
  </div>
</template>

<style scoped>
.panel { display:flex; flex-direction:column; min-height:0; min-width:0; background:var(--surface); border:1px solid var(--border); border-radius:var(--radius); overflow:hidden; }
.panel-head { padding:12px 16px; border-bottom:1px solid var(--border); font-size:13px; font-weight:600; color:var(--muted); }
.table-wrap { flex:1; min-height:0; min-width:0; overflow:auto; }
.loading-wrap { padding:16px; display:flex; flex-direction:column; gap:10px; }
.skeleton-row { height:40px; }
.game-icon { width:32px; height:32px; border-radius:4px; }
code { font-family:var(--mono); font-size:12px; }
.info-banner { margin:12px 16px 0; }
.data-table tbody tr:nth-child(even) { background: var(--surface-2); }
</style>
