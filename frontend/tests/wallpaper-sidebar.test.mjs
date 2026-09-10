import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
const css = readFileSync(new URL('../src/style.css', import.meta.url), 'utf8')
test('侧栏与常驻表面沿用Codeg的8px磨砂且不擅加透明度下限', () => {
 const rule = css.match(/html\.has-wallpaper \.main \.card,[\s\S]*?\n\}/)?.[0] || ''
 assert.match(rule, /html\.has-wallpaper \.sidebar/)
 assert.match(rule, /blur\(8px\)/)
 assert.match(rule, /color-mix\(in oklch,/)
 assert.doesNotMatch(css, /var\(--wp-panel\) \+ 0\.18/)
})
