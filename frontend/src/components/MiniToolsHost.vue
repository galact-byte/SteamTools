<script setup>
import { computed, watch, nextTick } from 'vue'
import MiniToolsHub from './MiniToolsHub.vue'
import LevelCalcView from './LevelCalcView.vue'
import { miniToolEntries } from '../utils/minitools.js'

const props = defineProps({
  tool: { type: String, default: 'minitools' },
  accounts: { type: Array, default: () => [] },
  activeId: { type: String, default: '' },
})
const emit = defineEmits(['navigate'])
const realTools = miniToolEntries()
const showHub = realTools.length >= 2
const displayTool = computed(() => {
  if (props.tool === 'minitools' && !showHub && realTools[0]) return realTools[0].id
  return props.tool
})

watch(() => props.tool, (t) => {
  if (t === 'minitools' && !showHub && realTools[0]) {
    nextTick(() => emit('navigate', realTools[0].id))
  }
}, { immediate: true })
</script>

<template>
  <MiniToolsHub v-if="displayTool === 'minitools'" @navigate="emit('navigate', $event)" />
  <LevelCalcView
    v-else-if="displayTool === 'levelcalc'"
    :accounts="accounts"
    :active-id="activeId"
    :show-back="showHub"
    @back="emit('navigate', 'minitools')"
  />
  <MiniToolsHub v-else @navigate="emit('navigate', $event)" />
</template>
