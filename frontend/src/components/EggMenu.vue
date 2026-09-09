<script setup>
import { watch } from 'vue'
import { useEscapeTick } from '../composables/useAppConfirm.js'
import { egg, closeEgg } from '../utils/egg.js'
import EggLabPanel from './EggLabPanel.vue'

defineProps({
  accounts: { type: Array, default: () => [] },
})
const escapeTick = useEscapeTick()
const sparks = Array.from({ length: 24 }, (_, i) => ({
  a: `${i * 15}deg`,
  d: `${(i % 6) * 35}ms`,
  c: i % 3 === 0 ? '#ff2bd6' : i % 3 === 1 ? '#66c0f4' : '#ffe66d',
}))
watch(escapeTick, () => { if (egg.open) closeEgg() })
</script>

<template>
  <Teleport to="body">
    <div v-if="egg.open" class="egg-root">
      <div class="egg-mask" @click="closeEgg" />
      <aside class="egg-card" @click.stop>
        <p v-if="egg.pinned" class="pin-note">已固定到账号管理，可在该页随时开关</p>
        <EggLabPanel :accounts="accounts" :flavor="egg.flavor" />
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
.pin-note {
  margin: 0;
  padding: 8px 14px;
  font-size: 11px;
  color: var(--accent);
  border-bottom: 1px solid var(--border);
  background: var(--accent-soft);
}
@keyframes egg-in {
  from { transform: scale(0.94); opacity: 0; }
  to { transform: scale(1); opacity: 1; }
}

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
