<script setup>
import { ref } from 'vue'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import { CheckForUpdates } from '../../wailsjs/go/main/App'
import { APP_VERSION } from '../utils/egg.js'
import AccountsView from './AccountsView.vue'
import AppearanceView from './AppearanceView.vue'
import LogsView from './LogsView.vue'

const section = defineModel('section', { type: String, default: 'appearance' })

defineProps({
  theme: { type: String, default: 'light' },
  accountLabel: { type: String, default: '' },
})

const emit = defineEmits([
  'theme-change',
  'accounts-changed',
  'navigate-compare',
  'monitor-changed',
  'caches-cleared',
  'toast',
])

const TABS = [
  { id: 'appearance', label: '外观与壁纸' },
  { id: 'accounts', label: '账号管理' },
  { id: 'prefs-webkey', label: 'API Key' },
  { id: 'prefs-monitor', label: '折扣监控' },
  { id: 'prefs-proxy', label: '网络代理' },
  { id: 'prefs-steampy', label: 'SteamPy' },
  { id: 'prefs-fx', label: '汇率' },
  { id: 'prefs-cache', label: '本地缓存' },
  { id: 'logs', label: '运行日志' },
  { id: 'about', label: '关于与更新' },
]

const checking = ref(false)
const updateInfo = ref(null)
const updateErr = ref('')

function isAccountsOrPrefs(id) {
  return id === 'accounts' || id.startsWith('prefs-')
}

function accountsSectionName(id) {
  return id.startsWith('prefs-') ? id.slice(6) : ''
}

async function runCheckUpdate() {
  if (checking.value) return
  checking.value = true
  updateErr.value = ''
  try {
    updateInfo.value = await CheckForUpdates(APP_VERSION)
  } catch (e) {
    updateErr.value = e?.message || String(e)
  } finally {
    checking.value = false
  }
}

function openUrl(url) {
  try { BrowserOpenURL(url) } catch { window.open(url, '_blank', 'noopener,noreferrer') }
}
</script>

<template>
  <div class="d-space-head">
    <h1>外观与系统设置</h1>
    <p>自定义主题与 Wallhaven 壁纸融合、管理本机多账号、配置网络代理与检查软件更新。</p>
  </div>

  <div class="d-sub-tabs" style="align-self: flex-start">
    <button
      v-for="t in TABS"
      :key="t.id"
      class="d-sub-tab"
      :class="{ on: section === t.id }"
      @click="section = t.id"
    >
      {{ t.label }}
    </button>
  </div>

  <div class="d-embed-wrap">
    <AppearanceView
      v-if="section === 'appearance'"
      :theme="theme"
      :account-label="accountLabel"
      @section-change="section = $event"
      @theme-change="emit('theme-change', $event)"
      @toast="emit('toast', $event)"
    />
    <AccountsView
      v-else-if="isAccountsOrPrefs(section)"
      :section="accountsSectionName(section)"
      @section-change="section = $event"
      @changed="emit('accounts-changed')"
      @toast="emit('toast', $event)"
      @navigate-compare="(page, ids) => emit('navigate-compare', page, ids)"
      @monitor-changed="emit('monitor-changed')"
      @caches-cleared="emit('caches-cleared')"
    />
    <LogsView v-else-if="section === 'logs'" @toast="emit('toast', $event)" />
    <section v-else style="display: grid; gap: 14px; max-width: 640px">
      <div class="d-drawer-card">
        <h4>关于 SteamTools</h4>
        <div class="d-kv"><span>当前版本</span><strong class="mono">v{{ APP_VERSION }}</strong></div>
        <div class="d-kv"><span>开发与维护</span><strong>Galact</strong></div>
        <div class="d-kv"><span>原项目作者</span><strong>SingSing</strong></div>
        <div class="d-kv">
          <span>项目仓库</span>
          <button class="d-pill" @click="openUrl('https://github.com/galact-byte/SteamTools')">galact-byte/SteamTools</button>
        </div>
      </div>

      <div class="d-drawer-card">
        <h4>软件更新检查</h4>
        <div class="d-kv">
          <span>通过当前网络代理检查 GitHub Releases 最新版</span>
          <button class="btn primary" :disabled="checking" @click="runCheckUpdate">
            {{ checking ? '检查中…' : '立即检查更新' }}
          </button>
        </div>
        <div v-if="updateErr" style="font-size: 13px; color: var(--danger)">{{ updateErr }}</div>
        <template v-else-if="updateInfo">
          <div class="d-kv">
            <span>检查结果</span>
            <strong :style="{ color: updateInfo.hasUpdate ? 'var(--d-coral)' : 'var(--d-deal)' }">
              {{ updateInfo.hasUpdate ? `发现新版本 v${updateInfo.latestVersion}` : `已是最新版本 v${updateInfo.latestVersion}` }}
            </strong>
          </div>
          <div v-if="updateInfo.notes" style="font-size: 12.5px; color: var(--d-text-muted); white-space: pre-wrap; line-height: 1.5">
            {{ updateInfo.notes }}
          </div>
          <div v-if="updateInfo.hasUpdate">
            <button class="btn primary" @click="openUrl(updateInfo.releaseUrl)">前往 GitHub Releases 下载</button>
          </div>
        </template>
      </div>
    </section>
  </div>
</template>
