import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
const css = readFileSync(new URL('../src/style.css', import.meta.url), 'utf8')
test('侧栏与常驻表面共用透明度且不抹掉壁纸轮廓', () => {
 const rule = css.match(/html\.has-wallpaper \.main \.card,[\s\S]*?\n\}/)?.[0] || ''
 assert.match(rule, /html\.has-wallpaper \.sidebar/)
 assert.match(rule, /blur\(2px\)/)
 assert.doesNotMatch(css, /var\(--wp-panel\) \+ 0\.18/)
})
