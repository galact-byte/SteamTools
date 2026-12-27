<script setup>
import { computed, ref, watch } from 'vue'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import { GetAppDetails } from '../../wailsjs/go/main/App'
import { headerUrl, heroUrl, storePageUrl, hoursText, playedWhen } from '../utils/steamMedia.js'
import { ownedGamesFromCache } from '../utils/familyLibrary.js'

const REGIONS = [
  { cc: 'CN', label: '国区' },
  { cc: 'HK', label: '港区' },
  { cc: 'JP', label: '日区' },
  { cc: 'US', label: '美区' },
]

const props = defineProps({
  game: { type: Object, default: null },
  accounts: { type: Array, default: () => [] },
})

const emit = defineEmits(['close', 'open-achievements', 'toast'])

const regionPrices = ref({})
const loadingPrices = ref(false)

const ownersList = computed(() => {
  if (!props.game) return []
  const id = Number(props.game.appId)
  const found = []
  for (const acc of props.accounts || []) {
    const games = ownedGamesFromCache(acc.steamId)
    if (games.some(g => Number(g.appId) === id)) {
      found.push(acc.label || acc.steamName || acc.steamId)
    }
  }
  return found.length ? found : (props.game.owners || [])
})

watch(() => props.game?.appId, async (appId, _, onCleanup) => {
  regionPrices.value = {}
  loadingPrices.value = !!appId
  if (!appId) return
  let active = true
  onCleanup(() => { active = false })
  try {
    await Promise.all(REGIONS.map(async r => {
      try {
        const res = await GetAppDetails(String(appId), r.cc)
        const item = res?.items?.[0]
        if (active && item) {
          regionPrices.value = {
            ...regionPrices.value,
            [r.cc]: item.isFree ? '免费' : (item.price || '暂无'),
          }
        }
      } catch {
        if (active) regionPrices.value = { ...regionPrices.value, [r.cc]: '暂无' }
      }
    }))
  } finally {
    if (active) loadingPrices.value = false
  }
}, { immediate: true })

function openStore() {
  if (!props.game) return
  const url = storePageUrl(props.game.appId)
  try { BrowserOpenURL(url) } catch { window.open(url, '_blank', 'noopener,noreferrer') }
}
</script>

<template>
  <template v-if="game">
    <div class="d-drawer-mask" @click="emit('close')" />
    <aside class="d-drawer" aria-label="游戏详情与比价抽屉">
      <div class="d-drawer-head">
        <span class="mono" style="font-size: 12px; color: var(--d-text-dim)">STEAM APP · {{ game.appId }}</span>
        <button class="d-head-btn" style="height: 30px" @click="emit('close')">关闭</button>
      </div>

      <div style="aspect-ratio: 16 / 7.2; border-radius: 12px; overflow: hidden; border: 1px solid var(--d-border); background: #141c27">
        <img
          :src="heroUrl(game.appId)"
          :alt="game.displayName"
          style="width: 100%; height: 100%; object-fit: cover; display: block"
          @error="e => { if (!e.target.dataset.fb) { e.target.dataset.fb = '1'; e.target.src = headerUrl(game.appId) } }"
        />
      </div>

      <div>
        <div style="font-size: 20px; font-weight: 700; color: var(--d-text-strong); line-height: 1.25">{{ game.displayName }}</div>
        <div style="font-size: 13px; color: var(--d-text-muted); margin-top: 3px">
          {{ game.subName || game.name }}
          <span v-if="game.reviewScore"> · {{ game.reviewScore }} {{ game.reviewPct }}</span>
        </div>
      </div>

      <div class="d-drawer-card">
        <h4>游玩进度与多账号归属</h4>
        <div class="d-kv"><span>累计游玩时长</span><strong class="mono">{{ hoursText(game.playtimeForever) }}</strong></div>
        <div class="d-kv"><span>上次游玩</span><strong>{{ playedWhen(game.rtimeLastPlayed) }}</strong></div>
        <div class="d-kv"><span>本机拥有该游戏的账号</span><strong>{{ ownersList.join('、') || '当前账号' }}</strong></div>
      </div>

      <div class="d-drawer-card">
        <div style="display: flex; justify-content: space-between; align-items: center">
          <h4>跨区商店实时价对照</h4>
          <span v-if="loadingPrices" style="font-size: 11.5px; color: var(--d-text-dim)">查询中…</span>
        </div>
        <div style="display: grid; grid-template-columns: repeat(4, 1fr); gap: 8px">
          <div
            v-for="r in REGIONS"
            :key="r.cc"
            style="padding: 9px 5px; border-radius: 9px; background: var(--surface); border: 1px solid var(--d-border); text-align: center"
          >
            <small style="display: block; font-size: 11.5px; color: var(--d-text-muted)">{{ r.label }}</small>
            <b class="mono" style="display: block; margin-top: 2px; font-size: 13px; color: var(--d-text-strong)">
              {{ regionPrices[r.cc] || (loadingPrices ? '…' : '—') }}
            </b>
          </div>
        </div>
      </div>

      <div style="margin-top: auto; display: grid; gap: 8px">
        <button class="btn primary" style="height: 38px; justify-content: center" @click="emit('open-achievements', game.appId); emit('close')">
          查询本游戏成就进度
        </button>
        <button class="btn" style="height: 38px; justify-content: center" @click="openStore">
          在浏览器打开 Steam 商店页
        </button>
      </div>
    </aside>
  </template>
</template>
