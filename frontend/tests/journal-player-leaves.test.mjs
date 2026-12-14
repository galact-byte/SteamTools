import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import * as vue from 'vue'
import { transformSync } from 'esbuild'
import { parse, compileScript, compileStyle } from 'vue/compiler-sfc'

const contracts = {
  Profile: ['<dl', 'copyText(profile.steamId', "go('owned')", "go('friends')", "go('gamestats')", "go('wishlist')", "go('achievements'", '<StatsHBarChart'],
  Dashboard: ['<dl', "emit('open-profile', row.accountId)", "emit('navigate', 'owned'", "emit('navigate', 'gamestats'", "emit('refresh')", "emit('cancel')"],
  RecentGames: ['<ol', '<AppIdLink', 'formatPlaytime(g.playtime2Weeks)', 'formatPlaytime(g.playtimeForever)'],
  Friends: ['<ul', 'visibleFriends', 'openSteamProfile(f.steamId)', 'ref="sentinel"', 'v-model="search"', '<ExportPicker', ':rows="friends"'],
  Bans: ['<dl', 'hasCommunity', 'hasVac', 'hasGameBan', 'ban.economyBan', 'daysText', '<AppIdLink'],
  Badges: ['<progress', 'visibleRows', 'toggleSort(', 'openBadge(row)', 'ref="sentinel"', 'exportCSV(', 'exportJSON(', '<ExportPicker', ':rows="filteredRows"'],
}
for (const [page, required] of Object.entries(contracts)) {
  test(`${page} 右页保留数据与操作，不重复书框或横向宽表`, () => {
    const filename = `${page}View.vue`
    const source = readFileSync(new URL(`../src/components/${filename}`, import.meta.url), 'utf8')
    const { descriptor, errors } = parse(source, { filename })
    assert.deepEqual(errors, [])
    const html = descriptor.template.content
    assert.ok(!/<h2|<table|<DataTable|class="panel"/.test(html), '不应嵌套旧面板、标题或宽表')
    for (const part of required) assert.ok(html.includes(part), part)
    compileScript(descriptor, { id: page, inlineTemplate: true })
    const css = descriptor.styles[0].content
    assert.match(css, /var\(--line\)/)
    assert.deepEqual(compileStyle({ source: css, filename, id: page, scoped: true }).errors, [])
  })
}

function renderLeaf(page, props) {
  const file = new URL(`../src/components/${page}View.vue`, import.meta.url)
  const { descriptor } = parse(readFileSync(file, 'utf8'))
  const { content } = compileScript(descriptor, { id: page, inlineTemplate: true })
  const mod = {}
  new Function('module', 'require', transformSync(content, { format: 'cjs' }).code)(mod, key => key === 'vue' ? vue : {})
  const events = []
  const render = mod.exports.default.setup(props, { emit: (...args) => events.push(args) })
  const walk = node => [node, ...(Array.isArray(node.children) ? node.children.flatMap(walk) : [])]
  const nodes = walk(render({}, []))
  return { events, buttons: nodes.filter(n => n.type === 'button'), text: nodes.map(n => typeof n.children === 'string' ? n.children : '').join('') }
}

test('总览的账号、款数和时长分别触发一次对应账号的导航', () => {
  const accounts = [{ accountId: 'A', status: 'ok', isPublic: true }, { accountId: 'B', status: 'error' }]
  const { events, buttons } = renderLeaf('Dashboard', { accounts, result: { accounts } })
  for (const button of buttons) button.props.onClick()
  assert.deepEqual(events, [['refresh'], ['open-profile', 'A'], ['navigate', 'owned', 'A'], ['navigate', 'gamestats', 'A'], ['open-profile', 'B']])
})

test('VAC 和社区封禁分开呈现，零天不等于无记录', () => {
  const ban = { steamId: '1', communityBanned: true, daysSinceLastBan: 0 }
  const { text } = renderLeaf('Bans', { result: { ban } })
  assert.match(text, /无 VAC 封禁/)
  assert.match(text, /社区封禁有/)
  assert.match(text, /0 天前/)
})
