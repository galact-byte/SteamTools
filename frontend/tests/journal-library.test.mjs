import assert from 'node:assert/strict'
import { readFileSync, existsSync } from 'node:fs'
import { createRequire } from 'node:module'
import { dirname } from 'node:path'
import { fileURLToPath } from 'node:url'
import test from 'node:test'
import { buildSync } from 'esbuild'
import { compileScript, parse } from 'vue/compiler-sfc'
import { h } from 'vue'
import { renderToString } from 'vue/server-renderer'

const file = fileURLToPath(new URL('../src/components/JournalLibrary.vue', import.meta.url))
let component
async function render(games, state = {}, selected = 0) {
  assert.ok(existsSync(file), '缺少清单双页组件')
  if (!component) {
    const { descriptor } = parse(readFileSync(file, 'utf8'))
    const { content } = compileScript(descriptor, { id: 'library', inlineTemplate: true })
    const result = buildSync({
      stdin: { contents: content, resolveDir: dirname(file) }, platform: 'node',
      bundle: true, write: false, external: ['vue', '*.vue'],
      define: { __APP_VERSION__: '"test"', __APP_BUILD_TIME__: '"test"' },
    })
    const module = {}
    const require = createRequire(import.meta.url)
    // 图片和图标不参与清单筛选；汇率模块初始化只读本地偏好。
    new Function('module', 'require', 'localStorage', result.outputFiles[0].text)(module,
      id => id.endsWith('.vue') ? () => null : require(id), { getItem: () => null })
    component = module.exports.default
  }
  return renderToString(h(component, { games, selected, state: {
    query: '', filter: 'all', sort: 'hours', scroll: 0, ...state,
  } }))
}

const games = [
  { appId: 120, name: 'Alpha 12', playtimeForever: 180 },
  { appId: 12, name: 'Beta', playtimeForever: 0 },
]

test('数字查询优先显示精确 AppID，同时保留模糊匹配', async () => {
  const html = await render(games, { query: ' 12 ' })
  assert.match(html, /AppID 12</)
  assert.ok(html.indexOf('Beta') < html.indexOf('Alpha 12'))
})

test('筛选挡住搜索结果时提供全库入口，不展示上次记录', async () => {
  const html = await render(games, { query: 'beTA', filter: 'played' }, 120)
  assert.match(html, /在全部游戏中查找/)
  assert.doesNotMatch(html, /Alpha 12/)
  assert.doesNotMatch(await render(games, { query: 'missing', filter: 'played' }), /在全部游戏中查找/)
})

test('未游玩包含零分钟，近两周按拥有游戏的上次游玩时间筛选', async () => {
  const recent = { appId: 3, name: 'Gamma', playtimeForever: 1, rtimeLastPlayed: Math.floor(Date.now() / 1000) }
  assert.match(await render(games, { filter: 'zero' }), /AppID 12</)
  const html = await render([...games, recent], { filter: 'recent' })
  assert.match(html, /AppID 3</)
  assert.doesNotMatch(html, /Alpha 12|Beta/)
})

test('大库仅渲染可视窗口，右页可独立展示远端选中项', async () => {
  const many = Array.from({ length: 10000 }, (_, i) => ({ appId: i + 1, name: `Title${i}`, playtimeForever: 1 }))
  const html = await render(many, {}, 9999)
  assert.match(html, /AppID 9999</)
  assert.ok(html.split('Title').length < 100)
})
