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
 assert.match(app, /v-else-if="page === 'appearance'">[^<]*主题[^<]*背景/)
})
