<script setup>
import { computed } from 'vue'
import { formatAccountCaption, shortAccountLabel } from '../utils/accountCaption.js'

const props = defineProps({
  steamId: { type: String, default: '' },
  accounts: { type: Array, default: () => [] },
  note: { type: String, default: '' },
})

const full = computed(() => formatAccountCaption(props.steamId, props.accounts, props.note))
const text = computed(() => shortAccountLabel(props.steamId, props.accounts, props.note))
</script>

<template>
  <span class="acct-caption" :title="full">{{ text }}</span>
</template>

<style scoped>
.acct-caption {
  display: inline-block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  vertical-align: bottom;
}
</style>
