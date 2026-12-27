<script setup>
import { computed, watch } from 'vue'
import { egg, visibleLabItems } from '../utils/egg.js'
import PlayersOnlineView from './PlayersOnlineView.vue'
import NewsView from './NewsView.vue'
import LevelCalcView from './LevelCalcView.vue'
import StoreBrowseView from './StoreBrowseView.vue'
import HikariFieldView from './HikariFieldView.vue'
import SteamGalView from './SteamGalView.vue'
import DlsiteView from './DlsiteView.vue'
import BannedGamesView from './BannedGamesView.vue'

const tab = defineModel('tab', { type: String, default: 'players' })

const props = defineProps({
  results: { type: Object, required: true },
  loading: { type: Object, required: true },
  errors: { type: Object, required: true },
  accounts: { type: Array, default: () => [] },
  activeId: { type: String, default: '' },
  region: { type: String, default: 'CN' },
})

const emit = defineEmits(['refresh-players', 'refresh-news', 'toast'])

const BASE_TABS = [
  { id: 'players', label: 'Steam 榜单' },
  { id: 'news', label: '社区新闻' },
  { id: 'levelcalc', label: '等级计算' },
]

const enabledLabTabs = computed(() => {
  return visibleLabItems()
    .filter(item => !!egg.labNav[item.id])
    .map(item => ({
      id: item.id,
      label: item.label.replace(/^实验[\u2011-]/, ''),
    }))
})

const allTabs = computed(() => [...BASE_TABS, ...enabledLabTabs.value])

watch(allTabs, list => {
  if (!list.some(t => t.id === tab.value)) {
    tab.value = 'players'
  }
}, { immediate: true })
</script>

<template>
  <div class="d-space-head">
    <h1>发现与小工具</h1>
    <p>实时热门在线榜单、Steam 社区官方新闻与等级经验计算；已启用的实验目录将同级直达。</p>
  </div>

  <!-- 同级直达子标签：启用几个实验目录就直接平铺几个，0 中转废页 -->
  <div class="d-sub-tabs" style="align-self: flex-start">
    <button
      v-for="t in allTabs"
      :key="t.id"
      class="d-sub-tab"
      :class="{ on: tab === t.id }"
      @click="tab = t.id"
    >
      {{ t.label }}
    </button>
  </div>

  <div class="d-embed-wrap">
    <KeepAlive>
      <PlayersOnlineView
        v-if="tab === 'players'"
        :result="results.players"
        :loading="loading.players"
        :error="errors.players"
        @refresh="emit('refresh-players')"
        @toast="emit('toast', $event)"
      />
      <NewsView
        v-else-if="tab === 'news'"
        :result="results.news"
        :loading="loading.news"
        :error="errors.news"
        @refresh="emit('refresh-news')"
        @toast="emit('toast', $event)"
      />
      <LevelCalcView
        v-else-if="tab === 'levelcalc'"
        :accounts="accounts"
        :active-id="activeId"
      />
      <StoreBrowseView
        v-else-if="tab === 'storebrowse' || tab === 'adultonly'"
        :key="tab"
        :mode="tab === 'adultonly' ? 'adultonly' : 'store'"
        :accounts="accounts"
        :active-id="activeId"
        :region="region"
        @toast="emit('toast', $event)"
        @leave="tab = 'players'"
      />
      <HikariFieldView v-else-if="tab === 'hikari'" @toast="emit('toast', $event)" @leave="tab = 'players'" />
      <SteamGalView v-else-if="tab === 'steamgal'" @toast="emit('toast', $event)" @leave="tab = 'players'" />
      <DlsiteView v-else-if="tab === 'dlsite'" @toast="emit('toast', $event)" @leave="tab = 'players'" />
      <BannedGamesView v-else-if="tab === 'bannedgames'" @toast="emit('toast', $event)" @leave="tab = 'players'" />
    </KeepAlive>
  </div>
</template>
