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
const runSeq = ref(0)

watch(() => props.initialKind, (v) => { kind.value = hubKind(v) })
watch(kind, (k) => {
  hydrateCompareKind(k)
  revealed.value = !!(compareState[k]?.result)
  emit('update:kind', k)
}, { immediate: true })

const config = computed(() => COMPARE_CONFIGS[kind.value])
const job = computed(() => compareState[kind.value] || {})
const failures = computed(() => failuresFromResult(job.value.result))
const restoreAppId = computed(() => {
  if (kind.value !== 'achievement') return ''
  return job.value.result?.appId || comparePayloadOf('achievement')?.appId || ''
})

async function onSubmit(payload) {
  const k = kind.value
  const mode = await replaceCompare(k, payload)
  if (kind.value !== k) return
  if (mode !== 'cache') runSeq.value += 1
  revealed.value = true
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
    <LibraryCompareView
      v-if="kind === 'library'"
      :key="'library-' + runSeq"
      :accounts="accounts"
      @toast="emit('toast', $event)"
    />
    <WishlistCompareView
      v-else-if="kind === 'wishlist'"
      :key="'wishlist-' + runSeq"
      :accounts="accounts"
      @toast="emit('toast', $event)"
    />
    <AchievementCompareView
      v-else-if="kind === 'achievement'"
      :key="'achievement-' + runSeq"
      :accounts="accounts"
      @toast="emit('toast', $event)"
    />
    <FriendsCompareView
      v-else-if="kind === 'friends'"
      :key="'friends-' + runSeq"
      :accounts="accounts"
      @toast="emit('toast', $event)"
    />
    <PlaytimeStatsView
      v-else-if="kind === 'playtime'"
      :key="'playtime-' + runSeq"
      :accounts="accounts"
      @toast="emit('toast', $event)"
      @navigate="emit('navigate', $event)"
    />
  </CompareShell>
</template>
