<script setup>
import AppIdLink from './AppIdLink.vue'

defineProps({
  appId: { type: [Number, String], default: 0 },
  name: { type: String, default: '' },
})
defineEmits(['copied'])
</script>

<template>
  <AppIdLink plain :id="appId" @copied="$emit('copied', $event)">{{ name || `AppID ${appId}` }}</AppIdLink>
</template>
