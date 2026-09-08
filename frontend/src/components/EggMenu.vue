<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { GetCacheStats } from '../../wailsjs/go/main/App'
import { useEscapeTick } from '../composables/useAppConfirm.js'
import { pageLabel } from '../utils/errorLog.js'
import { openStoreApp } from '../utils/compareFormat.js'
import {
  egg, closeEgg, setPin, setRetro, setForceAppId,
  readStats, topPages, formatRun, formatBytes, localStorageBytes,
  pickRandomOwned, APP_VERSION, APP_BUILD_TIME,
} from '../utils/egg.js'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  activeId: { type: String, default: '' },
})
const emit = defineEmits(['toast', 'navigate'])
const escapeTick = useEscapeTick()
const cacheLine = ref('—')
const snap = ref(readStats())

const steamId = computed(() =>
  props.accounts.find(a => a.id === props.activeId)?.steamId || ''
)
const gameTotal = computed(() =>
  props.accounts.reduce((s, a) => s + (Number(a.gameCount) || 0), 0)
)
const topText = computed(() => {
  const rows = topPages(snap.value.pages)
  if (!rows.length) return '—'
  return rows.map(([id, n]) => `${pageLabel(id) || id} ${n}`).join(' · ')
})

watch(escapeTick, () => { if (egg.open) closeEgg() })
watch(() => egg.open, (on) => { if (on) refresh() })
onMounted(() => { if (egg.open) refresh() })

async function refresh() {
  snap.value = readStats()
  let disk = '磁盘条数暂不可用'
  try {
    const s = await GetCacheStats()
    disk = `商店 ${s.store} · 愿望单 ${s.wishlist} · 评测 ${s.review} · 标签 ${s.genre}`
  } catch { /* ignore */ }
  cacheLine.value = `${formatBytes(localStorageBytes())}（浏览器） · ${disk}`
}

function onRandom() {
  const g = pickRandomOwned(steamId.value)
  if (!g) {
    emit('toast', '当前账号还没有本地游戏库')
    return
  }
  openStoreApp(g.appId)
  emit('toast', g.name || `AppID ${g.appId}`)
}

function goBrowse() {
  closeEgg()
  emit('navigate', 'storebrowse')
}
</script>

<template>
  <Teleport to="body">
    <div v-if="egg.open" class="egg-root">
      <div class="egg-mask" @click="closeEgg" />
      <aside class="egg-card" @click.stop>
        <section class="block">
          <div class="row"><span>累计查询</span><b>{{ snap.queries }}</b></div>
          <div class="row"><span>累计补全</span><b>{{ snap.enrich }}</b></div>
          <div class="row"><span>本地缓存</span><b>{{ cacheLine }}</b></div>
          <div class="row"><span>账号总游戏数</span><b>{{ gameTotal }}</b></div>
          <div class="row"><span>累计运行</span><b>{{ formatRun(snap.runMs) }}</b></div>
          <div class="row"><span>常用功能</span><b>{{ topText }}</b></div>
        </section>
        <section class="block">
          <label class="sw"><input type="checkbox" :checked="egg.retro" @change="setRetro($event.target.checked)" /> 怀旧主题</label>
          <label class="sw"><input type="checkbox" :checked="egg.forceAppId" @change="setForceAppId($event.target.checked)" /> 强制显示 AppID</label>
          <button type="button" class="btn" @click="onRandom">随机推荐</button>
          <button type="button" class="btn" @click="goBrowse">商店浏览</button>
        </section>
        <section class="block meta">
          <p>v{{ APP_VERSION }} · {{ APP_BUILD_TIME }}</p>
          <p>{{ egg.flavor }}</p>
          <label class="sw pin"><input type="checkbox" :checked="egg.pin" @change="setPin($event.target.checked)" /> 保持显示实验功能入口</label>
        </section>
      </aside>
    </div>
  </Teleport>
</template>

<style scoped>
.egg-root { position: fixed; inset: 0; z-index: 80; pointer-events: none; }
.egg-mask { position: absolute; inset: 0; pointer-events: auto; }
.egg-card {
  pointer-events: auto;
  position: absolute;
  left: 16px;
  bottom: 16px;
  width: 320px;
  max-width: calc(100vw - 32px);
  border-radius: 12px;
  background: var(--surface);
  border: 1px solid var(--border);
  box-shadow: var(--shadow);
  overflow: hidden;
  animation: egg-in 0.18s ease-out;
}
@keyframes egg-in {
  from { transform: scale(0.94); opacity: 0; }
  to { transform: scale(1); opacity: 1; }
}
.block { padding: 12px 14px; border-bottom: 1px solid var(--border); display: flex; flex-direction: column; gap: 8px; }
.block:last-child { border-bottom: none; }
.row { display: flex; justify-content: space-between; gap: 12px; font-size: 12px; color: var(--muted); }
.row b { color: var(--text); font-weight: 600; text-align: right; overflow: hidden; text-overflow: ellipsis; }
.sw { display: flex; align-items: center; gap: 8px; font-size: 13px; color: var(--text); cursor: pointer; }
.btn { align-self: flex-start; padding: 6px 12px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface-2); font-size: 12px; }
.meta { color: var(--muted); font-size: 11px; }
.meta p { margin: 0; line-height: 1.45; }
.pin { margin-top: 4px; }
</style>
