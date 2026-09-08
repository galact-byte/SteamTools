<script setup>
import { computed } from 'vue'
import { isPrivateError } from '../utils/errorMapper.js'
import EmptyState from './EmptyState.vue'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
})

const onlineClass = computed(() => {
  const s = props.result?.profile?.onlineState || ''
  if (s === '在线' || s === '想交易' || s === '想玩游戏') return 'online'
  if (s === '忙碌' || s === '离开' || s === '打盹') return 'away'
  return 'offline'
})
</script>

<template>
  <div class="panel">
    <div v-if="loading && !result" class="loading-wrap">
      <div class="skeleton avatar-skeleton skeleton" />
      <div v-for="i in 4" :key="i" class="skeleton-row skeleton" />
    </div>
    <EmptyState
      v-else-if="error && !result"
      title="查询失败"
      :description="error"
      :private="isPrivateError(error)"
      hint="请在 Steam 隐私设置中将「我的个人资料」设为公开"
    />
    <EmptyState
      v-else-if="!result?.profile?.steamId && !result?.warning"
      title="尚未查询"
      description="选择账号后点击「查询」获取用户资料"
    />
    <template v-else>
      <div v-if="loading" class="refresh-hint">正在刷新实时数据…</div>
      <div v-if="result.warning" class="info-banner">{{ result.warning }}</div>
      <div v-if="result.profile?.steamId" class="profile-card">
        <img
          v-if="result.profile.avatarFull"
          class="avatar"
          :src="result.profile.avatarFull"
          alt=""
        />
        <div class="profile-info">
          <div class="name-row">
            <h2>{{ result.profile.personaName || '未知' }}</h2>
            <span class="state-tag" :class="onlineClass">{{ result.profile.onlineState || '未知' }}</span>
            <span class="state-tag" :class="result.profile.isPublic ? 'ok' : 'private'">
              {{ result.profile.isPublic ? '资料公开' : '资料未公开' }}
            </span>
          </div>
          <div class="info-grid">
            <div class="info-tile">
              <span class="tile-label">创建时间</span>
              <span class="tile-value">{{ result.profile.timeCreated || '-' }}</span>
            </div>
            <div class="info-tile">
              <span class="tile-label">SteamID64</span>
              <span class="tile-value mono">{{ result.profile.steamId }}</span>
            </div>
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
  padding: 16px;
}

.profile-card {
  display: flex;
  gap: 20px;
  align-items: flex-start;
  padding: 20px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface-2);
}

.avatar {
  width: 96px;
  height: 96px;
  border-radius: 12px;
  object-fit: cover;
  flex-shrink: 0;
}

.profile-info { flex: 1; min-width: 0; }

.name-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 16px;
}

.profile-info h2 { font-size: 22px; margin: 0; }

.state-tag {
  font-size: 11px;
  padding: 3px 8px;
  border-radius: 999px;
  background: var(--surface);
  color: var(--muted);
}

.state-tag.online { background: var(--success-soft); color: var(--success); }
.state-tag.away { background: var(--warn-soft); color: var(--warn); }
.state-tag.offline { background: var(--surface); color: var(--muted); }
.state-tag.ok { background: var(--success-soft); color: var(--success); }
.state-tag.private { background: var(--danger-soft); color: var(--danger); }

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
.mono { font-family: var(--mono); font-size: 12px; font-weight: 500; }

.loading-wrap { display: flex; flex-direction: column; gap: 10px; }
.avatar-skeleton { width: 96px; height: 96px; border-radius: 12px; }
.skeleton-row { height: 24px; max-width: 400px; }
.cache-banner, .refresh-hint, .info-banner { margin-bottom: 12px; font-size: 12px; }
.cache-banner { color: var(--warn); }
.refresh-hint { color: var(--accent); }
</style>
