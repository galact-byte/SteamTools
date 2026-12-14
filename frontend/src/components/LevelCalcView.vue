<script setup>
import { ref, computed, watch } from 'vue'
import MiniToolFrame from './MiniToolFrame.vue'
import SteamIdSource from './SteamIdSource.vue'
import { GetSteamLevel } from '../../wailsjs/go/main/App'
import { mapSteamError } from '../utils/errorMapper.js'
import { xpNeeded, cardSetsNeeded, lookupByLevel, levelFromTotalXp, MAX_TARGET_LEVEL } from '../utils/steamLevel.js'
import { logApp } from '../utils/errorLog.js'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  activeId: { type: String, default: '' },
  showBack: { type: Boolean, default: true },
})
const emit = defineEmits(['back'])
const sidRef = ref(null)
const mode = ref('upgrade')
const source = ref('account')
const accountId = ref('')
const manualId = ref('')
const targetLevel = ref('')
const lookupLevel = ref('')
const lookupXp = ref('')
const loading = ref(false)
const error = ref('')
const fieldError = ref('')
const result = ref(null)
const preview = ref(null)
const byLevel = ref(null)
const byXp = ref(null)
let gen = 0

const steamId = computed(() => sidRef.value?.steamId?.() || '')
const knownLevel = computed(() => (preview.value?.steamId === steamId.value ? preview.value.level : null))
const minTarget = computed(() => (Number.isInteger(knownLevel.value) ? knownLevel.value + 1 : 1))

// 等选择器收到新属性后再读取 SteamID，旧请求不得覆盖新选择。
watch([source, accountId, manualId], () => {
  gen++
  loading.value = false
  fieldError.value = error.value = ''
  result.value = null
  preview.value = null
  if (mode.value === 'upgrade' && source.value === 'account') loadLevel()
}, { flush: 'post' })

async function loadLevel() {
  const sid = steamId.value
  if (!/^\d{17}$/.test(sid)) return
  const g = ++gen
  loading.value = true
  error.value = ''
  try {
    const dto = await GetSteamLevel(sid)
    if (g !== gen) return
    preview.value = { steamId: dto.steamId || sid, level: Number(dto.playerLevel) }
  } catch (e) {
    if (g !== gen) return
    preview.value = null
    error.value = mapSteamError(e)
  } finally {
    if (g === gen) loading.value = false
  }
}

function reset() {
  targetLevel.value = ''
  lookupLevel.value = ''
  lookupXp.value = ''
  result.value = null
  byLevel.value = null
  byXp.value = null
  error.value = ''
  fieldError.value = ''
  manualId.value = ''
  source.value = 'account'
}

function refresh() {
  if (mode.value === 'upgrade') loadLevel()
  else lookup()
}

function switchMode(next) {
  gen++
  loading.value = false
  mode.value = next
  error.value = ''
  fieldError.value = ''
  if (next === 'upgrade' && source.value === 'account') loadLevel()
}

function lookup() {
  error.value = ''
  fieldError.value = ''
  byLevel.value = null
  byXp.value = null
  if (mode.value === 'byLevel') {
    const n = parseInt(String(lookupLevel.value).trim(), 10)
    if (!Number.isInteger(n) || n < 0 || n > MAX_TARGET_LEVEL) {
      fieldError.value = `请输入 0–${MAX_TARGET_LEVEL} 的等级`
      return
    }
    byLevel.value = lookupByLevel(n)
    return
  }
  const n = parseInt(String(lookupXp.value).trim(), 10)
  if (!Number.isInteger(n) || n < 0) {
    fieldError.value = '请输入有效的总经验（非负整数）'
    return
  }
  byXp.value = { xp: n, ...levelFromTotalXp(n) }
}

async function calculate() {
  error.value = ''
  fieldError.value = ''
  result.value = null
  const sidErr = sidRef.value?.validate?.() || ''
  if (sidErr) { fieldError.value = sidErr; return }
  const sid = steamId.value
  const target = parseInt(String(targetLevel.value).trim(), 10)
  const g = ++gen
  loading.value = true
  try {
    let current = knownLevel.value
    let id = sid
    if (!Number.isInteger(current)) {
      const dto = await GetSteamLevel(sid)
      if (g !== gen) return
      current = Number(dto.playerLevel)
      id = dto.steamId || sid
      preview.value = { steamId: id, level: current }
    }
    if (!Number.isInteger(target) || target < 1) {
      fieldError.value = '请输入有效的目标等级'
      return
    }
    if (target <= current) {
      fieldError.value = `目标等级须大于当前等级 ${current}`
      return
    }
    if (target > MAX_TARGET_LEVEL) {
      fieldError.value = `目标等级最高 ${MAX_TARGET_LEVEL}`
      return
    }
    const xp = xpNeeded(current, target)
    result.value = { steamId: id, currentLevel: current, targetLevel: target, xpNeeded: xp, cardSets: cardSetsNeeded(xp) }
    logApp('info', 'levelcalc', '等级计算', `${id} ${current} → ${target}`)
  } catch (e) {
    if (g !== gen) return
    error.value = mapSteamError(e)
    logApp('error', 'levelcalc', '等级计算', e)
  } finally {
    if (g === gen) loading.value = false
  }
}

function submit() {
  if (mode.value === 'upgrade') calculate()
  else lookup()
}
</script>

<template>
  <MiniToolFrame tool="levelcalc" :loading="loading" :error="error" :show-back="showBack" @back="emit('back')" @refresh="refresh" @reset="reset">
    <form class="level-form" @submit.prevent="submit">
      <label class="tool-field">
        模式
        <select :value="mode" @change="switchMode($event.target.value)">
          <option value="upgrade">升级计算</option>
          <option value="byLevel">等级查经验</option>
          <option value="byXp">经验反查等级</option>
        </select>
      </label>

      <template v-if="mode === 'upgrade'">
        <SteamIdSource
          ref="sidRef"
          :accounts="accounts"
          :active-id="activeId"
          :source="source"
          :account-id="accountId"
          :manual-id="manualId"
          @update:source="source = $event"
          @update:account-id="accountId = $event"
          @update:manual-id="manualId = $event"
        />
        <div v-if="knownLevel != null" class="tool-value">当前等级 <strong>{{ knownLevel }}</strong></div>
        <label class="tool-field">
          目标等级
          <input v-model="targetLevel" type="number" :min="minTarget" :max="MAX_TARGET_LEVEL" step="1" placeholder="须大于当前等级" :class="{ invalid: fieldError }" />
        </label>
        <div class="tool-actions"><button type="submit" class="btn primary lg" :disabled="loading">{{ loading ? '正在获取等级…' : '开始计算' }}</button></div>
        <p class="tool-note">一套卡牌合成徽章获得 100 经验。Key 仅在后端使用。</p>
      </template>

      <template v-else-if="mode === 'byLevel'">
        <label class="tool-field">
          目标等级
          <input v-model="lookupLevel" type="number" min="0" :max="MAX_TARGET_LEVEL" placeholder="例如 42" :class="{ invalid: fieldError }" />
        </label>
      </template>

      <template v-else>
        <label class="tool-field">
          总经验
          <input v-model="lookupXp" type="number" min="0" placeholder="例如 3600" :class="{ invalid: fieldError }" />
        </label>
      </template>
      <div v-if="mode !== 'upgrade'" class="tool-actions"><button type="submit" class="btn primary lg">开始查询</button></div>
      <span v-if="fieldError" class="tool-error" role="alert">{{ fieldError }}</span>
    </form>

    <div v-if="mode === 'upgrade' && result" class="out">
      <div class="tile">
        <span class="lbl">当前账号</span>
        <strong class="mono">{{ result.steamId }}</strong>
        <span class="sub">当前等级 <em>{{ result.currentLevel }}</em></span>
      </div>
      <div class="tile">
        <span class="lbl">目标等级</span>
        <strong class="num">{{ result.targetLevel }}</strong>
      </div>
      <div class="tile accent">
        <span class="lbl">总共还需要经验</span>
        <strong class="num">{{ result.xpNeeded.toLocaleString() }}</strong>
        <span class="sub">点经验</span>
      </div>
      <div class="tile accent">
        <span class="lbl">需要徽章卡牌套数</span>
        <strong class="num">{{ result.cardSets.toLocaleString() }}</strong>
        <span class="sub">套（向上取整）</span>
      </div>
    </div>
    <div v-if="mode === 'byLevel' && byLevel" class="out">
      <div class="tile"><span class="lbl">等级</span><strong class="num">{{ byLevel.level }}</strong></div>
      <div class="tile"><span class="lbl">所属档位</span><strong class="num">{{ byLevel.band }}</strong></div>
      <div class="tile accent"><span class="lbl">本级所需经验</span><strong class="num">{{ byLevel.xpThisLevel }}</strong></div>
      <div class="tile accent"><span class="lbl">从 0 升到该级累计</span><strong class="num">{{ byLevel.xpFromZero.toLocaleString() }}</strong></div>
      <div class="tile accent"><span class="lbl">对应卡牌套数</span><strong class="num">{{ byLevel.cardSets.toLocaleString() }}</strong></div>
    </div>
    <div v-if="mode === 'byXp' && byXp" class="out">
      <div class="tile accent"><span class="lbl">当前精准等级</span><strong class="num">{{ byXp.level }}</strong></div>
      <div class="tile"><span class="lbl">本级已有经验</span><strong class="num">{{ byXp.intoLevel }}</strong><span class="sub">/ {{ byXp.xpForThisLevel }}</span></div>
      <div class="tile accent"><span class="lbl">下级还需经验</span><strong class="num">{{ byXp.xpToNext.toLocaleString() }}</strong></div>
      <div class="tile accent"><span class="lbl">下级还需套数</span><strong class="num">{{ byXp.setsToNext }}</strong></div>
    </div>
  </MiniToolFrame>
</template>

<style scoped>
.level-form .tool-actions { margin-block: 8px; }
.out .tile {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 4px 8px;
  padding-block: 10px;
  border-bottom: 1px solid var(--line);
}
.lbl { margin-right: auto; }
.accent strong { color: var(--pine); }
.sub { font-size: 12px; }
.sub em { color: var(--page-accent); font-style: normal; }
</style>
