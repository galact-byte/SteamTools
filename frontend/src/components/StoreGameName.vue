<script setup>
import { openStoreApp } from '../utils/compareFormat.js'

defineProps({
  appId: { type: [Number, String], default: 0 },
  name: { type: String, default: '' },
})
</script>

<template>
  <a href="#" class="gname" @click.prevent="openStoreApp(appId)">{{ name || `AppID ${appId}` }}</a>
</template>

<style scoped>
.gname { color: var(--accent); text-decoration: none; cursor: pointer; }
.gname:hover { text-decoration: underline; }
</style>
