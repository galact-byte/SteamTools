<script setup>
import { computed, reactive } from 'vue'
import { loadedCover } from '../utils/toolReader.js'
import { displayAppName } from '../utils/storePrices.js'

const props = defineProps({ game: { type: Object, required: true } })
const failed = reactive(new Set())
// 只复用本次会话已经加载过的图像，不为展架枚举 CDN 地址或向商店补查。
const image = computed(() => {
  const { appId, imgIconUrl, headerImage } = props.game
  const icon = imgIconUrl && `https://media.steampowered.com/steamcommunity/public/images/apps/${appId}/${imgIconUrl}.jpg`
  return [headerImage, icon].find(url => url && !failed.has(url) && loadedCover(url))
})
</script>

<template>
  <img v-if="image" :src="image" alt="" decoding="async" @error="failed.add(image)" />
  <span v-else class="art-fallback" :class="`print-${game.appId % 5}`" aria-hidden="true">
    <em>{{ displayAppName(game) }}</em>
  </span>
</template>

<style scoped>
.art-fallback {
  --tint: var(--pine);
  position: relative; isolation: isolate; display: grid; place-items: center; overflow: hidden;
  background: radial-gradient(circle at 76% 28%, var(--gold) 0 8%, transparent 8.5%),
    linear-gradient(145deg, transparent 48%, var(--tint) 49%),
    linear-gradient(30deg, var(--navy) 37%, transparent 38%), var(--blue);
  container-type: inline-size;
}
.print-1 { --tint: var(--cover); }
.print-2 { --tint: var(--leather); }
.print-3 { --tint: var(--accent); }
.print-4 { --tint: var(--navy); }
.art-fallback em {
  display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 3;
  max-width: 92%; overflow: hidden; white-space: normal; overflow-wrap: anywhere;
  font: bold italic clamp(10px, 10cqw, 34px)/1.1 var(--title); text-align: center;
  background: var(--paper); color: var(--ink); padding: 2% 5%; transform: rotate(-4deg);
}
</style>
