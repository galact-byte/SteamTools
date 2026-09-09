<script setup>
import { computed } from 'vue'
import { ownedGamesFromCache } from '../utils/familyLibrary.js'
import { readAppIdHistory } from '../utils/appIdHistory.js'
import { displayAppName, unnamedAppLabel } from '../utils/storePrices.js'

const props = defineProps({
  modelValue: { type: [Number, String], default: '' },
  accounts: { type: Array, default: () => [] },
})
const emit = defineEmits(['update:modelValue'])

const games = computed(() => {
  const map = new Map()
  for (const acc of props.accounts || []) {
    for (const g of ownedGamesFromCache(acc.steamId)) {
      const id = Number(g.appId)
      if (id > 0 && !map.has(id)) map.set(id, displayAppName({ name: g.name, appId: id }))
    }
  }
  return [...map.entries()].map(([id, name]) => ({ id, name })).sort((a, b) => a.name.localeCompare(b.name, 'zh-CN'))
})

const recent = computed(() => {
  const byId = new Map(games.value.map(g => [g.id, g.name]))
  return readAppIdHistory().map(id => ({ id, name: byId.get(id) || unnamedAppLabel(id) }))
})

function onInput(e) {
  emit('update:modelValue', e.target.value)
}

function onPick(e) {
  emit('update:modelValue', e.target.value)
}
</script>

<template>
  <div class="game-pick">
    <label>
      游戏编号
      <input :value="modelValue" type="number" min="1" placeholder="例如 570" @input="onInput" />
    </label>
    <label v-if="games.length">
      从已缓存游戏库选择
      <select :value="String(modelValue || '')" @change="onPick">
        <option value="">未选择</option>
        <option v-for="g in games" :key="g.id" :value="String(g.id)">{{ g.name }} ({{ g.id }})</option>
      </select>
    </label>
    <label v-if="recent.length">
      最近查询
      <select :value="String(modelValue || '')" @change="onPick">
        <option value="">未选择</option>
        <option v-for="g in recent" :key="'r'+g.id" :value="String(g.id)">{{ g.name }} ({{ g.id }})</option>
      </select>
    </label>
    <p v-if="!games.length" class="hint">查询过拥有游戏后，可在此下拉选择。也可直接填游戏编号。</p>
  </div>
</template>

<style scoped>
.game-pick { display: flex; flex-wrap: wrap; gap: 12px; align-items: flex-end; }
.game-pick label { display: flex; flex-direction: column; gap: 6px; font-size: 12px; font-weight: 600; color: var(--muted); }
.game-pick input, .game-pick select {
  min-width: 180px; padding: 8px 10px; border: 1px solid var(--border); border-radius: 8px; font-size: 13px;
}
.hint { font-size: 12px; color: var(--muted); margin: 0; }
</style>
