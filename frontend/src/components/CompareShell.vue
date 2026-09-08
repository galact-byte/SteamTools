<script setup>
import { ref, computed, watch } from 'vue'
import { ClipboardSetText } from '../../wailsjs/runtime/runtime'
import AccountMultiSelect from './AccountMultiSelect.vue'
import SteamIdTagList from './SteamIdTagList.vue'
import ProgressBar from './ProgressBar.vue'
import EmptyState from './EmptyState.vue'
import ErrorSummary from './ErrorSummary.vue'
import { parseSteamIdTokens, tokensToText } from '../utils/steamIdList.js'
import { useBatchProgress } from '../composables/useBatchProgress.js'
import { useQueryHotkey } from '../composables/useAppConfirm.js'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  prefillIds: { type: String, default: '' },
  config: { type: Object, required: true },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
  hasResult: { type: Boolean, default: false },
  failures: { type: Array, default: () => [] },
})

const emit = defineEmits(['submit', 'toast', 'cancel'])

const rawText = ref('')
const appId = ref('')
const checkboxOn = ref(false)
const multiOpen = ref(false)
const selectedIds = ref([])
const batchProgress = useBatchProgress()
const queryTick = useQueryHotkey()

const tokens = computed(() => parseSteamIdTokens(rawText.value, props.accounts))
const validIds = computed(() => tokens.value.filter(t => t.valid).map(t => t.steamId))
const invalidTokens = computed(() => tokens.value.filter(t => !t.valid))

const canSubmit = computed(() => {
  if (props.loading) return false
  if (validIds.value.length < props.config.minAccount) return false
  if (props.config.showAppIdInput && !(parseInt(appId.value, 10) > 0)) return false
  return true
})

const progressText = computed(() => {
  const p = batchProgress.value
  if (p?.total) return `正在查询 ${p.current}/${p.total} 账号`
  return p?.message || '正在请求 Steam…'
})

watch(() => props.prefillIds, (v) => {
  if (v?.trim()) rawText.value = v.trim()
}, { immediate: true })

watch(queryTick, () => { submit() })

function setFromAccountList(list) {
  const ids = list.map(a => a.steamId).filter(Boolean)
  const existing = new Set(tokens.value.map(t => t.steamId))
  const merged = [...tokens.value.map(t => t.steamId)]
  for (const id of ids) {
    if (!existing.has(id)) merged.push(id)
  }
  rawText.value = merged.join('\n')
}

function onMultiConfirm(selectedAccounts) {
  selectedIds.value = selectedAccounts.map(a => a.id)
  setFromAccountList(selectedAccounts)
}

function removeToken(steamId) {
  rawText.value = tokensToText(tokens.value.filter(t => t.steamId !== steamId))
}

function clearAll() {
  rawText.value = ''
  appId.value = ''
}

async function copyIds() {
  const text = validIds.value.join('\n')
  if (!text) {
    emit('toast', '没有可复制的有效 SteamID')
    return
  }
  try {
    await ClipboardSetText(text)
    emit('toast', `已复制 ${validIds.value.length} 个 SteamID`)
  } catch {
    emit('toast', '复制失败')
  }
}

function submit() {
  if (!canSubmit.value) return
  emit('submit', {
    steamIds: validIds.value.join('\n'),
    includeZero: checkboxOn.value,
    appId: parseInt(appId.value, 10) || 0,
  })
}
</script>

<template>
  <div class="panel">
    <div v-if="config.isReverseApi && config.riskTip" class="warn-banner sticky-warn">
      ⚠️ {{ config.riskTip }}
    </div>

    <div class="picker">
      <div class="picker-head">
        <label>SteamID64 列表（至少 {{ config.minAccount }} 个，逗号或换行分隔）</label>
        <button type="button" class="btn" :disabled="!accounts.length" @click="multiOpen = true">
          选择已保存账号
        </button>
      </div>

      <AccountMultiSelect
        v-model="selectedIds"
        v-model:open="multiOpen"
        :accounts="accounts"
        :min-select="config.minAccount"
        :show-chips="false"
        title="选择比对账号"
        @confirm="onMultiConfirm"
      />

      <SteamIdTagList :tokens="tokens" @remove="removeToken" />

      <textarea
        v-model="rawText"
        rows="3"
        placeholder="76561198000000000&#10;76561198111111111"
      />

      <div class="quick-row">
        <span v-if="invalidTokens.length" class="invalid-hint">{{ invalidTokens.length }} 个无效 ID 已标红，不会参与提交</span>
        <span v-else class="valid-hint">已解析 {{ validIds.length }} 个有效 ID</span>
        <button type="button" class="link" :disabled="!tokens.length" @click="clearAll">清空全部</button>
        <button type="button" class="link" :disabled="!validIds.length" @click="copyIds">复制 ID 列表</button>
      </div>

      <div v-if="config.showAppIdInput" class="app-row">
        <label>游戏 AppID</label>
        <input v-model="appId" type="number" min="1" placeholder="例如 570" />
      </div>

      <div class="action-row">
        <label v-if="config.showCheckbox" class="check">
          <input v-model="checkboxOn" type="checkbox" />
          {{ config.checkboxText }}
        </label>
        <button v-if="loading" type="button" class="btn" @click="emit('cancel')">取消</button>
        <button type="button" class="btn primary" :disabled="!canSubmit" @click="submit">
          {{ loading ? '处理中…' : config.actionBtnText }}
        </button>
      </div>

      <p v-if="config.riskTip && !config.isReverseApi" class="hint">{{ config.riskTip }}</p>
      <p v-if="config.hint" class="hint">{{ config.hint }}</p>
    </div>

    <div v-if="loading" class="loading-wrap">
      <ProgressBar
        :indeterminate="!batchProgress?.total"
        :current="batchProgress?.current || 0"
        :total="batchProgress?.total || 0"
        :message="progressText"
      />
      <div v-for="i in 5" :key="i" class="skeleton-row skeleton" />
    </div>

    <EmptyState v-else-if="error && !hasResult" title="请求失败" :description="error" />

    <template v-else-if="hasResult">
      <ErrorSummary :items="failures" :accounts="accounts" />
      <div class="result-slot">
        <slot />
      </div>
    </template>

    <EmptyState
      v-else
      :title="config.emptyTitle"
      :description="config.emptyDescription"
    />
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

.sticky-warn {
  margin: 0;
  border-radius: 0;
  border-left: none;
  border-right: none;
  border-top: none;
}

.picker {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
}

.picker-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.picker-head label,
.app-row label {
  font-size: 12px;
  font-weight: 600;
  color: var(--muted);
}

textarea {
  width: 100%;
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  font-family: var(--mono);
  font-size: 12px;
  resize: vertical;
  min-height: 72px;
}

.app-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.app-row input {
  width: 160px;
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 8px;
  font-family: var(--mono);
}

.quick-row,
.action-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.action-row { justify-content: space-between; }

.quick-row { justify-content: flex-end; }

.invalid-hint { margin-right: auto; font-size: 12px; color: var(--danger); }
.valid-hint { margin-right: auto; font-size: 12px; color: var(--muted); }

.check {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  cursor: pointer;
}

.hint {
  font-size: 12px;
  color: var(--muted);
  line-height: 1.5;
  margin: 0;
}

.btn {
  padding: 7px 14px;
  border-radius: 8px;
  background: var(--surface);
  border: 1px solid var(--border);
  font-size: 12px;
}

.btn.primary {
  background: var(--accent);
  border-color: var(--accent);
  color: #fff;
  margin-left: auto;
}

.btn:disabled { opacity: 0.55; cursor: not-allowed; }

.link {
  font-size: 12px;
  color: var(--accent);
  background: none;
  border: none;
  padding: 0;
}

.link:disabled { opacity: 0.45; cursor: not-allowed; }

.loading-wrap { padding: 16px; }
.skeleton-row { height: 36px; margin-bottom: 8px; border-radius: 6px; }

.result-slot {
  flex: 1;
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
  overflow: auto;
}
</style>
