<script setup>
import { computed } from 'vue'
import { isPrivateError } from '../utils/errorMapper.js'
import EmptyState from './EmptyState.vue'
import AppIdLink from './AppIdLink.vue'
import Icon from './Icon.vue'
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
  return h ? `${h} 小时 ${m} 分钟` : `${m} 分钟`
}

function iconURL(appId, hash) {
  return `https://media.steampowered.com/steamcommunity/public/images/apps/${appId}/${hash}.jpg`
}
</script>

<template>
  <div class="recent-log">
    <template v-if="loading && !result">
      <div v-for="i in 5" :key="i" class="skeleton" />
    </template>
    <EmptyState v-else-if="error && !result" title="查询失败" :description="error" :private="isPrivateError(error)" />
    <EmptyState v-else-if="!result" title="尚未查询" description="选择账号后点击「查询」" />
    <template v-else>
      <div v-if="result.warning" class="info-banner">{{ result.warning }}</div>
      <EmptyState v-if="!games.length" title="无数据" />
      <template v-else>
        <strong>最近游玩 · {{ result.count ?? games.length }} 款</strong>
        <ol>
          <li v-for="g in games" :key="g.appId">
            <span class="stamp">
              <img v-if="g.imgIconUrl" :key="g.imgIconUrl" :src="iconURL(g.appId, g.imgIconUrl)" alt="" @error="$event.target.hidden = true" />
              <Icon name="gamepad" :size="22" />
            </span>
            <div>
              <AppIdLink plain :id="g.appId">{{ realAppName(g.name) || unnamedAppLabel(g.appId) }}</AppIdLink>
              <div class="times"><span>近两周 {{ formatPlaytime(g.playtime2Weeks) }}</span><span>累计 {{ formatPlaytime(g.playtimeForever) }}</span></div>
            </div>
          </li>
        </ol>
      </template>
    </template>
  </div>
</template>

<style scoped>
.recent-log { color:var(--ink); overflow-wrap:anywhere; font-size:clamp(15px, calc(var(--unit) * 1.42), 19px); }
.skeleton { height:46px; margin-block:8px; }
ol { margin:6px 0; padding:0; list-style:none; }
li { display:grid; grid-template-columns:36px 1fr; align-items:center; gap:12px; padding:12px 0; border-bottom:1px solid var(--line); }
.stamp { display:grid; place-items:center; color:var(--pine); background:var(--paper); border:1px solid var(--line); height:36px; }
.stamp img { width:32px; height:32px; }
.stamp img:not([hidden]) + * { display:none; }
.recent-log .appid-link { color:var(--ink); font-weight:700; }
.times { display:flex; flex-wrap:wrap; gap:3px 14px; margin-top:4px; color:var(--pine); font-size:clamp(13.5px, calc(var(--unit) * 1.24), 16px); }
</style>
