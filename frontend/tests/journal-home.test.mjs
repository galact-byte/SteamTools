import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { compileScript, parse } from 'vue/compiler-sfc'
import * as vue from 'vue'
import { transformSync } from 'esbuild'

const file = new URL('../src/components/JournalHome.vue', import.meta.url)
const account = { steamId: '1', label: '本机账号' }
const games = Array.from({ length: 9 }, (_, i) => ({ appId: i + 1, name: `游戏${i + 1}`, playtimeForever: i === 1 ? 0 : 60 }))

// 直接执行 Vue 编译出的渲染函数，保留事件处理器，不挂载图片和图标组件。
function compileHome() {
  const { descriptor } = parse(readFileSync(file, 'utf8'))
  const { content } = compileScript(descriptor, { id: 'home', inlineTemplate: true })
  const { code } = transformSync(content, { format: 'cjs' })
  const mod = {}
  const deps = {
    vue: { ...vue, useId: () => 'stamp' },
    './JournalArt.vue': {},
    './Icon.vue': {},
    '../utils/storePrices.js': { displayAppName: g => g.name },
  }
  new Function('module', 'require', code)(mod, key => deps[key])
  return mod.exports.default
}
const Home = compileHome()

function render(props = {}) {
  const events = []
  const view = Home.setup({ account, games, loaded: true, sheet: 0, ...props }, { emit: (...args) => events.push(args) })
  function walk(v) { return [v, ...(Array.isArray(v.children) ? v.children.flatMap(walk) : [])] }
  const nodes = walk(view({}, []))
  const find = cls => nodes.filter(v => v.props?.class?.split(' ').includes(cls))
  const text = nodes.map(v => typeof v.children === 'string' ? v.children : '').join('')
  return { find, text, events, buttons: nodes.filter(v => v.type === 'button') }
}

test('首页两条、之后四条，跳过未游玩，末页仅可后退', () => {
  for (const [sheet, ids] of [[0, [1, 3]], [1, [4, 5, 6, 7]], [2, [8, 9]]]) {
    const { find, events } = render({ sheet })
    assert.equal(find('paper').length, 2)
    for (const v of find('snap')) v.props.onClick()
    assert.deepEqual(events, ids.map(id => ['record', id]))
    for (const v of find('fold')) v.props.onClick()
    assert.deepEqual(events.slice(ids.length), [[1], [-1, 1], [-1]][sheet].map(d => ['turn', d]))
  }
})

test('个人入口、账号隔离和累计时间', () => {
  const { buttons, text, events } = render({ profile: { profile: { steamId: '2', personaName: '旧账号' } } })
  assert.doesNotMatch(text, /旧账号/)
  assert.match(text, /本机账号/)
  assert.match(text, /8\.0/)
  for (const button of buttons) button.props.onClick()
  for (const id of ['profile', 'dashboard', 'friends', 'badges', 'bans', 'recent', 'list', 'stats', 'accounts']) {
    assert.ok(events.some(([event, key]) => event === 'open' && key === id), id)
  }
})

test('无账号、未查询、加载中、失败、空库与未游玩分别引导', () => {
  const empty = render({ account: null })
  assert.equal(empty.find('snap').length, 0)
  empty.buttons[0].props.onClick()
  assert.deepEqual(empty.events[0], ['open', 'accounts'])
  const query = render({ loaded: false })
  assert.equal(query.find('snap').length, 0)
  query.find('query-library')[0].props.onClick()
  assert.deepEqual(query.events, [['query']])
  assert.equal(render({ loaded: false, busy: true }).find('query-library').length, 0)
  assert.match(render({ loaded: false, error: '网络异常' }).text, /网络异常/)
  assert.match(render({ games: [] }).text, /游戏库为空/)
  assert.match(render({ games: [games[1]] }).text, /暂无游玩记录/)
})

test('相框仅展示当前账号的真实头像，未匹配或缺失时回退山景插画', () => {
  const withAvatar = render({
    profile: { profile: { steamId: '1', personaName: 'Aurora', avatarFull: 'https://example.invalid/a.jpg' } },
  })
  const photos = withAvatar.find('avatar-photo')
  assert.equal(photos.length, 1)
  assert.equal(photos[0].props.src, 'https://example.invalid/a.jpg')

  const wrongAccount = render({
    profile: { profile: { steamId: '2', personaName: 'Other', avatarFull: 'https://example.invalid/b.jpg' } },
  })
  assert.equal(wrongAccount.find('avatar-photo').length, 0)

  const missingAvatar = render({
    profile: { profile: { steamId: '1', personaName: 'Aurora', avatarFull: '' } },
  })
  assert.equal(missingAvatar.find('avatar-photo').length, 0)
})
