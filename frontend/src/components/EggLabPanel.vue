<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { GetCacheStats } from '../../wailsjs/go/main/App'
import { pageLabel } from '../utils/errorLog.js'
import {
  egg, setLabNav,
  readStats, topPages, formatRun, formatBytes, localStorageBytes,
  APP_VERSION, APP_BUILD_TIME, visibleLabItems, labNavGroup,
} from '../utils/egg.js'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  flavor: { type: String, default: '' },
  embedded: { type: Boolean, default: false },
})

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
const toolLabItems = computed(() => labItems.value.filter(i => labNavGroup(i) !== 'adult'))
const adultLabItems = computed(() => labItems.value.filter(i => labNavGroup(i) === 'adult'))

async function refresh() {
  snap.value = readStats()
  let disk = '磁盘条数暂不可用'
  try {
    const s = await GetCacheStats()
    disk = `商店 ${s.store} · 愿望单 ${s.wishlist} · 评测 ${s.review} · 标签 ${s.genre} · 浏览 ${s.browse || 0}`
  } catch { /* ignore */ }
  cacheLine.value = `${formatBytes(localStorageBytes())}（浏览器） · ${disk}`
}

watch(() => egg.open, (on) => { if (on) refresh() })
onMounted(refresh)
defineExpose({ refresh })
</script>

<template>
  <div class="lab-panel" :class="{ embedded }">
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
      <label v-for="it in toolLabItems" :key="it.id" class="sw">
        <input type="checkbox" :checked="!!egg.labNav[it.id]" @change="setLabNav(it.id, $event.target.checked)" />
        {{ it.label }}
      </label>
      <p class="hint">勾选后出现在侧栏「全局游戏工具」</p>
    </section>
    <section v-if="adultLabItems.length" class="block">
      <h4>成人内容</h4>
      <label v-for="it in adultLabItems" :key="it.id" class="sw">
        <input type="checkbox" :checked="!!egg.labNav[it.id]" @change="setLabNav(it.id, $event.target.checked)" />
        {{ it.label }}
      </label>
      <p class="hint">勾选后出现在侧栏「成人内容」，需已解锁双重彩蛋</p>
    </section>
    <section class="block meta">
      <p>v{{ APP_VERSION }} · {{ APP_BUILD_TIME }}</p>
      <p v-if="flavor">{{ flavor }}</p>
    </section>
  </div>
</template>

<style scoped>
.lab-panel { display: flex; flex-direction: column; }
.block { padding: 12px 14px; border-bottom: 1px solid var(--border); display: flex; flex-direction: column; gap: 8px; }
.block:last-child { border-bottom: none; }
.block h4 { margin: 0 0 2px; font-size: 12px; font-weight: 700; color: var(--text); }
.row { display: flex; justify-content: space-between; gap: 12px; font-size: 12px; color: var(--muted); }
.row b { color: var(--text); font-weight: 600; text-align: right; overflow: hidden; text-overflow: ellipsis; }
.sw { display: flex; align-items: center; gap: 8px; font-size: 13px; color: var(--text); cursor: pointer; }
.hint { margin: 0; font-size: 11px; color: var(--muted); }
.meta { color: var(--muted); font-size: 11px; }
.meta p { margin: 0; line-height: 1.45; }
.embedded .block { padding: 10px 0; }
.embedded .block:first-child { padding-top: 4px; }
</style>
