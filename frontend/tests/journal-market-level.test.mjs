import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { dirname } from 'node:path'
import { fileURLToPath } from 'node:url'
import { buildSync } from 'esbuild'
import { compileScript, parse } from 'vue/compiler-sfc'
import { h, onServerPrefetch } from 'vue'
import { renderToString } from 'vue/server-renderer'
import { mapSteamError } from '../src/utils/errorMapper.js'

const require = createRequire(import.meta.url)
// 让首次加载在服务端渲染前完成，不启动 WebView 或访问外部服务。
function render(name, api = {}) {
  function load(component) {
    const file = fileURLToPath(new URL(`../src/components/${component}.vue`, import.meta.url))
    const { descriptor } = parse(readFileSync(file, 'utf8'))
    const { content } = compileScript(descriptor, { id: component, inlineTemplate: true })
    const { outputFiles } = buildSync({
      stdin: { contents: content, resolveDir: dirname(file) }, platform: 'node', bundle: true, write: false,
      external: ['vue', '*.vue', '*/go/main/App', '*/runtime/runtime', '*/errorLog.js'],
    })
    const mod = {}
    new Function('module', 'require', outputFiles[0].text)(mod, id => {
      if (id === 'vue' && component === name) return { ...require(id), onMounted: onServerPrefetch }
      if (id.endsWith('/go/main/App')) return api
      if (id.endsWith('/runtime/runtime') || id.endsWith('/errorLog.js')) return {}
      if (id === './PriceText.vue') return props => h('span', props.price)
      if (id === './AccountSelect.vue') return () => h('button', '账号')
      if (id.endsWith('.vue')) return load(id.slice(2, -4))
      return require(id)
    })
    return mod.exports.default
  }
  return renderToString(h(load(name)))
}

test('等级工具右页仅有一个标题，直接选择模式，默认手填等级', async () => {
  const html = await render('LevelCalcView')
  assert.equal((html.match(/<h2/g) || []).length, 1)
  assert.equal((html.match(/aria-pressed=/g) || []).length, 3)
  for (const text of ['升级计算', '等级查经验', '经验查等级', '当前等级', '目标等级', '使用账号等级', '重置']) assert.ok(html.includes(text), text)
})

test('缺少全局 Key 时提示设置入口，缺少账号时提示账号管理', () => {
  assert.match(mapSteamError('请填写 Web API Key 或先保存配置'), /设置 → API Key/)
  assert.match(mapSteamError('NoAccounts'), /账号管理/)
})

test('SteamPy 缺少 token 时不请求货架，已有 token 时可用键盘打开缺图条目', async () => {
  let calls = 0
  const api = { GetSteamPyStatus: () => ({ hasToken: false }), GetSteamPyList: () => {
    calls++
    return { items: [{ name: '缺图测试', gameId: 'abc', keyPrice: 19, oriPrice: 25 }] }
  } }
  assert.ok((await render('SteampyCdkView', api)).includes('设置 → SteamPy'))
  assert.equal(calls, 0)
  api.GetSteamPyStatus = () => ({ hasToken: true })
  const html = await render('SteampyCdkView', api)
  assert.equal(calls, 1)
  assert.match(html, /<button[^>]*aria-label="缺图测试"[^>]*aria-pressed="true"/)
  assert.match(html, /<article[^]*<h3>缺图测试<\/h3>/)
  assert.doesNotMatch(html, /aria-haspopup="dialog"/)
  for (const text of ['19.00', '25.00', '上一页', '下一页', '不提供下单']) assert.ok(html.includes(text), text)
})

test('挂刀结果按饰品分行列出报价而非宽表，保留全部筛选与风险提示', async () => {
  const html = await render('SmisExchangeView', { GetSmisExchange: () => ({ items: [{ id: 'a', name: '测试贴纸', platform: 'buff', steamPrice: 42, platPrice: 32, netPrice: 36, ratio: 0.89, steamQty: 63 }] }) })
  assert.ok(!html.includes('<table'))
  assert.equal((html.match(/type="number"/g) || []).length, 6)
  assert.match(html, /aria-label="饰品游戏"[^]*?全部[^]*?CS2[^]*?Dota 2[^]*?class="filters"/)
  for (const text of ['测试贴纸', '网易 Buff', '42.00', '32.00', '36.00', '89.0%', '63', '7日涨跌', '7 天交易冷却', '套现', '最高求购价']) assert.ok(html.includes(text), text)
})
