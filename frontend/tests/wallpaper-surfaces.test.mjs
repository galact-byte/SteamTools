import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'

const css = readFileSync(new URL('../src/style.css', import.meta.url), 'utf8')

test('壁纸玻璃规则覆盖账号卡片和通用面板', () => {
  const rule = css.match(/([^{}]+)\{[^{}]*background:\s*color-mix\(in oklch, var\(--surface\) calc\(var\(--wp-panel\)[^{}]+\}/)
  assert.ok(rule, '缺少壁纸面板规则')
  assert.match(rule[1], /html\.has-wallpaper \.main \.card/)
  assert.match(rule[1], /html\.has-wallpaper \.main \.panel/)
})

test('壁纸浮层仍强制实色', () => {
  assert.match(css, /html\.has-wallpaper \.modal,[\s\S]*?#task-center-panel\s*\{\s*background: var\(--surface\);\s*backdrop-filter: none;/)
})
