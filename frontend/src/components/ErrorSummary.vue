<script setup>
import { formatAccountCaption, shortAccountLabel } from '../utils/accountCaption.js'

defineProps({
  items: { type: Array, default: () => [] },
  accounts: { type: Array, default: () => [] },
})
</script>

<template>
  <div v-if="items.length" class="fail-panel">
    <div class="fail-head">失败 / 已跳过（{{ items.length }}）</div>
    <ul>
      <li v-for="(item, i) in items" :key="(item.id || item.steamId) + i">
        <span class="acct" :title="formatAccountCaption(item.id || item.steamId, accounts)">{{ shortAccountLabel(item.id || item.steamId, accounts) }}</span>
        <span class="kind" :class="item.kind">{{ item.kind === 'excluded' ? '已跳过' : item.kind === 'invalid' ? 'ID 无效' : '失败' }}</span>
        <span class="reason">{{ item.reason }}</span>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.fail-panel {
  margin: 0 16px 12px;
  padding: 10px 14px;
  border: 1px solid var(--danger-border);
  background: var(--danger-soft);
  border-radius: 8px;
  font-size: 12px;
}

.fail-head {
  font-weight: 600;
  color: var(--danger);
  margin-bottom: 8px;
}

ul { list-style: none; display: flex; flex-direction: column; gap: 6px; }

li {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

code { font-family: var(--mono); font-size: 11px; }
.acct {
  font-weight: 600;
  max-width: 280px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.kind {
  font-size: 10px;
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--surface);
  color: var(--danger);
}

.kind.excluded { color: #856404; }

.reason { color: var(--text); }
</style>
