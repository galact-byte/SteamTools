<script>
// 任务排队时 payload 已切换，但旧结果会一直保留到新请求成功。
const resultKeys = new WeakMap()
</script>

<script setup>
import { ref, computed, watch } from 'vue'
import { COMPARE_CONFIGS, COMPARE_HUB_KINDS } from '../compareConfigs.js'
import { compareState, replaceCompare, cancelCompare, comparePayloadOf, hydrateCompareKind } from '../utils/compareJobs.js'
import { failuresFromResult } from '../utils/steamIdList.js'
import CompareShell from './CompareShell.vue'
import LibraryCompareView from './LibraryCompareView.vue'
import CompareLeaf from './CompareLeaf.vue'
import WishlistCompareView from './WishlistCompareView.vue'
import AchievementCompareView from './AchievementCompareView.vue'
import FriendsCompareView from './FriendsCompareView.vue'
import PlaytimeStatsView from './PlaytimeStatsView.vue'
import CompareInspectResult from './CompareInspectResult.vue'
import { compareCacheKey } from '../utils/compareResultCache.js'

const labels = { library: '游戏库', wishlist: '愿望单', achievement: '成就进度', friends: '好友', playtime: '游玩时长' }
const kinds = [...COMPARE_HUB_KINDS.map(({ id, label }) => ({ id, label: labels[id] || label })), { id: 'inspect', label: '账号检查' }]

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  prefillIds: { type: String, default: '' },
  initialKind: { type: String, default: 'library' },
})
const emit = defineEmits(['toast', 'navigate', 'update:kind'])

function hubKind(id) {
  return kinds.some(k => k.id === id) ? id : 'library'
}

const kind = ref(hubKind(props.initialKind))
const viewGen = ref(Object.fromEntries(kinds.map(k => [k.id, 0])))

function payloadKey(p) {
  if (!p) return ''
  return `${p.steamIds || ''}|${p.includeZero ? 1 : 0}|${p.appId || 0}`
}

watch(() => props.initialKind, (v) => { kind.value = hubKind(v) })
watch(kind, (k) => {
  hydrateCompareKind(k)
  emit('update:kind', k)
}, { immediate: true })

const VIEW_BY_KIND = {
  library: LibraryCompareView,
  wishlist: WishlistCompareView,
  achievement: AchievementCompareView,
  friends: FriendsCompareView,
  playtime: PlaytimeStatsView,
  inspect: CompareInspectResult,
}
const resultView = computed(() => VIEW_BY_KIND[kind.value] || LibraryCompareView)

const config = computed(() => COMPARE_CONFIGS[kind.value])
const job = computed(() => compareState[kind.value] || {})
const failures = computed(() => failuresFromResult(job.value.result))
const resultKey = computed(() => {
  const result = job.value.result
  if (!result) return ''
  if (!resultKeys.has(result)) resultKeys.set(result, compareCacheKey(kind.value, comparePayloadOf(kind.value)))
  return resultKeys.get(result)
})
const restoreAppId = computed(() => {
  if (kind.value !== 'achievement') return ''
  return job.value.result?.appId || comparePayloadOf('achievement')?.appId || ''
})

async function onSubmit(payload) {
  const k = kind.value
  const prevKey = payloadKey(comparePayloadOf(k))
  const mode = await replaceCompare(k, payload)
  if (kind.value !== k) return
  const nextKey = payloadKey(comparePayloadOf(k))
  if (mode === 'run' || prevKey !== nextKey) {
    viewGen.value = { ...viewGen.value, [k]: (viewGen.value[k] || 0) + 1 }
  }
  if (mode === 'cache') emit('toast', '已使用 1 小时内缓存')
}
</script>

<template>
  <CompareShell
    :accounts="accounts"
    :prefill-ids="prefillIds"
    :config="config"
    :loading="!!job.loading"
    :error="job.error || ''"
    :result-key="resultKey"
    :failures="failures"
    :restore-app-id="restoreAppId"
    :from-cache="!!job.fromCache"
    :cached-at="job.cachedAt || ''"
    v-slot="{ hasResult, wide }"
    :kinds="kinds"
    :kind="kind"
    @update:kind="kind = $event"
    @navigate="emit('navigate', $event)"
    @submit="onSubmit"
    @cancel="cancelCompare(kind)"
    @toast="emit('toast', $event)"
  >
    <div v-if="hasResult && kind !== 'inspect'" v-show="!wide">
      <CompareLeaf :key="resultKey" :kind="kind" :result="job.result" :accounts="accounts" />
    </div>
    <KeepAlive :max="6">
      <component
        v-if="hasResult && (wide || kind === 'inspect')"
        v-bind="kind === 'inspect' ? { compact: !wide } : {}"
        :is="resultView"
        :key="resultKey + '-' + (viewGen[kind] || 0)"
        :accounts="accounts"
        @toast="emit('toast', $event)"
        @navigate="emit('navigate', $event)"
      />
    </KeepAlive>
  </CompareShell>
</template>
