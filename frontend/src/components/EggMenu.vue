<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { GetCacheStats } from '../../wailsjs/go/main/App'
import { useEscapeTick } from '../composables/useAppConfirm.js'
import { pageLabel } from '../utils/errorLog.js'
import {
  egg, closeEgg, setLabNav, setNoGap, setDebug, pickRandomOwned,
  readStats, topPages, formatRun, formatBytes, localStorageBytes,
  APP_VERSION, APP_BUILD_TIME, LAB_NAV_ITEMS,
} from '../utils/egg.js'
import { openStoreApp } from '../utils/compareFormat.js'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
})
const emit = defineEmits(['navigate', 'toast'])
const escapeTick = useEscapeTick()
const cacheLine = ref('—')
const snap = ref(readStats())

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

function goBrowse() {
  closeEgg()
  emit('navigate', 'storebrowse')
}

function goRandom() {
  const g = pickRandomOwned(props.accounts)
  if (!g) {
    emit('toast', '没有可推荐的已缓存游戏库')
    return
  }
  closeEgg()
  openStoreApp(g.appId)
  emit('toast', g.name || `AppID ${g.appId}`)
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
          <h4>实验性功能（需重启界面生效）</h4>
          <label v-for="it in LAB_NAV_ITEMS" :key="it.id" class="sw">
            <input type="checkbox" :checked="!!egg.labNav[it.id]" @change="setLabNav(it.id, $event.target.checked)" />
            {{ it.label }}
          </label>
          <p class="hint">修改后重启界面生效</p>
        </section>
        <section class="block actions">
          <button type="button" class="btn" @click="goRandom">随机推荐</button>
          <button type="button" class="btn" @click="goBrowse">商店浏览</button>
        </section>
        <section class="block">
          <h4>调试</h4>
          <label class="sw">
            <input type="checkbox" :checked="egg.noGapEnrich" @change="setNoGap($event.target.checked)" />
            无间隔补全
          </label>
          <label class="sw">
            <input type="checkbox" :checked="egg.debugMode" @change="setDebug($event.target.checked)" />
            调试模式
          </label>
        </section>
        <section class="block meta">
          <p>v{{ APP_VERSION }} · {{ APP_BUILD_TIME }}</p>
          <p>{{ egg.flavor }}</p>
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
.block h4 { margin: 0 0 2px; font-size: 12px; font-weight: 700; color: var(--text); }
.row { display: flex; justify-content: space-between; gap: 12px; font-size: 12px; color: var(--muted); }
.row b { color: var(--text); font-weight: 600; text-align: right; overflow: hidden; text-overflow: ellipsis; }
.sw { display: flex; align-items: center; gap: 8px; font-size: 13px; color: var(--text); cursor: pointer; }
.btn { align-self: flex-start; padding: 6px 12px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface-2); font-size: 12px; }
.actions { flex-direction: row; flex-wrap: wrap; gap: 8px; }
.hint { margin: 0; font-size: 11px; color: var(--muted); }
.meta { color: var(--muted); font-size: 11px; }
.meta p { margin: 0; line-height: 1.45; }
</style>
