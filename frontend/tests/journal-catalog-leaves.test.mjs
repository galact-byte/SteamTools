import test from 'node:test'
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { parse, compileScript } from 'vue/compiler-sfc'

for (const name of ['HikariField', 'SteamGal', 'Dlsite', 'BannedGames', 'StoreBrowse']) {
  test(`${name} 书页保留确认边界、键盘条目与原生详情对话框`, async () => {
    const filename = `${name}View.vue`
    const source = await readFile(new URL(`../src/components/${filename}`, import.meta.url), 'utf8')
    const { descriptor, errors } = parse(source, { filename })
    assert.deepEqual(errors, [])
    compileScript(descriptor, { id: name, inlineTemplate: true })
    const html = descriptor.template.content
    assert.match(html, /^\s*<div v-if="ready"/)
    assert.doesNotMatch(html, /<h2\b|class="(?:panel|card)\b/)
    assert.match(html, /<button[^>]*class="record"[^>]*@click=/)
    assert.match(html, /<dialog[^>]*aria-label="[^"]+详情"/)
    assert.match(html, /<form method="dialog">/)
  })
}
