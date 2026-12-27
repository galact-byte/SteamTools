import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'

const read = file => readFileSync(new URL('../src/' + file, import.meta.url), 'utf8')
const app = read('App.vue')
const settingsSpace = read('components/DesktopSettingsSpace.vue')

test('主界面挂载全新桌面一体窗格，不再渲染旧工作区杂乱顶底栏', () => {
  assert.doesNotMatch(app, /class="(topbar|main-col|account-bar|statusbar)"/)
  assert.match(app, /<DesktopShell/)
  assert.match(app, /const space = ref\('library'\)/)
})

test('只有跨页表格的搜索框能替代顶栏找游戏并接管斜杠键', () => {
  const field = '.leaf-wide :is(.search-input, input[type=search])'
  assert.ok(read('components/JournalFrame.vue').includes(`querySelector('${field}')`))
  assert.ok(read('journal.css').includes(`:has(.book ${field}) .find { display: none; }`))
})

test('账号设置各分项与工具同名时仍走独立路由', () => {
  assert.match(app, /prefs-/)
  assert.match(settingsSpace, /id: 'prefs-steampy'/)
  assert.match(settingsSpace, /id: 'prefs-fx'/)
  assert.match(settingsSpace, /<AccountsView[\s\S]*?:section="accountsSectionName\(section\)"/)
})

test('设置入口直达外观，关于、更新检查与汇率保留在统一设置空间内', () => {
  const shell = read('components/DesktopShell.vue')
  assert.match(shell, /aria-label="外观与设置"[^>]*emit\('open-settings', 'appearance'\)/)
  assert.match(settingsSpace, /id: 'about'/)
  assert.match(settingsSpace, /Galact[\s\S]*SingSing/)
  assert.match(settingsSpace, /CheckForUpdates/)
  assert.match(read('components/AccountsView.vue'), /settingsTab === 'fx'[\s\S]*setFxEnabled\([\s\S]*setFxUnify\(/)
})

test('主按钮前景跟随主题反转，确保深浅模式高对比度', () => {
  assert.match(read('style.css'), /\.btn\.primary\s*\{[^}]*color: var\(--on-accent/)
  assert.match(read('desktop.css'), /--d-on-accent:\s*#071924/)
})

test('隐藏实验室平时彻底隐身，解锁后进入主窗格且不回退浮窗', () => {
  const shell = read('components/DesktopShell.vue')
  const panel = read('components/EggLabPanel.vue')
  const accounts = read('components/AccountsView.vue')
  assert.match(shell, /v-if="egg\.pinned"[^>]*aria-label="隐藏实验室"/)
  assert.match(app, /<EggLabPanel[\s\S]*?v-else-if="space === 'lab'"/)
  assert.match(panel, /visibleLabItems\(\)/)
  assert.match(panel, /Ⅱ 级通道已锁定/)
  assert.match(accounts, /v-if="egg\.pinned"[\s\S]*?emit\('section-change', 'lab'\)/)
  assert.doesNotMatch(accounts, /<EggLabPanel/)
  assert.doesNotMatch(read('components/EggMenu.vue'), /egg-card|egg-mask|<EggLabPanel/)
})

test('保留跨页查询、统计与巡检跳转', () => {
  const profileSpace = read('components/DesktopProfileSpace.vue')
  const compareSpace = read('components/DesktopCompareSpace.vue')
  assert.match(profileSpace, /<AchievementsView[\s\S]*?@navigate="emit\('navigate', \$event\)"/)
  assert.match(profileSpace, /<GameStatsView[\s\S]*?@navigate="emit\('navigate', \$event\)"/)
  assert.match(compareSpace, /<AccountInspectView[\s\S]*?@navigate="emit\('navigate', \$event\)"/)
  for (const name of ['WishlistView', 'OwnedGamesView']) {
    assert.match(read(`components/${name}.vue`), /<slot name="query"/)
  }
})
