<script setup>
import { computed } from 'vue'
import AppIdLink from './AppIdLink.vue'
import { realAppName, unnamedAppLabel } from '../utils/storePrices.js'

const props = defineProps({
  appId: { type: [Number, String], default: 0 },
  name: { type: String, default: '' },
})
defineEmits(['copied'])

const label = computed(() => realAppName(props.name) || unnamedAppLabel(props.appId))
</script>

<template>
  <AppIdLink plain :id="appId" @copied="$emit('copied', $event)">{{ label }}</AppIdLink>
</template>
