<script setup>
import { ref, computed, watch } from 'vue'
import { ClipboardSetText } from '../../wailsjs/runtime/runtime'
import AccountMultiSelect from './AccountMultiSelect.vue'
import AccountSelect from './AccountSelect.vue'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  activeId: { type: String, default: '' },
  busy: { type: Boolean, default: false },
  showQuery: { type: Boolean, default: true },
  multiMode: { type: Boolean, default: false },
  selectedCompareIds: { type: Array, default: () => [] },
  minSelect: { type: Number, default: 2 },
  needAccountBadge: { type: Boolean, default: false },
})

const emit = defineEmits(['change', 'query', 'manage', 'compare-select', 'toast'])

const multiOpen = ref(false)
const localCompareIds = ref([...props.selectedCompareIds])

watch(() => props.selectedCompareIds, (v) => {
  localCompareIds.value = [...v]
}, { deep: true })

const activeAccount = computed(() =>
  props.accounts.find(a => a.id === props.activeId) || props.accounts[0] || null
)

function onChange(id) {
  emit('change', id)
}

function openMultiSelect() {
  localCompareIds.value = [...props.selectedCompareIds]
  multiOpen.value = true
}

function onMultiConfirm(selectedAccounts) {
  emit('compare-select', selectedAccounts.map(a => a.id))
}

async function copySteamId() {
  const id = activeAccount.value?.steamId
  if (!id) return
  try {
    await ClipboardSetText(id)
    emit('toast', '已复制 SteamID')
  } catch {
    emit('toast', '复制失败')
  }
}
</script>

<template>
  <div class="account-bar">
    <template v-if="multiMode">
      <div class="field multi-field">
        <label>比对账号</label>
        <div class="multi-row">
          <AccountMultiSelect
            v-model="localCompareIds"
            v-model:open="multiOpen"
            :accounts="accounts"
            :min-select="minSelect"
            :show-chips="false"
            title="选择账号"
            @confirm="onMultiConfirm"
          />
          <button type="button" class="btn" @click="openMultiSelect">
            {{ selectedCompareIds.length ? `已选 ${selectedCompareIds.length} 个` : '选择账号' }}
          </button>
        </div>
      </div>
    </template>

    <template v-else>
      <div class="field">
        <label for="account-select">当前账号</label>
        <div class="select-row">
          <span v-if="needAccountBadge" class="attr-badge">需选择账号</span>
          <AccountSelect
            :accounts="accounts"
            :model-value="activeId"
            :disabled="!accounts.length"
            @change="onChange"
          />
        </div>
      </div>

      <button
        type="button"
        class="icon-btn"
        title="复制 SteamID"
        :disabled="!activeAccount?.steamId"
        @click="copySteamId"
      >
        ⧉
      </button>
    </template>

    <div class="actions">
      <button type="button" class="btn" @click="emit('manage')">管理账号</button>
      <button
        v-if="showQuery"
        type="button"
        class="btn primary"
        :disabled="busy || !activeAccount?.hasWebKey"
        @click="emit('query')"
      >
        {{ busy ? '查询中…' : '查询' }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.account-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 10px;
  margin: 0 28px 16px;
  padding: 12px 18px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  box-shadow: var(--shadow);
  flex-shrink: 0;
  min-width: 0;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 320px;
  flex: 1;
}

.select-row {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.select-row :deep(.account-select) {
  flex: 1;
  min-width: 0;
}

.attr-badge {
  font-size: 11px;
  font-weight: 600;
  padding: 4px 8px;
  border-radius: 4px;
  background: var(--surface-2);
  color: var(--muted);
  white-space: nowrap;
}

.multi-field { flex: 1; min-width: 280px; }

.multi-row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

label {
  font-size: 12px;
  font-weight: 600;
  color: var(--muted);
}

.icon-btn {
  width: 48px;
  height: 48px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface);
  font-size: 16px;
  line-height: 1;
}

.icon-btn:hover:not(:disabled) { background: var(--surface-2); }
.icon-btn:disabled { opacity: 0.45; cursor: not-allowed; }

.cache-tag {
  font-size: 12px;
  color: var(--warn);
  padding: 4px 8px 6px;
  font-weight: 600;
}

.actions {
  display: flex;
  gap: 8px;
  margin-left: auto;
}

.btn {
  padding: 9px 16px;
  border-radius: 8px;
  background: var(--surface);
  border: 1px solid var(--border);
  color: var(--text);
  font-size: 13px;
  font-weight: 550;
}

.btn:hover:not(:disabled) { background: var(--surface-2); }

.btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.btn.primary {
  background: var(--accent);
  border-color: var(--accent);
  color: #fff;
}

.btn.primary:hover:not(:disabled) { background: var(--accent-hover); }
</style>
