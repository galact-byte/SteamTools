<script setup>
import { computed } from 'vue'
import EmptyState from './EmptyState.vue'
import AppIdLink from './AppIdLink.vue'
import { realAppName, unnamedAppLabel } from '../utils/storePrices.js'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
  steamName: { type: String, default: '' },
})

const BAN_FAIL_HINT = 'VAC信息查询失败，请检查网络或稍后重试'

const ban = computed(() => props.result?.ban)
const personaName = computed(() => ban.value?.personaName || props.steamName || '')
const hasVac = computed(() => !!ban.value?.vacBanned || (ban.value?.numberOfVacBans || 0) > 0)
const hasGameBan = computed(() => (ban.value?.numberOfGameBans || 0) > 0 || (ban.value?.gameBans || []).length > 0)
const hasCommunity = computed(() => !!ban.value?.communityBanned)
const hasRisk = computed(() => hasVac.value || hasGameBan.value || hasCommunity.value)
const gameBans = computed(() => ban.value?.gameBans || [])
const errorText = computed(() => {
  if (!props.error) return ''
  if (/HTTP\s*[1-5]\d{2}|请求失败|网络|timeout|VAC信息查询失败/i.test(props.error)) return BAN_FAIL_HINT
  return props.error
})
const daysText = computed(() => {
  if (!hasRisk.value) return '—'
  const n = ban.value?.daysSinceLastBan
  if (n == null || n < 0) return '—'
  return `${n} 天`
})
</script>

<template>
  <div class="panel">
    <div v-if="loading && !result" class="loading-wrap">
      <div class="skeleton-block skeleton" />
    </div>
    <EmptyState
      v-else-if="errorText && !result"
      title="查询失败"
      :description="errorText"
    />
    <EmptyState
      v-else-if="!ban?.steamId && !result?.warning"
      title="尚未查询"
      description="选择账号后点击「查询」检查 VAC / 游戏封禁记录"
    />
    <template v-else>
      <div v-if="result.warning" class="info-banner">{{ result.warning }}</div>
      <div v-if="ban?.steamId" class="ban-card" :class="{ danger: hasRisk }">
        <div class="head">
          <div>
            <h3>{{ personaName || '未知昵称' }}</h3>
            <p class="sid mono">SteamID {{ ban.steamId }}</p>
          </div>
          <span class="chip status-tag lg" :class="hasRisk ? 'bad' : 'ok'">
            {{ hasRisk ? '存在封禁' : '无封禁' }}
          </span>
        </div>

        <div class="tag-row">
          <span class="chip status-tag" :class="hasVac ? 'bad' : 'ok'">{{ hasVac ? '有 VAC 封禁' : '无 VAC 封禁' }}</span>
          <span class="chip status-tag" :class="hasGameBan ? 'bad' : 'ok'">{{ hasGameBan ? '有游戏封禁' : '无游戏封禁' }}</span>
          <span v-if="hasCommunity" class="chip status-tag bad">社区封禁</span>
        </div>

        <div class="info-grid">
          <div class="info-tile">
            <span class="tile-label">昵称</span>
            <span class="tile-value">{{ personaName || '—' }}</span>
          </div>
          <div class="info-tile">
            <span class="tile-label">SteamID64</span>
            <span class="tile-value mono">{{ ban.steamId }}</span>
          </div>
          <div class="info-tile">
            <span class="tile-label">VAC 封禁次数</span>
            <span class="tile-value" :class="{ alert: hasVac }">{{ ban.numberOfVacBans || 0 }}</span>
          </div>
          <div class="info-tile">
            <span class="tile-label">距最近一次封禁</span>
            <span class="tile-value">{{ daysText }}</span>
          </div>
          <div class="info-tile">
            <span class="tile-label">游戏封禁数量</span>
            <span class="tile-value" :class="{ alert: hasGameBan }">{{ ban.numberOfGameBans || 0 }}</span>
          </div>
          <div class="info-tile">
            <span class="tile-label">经济封禁</span>
            <span class="tile-value">{{ ban.economyBan || '无' }}</span>
          </div>
        </div>

        <div v-if="gameBans.length" class="games">
          <h4>受封禁的游戏</h4>
          <ul>
            <li v-for="g in gameBans" :key="g.appId">
              <strong>
                <AppIdLink plain :id="g.appId">{{ realAppName(g.name) || unnamedAppLabel(g.appId) }}</AppIdLink>
              </strong>
              <span class="meta"><template v-if="g.banType">{{ g.banType }}</template><template v-if="g.banStart"> · {{ g.banStart }}</template></span>
            </li>
          </ul>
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
  padding: 16px;
}

.ban-card {
  padding: 20px;
  border-radius: var(--radius);
  border: 1px solid var(--border);
  background: var(--success-soft);
}

.ban-card.danger {
  background: var(--danger-soft);
  border-color: var(--danger-border);
}

.head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}

.head h3 { margin: 0 0 4px; font-size: 20px; }
.sid { margin: 0; font-size: 12px; color: var(--muted); }

.tag-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 16px;
}

.status-tag {
  font-size: var(--fs-sm);
  font-weight: 600;
  padding: 3px var(--sp-3);
}

.status-tag.lg { font-size: var(--fs-md); padding: 5px var(--sp-3); }
.status-tag.ok { background: var(--success-soft); color: var(--success); border-color: var(--success); }
.status-tag.bad { background: var(--surface); color: var(--danger); border-color: var(--danger); }

.ban-card.danger .status-tag.bad {
  background: var(--danger);
  color: #fff;
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 10px;
}

.info-tile {
  padding: 12px 14px;
  border-radius: 8px;
  background: var(--surface);
  border: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.tile-label { font-size: 11px; color: var(--muted); }
.tile-value { font-size: 14px; font-weight: 600; }
.tile-value.alert { color: var(--danger); }
.mono { font-family: var(--mono); font-size: 12px; font-weight: 500; }

.games { margin-top: 16px; }
.games h4 { font-size: 13px; color: var(--muted); margin-bottom: 8px; }
.games ul { list-style: none; display: grid; gap: 8px; }
.games li {
  padding: 10px 12px;
  border-radius: 8px;
  background: var(--surface);
  border: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.games .meta { font-size: 12px; color: var(--muted); }

.skeleton-block { height: 220px; border-radius: var(--radius); }
.info-banner { margin-bottom: 12px; }
</style>
