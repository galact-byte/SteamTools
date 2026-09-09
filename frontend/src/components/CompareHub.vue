<script setup>
import { ref, computed, watch } from 'vue'
import { COMPARE_CONFIGS, COMPARE_HUB_KINDS } from '../compareConfigs.js'
import { compareState, replaceCompare, cancelCompare, comparePayloadOf, hydrateCompareKind } from '../utils/compareJobs.js'
import { failuresFromResult } from '../utils/steamIdList.js'
import CompareShell from './CompareShell.vue'
import LibraryCompareView from './LibraryCompareView.vue'
import WishlistCompareView from './WishlistCompareView.vue'
import AchievementCompareView from './AchievementCompareView.vue'
import FriendsCompareView from './FriendsCompareView.vue'
import PlaytimeStatsView from './PlaytimeStatsView.vue'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  prefillIds: { type: String, default: '' },
  initialKind: { type: String, default: 'library' },
})
const emit = defineEmits(['toast', 'navigate', 'update:kind'])

function hubKind(id) {
  return COMPARE_HUB_KINDS.some(k => k.id === id) ? id : 'library'
}

const kind = ref(hubKind(props.initialKind))
const revealed = ref(!!(compareState[hubKind(props.initialKind)]?.result))
const viewGen = ref(Object.fromEntries(COMPARE_HUB_KINDS.map(k => [k.id, 0])))

function payloadKey(p) {
  if (!p) return ''
  return `${p.steamIds || ''}|${p.includeZero ? 1 : 0}|${p.appId || 0}`
}

watch(() => props.initialKind, (v) => { kind.value = hubKind(v) })
watch(kind, (k) => {
  hydrateCompareKind(k)
  revealed.value = !!(compareState[k]?.result)
  emit('update:kind', k)
}, { immediate: true })

const VIEW_BY_KIND = {
  library: LibraryCompareView,
  wishlist: WishlistCompareView,
  achievement: AchievementCompareView,
  friends: FriendsCompareView,
  playtime: PlaytimeStatsView,
}
const resultView = computed(() => VIEW_BY_KIND[kind.value] || LibraryCompareView)

const config = computed(() => COMPARE_CONFIGS[kind.value])
const job = computed(() => compareState[kind.value] || {})
const failures = computed(() => failuresFromResult(job.value.result))
const restoreAppId = computed(() => {
  if (kind.value !== 'achievement') return ''
  return job.value.result?.appId || comparePayloadOf('achievement')?.appId || ''
})

async function onSubmit(payload) {
  const k = kind.value
  const prevKey = payloadKey(comparePayloadOf(k))
  const mode = await replaceCompare(k, payload)
  if (kind.value !== k) return
  revealed.value = true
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
    :has-result="revealed && !!job.result"
    :failures="failures"
    :restore-app-id="restoreAppId"
    :from-cache="!!job.fromCache"
    :cached-at="job.cachedAt || ''"
    :progress-kind="kind"
    :kinds="COMPARE_HUB_KINDS"
    :kind="kind"
    @update:kind="kind = $event"
    @submit="onSubmit"
    @cancel="cancelCompare(kind)"
    @toast="emit('toast', $event)"
  >
    <KeepAlive :max="5">
      <component
        :is="resultView"
        :key="kind + '-' + (viewGen[kind] || 0)"
        :accounts="accounts"
        @toast="emit('toast', $event)"
        @navigate="emit('navigate', $event)"
      />
    </KeepAlive>
  </CompareShell>
</template>
