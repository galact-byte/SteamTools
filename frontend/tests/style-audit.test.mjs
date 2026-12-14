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
 assert.match(app, /<AppearanceView\s+v-else-if="page === 'appearance'"/)
 assert.match(appearance, /theme-toggle[\s\S]*工作区背景/)
 assert.doesNotMatch(appearance, /选择账号|<AccountBar|点击「查询」/)
})
