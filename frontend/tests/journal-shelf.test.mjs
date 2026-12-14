import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { createRequire } from 'node:module'
import { build } from 'esbuild'
import { parse, compileScript } from 'vue/compiler-sfc'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'

// 只替换独立的封面组件，保留真实模板、数据排序与格式化逻辑。
const dir = fileURLToPath(new URL('../src/components/', import.meta.url))
const source = readFileSync(`${dir}/JournalShelf.vue`, 'utf8')
const { descriptor } = parse(source)
const { content } = compileScript(descriptor, { id: 'shelf', inlineTemplate: true })
const result = await build({
  stdin: { contents: content, resolveDir: dir }, write: false, bundle: true,
  platform: 'node', external: ['vue', '*.vue'],
  define: { __APP_VERSION__: '"test"', __APP_BUILD_TIME__: '""' },
})
const mod = {}
const require = createRequire(import.meta.url)
new Function('module', 'require', 'localStorage', result.outputFiles[0].text)(mod,
  id => id.endsWith('.vue') ? () => null : require(id), { getItem: () => null })
const render = (games, selected) => renderToString(createSSRApp(mod.exports.default, { games, selected }))
const game = appId => ({ appId, name: `标题${appId}`, playtimeForever: appId })

test('单款无名游戏仍有可打开的中心卡，不重复邻卡', async () => {
  const html = await render([{ appId: 31 }], 99)
  assert.match(html, /<h3[^>]*>游戏编号 31<\/h3>/)
  assert.equal(html.match(/class="sleeve /g).length, 1)
  assert.equal(html.match(/class="mini"[^>]*disabled/g).length, 2)
})

test('两款按时长排序，不修改调用者数组，选中按 AppID 而非下标', async () => {
  const games = Object.freeze([game(11), game(22)])
  const html = await render(games, 11)
  assert.match(html, /<h3[^>]*>标题11<\/h3>/)
  assert.match(html, /02\s+\/\s+02/)
  assert.equal(html.match(/aria-current="true"/g).length, 1)
})

test('万款库仅渲染当前九宫格和有限数量的时长柱，末组不足九款', async () => {
  const games = Array.from({ length: 10000 }, (_, i) => game(i + 1))
  const html = await render(games, 1)
  assert.match(html, /1112\s+\/\s+1112/)
  assert.match(html, /上一组/)
  assert.doesNotMatch(html, /下一组/)
  assert.equal(html.split('class="contact"')[1].split('</div>')[0].match(/<button/g).length, 1)
  assert.ok(html.match(/<i\b/g).length <= 100)
  assert.match(html, /max="9999"/)
})
