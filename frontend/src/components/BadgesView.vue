<script setup>
import { computed } from 'vue'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import { isPrivateError } from '../utils/errorMapper.js'
import {
  ownedBadgeNames,
  isGameBadge,
  badgeHref,
  badgeIcon,
  badgeDisplayName,
  badgeTags,
  levelProgress,
  formatXP,
} from '../utils/badgeMeta.js'
import EmptyState from './EmptyState.vue'
import DataTable from './DataTable.vue'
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
const hasAppIdInfo = computed(() => badges.value.some(b => Number(b.appId) > 0))
const gameBadgeCount = computed(() => {
  if (!hasAppIdInfo.value) return null
  return badges.value.filter(isGameBadge).length
})
const progress = computed(() => levelProgress(props.result))

const tableRows = computed(() => {
  const list = badges.value.map((b, i) => {
    const name = badgeDisplayName(b, owned.value.names)
    return {
      ...b,
      _key: `${b.appId || 0}-${b.badgeId}-${b.level}-${i}`,
      name,
      icon: badgeIcon(b, owned.value.icons),
      href: badgeHref(b, props.steamId),
      tags: badgeTags(b),
      subtitle: isGameBadge(b)
        ? `AppID ${b.appId}`
        : (b.badgeId ? `徽章 ID ${b.badgeId}` : ''),
    }
  })
  return list
})

const columns = [
  { key: 'name', label: '徽章', sortable: false },
  { key: 'level', label: '等级', width: '88px' },
  { key: 'xp', label: 'XP', width: '108px', accessor: r => Number(r.xp) || 0 },
  { key: 'completionTime', label: '获得时间', width: '140px' },
]

function openBadge(row) {
  if (!row?.href) return
  BrowserOpenURL(row.href)
}

function onImgError(e) {
  e.target.classList.add('is-hidden')
  const ph = e.target.nextElementSibling
  if (ph) ph.classList.add('shown')
}

function formatXPCell(n) {
  return formatXP(n)
}
</script>

<template>
  <div class="panel">
    <div v-if="loading && !result" class="loading-wrap">
      <div class="cards four">
        <div v-for="i in 4" :key="'c'+i" class="tile skeleton-tile skeleton" />
      </div>
      <div class="level-card skeleton-level skeleton" />
      <div v-for="i in 6" :key="'r'+i" class="skeleton-row skeleton" />
    </div>
    <EmptyState
      v-else-if="error && !result"
      title="查询失败"
      :description="error"
      :private="isPrivateError(error)"
    />
    <EmptyState
      v-else-if="!result"
      title="尚未查询"
      description="点击「查询」获取 Steam 等级与徽章"
    />
    <template v-else>
      <div v-if="result.warning" class="info-banner">{{ result.warning }}</div>
      <div v-if="loading" class="refresh-hint">正在刷新最新数据…</div>

      <section class="block">
        <div class="cards four">
          <div class="tile">
            <div class="lab">Steam等级</div>
            <div class="num">{{ progress.level }}</div>
            <div class="hint">账号当前Steam等级</div>
          </div>
          <div class="tile">
            <div class="lab">徽章总数</div>
            <div class="num">{{ result.count ?? badges.length }}</div>
            <div class="hint">已解锁徽章总个数</div>
          </div>
          <div class="tile">
            <div class="lab">总XP值</div>
            <div class="num">{{ formatXP(progress.totalXP) }}</div>
            <div class="hint">全部徽章累计经验值</div>
          </div>
          <div class="tile">
            <div class="lab">游戏徽章数</div>
            <div class="num">{{ gameBadgeCount == null ? '—' : gameBadgeCount }}</div>
            <div class="hint">{{ gameBadgeCount == null ? '刷新后可区分游戏 / 活动徽章' : '排除事件、社区等特殊徽章' }}</div>
          </div>
        </div>
      </section>

      <section class="block">
        <div class="level-card">
          <div class="lv">Lv. {{ progress.level }}</div>
          <div class="lv-main">
            <div class="bar-track" :title="progress.pct + '%'">
              <div class="bar-fill" :style="{ width: progress.pct + '%' }" />
            </div>
            <p class="lv-meta">
              当前总XP：{{ formatXP(progress.totalXP) }}
              <span class="sep">/</span>
              下一等级所需：{{ formatXP(progress.nextNeed) }}
              <span class="remain">（还差 {{ formatXP(progress.remain) }} XP 升级）</span>
            </p>
          </div>
        </div>
      </section>

      <section class="block table-block">
        <EmptyState v-if="!badges.length" title="暂无徽章数据" />
        <DataTable
          v-else
          class="badge-table"
          :columns="columns"
          :rows="tableRows"
          export-name="steam-badges"
          empty-title="无匹配徽章"
          initial-sort-key="completionTime"
          initial-sort-dir="desc"
          @toast="emit('toast', $event)"
        >
          <template #cell-name="{ row }">
            <div class="badge-cell">
              <img
                v-if="row.icon"
                class="badge-icon"
                :src="row.icon"
                alt=""
                loading="lazy"
                @error="onImgError"
              />
              <span class="badge-ph" :class="{ shown: !row.icon, foil: Number(row.borderColor) === 1 }"><Icon name="award" :size="22" :stroke="1.6" /></span>
              <div class="badge-text">
                <button type="button" class="badge-name" :title="'打开 ' + row.name" @click="openBadge(row)">
                  {{ row.name }}
                </button>
                <div class="badge-sub">
                  <span v-if="row.subtitle" class="muted">{{ row.subtitle }}</span>
                  <span v-for="t in row.tags" :key="t.id" class="mark" :class="t.id">{{ t.label }}</span>
                </div>
              </div>
            </div>
          </template>
          <template #cell-xp="{ value }">{{ formatXPCell(value) }}</template>
          <template #cell-completionTime="{ value }">{{ value || '—' }}</template>
        </DataTable>
      </section>
    </template>
  </div>
</template>

<style scoped>
.panel {
  display: flex;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  overflow: hidden;
}

.block {
  padding: 16px 16px 0;
  flex-shrink: 0;
}

.table-block {
  flex: 1;
  min-height: 0;
  padding: 16px;
  display: flex;
  flex-direction: column;
}

.cards {
  display: grid;
  gap: 10px;
}

.cards.four {
  grid-template-columns: repeat(4, minmax(0, 1fr));
}

@media (max-width: 1100px) {
  .cards.four { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}

.tile {
  padding: 14px 16px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface-2);
  min-width: 0;
}

.lab {
  font-size: 12px;
  font-weight: 600;
  color: var(--muted);
}

.num {
  font-size: 28px;
  font-weight: 700;
  line-height: 1.25;
  margin-top: 6px;
  letter-spacing: -0.02em;
  word-break: break-word;
}

.hint {
  font-size: 12px;
  color: var(--muted);
  margin-top: 4px;
}

.level-card {
  display: flex;
  align-items: center;
  gap: 20px;
  padding: 18px 20px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface-2);
}

.lv {
  flex-shrink: 0;
  font-size: 32px;
  font-weight: 800;
  color: var(--accent);
  letter-spacing: -0.03em;
  line-height: 1;
  min-width: 88px;
}

.lv-main { flex: 1; min-width: 0; }

.bar-track {
  height: 10px;
  background: rgba(26, 159, 255, 0.16);
  border-radius: 999px;
  overflow: hidden;
}

.bar-fill {
  height: 100%;
  background: var(--accent);
  border-radius: 999px;
  transition: width 0.25s ease;
}

:global([data-theme="dark"]) .bar-fill {
  background: #4cbcff;
}

:global([data-theme="dark"]) .bar-track {
  background: rgba(76, 188, 255, 0.18);
}

.lv-meta {
  margin: 8px 0 0;
  font-size: 12px;
  color: var(--muted);
  line-height: 1.5;
}

.sep { margin: 0 6px; opacity: 0.5; }
.remain { color: var(--text); }

.badge-table :deep(.data-table th),
.badge-table :deep(.data-table td) {
  padding: 12px 14px;
  vertical-align: middle;
}

.badge-table :deep(.data-table.zebra tbody tr:nth-child(even)) {
  background: rgba(238, 242, 246, 0.55);
}

:global([data-theme="dark"]) .badge-table :deep(.data-table.zebra tbody tr:nth-child(even)) {
  background: rgba(36, 48, 68, 0.45);
}

.badge-cell {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.badge-icon {
  width: 40px;
  height: 40px;
  border-radius: 8px;
  object-fit: cover;
  background: var(--surface);
  border: 1px solid var(--border);
  flex-shrink: 0;
}

.badge-icon.is-hidden { display: none; }

.badge-ph {
  display: none;
  width: 40px;
  height: 40px;
  border-radius: 8px;
  align-items: center;
  justify-content: center;
  background: var(--accent-soft);
  border: 1px solid var(--border);
  flex-shrink: 0;
  color: var(--accent);
}

.badge-ph.shown { display: flex; }

.badge-ph.foil {
  background: var(--warn-soft);
  color: var(--warn);
}

.badge-text { min-width: 0; }

.badge-name {
  display: inline;
  padding: 0;
  border: 0;
  background: none;
  color: var(--accent);
  font-size: 13px;
  font-weight: 600;
  text-align: left;
  cursor: pointer;
  max-width: 100%;
}

.badge-name:hover { text-decoration: underline; }

.badge-sub {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  margin-top: 3px;
}

.muted { color: var(--muted); font-size: 11px; }

.mark {
  font-size: 10px;
  padding: 1px 6px;
  border-radius: 999px;
  background: var(--accent-soft);
  color: var(--accent);
  font-weight: 600;
}

.mark.foil { background: var(--warn-soft); color: var(--warn); }
.mark.max, .mark.leader { background: var(--success-soft); color: var(--success); }
.mark.rare, .mark.veteran { background: var(--warn-soft); color: var(--warn); }

.loading-wrap {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.skeleton-tile { height: 92px; }
.skeleton-level { height: 88px; border-radius: var(--radius); }
.skeleton-row { height: 44px; }
.refresh-hint {
  padding: 0 16px;
  font-size: 12px;
  color: var(--accent);
}
.info-banner { margin: 12px 16px 0; }
</style>
