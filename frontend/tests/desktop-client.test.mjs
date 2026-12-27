import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'

const read = p => readFileSync(new URL('../src/' + p, import.meta.url), 'utf8')

test('桌面客户端默认第一屏进入游戏库且支持海报/宽图/表格三视图与右键菜单', () => {
  const app = read('App.vue')
  const lib = read('components/DesktopLibraryView.vue')
  assert.match(app, /const space = ref\('library'\)/)
  assert.match(lib, /d-spotlight/)
  assert.match(lib, /d-poster-grid/)
  assert.match(lib, /<OwnedGamesView/)
  assert.match(lib, /d-ctx-menu/)
})

test('左上角 Logo 绑定 GitHub 仓库跳转，壁纸与深浅按钮在微轨唯一不重复', () => {
  const shell = read('components/DesktopShell.vue')
  assert.match(shell, /https:\/\/github\.com\/galact-byte\/SteamTools/)
  assert.match(shell, /BrowserOpenURL\(REPO_URL\)/)
  assert.equal((shell.match(/aria-label="壁纸玻璃融合"/g) || []).length, 1)
  assert.equal((shell.match(/aria-label="深浅主题"/g) || []).length, 1)
  assert.match(read('desktop.css'), /html\.has-wallpaper \.d-ver-egg/)
})

test('彩蛋平时零剧透，开启后实验目录以同级标签平铺直达工具页', () => {
  const drawer = read('components/DesktopAccountDrawer.vue')
  const tools = read('components/DesktopToolsSpace.vue')
  const lab = read('components/EggLabPanel.vue')
  assert.match(drawer, /v-if="egg\.pinned"/)
  assert.match(drawer, /CheckForUpdates/)
  assert.match(tools, /allTabs = computed\(\(\) => \[\.\.\.BASE_TABS, \.\.\.enabledLabTabs\.value\]\)/)
  assert.doesNotMatch(tools, /点击进入检索/)
  assert.match(lab, /KONAMI_KEYS/)
  assert.doesNotMatch(lab, /模拟秘籍/)
})
