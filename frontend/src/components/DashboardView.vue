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
const totals = computed(() => ({
  accounts: props.result?.accountCount || 0,
  games: props.result?.totalGames || 0,
  playtime: props.result?.totalPlaytime || 0,
}))

function formatPlaytime(minutes) {
  const n = Math.max(0, Number(minutes) || 0)
  if (!n) return '0 分钟'
  const h = Math.floor(n / 60)
  const m = n % 60
  if (h === 0) return `${m} 分钟`
  return m ? `${h} 小时 ${m} 分钟` : `${h} 小时`
}

function cardClass(row) {
  if (row.vacBanned) return 'danger'
  if (!row.isPublic || row.status !== 'ok') return 'warn'
  return ''
}
</script>

<template>
  <div class="panel">
    <div class="toolbar">
      <p class="hint">汇总本地已保存账号。点击卡片将切换该账号并打开用户资料；合计可跳转拥有游戏 / 游戏统计。数据仅本机请求，不会上传。</p>
      <button type="button" class="btn" :disabled="loading || !accounts.length" @click="emit('refresh')">
        {{ loading ? '刷新中…' : '刷新总览' }}
      </button>
      <button v-if="loading" type="button" class="btn" @click="emit('cancel')">取消</button>
    </div>

    <div v-if="loading && !result" class="loading-wrap">
      <div v-for="i in 4" :key="i" class="skeleton-row skeleton" />
    </div>
    <EmptyState v-else-if="!accounts.length" title="暂无账号" description="请先在账号管理中添加账号" />
    <EmptyState v-else-if="error && !result" title="总览加载失败" :description="error" />

    <template v-else-if="result">
      <div class="totals">
        <div class="tile"><div class="num">{{ totals.accounts }}</div><div class="lab">账号数</div></div>
        <div class="tile clickable" role="button" title="打开拥有游戏" @click="emit('navigate', 'owned')">
          <div class="num">{{ totals.games }}</div><div class="lab">游戏数合计</div>
        </div>
        <div class="tile clickable" role="button" title="打开游戏统计" @click="emit('navigate', 'gamestats')">
          <div class="num">{{ formatPlaytime(totals.playtime) }}</div><div class="lab">总游玩时长</div>
        </div>
      </div>
      <div class="grid">
        <div
          v-for="row in cards"
          :key="row.accountId"
          role="button"
          tabindex="0"
          class="card"
          :class="cardClass(row)"
          @click="emit('open-profile', row.accountId)"
          @keydown.enter.prevent="emit('open-profile', row.accountId)"
          @keydown.space.prevent="emit('open-profile', row.accountId)"
        >
          <div class="name">{{ row.personaName || row.label || '未命名' }}</div>
          <div class="sub">{{ row.label }}</div>
          <div class="meta">
            <span>Lv.{{ row.status === 'ok' ? row.playerLevel : '—' }}</span>
            <span
              v-if="row.status === 'ok'"
              class="jump"
              title="打开拥有游戏"
              @click.stop="emit('navigate', 'owned', row.accountId)"
            >{{ row.gameCount }} 款</span>
            <span v-else>—</span>
            <span
              v-if="row.status === 'ok'"
              class="jump"
              title="打开游戏统计"
              @click.stop="emit('navigate', 'gamestats', row.accountId)"
            >{{ formatPlaytime(row.totalPlaytime) }}</span>
            <span v-else>—</span>
          </div>
          <div class="tags">
            <span class="tag" :class="row.vacBanned ? 'bad' : 'ok'">{{ row.vacBanned ? 'VAC 封禁' : '无 VAC' }}</span>
            <span v-if="!row.isPublic || row.status !== 'ok'" class="tag warn">{{ row.message || '资料异常' }}</span>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.panel {
  display: flex;
  flex-direction: column;
  min-width: 0;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  overflow: visible;
}
.toolbar { display: flex; gap: 12px; align-items: flex-start; padding: 12px 16px; border-bottom: 1px solid var(--border); }
.hint { flex: 1; font-size: 12px; color: var(--muted); line-height: 1.5; margin: 0; }
.btn { padding: 7px 14px; border-radius: 8px; border: 1px solid var(--border); font-size: 12px; }
.btn:disabled { opacity: 0.5; }
.totals { display: flex; gap: 10px; padding: 12px 16px; flex-wrap: wrap; }
.tile { padding: 10px 14px; border: 1px solid var(--border); border-radius: 8px; background: var(--surface-2); min-width: 120px; }
.tile.clickable { cursor: pointer; }
.tile.clickable:hover { border-color: var(--accent); }
.num { font-size: 18px; font-weight: 700; }
.lab { font-size: 11px; color: var(--muted); margin-top: 2px; }
.grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(240px, 1fr)); gap: 12px; padding: 12px 16px 20px; }
.card {
  text-align: left;
  padding: 14px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-2);
  color: inherit;
  cursor: pointer;
}
.card:hover { border-color: var(--accent); }
.card.danger { border-color: var(--danger); background: var(--danger-soft); }
.card.warn { border-color: var(--warn); background: var(--warn-soft); }
.name { font-weight: 700; font-size: 15px; }
.sub { font-size: 12px; color: var(--muted); margin: 2px 0 8px; }
.meta { display: flex; gap: 10px; font-size: 12px; flex-wrap: wrap; }
.jump { color: var(--accent); cursor: pointer; }
.jump:hover { text-decoration: underline; }
.tags { margin-top: 8px; display: flex; gap: 6px; flex-wrap: wrap; }
.tag { font-size: 11px; padding: 2px 8px; border-radius: 999px; background: var(--surface); }
.tag.ok { background: var(--success-soft); color: var(--success); }
.tag.bad { background: var(--danger-soft); color: var(--danger); }
.tag.warn { background: var(--warn-soft); color: var(--warn); }
.loading-wrap { padding: 16px; display: flex; flex-direction: column; gap: 10px; }
.skeleton-row { height: 72px; }
</style>
