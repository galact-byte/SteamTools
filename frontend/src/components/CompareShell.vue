<script setup>
import { ref, computed, watch } from 'vue'
import { ClipboardSetText } from '../../wailsjs/runtime/runtime'
import AccountMultiSelect from './AccountMultiSelect.vue'
import SteamIdTagList from './SteamIdTagList.vue'
import CompareGamePick from './CompareGamePick.vue'
import ProgressBar from './ProgressBar.vue'
import EmptyState from './EmptyState.vue'
import ErrorSummary from './ErrorSummary.vue'
import Icon from './Icon.vue'
import { parseSteamIdTokens, tokensToText } from '../utils/steamIdList.js'
import { useBatchProgress } from '../composables/useBatchProgress.js'
import { useQueryHotkey } from '../composables/useAppConfirm.js'
import { ensureTaskSystem } from '../utils/enrichTasks.js'
import { comparePayloadOf } from '../utils/compareJobs.js'
import { readRecent, recentLabel } from '../utils/compareRecent.js'
import { cacheAgeText, compareCacheKey } from '../utils/compareResultCache.js'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  prefillIds: { type: String, default: '' },
  config: { type: Object, required: true },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
  resultKey: { type: String, default: '' },
  failures: { type: Array, default: () => [] },
  restoreAppId: { type: [Number, String], default: '' },
  fromCache: { type: Boolean, default: false },
  cachedAt: { type: String, default: '' },
  kinds: { type: Array, default: () => [] },
  kind: { type: String, default: '' },
})
const emit = defineEmits(['submit', 'toast', 'cancel', 'update:kind', 'navigate'])
const selectedIds = ref([])
const manualText = ref('')
const manualOpen = ref(false)
const appId = ref('')
const checkboxOn = ref(!!props.config.checkboxDefaultOn)
const checkboxByKind = {}
const triedRecent = ref(false)
const batchProgress = useBatchProgress(() => props.kind)
const queryTick = useQueryHotkey()
const wide = ref(false)
const pickerOpen = ref(false)
const heading = computed(() => props.kinds.find(k => k.id === props.kind)?.label)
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
const selection = computed(() => recentLabel(validIds.value.join('\n'), props.accounts))
const recent = ref(null)
const recentText = computed(() => recent.value ? recentLabel(recent.value.steamIds, props.accounts) : '')
const canSubmit = computed(() => {
  if (validIds.value.length < props.config.minAccount) return false
  if (props.config.showAppIdInput && !(parseInt(appId.value, 10) > 0)) return false
  return true
})
const hasResult = computed(() => props.resultKey === compareCacheKey(props.kind, payload(false)))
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
  manualOpen.value = !!extra.length
}

function applyRecent() {
  const rec = recent.value
  if (!rec?.steamIds) return
  applyPrefill(rec.steamIds)
  checkboxOn.value = !!rec.includeZero
  if (rec.appId) appId.value = String(rec.appId)
}

watch(() => props.kind, k => {
  wide.value = false
  recent.value = readRecent(k)
  checkboxOn.value = checkboxByKind[k] ?? comparePayloadOf(k)?.includeZero ?? !!props.config.checkboxDefaultOn
}, { immediate: true })
watch(checkboxOn, v => { checkboxByKind[props.kind] = v })
watch(hasResult, visible => { if (!visible) wide.value = false })
watch(() => [props.prefillIds, props.accounts], () => {
  if (props.prefillIds?.trim()) {
    applyPrefill(props.prefillIds)
    return
  }
  if (triedRecent.value) return
  triedRecent.value = true
  applyRecent()
}, { immediate: true })
watch(() => props.restoreAppId, v => {
  if (v) appId.value = String(v)
}, { immediate: true })
watch(queryTick, () => { submit(false) })

function removeToken(steamId) {
  manualText.value = tokensToText(manualTokens.value.filter(t => t.steamId !== steamId))
}

async function copyIds() {
  const text = validIds.value.join('\n')
  if (!text) return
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
  if (!canSubmit.value || props.loading) return
  const request = payload(force)
  recent.value = request
  emit('submit', request)
}
</script>

<template>
  <div :class="wide ? 'leaf-wide' : 'leaf-pair'" class="comparison">
    <section v-show="!wide" class="leaf">
      <header class="leaf-head"><h1>多账号比对</h1><span>已选 {{ validIds.length }} 个</span></header>
      <div class="leaf-body">
        <button type="button" class="account-toggle" :aria-expanded="pickerOpen" @click="pickerOpen = !pickerOpen">
          对照账号<strong :title="selection">{{ selection || `选择至少 ${config.minAccount} 个账号` }}</strong>
          <span aria-hidden="true">{{ pickerOpen ? '−' : '＋' }}</span>
        </button>
        <div v-show="pickerOpen" class="picker">
          <AccountMultiSelect v-model="selectedIds" variant="grid" :accounts="accounts" :min-select="config.minAccount" :show-chips="false" />
          <button v-if="recentText" type="button" class="link recent" @click="applyRecent">最近比对：{{ recentText }}</button>
          <div class="actions">
            <button type="button" class="link" :aria-expanded="manualOpen" @click="manualOpen = !manualOpen">
              {{ manualOpen ? '收起手动 SteamID' : '手动输入 SteamID' }}
            </button>
            <button type="button" class="link" :disabled="!validIds.length" @click="copyIds">复制 ID</button>
          </div>
          <template v-if="manualOpen">
            <textarea v-model="manualText" aria-label="手动输入 SteamID" rows="3" placeholder="逗号或换行分隔，例如 76561198000000000" />
            <SteamIdTagList :tokens="manualTokens" @remove="removeToken" />
          </template>
        </div>
        <p v-if="invalidTokens.length" class="err" role="alert">{{ invalidTokens.length }} 个无效 ID 不参与查询</p>
        <nav class="leaf-lines" aria-label="比对目录">
          <button v-for="(k, index) in kinds" :key="k.id" type="button" :class="{ marked: kind === k.id }"
            :aria-pressed="kind === k.id" @click="pickerOpen = false; emit('update:kind', k.id)">
            <i aria-hidden="true">0{{ index + 1 }}</i><strong>{{ k.label }}</strong><Icon name="arrow-right" :size="16" />
          </button>
        </nav>
      </div>
      <footer class="leaf-foot">
        <button type="button" class="link" @click="emit('navigate', 'accounts')">管理账号 ›</button>
        <button v-if="pickerOpen" type="button" class="btn sm" @click="pickerOpen = false">收起选择</button>
      </footer>
    </section>
    <section :class="wide ? 'expanded' : 'leaf'">
      <header class="leaf-head">
        <h2>{{ heading }}</h2>
        <button v-if="hasResult" type="button" class="btn sm" @click="wide = !wide">{{ wide ? '返回双页' : '跨页查看' }}</button>
        <Icon v-else name="compare" :size="24" />
      </header>
      <div class="leaf-body">
        <div v-show="!wide && (!hasResult || config.showAppIdInput || config.showCheckbox || config.riskTip)" class="params">
          <CompareGamePick v-if="config.showAppIdInput" v-model="appId" :accounts="accounts" />
          <label v-if="config.showCheckbox" class="check"><input v-model="checkboxOn" type="checkbox" />{{ config.checkboxText }}</label>
          <p v-if="!hasResult && config.hint" class="hint">{{ config.hint }}</p>
          <p v-if="config.riskTip" class="hint">{{ config.riskTip }}</p>
        </div>
        <div v-if="loading && !hasResult" role="status">
          <ProgressBar :indeterminate="!batchProgress?.total" :current="batchProgress?.current || 0" :total="batchProgress?.total || 0" :message="progressText" />
          <div v-for="i in 5" :key="i" class="skeleton-row skeleton" />
        </div>
        <EmptyState v-else-if="error && !hasResult" title="请求失败" :description="error" />
        <template v-else-if="hasResult">
          <p v-if="loading" class="hint" role="status">{{ progressText }}，可切换页面，完成后自动更新。</p>
          <p v-else-if="error" class="err" role="alert">{{ error }}</p>
          <p v-else-if="fromCache" class="hint">来自 {{ cacheAgeText(cachedAt) || '1 小时内' }}缓存，短时间重复查看未请求 Steam。</p>
          <ErrorSummary :items="failures" :accounts="accounts" />
        </template>
        <EmptyState v-else icon="compare" :title="config.emptyTitle" :description="config.emptyDescription" />
        <div class="result-slot"><slot :hasResult="hasResult" :wide="wide" /></div>
      </div>
      <footer class="leaf-foot actions">
        <button v-if="loading" type="button" class="btn" @click="emit('cancel')">取消</button>
        <button v-if="hasResult && !loading" type="button" class="btn" :disabled="!canSubmit" @click="submit(true)">刷新比对</button>
        <button type="button" class="btn primary" :disabled="!canSubmit || loading" @click="submit(false)">
          {{ loading ? '比对中…' : config.actionBtnText }}
        </button>
      </footer>
    </section>
  </div>
</template>

<style scoped>
.expanded { display: flex; flex-direction: column; flex: 1; min-height: 0; min-width: 0; }
.leaf-head span, .hint { font-size: var(--fs-sm); color: var(--muted); }
.leaf-foot, .actions, .check, .account-toggle, .leaf-lines button { display: flex; align-items: center; gap: 8px; }
.leaf-foot, .picker .actions { justify-content: space-between; }
.account-toggle, .leaf-lines button { width: 100%; min-height: 44px; text-align: left; color: var(--ink); }
.account-toggle { background: none; border: none; border-bottom: 1px solid var(--line); padding: 0 4px; }
.account-toggle strong { margin-left: auto; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--pine); }
.account-toggle:hover { background: var(--row-hover); }
.leaf-lines strong { flex: 1; }
.leaf-lines i, .link { color: var(--page-accent); font-weight: bold; }
.link { background: none; border: none; padding: 4px; }
.link:disabled { color: var(--muted); opacity: .6; }
.picker, .params { display: grid; grid-template-columns: minmax(0, 1fr); gap: 8px; padding: 12px 0; border-bottom: 1px solid var(--line); }
.picker :deep(.acc-grid) { max-height: 28vh; overflow: auto; }
.picker :deep(.acc-card) { border-radius: 0; padding: 4px 8px; }
.recent { text-align: left; overflow-wrap: anywhere; }
textarea { width: 100%; }
.check { cursor: pointer; }
.hint, .err { margin: 0; line-height: 1.6; overflow-wrap: anywhere; }
.err { color: var(--danger); }
.skeleton-row { height: 36px; margin-bottom: 8px; border-radius: 6px; }
.actions { justify-content: flex-end; flex-wrap: wrap; }
.result-slot { min-width: 0; }
.result-slot :deep(.toolbar) { padding: 12px 0; gap: 8px; border-color: var(--line); }
.result-slot :deep(.tab) { background: transparent; border-color: var(--line); border-radius: 4px; }
.result-slot :deep(.tab.active) { background: var(--accent-soft); border-color: var(--page-accent); color: var(--ink); }
.result-slot :deep(.export-actions) { min-width: 0; }
.result-slot :deep(.search) { max-width: 100%; }
.result-slot :deep(.table-wrap), .result-slot :deep(.table-scroll) { max-height: 65vh; overflow: auto; border-radius: 0; }
.result-slot :deep(.data-table) { min-width: max-content; }
.result-slot :deep(.data-table th), .result-slot :deep(.data-table td) { max-width: 28em; overflow-wrap: anywhere; }
</style>
