<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { GetCacheStats } from '../../wailsjs/go/main/App'
import { useEscapeTick } from '../composables/useAppConfirm.js'
import { pageLabel } from '../utils/errorLog.js'
import {
  egg, closeEgg, setLabNav,
  readStats, topPages, formatRun, formatBytes, localStorageBytes,
  APP_VERSION, APP_BUILD_TIME, visibleLabItems,
} from '../utils/egg.js'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
})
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

const labItems = computed(() => visibleLabItems())
const sparks = Array.from({ length: 24 }, (_, i) => ({
  a: `${i * 15}deg`,
  d: `${(i % 6) * 35}ms`,
  c: i % 3 === 0 ? '#ff2bd6' : i % 3 === 1 ? '#66c0f4' : '#ffe66d',
}))
watch(escapeTick, () => { if (egg.open) closeEgg() })
watch(() => egg.open, (on) => { if (on) refresh() })
onMounted(() => { if (egg.open) refresh() })

async function refresh() {
  snap.value = readStats()
  let disk = '磁盘条数暂不可用'
  try {
    const s = await GetCacheStats()
    disk = `商店 ${s.store} · 愿望单 ${s.wishlist} · 评测 ${s.review} · 标签 ${s.genre} · 浏览 ${s.browse || 0}`
  } catch { /* ignore */ }
  cacheLine.value = `${formatBytes(localStorageBytes())}（浏览器） · ${disk}`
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
          <h4>实验性功能</h4>
          <label v-for="it in labItems" :key="it.id" class="sw">
            <input type="checkbox" :checked="!!egg.labNav[it.id]" @change="setLabNav(it.id, $event.target.checked)" />
            {{ it.label }}
          </label>
          <p class="hint">勾选后侧栏「全局游戏工具」会出现对应菜单</p>
        </section>
        <section class="block meta">
          <p>v{{ APP_VERSION }} · {{ APP_BUILD_TIME }}</p>
          <p>{{ egg.flavor }}</p>
        </section>
      </aside>
    </div>
    <div v-if="egg.celebrate" :key="egg.fxGen" class="egg-fx" aria-hidden="true">
      <div class="egg-fx-grid" />
      <div class="egg-fx-scan" />
      <div class="egg-fx-flash" />
      <div class="egg-fx-ring" style="--d: 0ms" />
      <div class="egg-fx-ring mag" style="--d: 90ms" />
      <div class="egg-fx-ring" style="--d: 180ms" />
      <span
        v-for="(s, i) in sparks"
        :key="i"
        class="egg-fx-spark"
        :style="{ '--a': s.a, '--d': s.d, '--c': s.c }"
      />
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
.hint { margin: 0; font-size: 11px; color: var(--muted); }
.meta { color: var(--muted); font-size: 11px; }
.meta p { margin: 0; line-height: 1.45; }

.egg-fx {
  position: fixed;
  inset: 0;
  z-index: 200;
  pointer-events: none;
  overflow: hidden;
}
.egg-fx-grid {
  position: absolute;
  inset: -20%;
  background-image:
    linear-gradient(rgba(102, 192, 244, 0.16) 1px, transparent 1px),
    linear-gradient(90deg, rgba(255, 43, 214, 0.1) 1px, transparent 1px);
  background-size: 42px 42px;
  mix-blend-mode: screen;
  animation: egg-grid 2.6s ease-out both;
}
.egg-fx-scan {
  position: absolute;
  left: -10%;
  right: -10%;
  height: 22%;
  background: linear-gradient(180deg, transparent, rgba(102, 192, 244, 0.42), transparent);
  animation: egg-scan 2.6s cubic-bezier(.2,.7,.2,1) both;
}
.egg-fx-flash {
  position: absolute;
  inset: 0;
  background: radial-gradient(circle at 50% 48%, rgba(255,255,255,.9) 0%, rgba(102,192,244,.45) 16%, transparent 52%);
  animation: egg-flash 2.6s ease-out both;
}
.egg-fx-ring {
  position: absolute;
  left: 50%;
  top: 50%;
  width: 48px;
  height: 48px;
  margin: -24px 0 0 -24px;
  border: 3px solid #66c0f4;
  border-radius: 50%;
  box-shadow: 0 0 18px #66c0f4, inset 0 0 12px rgba(102, 192, 244, 0.5);
  animation: egg-shock 1.15s cubic-bezier(.08,.8,.15,1) both;
  animation-delay: var(--d, 0ms);
}
.egg-fx-ring.mag {
  border-color: #ff2bd6;
  box-shadow: 0 0 18px #ff2bd6, inset 0 0 12px rgba(255, 43, 214, 0.45);
}
.egg-fx-spark {
  position: absolute;
  left: 50%;
  top: 50%;
  width: 7px;
  height: 7px;
  margin: -3px 0 0 -3px;
  border-radius: 50%;
  background: var(--c, #66c0f4);
  box-shadow: 0 0 10px var(--c, #66c0f4);
  animation: egg-spark 0.95s cubic-bezier(.1,.75,.2,1) both;
  animation-delay: var(--d, 0ms);
}
@keyframes egg-grid {
  0% { opacity: 0; transform: perspective(700px) rotateX(62deg) scale(1.45); }
  16% { opacity: 0.75; }
  100% { opacity: 0; transform: perspective(700px) rotateX(0deg) scale(1); }
}
@keyframes egg-scan {
  0% { top: -28%; opacity: 0; }
  10% { opacity: 1; }
  100% { top: 108%; opacity: 0; }
}
@keyframes egg-flash {
  0% { opacity: 0; }
  6% { opacity: 1; }
  22% { opacity: 0.18; }
  100% { opacity: 0; }
}
@keyframes egg-shock {
  0% { transform: scale(0.15); opacity: 1; }
  100% { transform: scale(32); opacity: 0; }
}
@keyframes egg-spark {
  0% { transform: rotate(var(--a)) translateY(0) scale(1.2); opacity: 1; }
  100% { transform: rotate(var(--a)) translateY(-46vh) scale(0.15); opacity: 0; }
}
@media (prefers-reduced-motion: reduce) {
  .egg-fx-grid, .egg-fx-scan, .egg-fx-ring, .egg-fx-spark { animation-duration: 0.01ms !important; animation-iteration-count: 1 !important; }
  .egg-fx-flash { animation: egg-flash 0.4s ease-out both; }
}
</style>
