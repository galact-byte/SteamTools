import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
const css = readFileSync(new URL('../src/style.css', import.meta.url), 'utf8')
const app = readFileSync(new URL('../src/App.vue', import.meta.url), 'utf8')
test('可点击chip使用控件圆角而不是标签圆角', () => {
 const rule = css.match(/button\.chip,\s*a\.chip\s*\{([^}]+)\}/)?.[1] || ''
 assert.match(rule, /border-radius: var\(--radius-md\)/)
})
test('独立外观页不显示账号查询提示', () => {
 const appearance = readFileSync(new URL('../src/components/AppearanceView.vue', import.meta.url), 'utf8')
 const settingsSpace = readFileSync(new URL('../src/components/DesktopSettingsSpace.vue', import.meta.url), 'utf8')
 assert.match(settingsSpace, /<AppearanceView\s+v-if="section === 'appearance'"/)
 assert.match(appearance, /theme-toggle[\s\S]*工作区背景/)
 assert.doesNotMatch(appearance, /选择账号|<AccountBar|点击「查询」/)
})
test('手账排版告别宋体硬描边，深色书签区分色相且清除旧版冷蓝残留', () => {
 const journal = readFileSync(new URL('../src/journal.css', import.meta.url), 'utf8')
 const progress = readFileSync(new URL('../src/components/ProgressBar.vue', import.meta.url), 'utf8')
 const table = readFileSync(new URL('../src/components/DataTable.vue', import.meta.url), 'utf8')
 assert.doesNotMatch(journal, /SimSun|-webkit-text-stroke/)
 assert.match(journal, /:scope\.night \.tabs button:nth-child\(6\)/)
 assert.doesNotMatch(css, /#1a9fff|#b8dcf5|#1a5a8a/)
 assert.doesNotMatch(progress, /#b8dcf5|#1a5a8a|rgba\(26,\s*159,\s*255/)
 assert.doesNotMatch(table, /rgba\(102,\s*192,\s*244/)
 const html = readFileSync(new URL('../index.html', import.meta.url), 'utf8')
 assert.match(html, /href="\/favicon\.svg"/)
})
