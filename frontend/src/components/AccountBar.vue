<script setup>
import { computed } from 'vue'
import { ClipboardSetText } from '../../wailsjs/runtime/runtime'
import AccountSelect from './AccountSelect.vue'
import Icon from './Icon.vue'

const props = defineProps({ accounts: Array, activeId: String })
const emit = defineEmits(['change', 'manage', 'toast'])
const account = computed(() => props.accounts.find(a => a.id === props.activeId))
async function copySteamId() {
  if (!account.value) return
  try {
    await ClipboardSetText(account.value.steamId)
    emit('toast', '已复制 SteamID')
  } catch {
    emit('toast', '复制失败')
  }
}
</script>

<template>
  <div v-if="account" class="player-card">
    <AccountSelect :accounts="accounts" :model-value="activeId" @change="emit('change', $event)" />
    <button type="button" title="复制 SteamID" aria-label="复制 SteamID" @click="copySteamId"><Icon name="clipboard" /></button>
  </div>
  <button v-else class="btn" @click="emit('manage')">添加账号</button>
</template>

<style scoped>
.player-card { display: flex; align-items: center; border-radius: 6px; background: color-mix(in srgb,var(--pine) 12%,transparent); padding: 6px 8px; }
.player-card .account-select { flex: 1; min-width: 0; }
.player-card :deep(.as-trigger) { background: transparent; border: none; height: auto; padding: 6px; }
.player-card :deep(.as-title) { font: 700 calc(var(--letters) * 1.15) var(--title); }
.player-card :deep(.as-sub) { font-size: clamp(13px, calc(var(--unit) * 1.2), 15px); }
.player-card :deep(.as-avatar) { width: 44px; height: 44px; border-radius: 4px; }
.player-card > button { width: 44px; height: 44px; border: 0; background: none; color: var(--ink); }
.player-card > button:hover { color: var(--page-accent); }
</style>
