<script setup>
import { computed, ref } from 'vue'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import { taskCenter, toggleTaskPanel } from '../utils/taskCenter.js'
import { wallpaper, setEnabled as setWallpaperEnabled } from '../composables/useWallpaper.js'
import { egg, APP_VERSION } from '../utils/egg.js'
import TaskCenter from './TaskCenter.vue'
import Icon from './Icon.vue'

const REPO_URL = 'https://github.com/galact-byte/SteamTools'
const ACC_COLORS = ['#0f768a', '#c95d3e', '#537a67', '#6d5bd0', '#b57218']

const props = defineProps({
  space: { type: String, required: true },
  accounts: { type: Array, default: () => [] },
  activeId: { type: String, default: '' },
  familyMode: { type: Boolean, default: false },
  avatarUrl: { type: String, default: '' },
  dark: { type: Boolean, default: false },
  busy: { type: Boolean, default: false },
  ambientUrl: { type: String, default: '' },
  searchQuery: { type: String, default: '' },
  dealsCount: { type: Number, default: 0 },
  statusText: { type: String, default: '' },
  cacheHint: { type: Boolean, default: false },
})

const emit = defineEmits([
  'update:space',
  'update:searchQuery',
  'select-account',
  'select-family',
  'open-account-drawer',
  'open-settings',
  'refresh',
  'toggle-theme',
  'credit-click',
])

const searchInput = ref(null)
const runningTasks = computed(() => taskCenter.tasks.filter(t => t.status === 'running' || t.status === 'queued').length)
const activeAccount = computed(() => props.accounts.find(a => a.id === props.activeId) || null)
const orbLetter = computed(() => {
  if (props.familyMode) return '联'
  const label = activeAccount.value?.label || activeAccount.value?.steamName || 'S'
  return label.slice(0, 1).toUpperCase()
})
const shortVersion = computed(() => String(APP_VERSION).replace(/^v/i, ''))
const wallOn = computed(() => !!(wallpaper.enabled && wallpaper.file))

function openGithub() {
  try {
    BrowserOpenURL(REPO_URL)
  } catch {
    window.open(REPO_URL, '_blank', 'noopener,noreferrer')
  }
}

async function onToggleWallpaper() {
  if (!wallpaper.file) {
    emit('open-settings', 'appearance')
    return
  }
  await setWallpaperEnabled(!wallpaper.enabled)
}

function focusSearch() {
  searchInput.value?.focus()
  searchInput.value?.select?.()
}

defineExpose({ focusSearch })
</script>

<template>
  <div class="d-ambient" aria-hidden="true">
    <div class="d-ambient-img" :style="ambientUrl ? { backgroundImage: `url('${ambientUrl}')` } : undefined" />
  </div>

  <div class="d-frame">
    <!-- 左侧 62px 集成微轨 -->
    <aside class="d-rail" aria-label="主导航">
      <a
        class="d-brand"
        :href="REPO_URL"
        target="_blank"
        rel="noopener noreferrer"
        title="打开 GitHub 仓库 (galact-byte/SteamTools)"
        @click.prevent="openGithub"
      >
        <svg viewBox="0 0 64 64" aria-hidden="true">
          <defs>
            <linearGradient id="st-rail-ico" x1="0" y1="0" x2="1" y2="1">
              <stop offset="0%" stop-color="#edf5f4" />
              <stop offset="100%" stop-color="#d5e6e4" />
            </linearGradient>
          </defs>
          <rect x="4" y="4" width="56" height="56" rx="14" fill="url(#st-rail-ico)" stroke="#acc7c4" stroke-width="1.5" />
          <g transform="rotate(-10 32 32)">
            <rect x="23" y="13" width="18" height="5" rx="1.2" fill="#a9d4bf" opacity="0.9" />
            <path d="M12 18h25a3 3 0 0 0 6 0h9a3 3 0 0 1 3 3v22a3 3 0 0 1-3 3h-9a3 3 0 0 0-6 0H12a3 3 0 0 1-3-3V21a3 3 0 0 1 3-3Z" fill="#fffcf4" stroke="#7aa397" stroke-width="1.6" />
            <line x1="40" y1="22" x2="40" y2="42" stroke="#99bbb0" stroke-width="1.4" stroke-dasharray="2.4 2.2" />
            <rect x="14" y="23.5" width="12" height="2.6" rx="1.2" fill="#93b3a8" />
            <rect x="14" y="29.5" width="19" height="4.5" rx="1.5" fill="#3a685b" />
            <rect x="14" y="37.5" width="14" height="2.6" rx="1.2" fill="#e59373" />
            <circle cx="47.5" cy="32" r="5.4" fill="none" stroke="#e28765" stroke-width="1.4" />
            <path d="M47.5 28.2l1.1 2.7 2.7 1.1-2.7 1.1-1.1 2.7-1.1-2.7-2.7-1.1 2.7-1.1Z" fill="#e28765" />
          </g>
        </svg>
        <span class="d-rail-tip">GitHub · galact-byte/SteamTools</span>
      </a>

      <nav class="d-rail-nav">
        <button class="d-rail-btn" :class="{ on: space === 'library' }" aria-label="游戏库" @click="emit('update:space', 'library')">
          <Icon name="dashboard" :size="19" />
          <span class="d-rail-tip">游戏库</span>
        </button>
        <button class="d-rail-btn" :class="{ on: space === 'deals' }" aria-label="愿望单与淘折扣" @click="emit('update:space', 'deals')">
          <Icon name="heart" :size="19" />
          <span v-if="dealsCount > 0" class="d-rail-dot">{{ dealsCount }}</span>
          <span class="d-rail-tip">愿望单与淘折扣</span>
        </button>
        <button class="d-rail-btn" :class="{ on: space === 'compare' }" aria-label="多号比对中心" @click="emit('update:space', 'compare')">
          <Icon name="compare" :size="19" />
          <span class="d-rail-tip">多号比对中心</span>
        </button>
        <button class="d-rail-btn" :class="{ on: space === 'stats' }" aria-label="游玩统计与档案" @click="emit('update:space', 'stats')">
          <Icon name="bar-chart" :size="19" />
          <span class="d-rail-tip">游玩统计与档案</span>
        </button>
        <button class="d-rail-btn" :class="{ on: space === 'tools' }" aria-label="发现与小工具" @click="emit('update:space', 'tools')">
          <Icon name="gamepad" :size="19" />
          <span class="d-rail-tip">发现与小工具</span>
        </button>
        <button v-if="egg.pinned" class="d-rail-btn" :class="{ on: space === 'lab' }" aria-label="隐藏实验室" @click="emit('update:space', 'lab')">
          <Icon name="flask" :size="19" />
          <span class="d-rail-tip">隐藏实验室</span>
        </button>
      </nav>

      <div class="d-rail-foot">
        <button
          class="d-rail-btn"
          :class="{ on: wallOn }"
          aria-label="壁纸玻璃融合"
          @click="onToggleWallpaper"
        >
          <Icon name="image" :size="19" />
          <span class="d-rail-tip">{{ wallpaper.file ? (wallOn ? '关闭壁纸融合' : '开启壁纸融合') : '外观与壁纸市场' }}</span>
        </button>
        <button class="d-rail-btn" aria-label="深浅主题" @click="emit('toggle-theme')">
          <Icon :name="dark ? 'sun' : 'moon'" :size="19" />
          <span class="d-rail-tip">{{ dark ? '切至晴日画廊' : '切至深空影院' }}</span>
        </button>
        <button class="d-rail-btn" :class="{ on: taskCenter.open }" aria-label="后台任务中心" @click="toggleTaskPanel()">
          <Icon name="clipboard" :size="19" />
          <span v-if="runningTasks > 0" class="d-rail-dot">{{ runningTasks }}</span>
          <span class="d-rail-tip">后台任务中心</span>
        </button>
        <button class="d-rail-btn" :class="{ on: space === 'settings' }" aria-label="外观与设置" @click="emit('open-settings', 'appearance')">
          <Icon name="settings" :size="19" />
          <span class="d-rail-tip">外观与设置</span>
        </button>
        <span class="d-rail-sep" />
        <button class="d-acc-orb" title="管理账号与检查更新" @click="emit('open-account-drawer')">
          <img v-if="avatarUrl && !familyMode" :src="avatarUrl" alt="" />
          <span v-else>{{ orbLetter }}</span>
        </button>
        <button class="d-ver-egg" :title="`SteamTools v${shortVersion}`" @click="emit('credit-click')">
          {{ shortVersion }}
        </button>
      </div>
    </aside>

    <!-- 右侧一体化圆角玻璃主窗格 -->
    <div class="d-pane">
      <header class="d-head">
        <div class="d-acc-seg">
          <button
            v-for="(acc, idx) in accounts"
            :key="acc.id"
            class="d-acc-pill"
            :class="{ on: !familyMode && acc.id === activeId }"
            @click="emit('select-account', acc.id)"
          >
            <span class="d-acc-dot" :style="{ background: ACC_COLORS[idx % ACC_COLORS.length] }" />
            {{ acc.label || acc.steamName || acc.steamId }}
            <span v-if="acc.region" style="opacity: 0.72; font-size: 11.5px">{{ acc.region }}</span>
          </button>
          <button
            v-if="accounts.length > 1"
            class="d-acc-pill"
            :class="{ on: familyMode }"
            @click="emit('select-family')"
          >
            <span class="d-acc-dot" style="background: #15803d" />
            家庭共享联库
          </button>
          <button class="d-acc-add" @click="emit('open-account-drawer')">
            {{ accounts.length ? '+ 管理' : '+ 添加账号' }}
          </button>
        </div>

        <div class="d-head-right">
          <span v-if="statusText" style="font-size: 12px; color: var(--d-text-muted)" role="status">{{ statusText }}</span>
          <div class="d-search">
            <span class="d-search-ico"><Icon name="search" :size="14" /></span>
            <input
              ref="searchInput"
              type="search"
              :value="searchQuery"
              placeholder="搜索游戏名 / 中文名 / AppID"
              @input="emit('update:searchQuery', $event.target.value)"
            />
            <span class="d-kbd">Ctrl+K</span>
          </div>
          <button class="d-head-btn" :disabled="busy" @click="emit('refresh')">
            <Icon name="refresh" :size="14" />
            {{ busy ? '刷新中' : (cacheHint ? '刷新缓存' : '刷新库') }}
          </button>
        </div>
      </header>

      <main class="d-scroll">
        <slot />
      </main>

      <!-- 窗格内右滑抽屉插槽 -->
      <slot name="drawer" />

      <!-- 后台任务中心抽屉宿主（挂载 TaskCenter 的 Teleport 目标 #task-pages） -->
      <div v-if="taskCenter.open" class="d-drawer-mask" @click="toggleTaskPanel(false)" />
      <aside v-show="taskCenter.open" id="task-pages" class="d-drawer" aria-label="后台任务中心" />
    </div>

    <div class="d-task-host">
      <TaskCenter :accounts="accounts" @open="emit('open-settings', $event)" />
    </div>
  </div>
</template>
