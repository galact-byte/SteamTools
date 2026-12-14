import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { parse, compileScript, compileStyle } from 'vue/compiler-sfc'

for (const name of ['HikariField', 'Dlsite', 'SteamGal', 'StoreBrowse', 'BannedGames']) {
  test(`${name} 详情在右页内切换，保留可滚动列表并支持键盘返回`, () => {
    const filename = `${name}View.vue`
    const source = readFileSync(new URL(`../src/components/${filename}`, import.meta.url), 'utf8')
    const { descriptor, errors } = parse(source, { filename })
    assert.deepEqual(errors, [])
    compileScript(descriptor, { id: name, inlineTemplate: true })
    const html = descriptor.template.content
    const detail = html.match(/<dialog[^>]*aria-label="[^"]+详情"[\s\S]*?<\/dialog>/)?.[0]
    assert.ok(detail?.includes('.show()'), '使用非模态内页，不占用整窗顶层')
    assert.ok(detail.includes('closedby="closerequest"'))
    assert.match(detail, /<form method="dialog"><button[^>]*>返回列表<\/button>/)
    assert.match(html, /<div class="lab-list">[\s\S]*class="record"[\s\S]*<\/div>\s*<dialog/)
    const css = descriptor.styles[0].content
    assert.deepEqual(compileStyle({ source: css, filename, id: name, scoped: true }).errors, [])
    assert.match(css, /\.lab-list\s*\{[^}]*overflow: auto/)
    assert.match(css, /:has\([^)]*\.detail\[open\]\)[^{]*\.lab-list\s*\{\s*display: none/)
    assert.match(css, /\.detail\s*\{[^}]*position: static/)
    if (name === 'BannedGames') assert.match(html, /<dialog v-if="preview"[^\n]+showModal\(\)/)
    else assert.ok(!html.includes('showModal()'))
  })
}
