<script setup>
import { computed, ref, watch } from 'vue'
import SteamIdSource from './SteamIdSource.vue'
import { GetSteamLevel } from '../../wailsjs/go/main/App'
import { mapSteamError } from '../utils/errorMapper.js'
import { cardSetsNeeded, levelFromTotalXp, lookupByLevel, MAX_TARGET_LEVEL, XP_PER_SET, xpFromZero } from '../utils/steamLevel.js'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  activeId: { type: String, default: '' },
})
const modes = { upgrade: '升级计算', byLevel: '等级查经验', byXp: '经验查等级' }
const maxXp = xpFromZero(MAX_TARGET_LEVEL)
const mode = ref('upgrade')
const current = ref('')
const target = ref('')
const level = ref('')
const totalXp = ref('')
const useAccount = ref(false)
const sidRef = ref(null)
const source = ref('account')
const accountId = ref('')
const manualId = ref('')
const accountLevel = ref(null)
const loading = ref(false)
const error = ref('')
let generation = 0

const steamId = computed(() => sidRef.value?.steamId() || '')
watch(() => props.activeId, id => {
  accountId.value = props.accounts.some(a => a.id === id) ? id : (props.accounts[0]?.id || '')
})

// 等选择器更新后再查询，切换来源或计算模式时丢弃旧请求。
watch([steamId, source, useAccount, mode], () => {
  generation++
  loading.value = false
  error.value = ''
  accountLevel.value = null
  if (mode.value === 'upgrade' && useAccount.value && source.value === 'account' && steamId.value) loadLevel()
}, { flush: 'post' })

async function loadLevel() {
  const sid = steamId.value
  error.value = sidRef.value.validate()
  if (error.value) return
  const request = ++generation
  loading.value = true
  accountLevel.value = null
  try {
    const dto = await GetSteamLevel(sid)
    if (request !== generation) return
    if ((dto.steamId && dto.steamId !== sid) || !Number.isInteger(dto.playerLevel) || dto.playerLevel < 0) {
      error.value = '未取得有效的账号等级，请刷新重试。'
      return
    }
    accountLevel.value = dto.playerLevel
  } catch (e) {
    if (request === generation) error.value = mapSteamError(e)
  } finally {
    if (request === generation) loading.value = false
  }
}

function reset() {
  if (mode.value === 'byLevel') level.value = ''
  else if (mode.value === 'byXp') totalXp.value = ''
  else {
    current.value = target.value = manualId.value = accountId.value = ''
    useAccount.value = false
    source.value = 'account'
  }
}

const valid = (n, max = MAX_TARGET_LEVEL) => Number.isInteger(n) && n >= 0 && n <= max
const result = computed(() => {
  if (mode.value === 'byLevel') {
    if (level.value === '') return null
    if (!valid(level.value)) return { error: `请输入 0 到 ${MAX_TARGET_LEVEL} 之间的整数等级。` }
    const info = lookupByLevel(level.value)
    return { level: info.level, lines: [
      ['所属档位', info.band, ''], ['本级所需', info.xpThisLevel, '经验'],
      ['累计所需', info.xpFromZero, '经验'], ['从零合成', info.cardSets, '套卡牌'],
    ] }
  }
  if (mode.value === 'byXp') {
    if (totalXp.value === '') return null
    if (!valid(totalXp.value, maxXp)) return { error: `请输入 0 到 ${maxXp} 之间的整数经验值。` }
    const info = levelFromTotalXp(totalXp.value)
    return {
      level: info.level, target: Math.min(info.level + 1, MAX_TARGET_LEVEL),
      progress: info.xpForThisLevel ? info.intoLevel / info.xpForThisLevel : 1,
      lines: [['本级已有', info.intoLevel, '经验'], ['下级还需', info.xpToNext, '经验'], ['合成徽章', info.setsToNext, '套卡牌']],
    }
  }
  const from = useAccount.value ? accountLevel.value : current.value
  const to = target.value
  if (from == null || from === '' || to === '') return null
  if (!valid(from) || !valid(to) || to <= from) {
    return { error: `目标等级须高于当前等级，两项都应为 0 到 ${MAX_TARGET_LEVEL} 之间的整数。` }
  }
  const earned = xpFromZero(from)
  const goal = xpFromZero(to)
  const need = goal - earned
  return { level: from, target: to, progress: earned / goal, lines: [
    ['升级还需', need, '经验'], ['合成徽章', cardSetsNeeded(need), '套卡牌'], ['目标累计', goal, '经验'],
  ] }
})
</script>

<template>
  <section class="paper chapter insert folio right-page inline levelcalc" id="tool-reader" aria-labelledby="level-title">
    <div class="paperhead"><h2 id="level-title">等级经验</h2></div>
    <div class="drawer reader calc">
      <div class="choices" role="group" aria-label="计算模式">
        <button v-for="(label, key) in modes" :key="key" :aria-pressed="mode === key" @click="mode = key">{{ label }}</button>
      </div>
      <template v-if="mode === 'upgrade'">
        <form v-if="useAccount" @submit.prevent="loadLevel">
          <SteamIdSource ref="sidRef" :accounts="accounts" :active-id="activeId"
            v-model:source="source" v-model:account-id="accountId" v-model:manual-id="manualId" />
          <div class="request"><small>Key 仅在后端使用</small>
            <button type="submit" :disabled="loading">{{ loading ? '正在获取等级…' : source === 'manual' ? '获取等级' : '刷新' }}</button>
          </div>
          <p v-if="error" role="alert">{{ error }}</p>
        </form>
        <div class="fields">
          <label>当前等级
            <input v-if="useAccount" readonly :value="accountLevel" placeholder="待获取" />
            <input v-else v-model="current" type="number" min="0" :max="MAX_TARGET_LEVEL" />
          </label>
          <label>目标等级<input v-model="target" type="number" min="1" :max="MAX_TARGET_LEVEL" /></label>
        </div>
      </template>
      <label v-else-if="mode === 'byLevel'">等级<input v-model="level" type="number" min="0" :max="MAX_TARGET_LEVEL" /></label>
      <label v-else>总经验<input v-model="totalXp" type="number" min="0" :max="maxXp" /></label>
      <div aria-live="polite" aria-atomic="true">
        <p v-if="result?.error" role="alert">{{ result.error }}</p>
        <template v-else-if="result">
          <div class="milestone">
            <strong class="seal">{{ result.level }}</strong>
            <template v-if="result.target != null">
              <progress :value="result.progress" max="1" aria-label="经验进度"></progress>
              <strong class="seal">{{ result.target }}</strong>
            </template>
          </div>
          <p v-if="result.progress != null" class="fraction">{{ mode === 'byXp' ? '本级经验' : '目标累计经验' }} · {{ Math.floor(result.progress * 100) }}%</p>
          <div v-for="[title, value, unit] in result.lines" :key="title" class="numbers">
            <span>{{ title }}</span><b>{{ value.toLocaleString('zh-CN') }} {{ unit }}</b>
          </div>
        </template>
      </div>
    </div>
    <footer>
      <small>每套卡牌 {{ XP_PER_SET }} 经验</small>
      <button @click="reset">重置</button>
      <button v-if="mode === 'upgrade'" @click="useAccount = !useAccount">{{ useAccount ? '手动填写等级' : '使用账号等级' }}</button>
    </footer>
  </section>
</template>

<style scoped>
.levelcalc { min-width: 0; min-height: 0; --quiet: color-mix(in srgb, var(--ink) 79%, var(--paper)); }
.calc {
  overflow: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
  padding-right: clamp(5px, .78vw, 12px);
  font-size: var(--fine);
}
.choices, .fields, .calc :deep(.sid-src) { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
.choices { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 4px; }
.choices button {
  min-height: 44px;
  font-size: clamp(13px, calc(1.25 * var(--unit)), 18px);
  font-weight: 650;
  justify-content: center;
  border-bottom: 2px solid var(--rule);
}
.choices button[aria-pressed=true] {
  border-color: var(--page-accent);
  background: color-mix(in srgb, var(--gold) 20%, transparent);
}
.calc button:hover:not(:disabled) { background: var(--hover); }
.calc button:disabled { color: var(--quiet); cursor: wait; }
.calc :deep(label) { display: grid; min-width: 0; gap: 6px; margin-block: 6px; }
.calc :deep(:is(input, select, .as-trigger)) {
  min-width: 0;
  width: 100%;
  height: 44px;
  padding-inline: 12px;
  font: inherit;
  color: var(--ink);
  background-color: color-mix(in srgb, var(--paper) 72%, var(--ivory));
  border: 1px solid var(--line);
  border-radius: 6px;
}
.calc :deep(select) {
  padding-right: 28px;
}
.levelcalc :deep(:focus-visible) { outline: 2px solid var(--pine); outline-offset: -3px; }
.request, .numbers, .milestone { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.request button, .calc [role=alert] { color: var(--page-accent); min-height: 44px; overflow-wrap: anywhere; }
.milestone { justify-content: center; gap: 10px; margin: 1.25vh 0; }
.seal {
  display: grid;
  place-items: center;
  border: 3px double var(--pine);
  border-radius: 50%;
  background: var(--memo);
  color: var(--pine);
  width: clamp(64px, 10vh, 96px);
  aspect-ratio: 1;
  font: 700 clamp(18px, 2.7vh, 28px) var(--num);
  box-shadow: inset 0 0 0 3px var(--paper);
}
progress {
  width: 44%;
  height: 10px;
  appearance: none;
  -webkit-appearance: none;
  border: none;
  border-radius: 999px;
  overflow: hidden;
  background: var(--rule);
}
progress::-webkit-progress-bar {
  background: var(--rule);
  border-radius: 999px;
}
progress::-webkit-progress-value {
  background: var(--pine);
  border-radius: 999px;
}
progress::-moz-progress-bar {
  background: var(--pine);
  border-radius: 999px;
}
.fraction { text-align: center; padding-bottom: 12px; }
.numbers { padding-block: 4px; border-bottom: 1px solid var(--rule); line-height: 1.4; }
.numbers b, .fraction { color: var(--pine); font-weight: 700; font-variant-numeric: tabular-nums; }
.levelcalc footer small, .request small { color: var(--quiet); font-size: var(--fine); }
@media (max-width: 1000px) {
  .choices { gap: 1px; }
  .choices button, .levelcalc footer button, .levelcalc footer small { font-size: 13px; padding-inline: 2px; }
  .calc :deep(.sid-src) { grid-template-columns: minmax(0, 1fr); gap: 0; }
}
</style>
