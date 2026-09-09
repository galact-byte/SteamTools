<script setup>
import { ref, computed, watch } from 'vue'
import { ClipboardSetText } from '../../wailsjs/runtime/runtime'
import AppIdTagList from './AppIdTagList.vue'
import { parseAppIdTokens, tokensToAppIdText, validAppIdNumbers } from '../utils/appIdList.js'
import { readAppIdHistory, pushAppIdHistory, clearAppIdHistory } from '../utils/appIdHistory.js'
import { useQueryHotkey } from '../composables/useAppConfirm.js'

const props = defineProps({
  batch: { type: Boolean, default: false },
  max: { type: Number, default: 0 },
  placeholder: { type: String, default: '例如 730' },
  buttonText: { type: String, default: '查询' },
  loading: { type: Boolean, default: false },
  disabled: { type: Boolean, default: false },
  badge: { type: String, default: '' },
  initialText: { type: String, default: '' },
  externalText: { type: String, default: '' },
})

const emit = defineEmits(['submit', 'toast'])

const rawText = ref(props.initialText || '')
const history = ref(readAppIdHistory())
const queryTick = useQueryHotkey()

watch(() => props.initialText, (v) => {
  if (v && !rawText.value) rawText.value = v
}, { immediate: true })

watch(() => props.externalText, (v) => {
  if (v == null || v === '') return
  const s = String(v)
  if (rawText.value !== s) rawText.value = s
})

watch(queryTick, () => { submit() })

const tokens = computed(() =>
  parseAppIdTokens(rawText.value, { max: props.max, single: !props.batch })
)
const validIds = computed(() => validAppIdNumbers(tokens.value))
const invalidCount = computed(() => tokens.value.filter(t => !t.valid).length)
const canSubmit = computed(() => !props.loading && !props.disabled && validIds.value.length > 0)

watch(rawText, (v) => {
  if (props.batch || !v.includes('\n')) return
  rawText.value = v.replace(/\n+/g, ' ').trim()
})

function removeToken(appId) {
  rawText.value = tokensToAppIdText(tokens.value.filter(t => t.appId !== appId))
}

function clearAll() {
  rawText.value = ''
}

function applyHistory(id) {
  if (!props.batch) {
    rawText.value = String(id)
    return
  }
  const cur = tokens.value.map(t => t.appId)
  if (cur.includes(String(id))) return
  rawText.value = [...cur, String(id)].join('\n')
}

function clearHistory() {
  history.value = clearAppIdHistory()
  emit('toast', '已清空查询历史', 1500)
}

async function copyIds() {
  if (!validIds.value.length) {
    emit('toast', '没有可复制的有效 AppID')
    return
  }
  try {
    await ClipboardSetText(validIds.value.join(','))
    emit('toast', `已复制 ${validIds.value.length} 个 AppID`)
  } catch {
    emit('toast', '复制失败')
  }
}

function submit() {
  if (!canSubmit.value) return
  history.value = pushAppIdHistory(validIds.value)
  emit('submit', validIds.value)
}

function onPaste(e) {
  const text = e.clipboardData?.getData('text')
  if (!text || !/[\s,;]/.test(text)) return
  e.preventDefault()
  const merged = props.batch
    ? [rawText.value, text].filter(Boolean).join('\n')
    : text
  rawText.value = merged
}
</script>

<template>
  <div class="appid-input">
    <div class="main-row">
      <span v-if="badge === 'nokey'" class="attr-badge nokey">无需密钥</span>
      <span v-else-if="badge === 'account'" class="attr-badge account">需选择账号</span>
      <div class="field">
        <AppIdTagList :tokens="tokens" @remove="removeToken" />
        <textarea
          v-if="batch"
          v-model="rawText"
          rows="2"
          :placeholder="placeholder"
          @paste="onPaste"
        />
        <input
          v-else
          v-model="rawText"
          type="text"
          inputmode="numeric"
          :placeholder="placeholder"
          @paste="onPaste"
          @keydown.enter.prevent="submit"
        />
      </div>
      <button type="button" class="btn primary" :disabled="!canSubmit" @click="submit">
        {{ loading ? '查询中…' : buttonText }}
      </button>
    </div>

    <div class="quick-row">
      <span v-if="invalidCount" class="invalid-hint">{{ invalidCount }} 个无效 ID 已标红，不会参与查询</span>
      <span v-else-if="validIds.length" class="valid-hint">已解析 {{ validIds.length }} 个有效 AppID</span>
      <button type="button" class="link" :disabled="!tokens.length" @click="clearAll">清空</button>
      <button type="button" class="link" :disabled="!validIds.length" @click="copyIds">复制列表</button>
      <slot name="extra" />
    </div>

    <div v-if="history.length" class="history">
      <span class="hist-label">最近查询</span>
      <button type="button" class="link hist-clear" @click="clearHistory">清空</button>
      <button
        v-for="id in history"
        :key="id"
        type="button"
        class="hist-chip"
        @click="applyHistory(id)"
      >{{ id }}</button>
    </div>
  </div>
</template>

<style scoped>
.appid-input {
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 100%;
}

.main-row {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  flex-wrap: wrap;
}

.attr-badge {
  font-size: 11px;
  font-weight: 600;
  padding: 4px 8px;
  border-radius: 4px;
  white-space: nowrap;
  margin-top: 8px;
}

.attr-badge.nokey {
  background: var(--success-soft);
  color: var(--success);
}

.attr-badge.account {
  background: var(--surface-2);
  color: var(--muted);
}

.field {
  flex: 1;
  min-width: 180px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

textarea, input {
  width: 100%;
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 8px;
  font-family: var(--mono);
  font-size: 13px;
  color: var(--text);
  background: var(--surface);
}

textarea { resize: vertical; min-height: 56px; }

.quick-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.invalid-hint { margin-right: auto; font-size: 12px; color: var(--danger); }
.valid-hint { margin-right: auto; font-size: 12px; color: var(--muted); }

.link {
  font-size: 12px;
  color: var(--accent);
  background: none;
  border: none;
  padding: 0;
}

.link:disabled { opacity: 0.45; cursor: not-allowed; }

.btn.primary {
  padding: 8px 14px;
  border-radius: 8px;
  background: var(--accent);
  color: #fff;
  font-size: 13px;
  margin-top: 4px;
}

.btn.primary:disabled { opacity: 0.55; cursor: not-allowed; }

.history {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.hist-label { font-size: 11px; color: var(--muted); }

.hist-clear {
  font-size: 11px;
  margin-right: 4px;
}

.hist-chip {
  font-family: var(--mono);
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--text);
}

.hist-chip:hover { border-color: var(--accent); color: var(--accent); }
</style>
