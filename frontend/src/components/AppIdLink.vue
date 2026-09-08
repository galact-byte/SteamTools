<script setup>
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import { ClipboardSetText } from '../../wailsjs/runtime/runtime'

const props = defineProps({
  id: { type: [Number, String], required: true },
  copyOnRight: { type: Boolean, default: true },
})

const emit = defineEmits(['copied'])

function storeUrl() {
  return `https://store.steampowered.com/app/${props.id}`
}

function openStore() {
  if (!props.id) return
  BrowserOpenURL(storeUrl())
}

async function onContext(e) {
  if (!props.copyOnRight) return
  e.preventDefault()
  try {
    await ClipboardSetText(String(props.id))
    emit('copied', props.id)
  } catch { /* ignore */ }
}
</script>

<template>
  <a
    class="appid-link"
    href="#"
    title="打开 Steam 商店页面"
    @click.prevent="openStore"
    @contextmenu="onContext"
  >{{ id }}</a>
</template>

<style scoped>
.appid-link {
  font-family: var(--mono);
  font-size: 12px;
  color: var(--accent);
  text-decoration: none;
  cursor: pointer;
}
.appid-link:hover { text-decoration: underline; }
</style>
