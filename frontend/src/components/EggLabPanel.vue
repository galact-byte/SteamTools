<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { GetCacheStats } from '../../wailsjs/go/main/App'
import { pageLabel } from '../utils/errorLog.js'
import {
  egg, openEgg, closeEgg, setLabNav, visibleLabItems,
  readStats, topPages, formatRun, formatBytes, localStorageBytes,
  APP_VERSION, APP_BUILD_TIME,
} from '../utils/egg.js'
import Icon from './Icon.vue'

const props = defineProps({ accounts: { type: Array, default: () => [] } })
const snap = readStats()
const popular = topPages(snap.pages).map(([id, n]) => `${pageLabel(id) || id} ${n}`).join(' · ')
const gameTotal = computed(() => props.accounts.reduce((sum, a) => sum + (Number(a.gameCount) || 0), 0))
const labItems = computed(() => visibleLabItems())
const browserSize = formatBytes(localStorageBytes())
const disk = ref('正在读取…')

onMounted(async () => {
  openEgg()
  try {
    const s = await GetCacheStats()
    disk.value = `商店 ${s.store} · 愿望单 ${s.wishlist} · 评测 ${s.review} · 标签 ${s.genre} · 浏览 ${s.browse ?? 0}`
  } catch {
    disk.value = '磁盘条数暂不可用'
  }
})
onBeforeUnmount(closeEgg)
</script>

<template>
  <section class="paper chapter insert left-page lab">
    <div class="paperhead"><h1>隐藏实验室</h1><Icon name="flask" :size="24" /></div>
    <div class="note" tabindex="0" aria-label="本机统计">
      <div class="entryline"><span>累计查询</span><b>{{ snap.queries }} 次</b></div>
      <div class="entryline"><span>数据补全</span><b>{{ snap.enrich }} 次</b></div>
      <div class="entryline"><span>本地缓存</span><b class="lab-cache">{{ browserSize }}（浏览器）<br>{{ disk }}</b></div>
      <div class="entryline"><span>全部账号游戏</span><b>{{ gameTotal }} 款</b></div>
      <div class="entryline"><span>累计运行</span><b>{{ formatRun(snap.runMs) }}</b></div>
      <div class="entryline"><span>常用功能</span><b>{{ popular || '—' }}</b></div>
      <p class="lab-memo">{{ egg.flavor }}</p>
    </div>
    <footer>v{{ APP_VERSION }} · {{ APP_BUILD_TIME }}</footer>
  </section>
  <section class="paper chapter insert right-page lab">
    <div class="paperhead"><h2>实验目录</h2><span>{{ egg.adultUnlock ? 'Ⅱ' : 'Ⅰ' }}</span></div>
    <div class="note">
      <label v-for="item in labItems" :key="item.id" class="entryline lab-switch">
        <span><Icon name="flask" />{{ item.label.replace(/^实验‑/, '') }}</span>
        <input type="checkbox" :checked="!!egg.labNav[item.id]" @change="setLabNav(item.id, $event.target.checked)" />
      </label>
      <p class="lab-memo">勾选后，可在「工具」找到对应的实验功能。</p>
    </div>
    <footer></footer>
  </section>
</template>

<style scoped>
.lab .entryline > span { flex-shrink: 0; }
.lab-cache { word-break: keep-all; text-wrap: balance; }
@media (max-height: 680px) {
  .lab.left-page .entryline { min-height: 38px; }
  .lab .lab-memo { margin-top: 8px; padding: 8px 12px; }
}
.lab-switch, .lab-switch input { cursor: pointer; }
.lab-switch:hover { background: var(--hover); }
.lab-switch input { margin-inline: 12px; }
.lab-memo {
  margin: 12px 0 0;
  padding: 12px 16px;
  background: var(--memo);
  border-left: 3px solid var(--gold);
  font: 600 var(--fine)/1.6 var(--hand);
}
</style>
