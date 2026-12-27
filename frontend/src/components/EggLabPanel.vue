<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { GetCacheStats } from '../../wailsjs/go/main/App'
import { pageLabel } from '../utils/errorLog.js'
import {
  egg, openEgg, closeEgg, setLabNav, setEggPinned, visibleLabItems, pickFlavor,
  readStats, topPages, formatRun, formatBytes, localStorageBytes,
  APP_VERSION, APP_BUILD_TIME,
} from '../utils/egg.js'
import Icon from './Icon.vue'

const KONAMI_KEYS = ['ArrowUp', 'ArrowUp', 'ArrowDown', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'ArrowLeft', 'ArrowRight', 'b', 'a', 'Enter']
const KONAMI_GLYPHS = ['↑', '↑', '↓', '↓', '←', '→', '←', '→', 'B', 'A', '↵']

const props = defineProps({ accounts: { type: Array, default: () => [] } })
const emit = defineEmits(['unpin'])

const snap = readStats()
const popular = topPages(snap.pages).map(([id, n]) => `${pageLabel(id) || id} ${n}`).join(' · ')
const gameTotal = computed(() => props.accounts.reduce((sum, a) => sum + (Number(a.gameCount) || 0), 0))
const labItems = computed(() => visibleLabItems())
const browserSize = formatBytes(localStorageBytes())
const disk = ref('正在读取…')
const konamiStep = ref(0)

function nextFlavor() {
  egg.flavor = pickFlavor()
}

function unpinLab() {
  setEggPinned(false)
  emit('unpin')
}

function onKeyProgress(e) {
  if (egg.adultUnlock) return
  const k = e.key.length === 1 ? e.key.toLowerCase() : e.key
  if (k === KONAMI_KEYS[konamiStep.value]) {
    konamiStep.value += 1
    if (konamiStep.value >= KONAMI_KEYS.length) konamiStep.value = 0
  } else {
    konamiStep.value = k === KONAMI_KEYS[0] ? 1 : 0
  }
}

onMounted(async () => {
  openEgg()
  window.addEventListener('keydown', onKeyProgress)
  try {
    const s = await GetCacheStats()
    disk.value = `商店 ${s.store} · 愿望单 ${s.wishlist} · 评测 ${s.review} · 标签 ${s.genre} · 浏览 ${s.browse ?? 0}`
  } catch {
    disk.value = '磁盘条数暂不可用'
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeyProgress)
  closeEgg()
})
</script>

<template>
  <section class="lab-banner">
    <div class="lab-banner-top">
      <div class="lab-quote-box">
        <span class="d-pill" :class="{ coral: egg.adultUnlock }" style="padding: 4px 10px">
          {{ egg.adultUnlock ? 'LAB TIER II · 完整解锁' : 'LAB TIER I · 隐藏实验室' }}
        </span>
        <span class="lab-quote-text">「{{ egg.flavor || '库比钱包先空。' }}」</span>
        <button class="d-head-btn" style="height: 30px" @click="nextFlavor">换一句</button>
      </div>
      <div style="display: flex; align-items: center; gap: 10px">
        <span class="mono" style="font-size: 12px; color: var(--d-text-muted)">v{{ APP_VERSION }} · {{ APP_BUILD_TIME }}</span>
        <button class="d-head-btn" style="height: 30px" @click="unpinLab">从侧栏隐藏</button>
      </div>
    </div>

    <div class="lab-kpis">
      <div class="lab-kpi"><strong>{{ snap.queries }} 次</strong><span>本机累计查询</span></div>
      <div class="lab-kpi"><strong>{{ snap.enrich }} 次</strong><span>价格与好评补全</span></div>
      <div class="lab-kpi"><strong>{{ formatRun(snap.runMs) }}</strong><span>累计运行陪伴 · {{ gameTotal }} 款游戏</span></div>
      <div class="lab-kpi"><strong>{{ browserSize }}</strong><span>{{ disk }}</span></div>
    </div>
    <div v-if="popular" style="font-size: 12px; color: var(--d-text-muted)">最常使用：{{ popular }}</div>
  </section>

  <div class="d-space-head">
    <h1 style="font-size: 17px">实验功能画廊</h1>
    <p>拨动开关后，对应的实验检索页签将直接同级平铺到「发现与小工具」顶栏，点开即直达检索画面。</p>
  </div>

  <section class="lab-cards">
    <div v-for="item in labItems" :key="item.id" class="lab-card" :class="{ on: !!egg.labNav[item.id] }">
      <div class="lab-card-top">
        <span class="lab-ico" :class="{ coral: !!item.secret }">
          <Icon :name="item.icon || 'flask'" :size="18" />
        </span>
        <label class="lab-toggle" :aria-label="item.label">
          <input type="checkbox" :checked="!!egg.labNav[item.id]" @change="setLabNav(item.id, $event.target.checked)" />
          <span class="lab-toggle-track" />
        </label>
      </div>
      <div>
        <strong style="color: var(--d-text-strong); font-size: 14.5px">{{ item.label.replace(/^实验[\u2011-]/, '') }}</strong>
        <div style="font-size: 12.5px; color: var(--d-text-muted); margin-top: 4px">
          {{ item.secret ? 'Ⅱ 级解锁的可选专题目录与检索工具。' : '支持按价格、语言、商品类型与标签组合筛选 Steam 商店。' }}
        </div>
      </div>
      <div style="margin-top: auto; display: flex; justify-content: space-between; align-items: center">
        <span class="d-pill" :class="{ coral: !!item.secret }">{{ item.secret ? 'Ⅱ 级秘密目录' : 'Ⅰ 级默认实验' }}</span>
        <span :style="{ fontSize: '12px', fontWeight: 600, color: egg.labNav[item.id] ? 'var(--d-accent)' : 'var(--d-text-dim)' }">
          {{ egg.labNav[item.id] ? '已启用' : '未启用' }}
        </span>
      </div>
    </div>

    <div v-if="!egg.adultUnlock" class="konami-lock">
      <div>
        <strong style="color: var(--d-text-strong); font-size: 14.5px">Ⅱ 级通道已锁定</strong>
        <div style="font-size: 12.5px; color: var(--d-text-muted); margin-top: 2px">你懂的，老规矩。</div>
      </div>
      <div class="keycap-row">
        <span v-for="(g, idx) in KONAMI_GLYPHS" :key="idx" class="keycap" :class="{ lit: idx < konamiStep }">
          {{ idx < konamiStep ? g : '?' }}
        </span>
      </div>
    </div>
  </section>
</template>

<style scoped>
.lab-banner {
  border-radius: var(--d-r-lg);
  background: linear-gradient(125deg, var(--d-surface) 0%, var(--d-accent-soft) 100%);
  border: 1px solid var(--d-accent-border);
  box-shadow: var(--d-shadow-card), var(--d-inner-glow);
  padding: 18px 22px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.lab-banner-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
}
.lab-quote-box { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
.lab-quote-text { font: 700 18px/1.3 var(--font); color: var(--d-text-strong); }
.lab-kpis { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 10px; }
.lab-kpi {
  padding: 10px 12px;
  border-radius: var(--d-r-md);
  background: var(--d-surface);
  border: 1px solid var(--d-border);
}
.lab-kpi strong { display: block; font: 700 16px/1.2 var(--mono); color: var(--d-text-strong); }
.lab-kpi span { display: block; font-size: 12px; color: var(--d-text-muted); margin-top: 2px; }

.lab-cards { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 14px; }
.lab-card {
  border-radius: var(--d-r-md);
  background: var(--d-surface);
  border: 1px solid var(--d-border);
  box-shadow: var(--d-shadow-card), var(--d-inner-glow);
  padding: 15px 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  transition: border-color 150ms;
}
.lab-card.on {
  border-color: var(--d-accent-border);
  background: linear-gradient(180deg, var(--d-surface) 60%, var(--d-accent-soft) 100%);
}
.lab-card-top { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.lab-ico {
  width: 36px;
  height: 36px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  background: var(--d-accent-soft);
  color: var(--d-accent);
}
.lab-ico.coral { background: var(--d-coral-bg); color: var(--d-coral); }

.lab-toggle { position: relative; width: 40px; height: 22px; flex: none; cursor: pointer; }
.lab-toggle input { opacity: 0; width: 0; height: 0; }
.lab-toggle-track {
  position: absolute;
  inset: 0;
  border-radius: 99px;
  background: var(--d-border-strong);
  transition: background-color 180ms;
}
.lab-toggle-track::after {
  content: "";
  position: absolute;
  left: 3px;
  top: 3px;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: #fff;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.22);
  transition: transform 180ms cubic-bezier(0.22, 1, 0.36, 1);
}
.lab-toggle input:checked + .lab-toggle-track { background: var(--d-accent); }
.lab-toggle input:checked + .lab-toggle-track::after { transform: translateX(18px); }

.konami-lock {
  grid-column: span 2;
  border-radius: var(--d-r-md);
  border: 1px dashed var(--d-border-strong);
  background: var(--d-surface-soft);
  padding: 16px 18px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 12px;
}
.keycap-row { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.keycap {
  min-width: 28px;
  height: 28px;
  padding: 0 7px;
  border-radius: 6px;
  background: var(--d-surface);
  border: 1px solid var(--d-border-strong);
  box-shadow: 0 2px 0 var(--d-border-strong);
  font: 700 12px/26px var(--mono);
  text-align: center;
  color: var(--d-text-muted);
  transition: all 140ms;
}
.keycap.lit {
  background: var(--d-accent);
  border-color: var(--d-accent);
  color: var(--d-on-accent);
  box-shadow: 0 2px 10px var(--d-accent-soft);
  transform: translateY(-1px);
}

@media (max-width: 960px) {
  .lab-kpis { grid-template-columns: repeat(2, 1fr); }
  .lab-cards { grid-template-columns: 1fr; }
  .konami-lock { grid-column: auto; }
}
</style>
