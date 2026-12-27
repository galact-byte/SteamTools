<script setup>
import CompareHub from './CompareHub.vue'
import AccountInspectView from './AccountInspectView.vue'

const tab = defineModel('tab', { type: String, default: 'compare' })
const kind = defineModel('kind', { type: String, default: 'library' })

defineProps({
  accounts: { type: Array, default: () => [] },
  prefillIds: { type: String, default: '' },
})

const emit = defineEmits(['toast', 'navigate'])
</script>

<template>
  <div class="d-space-top">
    <div class="d-space-head">
      <h1>多号比对中心</h1>
      <p>把多个 Steam 账号的游戏库、愿望单、成就、好友与游玩时长并排对照，支持批量账号体检。</p>
    </div>
    <div class="d-sub-tabs">
      <button class="d-sub-tab" :class="{ on: tab === 'compare' }" @click="tab = 'compare'">多号比对</button>
      <button class="d-sub-tab" :class="{ on: tab === 'inspect' }" @click="tab = 'inspect'">批量体检</button>
    </div>
  </div>

  <div class="d-embed-wrap">
    <CompareHub
      v-if="tab === 'compare'"
      :accounts="accounts"
      :prefill-ids="prefillIds"
      :initial-kind="kind"
      @update:kind="kind = $event"
      @toast="emit('toast', $event)"
      @navigate="emit('navigate', $event)"
    />
    <AccountInspectView
      v-else
      :accounts="accounts"
      :prefill-ids="prefillIds"
      @toast="emit('toast', $event)"
      @navigate="emit('navigate', $event)"
    />
  </div>
</template>
