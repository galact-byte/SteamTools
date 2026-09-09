<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { ClipboardSetText } from '../../wailsjs/runtime/runtime'
import AccountMultiSelect from './AccountMultiSelect.vue'
import SteamIdTagList from './SteamIdTagList.vue'
import CompareGamePick from './CompareGamePick.vue'
import ProgressBar from './ProgressBar.vue'
import EmptyState from './EmptyState.vue'
import ErrorSummary from './ErrorSummary.vue'
import { parseSteamIdTokens, tokensToText } from '../utils/steamIdList.js'
import { useBatchProgress } from '../composables/useBatchProgress.js'
import { useQueryHotkey } from '../composables/useAppConfirm.js'
import { ensureTaskSystem } from '../utils/enrichTasks.js'
import { hydrateCompareKind, comparePayloadOf } from '../utils/compareJobs.js'
import { readRecent, recentLabel } from '../utils/compareRecent.js'
import { cacheAgeText } from '../utils/compareResultCache.js'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  prefillIds: { type: String, default: '' },
  config: { type: Object, required: true },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
  hasResult: { type: Boolean, default: false },
  failures: { type: Array, default: () => [] },
  restoreAppId: { type: [Number, String], default: '' },
  progressKind: { type: String, default: '' },
  fromCache: { type: Boolean, default: false },
  cachedAt: { type: String, default: '' },
  kinds: { type: Array, default: () => [] },
  kind: { type: String, default: '' },
  autoHydrate: { type: Boolean, default: true },
})

const emit = defineEmits(['submit', 'toast', 'cancel', 'update:kind'])

const selectedIds = ref([])
const manualText = ref('')
const manualOpen = ref(false)
const appId = ref('')
const checkboxOn = ref(!!props.config.checkboxDefaultOn)
const checkboxByKind = {}
const triedRecent = ref(false)
const batchProgress = useBatchProgress(() => props.progressKind)
const accountHeading = computed(() => {
  if (props.kinds.length) return '① 选择账号'
  return props.config.showAppIdInput ? '② 选择账号' : '① 选择账号'
})
const gameHeading = computed(() => (props.kinds.length ? '③ 选择游戏' : '① 选择游戏'))
const queryTick = useQueryHotkey()

ensureTaskSystem()

const savedIds = computed(() =>
  selectedIds.value.map(id => props.accounts.find(a => a.id === id)?.steamId).filter(Boolean)
)
const manualTokens = computed(() => parseSteamIdTokens(manualText.value, props.accounts))
const validIds = computed(() => {
  const set = new Set(savedIds.value)
  for (const t of manualTokens.value) {
    if (t.valid) set.add(t.steamId)
  }
  return [...set]
})
const invalidTokens = computed(() => manualTokens.value.filter(t => !t.valid))
const recent = computed(() => props.progressKind ? readRecent(props.progressKind) : null)
const recentText = computed(() => recent.value ? recentLabel(recent.value.steamIds, props.accounts) : '')

const canSubmit = computed(() => {
  if (validIds.value.length < props.config.minAccount) return false
  if (props.config.showAppIdInput && !(parseInt(appId.value, 10) > 0)) return false
  return true
})

const progressText = computed(() => {
  const p = batchProgress.value
  if (p?.message) return p.message
  if (p?.total) return `正在查询 ${p.current}/${p.total} 账号`
  return '正在后台比对…'
})

function applyPrefill(raw) {
  const tokens = parseSteamIdTokens(raw, props.accounts)
  const saved = []
  const extra = []
  for (const t of tokens) {
    const acc = props.accounts.find(a => a.steamId === t.steamId)
    if (acc) saved.push(acc.id)
    else extra.push(t.steamId)
  }
  selectedIds.value = [...new Set(saved)]
  manualText.value = extra.join('\n')
  if (extra.length) manualOpen.value = true
}

function applyRecent() {
  const rec = recent.value
  if (!rec?.steamIds) return
  applyPrefill(rec.steamIds)
  checkboxOn.value = !!rec.includeZero
  if (rec.appId) appId.value = String(rec.appId)
}

watch(() => [props.prefillIds, props.accounts], () => {
  if (props.prefillIds?.trim()) {
    applyPrefill(props.prefillIds)
    return
  }
  if (triedRecent.value || !props.accounts.length) return
  triedRecent.value = true
  applyRecent()
}, { immediate: true })

watch(() => props.restoreAppId, (v) => {
  if (v) appId.value = String(v)
}, { immediate: true })

watch(() => props.kind, (k) => {
  if (!props.config.showCheckbox) {
    checkboxOn.value = !!props.config.checkboxDefaultOn
    return
  }
  const payload = k ? comparePayloadOf(k) : null
  if (payload) {
    checkboxOn.value = !!payload.includeZero
    return
  }
  if (k && Object.prototype.hasOwnProperty.call(checkboxByKind, k)) {
    checkboxOn.value = checkboxByKind[k]
    return
  }
  checkboxOn.value = !!props.config.checkboxDefaultOn
}, { immediate: true })

watch(checkboxOn, (v) => {
  if (props.kind) checkboxByKind[props.kind] = v
})

watch(() => props.progressKind, (k) => {
  if (props.autoHydrate && k) hydrateCompareKind(k)
})

watch(queryTick, () => { submit(false) })

onMounted(() => {
  if (props.autoHydrate && props.progressKind) hydrateCompareKind(props.progressKind)
})

function removeToken(steamId) {
  manualText.value = tokensToText(manualTokens.value.filter(t => t.steamId !== steamId))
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

function payload(force) {
  return {
    steamIds: validIds.value.join('\n'),
    includeZero: checkboxOn.value,
    appId: props.config.showAppIdInput ? (parseInt(appId.value, 10) || 0) : 0,
    force: !!force,
  }
}

function submit(force) {
  if (!canSubmit.value) return
  emit('submit', payload(force))
}
</script>

<template>
  <div class="panel">
    <section class="block">
      <h3>{{ accountHeading }}</h3>
      <AccountMultiSelect
        v-model="selectedIds"
        variant="grid"
        :accounts="accounts"
        :min-select="config.minAccount"
        :show-chips="false"
      />
      <button v-if="recentText" type="button" class="recent" @click="applyRecent">
        最近比对：{{ recentText }}
      </button>
      <button type="button" class="link fold" @click="manualOpen = !manualOpen">
        {{ manualOpen ? '收起手动 SteamID' : '添加手动 SteamID（高级）' }}
      </button>
      <div v-if="manualOpen" class="manual">
        <textarea v-model="manualText" rows="3" placeholder="逗号或换行分隔，例如&#10;76561198000000000" />
        <SteamIdTagList :tokens="manualTokens" @remove="removeToken" />
      </div>
      <div class="quick-row">
        <span v-if="invalidTokens.length" class="invalid-hint">{{ invalidTokens.length }} 个无效 ID 已标红</span>
        <span v-else class="valid-hint">已选 <strong>{{ validIds.length }}</strong> 个账号</span>
        <button type="button" class="link" :disabled="!validIds.length" @click="copyIds">复制 ID</button>
      </div>
    </section>

    <section v-if="kinds.length" class="block">
      <h3>② 选择比对类型</h3>
      <div class="kind-row">
        <button
          v-for="k in kinds"
          :key="k.id"
          type="button"
          class="kind"
          :class="{ active: kind === k.id }"
          @click="emit('update:kind', k.id)"
        >{{ k.label }}</button>
      </div>
    </section>

    <section v-if="config.showAppIdInput" class="block">
      <h3>{{ gameHeading }}</h3>
      <CompareGamePick v-model="appId" :accounts="accounts" />
    </section>

    <section class="block params">
      <label v-if="config.showCheckbox" class="check">
        <input v-model="checkboxOn" type="checkbox" />
        {{ config.checkboxText }}
      </label>
      <p v-if="config.hint" class="hint">{{ config.hint }}</p>
      <p v-if="config.riskTip" class="hint">{{ config.riskTip }}</p>
      <div class="action-row">
        <button v-if="loading" type="button" class="btn" @click="emit('cancel')">取消</button>
        <button
          v-if="hasResult && !loading"
          type="button"
          class="btn"
          :disabled="!canSubmit"
          @click="submit(true)"
        >刷新比对</button>
        <button type="button" class="btn primary" :disabled="!canSubmit || loading" @click="submit(false)">
          {{ loading ? '比对中…' : config.actionBtnText }}
        </button>
      </div>
    </section>

    <div v-if="loading && !hasResult" class="loading-wrap">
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
      <p v-if="loading" class="run-hint">{{ progressText }}，可切换页面，完成后自动更新。</p>
      <p v-else-if="fromCache" class="run-hint">来自 {{ cacheAgeText(cachedAt) || '1 小时内' }}缓存，短时间重复查看未请求 Steam。</p>
      <p v-else-if="error" class="run-hint err">{{ error }}</p>
      <ErrorSummary :items="failures" :accounts="accounts" />
    </template>

    <EmptyState
      v-else
      icon="compare"
      :title="config.emptyTitle"
      :description="config.emptyDescription"
      hint="勾选上方已保存账号即可开始，无需手动输入 SteamID。"
    />

    <div v-show="hasResult" class="result-slot">
      <slot />
    </div>
  </div>
</template>

<style scoped>
.panel {
  display: flex; flex-direction: column; min-height: 0; min-width: 0;
  background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius); overflow: hidden;
}
.block { padding: 14px 16px; border-bottom: 1px solid var(--border); display: flex; flex-direction: column; gap: 10px; }
.block h3 { font-size: 13px; font-weight: 700; color: var(--text); }
.kind-row { display: flex; flex-wrap: wrap; gap: 6px; }
.kind { padding: 6px 12px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 12px; color: var(--muted); }
.kind.active { background: var(--accent-soft); border-color: var(--accent); color: var(--accent); font-weight: 600; }
.params { gap: 8px; }
.fold { align-self: flex-start; }
.recent {
  align-self: flex-start; font-size: 12px; padding: 4px 10px; border-radius: 999px;
  border: 1px solid var(--border); background: var(--surface-2); color: var(--text); cursor: pointer;
}
.manual { display: flex; flex-direction: column; gap: 8px; }
textarea {
  width: 100%; padding: 10px 12px; border: 1px solid var(--border); border-radius: 8px;
  font-family: var(--mono); font-size: 12px; resize: vertical; min-height: 72px;
}
.quick-row, .action-row { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
.action-row { justify-content: flex-end; }
.invalid-hint { margin-right: auto; font-size: 12px; color: var(--danger); }
.valid-hint { margin-right: auto; font-size: 12px; color: var(--muted); }
.valid-hint strong { color: var(--success); font-size: 14px; }
.check { display: flex; align-items: center; gap: 6px; font-size: 13px; cursor: pointer; }
.hint { font-size: 12px; color: var(--muted); line-height: 1.5; margin: 0; }
.btn { padding: 7px 14px; border-radius: 8px; background: var(--surface); border: 1px solid var(--border); font-size: 12px; }
.btn.primary { background: var(--accent); border-color: var(--accent); color: #fff; }
.btn:disabled { opacity: 0.55; cursor: not-allowed; }
.link { font-size: 12px; color: var(--accent); background: none; border: none; padding: 0; }
.link:disabled { opacity: 0.45; }
.loading-wrap { padding: 16px; }
.skeleton-row { height: 36px; margin-bottom: 8px; border-radius: 6px; }
.run-hint { padding: 8px 16px; font-size: 12px; color: var(--muted); border-bottom: 1px solid var(--border); }
.run-hint.err { color: var(--danger); }
.result-slot { flex: 1; min-height: 0; min-width: 0; display: flex; flex-direction: column; overflow: auto; }
</style>
