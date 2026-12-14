import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { fileURLToPath } from 'node:url'
import { build } from 'esbuild'
import { parse, compileScript } from 'vue/compiler-sfc'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'

const dir = fileURLToPath(new URL('../src/components/', import.meta.url))
const { descriptor } = parse(readFileSync(`${dir}/WishlistView.vue`, 'utf8'))
const { content } = compileScript(descriptor, { id: 'wishlist', inlineTemplate: true })
const bundle = await build({
  stdin: { contents: content, resolveDir: dir }, write: false, bundle: true,
  platform: 'node', external: ['vue', '*.vue'],
  define: { __APP_VERSION__: '"test"', __APP_BUILD_TIME__: '""' },
})
const mod = {}
const require = createRequire(import.meta.url)
new Function('module', 'require', 'localStorage', bundle.outputFiles[0].text)(mod,
  id => id.endsWith('.vue') ? () => null : require(id), { getItem: () => null })
const render = props => renderToString(createSSRApp(mod.exports.default, props))
const game = appId => ({ appId, name: `标题${appId}`, price: `¥${appId}`, priority: appId })

test('左页默认选中首款，右页只展示它的真实价格标签', async () => {
  const html = await render({ result: { items: [game(11), game(22)] } })
  const [list, detail] = html.split('价格标签')
  assert.match(list, /aria-pressed="true"/)
  assert.match(list, /标题22/)
  assert.match(detail, /标题11/)
  assert.doesNotMatch(detail, /标题22/)
  assert.match(detail, /优先级/)
})

test('切换目录项同步更新价格，批量勾选与详情选择相互独立', async () => {
  const view = mod.exports.default
  const app = createSSRApp({
    ...view,
    setup(props, ctx) {
      const draw = view.setup(props, ctx)
      function nodes(node) {
        return [node, ...(Array.isArray(node.children) ? node.children.flatMap(nodes) : [])]
      }
      return () => {
        const find = check => nodes(draw({ $slots: ctx.slots }, [])).filter(check)
        find(n => n.props?.['aria-pressed'] === false)[0].props.onClick()
        assert.equal(find(n => n.type === 'strong')[0].children[0].props.price, '¥22')
        find(n => n.children === '比价与导出')[0].props.onClick()
        const checkbox = () => find(n => n.props?.['aria-label'] === '勾选 标题11')[0]
        checkbox().props.onChange({ target: { checked: true } })
        assert.equal(checkbox().props.checked, true)
        assert.equal(find(n => n.props?.['aria-pressed'] === true)[0].props.title, '标题22')
        return draw({ $slots: ctx.slots }, [])
      }
    },
  }, { result: { items: [game(11), game(22)] } })
  const html = await renderToString(app)
  for (const action of ['导出 JSON', '导出 CSV', '导出 Excel', '跨区对照']) assert.ok(html.includes(action))
})

test('大愿望单分批展示，无名项目用游戏编号', async () => {
  const html = await render({ result: { items: [{ appId: 901 }, ...Array.from({ length: 500 }, (_, i) => game(i + 1))] } })
  assert.match(html, /游戏编号 901/)
  assert.equal(html.match(/aria-pressed=/g)?.length, 200)
  assert.doesNotMatch(html, /标题500/)
})

test('请求失败时两页均不展示旧结果，空愿望单不生成价格', async () => {
  const html = await render({ result: { items: [game(33)] }, error: '离线' })
  assert.match(html, /离线/)
  assert.doesNotMatch(html, /标题33/)
  assert.match(await render({ result: { items: [] } }), /无愿望单数据/)
})
