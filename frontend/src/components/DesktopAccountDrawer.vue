<script setup>
import { ref } from 'vue'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import { CheckForUpdates } from '../../wailsjs/go/main/App'
import { APP_VERSION, egg } from '../utils/egg.js'

const props = defineProps({
  open: { type: Boolean, default: false },
  accounts: { type: Array, default: () => [] },
  activeId: { type: String, default: '' },
})

const emit = defineEmits(['close', 'select-account', 'open-settings', 'open-lab', 'toast'])

const checking = ref(false)
const updateState = ref(null)
const updateError = ref('')

async function handleCheckUpdate() {
  if (checking.value) return
  checking.value = true
  updateError.value = ''
  try {
    const res = await CheckForUpdates(APP_VERSION)
    updateState.value = res
    if (res?.hasUpdate) {
      emit('toast', `发现新版本 v${res.latestVersion}`)
    } else {
      emit('toast', `当前已是最新版本 v${res?.currentVersion || APP_VERSION}`)
    }
  } catch (e) {
    updateError.value = e?.message || String(e)
  } finally {
    checking.value = false
  }
}

function openRelease(url) {
  const target = url || 'https://github.com/galact-byte/SteamTools/releases/latest'
  try { BrowserOpenURL(target) } catch { window.open(target, '_blank', 'noopener,noreferrer') }
}
</script>

<template>
  <template v-if="open">
    <div class="d-drawer-mask" @click="emit('close')" />
    <aside class="d-drawer" aria-label="账号与软件更新抽屉">
      <div class="d-drawer-head">
        <span class="mono" style="font-size: 12px; color: var(--d-text-dim)">LOCAL ACCOUNTS</span>
        <button class="d-head-btn" style="height: 30px" @click="emit('close')">关闭</button>
      </div>

      <div>
        <div style="font-size: 20px; font-weight: 700; color: var(--d-text-strong)">管理本机 Steam 账号</div>
        <div style="font-size: 13px; color: var(--d-text-muted); margin-top: 4px">
          所有 SteamID 与 Web API Key 仅保存于本地加密配置，支持一键导入本机 Steam 登录记录。
        </div>
      </div>

      <div class="d-drawer-card">
        <h4>已保存账号（{{ accounts.length }}）</h4>
        <div v-if="!accounts.length" style="font-size: 13px; color: var(--d-text-muted)">尚未添加账号，点击下方进入账号管理页添加。</div>
        <button
          v-for="acc in accounts"
          :key="acc.id"
          class="d-kv"
          style="padding: 6px 8px; border-radius: 8px; text-align: left"
          :style="acc.id === activeId ? { background: 'var(--d-accent-soft)' } : undefined"
          @click="emit('select-account', acc.id); emit('close')"
        >
          <span>{{ acc.label || acc.steamName || acc.steamId }} · {{ acc.region || 'CN' }}</span>
          <strong :style="{ color: acc.id === activeId ? 'var(--d-accent)' : 'var(--d-text-muted)' }">
            {{ acc.id === activeId ? '当前' : (acc.gameCount ? `${acc.gameCount} 款` : '切换') }}
          </strong>
        </button>
      </div>

      <div class="d-drawer-card">
        <h4>软件更新与快捷设置</h4>
        <div class="d-kv">
          <span>当前版本 <b class="mono" style="color: var(--d-text-strong)">v{{ APP_VERSION }}</b></span>
          <button
            class="d-pill"
            :class="{ deal: updateState && !updateState.hasUpdate, coral: updateState?.hasUpdate }"
            :disabled="checking"
            @click="handleCheckUpdate"
          >
            {{ checking ? '检查中…' : (updateState ? (updateState.hasUpdate ? `有新版 v${updateState.latestVersion}` : '已是最新') : '检查更新') }}
          </button>
        </div>
        <div v-if="updateError" style="font-size: 12px; color: var(--danger)">{{ updateError }}</div>
        <div v-else-if="updateState?.hasUpdate" style="font-size: 12.5px; color: var(--d-text-muted); display: grid; gap: 6px">
          <div>检测到新版本 <b class="mono">v{{ updateState.latestVersion }}</b>，可前往 GitHub Releases 下载更新包。</div>
          <button class="d-head-btn" style="height: 30px; justify-content: center" @click="openRelease(updateState.releaseUrl)">
            前往 GitHub 下载新版
          </button>
        </div>
        <div v-else-if="updateState" style="font-size: 12px; color: var(--d-text-muted)">
          当前已是最新版本 v{{ updateState.latestVersion }}。
        </div>
        <div v-if="egg.pinned" class="d-kv">
          <span>实验室</span>
          <button class="d-pill" @click="emit('open-lab'); emit('close')">打开</button>
        </div>
      </div>

      <div style="margin-top: auto; display: grid; gap: 8px">
        <button class="btn primary" style="height: 38px; justify-content: center" @click="emit('open-settings', 'accounts'); emit('close')">
          账号管理与本机导入
        </button>
        <button class="btn" style="height: 38px; justify-content: center" @click="emit('open-settings', 'appearance'); emit('close')">
          外观、壁纸市场与系统设置
        </button>
      </div>
    </aside>
  </template>
</template>
