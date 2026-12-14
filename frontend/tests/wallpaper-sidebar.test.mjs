import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'

const read = file => readFileSync(new URL(`../src/${file}`, import.meta.url), 'utf8')
test('手账纸页、顶栏与业务面板统一沿用 8px 磨砂和用户透明度', () => {
  const styles = read('style.css')
  const journal = read('journal.css')
  const surfaces = styles.match(/html\.has-wallpaper \.main \.card,[\s\S]*?\n\}/)?.[0] || ''
  const paper = journal.match(/html\.has-wallpaper \.journal \.paper,[\s\S]*?\n\}/)?.[0] || ''
  assert.match(paper, /\.desktop > header/)
  assert.match(paper, /\.library-refresh/)
  for (const rule of [surfaces, paper]) {
    assert.match(rule, /blur\(8px\)/)
    assert.match(rule, /color-mix\(in oklch,/)
    assert.match(rule, /var\(--wp-panel\) \* 100%/)
  }
  assert.doesNotMatch(styles + journal, /var\(--wp-panel\) \+ 0\.18/)
})
