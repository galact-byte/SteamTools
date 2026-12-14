import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { fileURLToPath } from 'node:url'
import { buildSync } from 'esbuild'
import { parse, compileScript, compileStyle } from 'vue/compiler-sfc'
import { h } from 'vue'
import { renderToString } from 'vue/server-renderer'

const dir = fileURLToPath(new URL('../src/components/', import.meta.url))
const { descriptor, errors } = parse(readFileSync(`${dir}/LevelCalcView.vue`, 'utf8'))
assert.deepEqual(errors, [])
const id = 'level-reader'
const style = descriptor.styles[0]
assert.ok(style.scoped)
assert.deepEqual(compileStyle({ source: style.content, id, scoped: true, filename: 'LevelCalcView.vue' }).errors, [])
const { outputFiles } = buildSync({
  stdin: { contents: compileScript(descriptor, { id, inlineTemplate: true }).content, resolveDir: dir },
  platform: 'node', bundle: true, write: false, external: ['vue', '*.vue', '*/go/main/App', '*/errorLog.js'],
})
const mod = {}
const require = createRequire(import.meta.url)
new Function('module', 'require', outputFiles[0].text)(mod, name => {
  if (name === 'vue') return require(name)
  if (name.endsWith('.vue')) return () => h('div')
  return {}
})
const Level = mod.exports.default

test('等级计算独占工具右页，三种算法可直接切换', async () => {
  const html = await renderToString(h(Level))
  assert.match(html, /^<section class="paper chapter insert folio right-page inline levelcalc" id="tool-reader"/)
  assert.match(html, /<h2[^>]*>等级经验<\/h2>/)
  assert.equal((html.match(/aria-pressed=/g) || []).length, 3)
  for (const label of ['升级计算', '等级查经验', '经验查等级', '使用账号等级', '重置']) assert.ok(html.includes(label), label)
})

// 直接操作编译后的模板事件，不依赖浏览器或 Steam 服务。
function calculator() {
  const render = Level.setup({ accounts: [], activeId: '' }, { expose() {}, emit() {} })
  const actions = []
  function nodes(node) {
    if (!node?.type) return []
    return [node, ...(Array.isArray(node.children) ? node.children.flatMap(nodes) : [])]
  }
  return {
    mode(index) { actions.push(tree => tree.filter(n => n.props?.['aria-pressed'] != null)[index].props.onClick()) },
    fill(...values) { actions.push(tree => tree.filter(n => n.type === 'input').forEach((n, i) => n.props['onUpdate:modelValue'](values[i]))) },
    html: () => renderToString(h(() => {
      for (const action of actions.splice(0)) action(nodes(render({}, [])))
      return render({}, [])
    })),
  }
}

test('升级按累计经验而非等级比例显示双徽章，错误输入清空旧结果', async () => {
  const calc = calculator()
  calc.fill(22, 30)
  const html = await calc.html()
  assert.equal((html.match(/class="seal"/g) || []).length, 2)
  for (const text of ['<progress', '60%', '2,400 经验', '24 套卡牌', '6,000 经验']) assert.ok(html.includes(text), text)
  for (const target of [22, 30.5, 5001]) {
    calc.fill(22, target)
    assert.doesNotMatch(await calc.html(), /<progress/)
    assert.match(await calc.html(), /role="alert"/)
  }
})

test('等级查经验与反查的结果隔离，零级、跨档和最大等级均可显示', async () => {
  const calc = calculator()
  calc.mode(1)
  calc.fill(0)
  assert.match(await calc.html(), /0 套卡牌/)
  calc.fill(30)
  assert.match(await calc.html(), /6,000 经验/)
  calc.mode(2)
  calc.fill(1100)
  const html = await calc.html()
  assert.match(html, /本级经验 · 50%/)
  assert.doesNotMatch(html, /6,000 经验/)
  calc.fill(125250000)
  assert.match(await calc.html(), /5000/)
  assert.doesNotMatch(await calc.html(), /NaN|Infinity|5001/)
})
