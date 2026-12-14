import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
const read = file => readFileSync(new URL('../src/' + file, import.meta.url), 'utf8')
const app = read('App.vue')

test('业务夹页不挂载旧工作区，双页保留装订，跨页表格不盖装订环', () => {
  assert.doesNotMatch(app, /class="(topbar|main-col|account-bar|statusbar)"/)
  assert.match(app, /<JournalLeaves/)
  assert.match(read('journal.css'), /:has\(.leaf-wide\) .rings/)
})
test('只有跨页表格的搜索框能替代顶栏找游戏并接管斜杠键', () => {
  const field = '.leaf-wide :is(.search-input, input[type=search])'
  assert.ok(read('components/JournalFrame.vue').includes(`querySelector('${field}')`))
  assert.ok(read('journal.css').includes(`:has(.book ${field}) .find { display: none; }`))
})
test('账号设置各分项与工具同名时仍走独立路由', () => {
  assert.match(app, /prefs-/)
  assert.match(app, /:section="settingsSection"/)
  for (const name of ['AccountsView', 'AppearanceView', 'SettingsLeaves']) assert.match(app, new RegExp(`<${name}[^>]*@section-change=`))
})
test('齿轮直达外观，关于和汇率保留在同一本设置目录内', () => {
  const frame = read('components/JournalFrame.vue')
  assert.match(frame, /aria-label="设置"[^>]+open\('appearance'\)/)
  assert.doesNotMatch(read('components/JournalIndex.vue'), /账号与查询设置/)
  assert.match(app, /<SettingsLeaves[^>]*about/)
  assert.match(app, /Galact[\s\S]*SingSing/)
  assert.match(read('components/AccountsView.vue'), /settingsTab === 'fx'[\s\S]*setFxEnabled\([\s\S]*setFxUnify\(/)
})
test('深色夹页不叠纸纹，主按钮前景跟随纸色反转', () => {
  const css = read('journal.css')
  assert.match(css, /\.journal\.night \.leaf:first-child\s*\{\s*background-image: linear-gradient\([^;]+\);/)
  assert.match(css, /\.journal\.night \.leaf-wide\s*\{\s*background-image: none/)
  assert.match(css, /--on-accent: var\(--paper\)/)
  assert.match(read('style.css'), /\.btn\.primary\s*\{[^}]*color: var\(--on-accent/)
})
test('实验室在书内打开，账号固定入口复用双页，不回退到浮窗', () => {
  const frame = read('components/JournalFrame.vue')
  const panel = read('components/EggLabPanel.vue')
  const accounts = read('components/AccountsView.vue')
  assert.ok(frame.includes(`<EggLabPanel v-else-if="page === 'lab'"`))
  assert.match(panel, /class="paper chapter insert left-page[^>]*>[\s\S]*?<h1[^>]*>隐藏实验室<\/h1>/)
  assert.match(panel, /class="paper chapter insert right-page[^>]*>[\s\S]*?<h2>实验目录<\/h2>/)
  assert.match(panel, /visibleLabItems\(\)/)
  assert.match(accounts, /v-if="egg.pinned"[\s\S]*?emit\('section-change', 'lab'\)/)
  assert.doesNotMatch(accounts, /<EggLabPanel/)
  assert.doesNotMatch(read('components/EggMenu.vue'), /egg-card|egg-mask|<EggLabPanel/)
})
test('保留跨页查询、统计与巡检跳转', () => {
  for (const name of ['AchievementsView', 'GameStatsView', 'AccountInspectView']) assert.match(app, new RegExp(`<${name}[\\s\\S]*?@navigate="page = \\$event"[^>]*?/>`))
  for (const name of ['WishlistView', 'OwnedGamesView']) assert.match(read(`components/${name}.vue`), /<slot name="query"/)
})
