<script setup>
import { computed } from 'vue'
import EmptyState from './EmptyState.vue'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
})
const emit = defineEmits(['open-profile', 'refresh', 'cancel', 'navigate'])
const cards = computed(() => props.result?.accounts || [])

function formatPlaytime(minutes) {
  const n = Math.max(0, Number(minutes) || 0)
  const h = Math.floor(n / 60)
  const m = n % 60
  if (!h) return `${m} 分钟`
  return m ? `${h} 小时 ${m} 分钟` : `${h} 小时`
}
</script>

<template>
  <div class="account-log">
    <div class="actions">
      <span>本机账号 · 数据不上传</span>
      <button type="button" class="btn sm" :disabled="loading || !accounts.length" @click="emit('refresh')">{{ loading ? '刷新中…' : '刷新总览' }}</button>
      <button v-if="loading" type="button" class="btn sm" @click="emit('cancel')">取消</button>
    </div>
    <template v-if="loading && !result">
      <div v-for="i in 4" :key="i" class="skeleton" />
    </template>
    <EmptyState v-else-if="!accounts.length" title="暂无账号" description="请先在账号管理中添加账号" />
    <EmptyState v-else-if="error && !result" title="总览加载失败" :description="error" />
    <template v-else-if="result">
      <dl>
        <div><dt>账号数</dt><dd>{{ result.accountCount || 0 }}</dd></div>
        <div title="各账号游戏数加总，同款可能重复计"><dt>游戏数合计</dt><dd>{{ result.totalGames || 0 }}</dd></div>
        <div><dt>总游玩时长</dt><dd>{{ formatPlaytime(result.totalPlaytime) }}</dd></div>
      </dl>
      <ul>
        <li v-for="row in cards" :key="row.accountId">
          <button type="button" class="identity" title="切换账号并打开用户资料" @click="emit('open-profile', row.accountId)">
            <strong>{{ row.personaName || row.label || '未命名' }}</strong>
            <span v-if="row.personaName && row.label !== row.personaName">{{ row.label }}</span>
            <span>Lv.{{ row.status === 'ok' ? row.playerLevel : '—' }}</span>
          </button>
          <div class="details">
            <template v-if="row.status === 'ok'">
              <button type="button" title="打开拥有游戏" @click="emit('navigate', 'owned', row.accountId)">{{ row.gameCount }} 款</button>
              <button type="button" title="打开游戏统计" @click="emit('navigate', 'gamestats', row.accountId)">{{ formatPlaytime(row.totalPlaytime) }}</button>
            </template>
            <span v-if="row.vacBanned || row.status === 'ok'" :class="{ alert: row.vacBanned }">{{ row.vacBanned ? 'VAC 封禁' : '无 VAC' }}</span>
            <span v-if="!row.isPublic || row.status !== 'ok'" class="alert">{{ row.message || '资料异常' }}</span>
          </div>
        </li>
      </ul>
    </template>
  </div>
</template>

<style scoped>
.account-log { color:var(--ink); font-size:clamp(15px, calc(var(--unit) * 1.42), 19px); line-height:1.5; overflow-wrap:anywhere; }
.actions,.identity,.details { display:flex; align-items:center; gap:6px 14px; flex-wrap:wrap; }
.actions span { margin-right:auto; color:var(--muted); font-size:clamp(13.5px, calc(var(--unit) * 1.24), 16px); }
.identity strong { margin-right:auto; }
.skeleton { height:46px; margin-top:10px; }
dl { display:grid; grid-template-columns:1fr 1.3fr 1.8fr; gap:12px; margin:14px 0 4px; padding:14px 16px; border-radius:6px; border:1px solid var(--line); background:color-mix(in srgb,var(--pine) 10%,transparent); }
dt { font-size:clamp(13.5px, calc(var(--unit) * 1.24), 16px); color:var(--muted); }
dd { margin:6px 0 0; font:700 clamp(20px, calc(var(--unit) * 2), 26px)/1.2 var(--num); color:var(--ink); }
ul { padding:0; margin:4px 0 0; list-style:none; }
li { border-bottom:1px solid var(--line); padding:12px 0; }
li button { border:none; background:none; color:var(--pine); font:inherit; padding:4px 0; cursor:pointer; }
li button:hover { text-decoration:underline; }
.identity { width:100%; color:var(--ink); text-align:left; }
strong { font-size:clamp(16.5px, calc(var(--unit) * 1.56), 21px); }
.details { margin-top:4px; font-size:clamp(14px, calc(var(--unit) * 1.32), 17.5px); }
.alert { color:var(--danger); }
</style>
