import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { buildSync } from 'esbuild'
import { compileScript, parse } from 'vue/compiler-sfc'
import * as Vue from 'vue'
import { renderToString } from 'vue/server-renderer'

const modules = {
  vue: Vue,
  './Icon.vue': () => null,
  './AppIdInput.vue': () => Vue.h('button', '查询成就'),
  '../utils/profileBoard.js': { ownedGamesOf: (_, result) => result?.games },
  '../utils/storePrices.js': { realAppName: name => name, unnamedAppLabel: id => String(id) },
  './storePrices.js': { displayAppName: game => game.name },
  '../composables/useFx.js': { fxEnabled: Vue.ref(false), fxUnify: Vue.ref(false), steamAmount: cents => cents / 100, ZERO_DEC: new Set() },
  '../utils/ownedEnrich.js': {
    overlayOwnedGame: game => game, storeItemOf: () => ({}), failedStoreIds: () => [],
    peekStoreCache() {}, peekReviewCache() {}, peekStoreFallbacks() {}, peekReviewFallbacks() {},
  },
  '../utils/familyLibrary.js': { accountExtraCcs: () => [] },
  '../utils/genreEnrich.js': { ownedGenreJob: { map: {} }, peekGenreCache() {}, peekGenreFallbacks() {} },
  '../utils/regions.js': { storeCC: region => region },
  '../utils/queryCache.js': { readQueryCache: () => null },
  '../composables/useAppConfirm.js': { useQueryHotkey: () => Vue.ref(0) },
}
function evaluate(content) {
  const mod = {}
  const js = buildSync({ stdin: { contents: content }, format: 'cjs', write: false })
  new Function('module', 'require', js.outputFiles[0].text)(mod, id => modules[id] || (id.endsWith('.vue') ? () => null : {}))
  return mod.exports
}
function load(name) {
  const path = new URL(`../src/components/${name}.vue`, import.meta.url)
  const { descriptor } = parse(readFileSync(path, 'utf8'))
  const { content } = compileScript(descriptor, { id: name, inlineTemplate: true })
  return modules[`./${name}.vue`] = evaluate(content).default
}

modules['../utils/libraryStats.js'] = evaluate(readFileSync(new URL('../src/utils/libraryStats.js', import.meta.url), 'utf8'))
const Leaves = load('StatsLeaves')
const achievements = load('AchievementsView')
const gameStats = load('GameStatsView')
for (const [name, title] of [['AchievementsView', '游戏成就'], ['GameStatsView', '游戏库估值']]) {
  test(`${name} 无缓存时仍能访问完整目录与查询操作`, async () => {
    const view = name === 'AchievementsView' ? achievements : gameStats
    const html = await renderToString(Vue.h(view))
    assert.equal((html.match(/class="leaf"/g) || []).length, 2)
    assert.ok(html.includes(`<h2>${title}</h2>`))
    for (const label of ['统计索引', '游戏库估值', '类型与标签', '活跃与沉睡', '评测分布', '游戏成就', '游玩时长', '单游戏统计']) assert.ok(html.includes(label), label)
    assert.ok(html.includes(name === 'AchievementsView' ? '查询成就' : '从 Steam 刷新游戏库'))
  })
}

test('点击统计目录保留目标子页，切换账号不沿用其他账号的选择', async () => {
  const events = []
  const renderer = Vue.createRenderer({
    createElement: tag => ({ tag, children: [] }),
    createText: text => ({ text }), createComment: () => ({}),
    insert(child, parent) { parent.children.push(child) },
    setElementText(node, text) { node.text = text },
    patchProp(node, key, _, value) { node[key] = value },
  })
  const root = { children: [] }
  renderer.render(Vue.h(Leaves, { steamId: 'a', achievements: true, onNavigate: target => events.push(target) }), root)
  const buttons = root.children[0].children[0].children.find(n => n.tag === 'nav').children.filter(n => n.tag === 'button')
  buttons.find(b => b.children.some(n => n.text === '评测分布')).onClick()
  assert.deepEqual(events, ['gamestats'])
  const html = id => renderToString(Vue.h(gameStats, { steamId: id }))
  assert.match(await html('a'), /<h2>评测分布<\/h2>/)
  assert.match(await html('b'), /<h2>游戏库估值<\/h2>/)
})

test('估值页使用游戏库的价格与折扣，区分原价与当前价格', async () => {
  const games = [{ appId: 1, name: '测试游戏', initialCents: 2500, priceCents: 1500, currency: 'CNY', isDiscounted: true }]
  const html = await renderToString(Vue.h(gameStats, { accounts: [{ id: 'c' }], steamId: 'c', ownedResult: { games } }))
  assert.match(html, /当前折后合计<strong>¥15\.00/)
  assert.match(html, /原价合计<strong>¥25\.00/)
  assert.match(html, /折扣游戏<strong>1 款 · 100%/)
})

test('成就详情保留解锁率、隐藏标记、描述、时间与导出', async () => {
  const result = { appId: 12, gameName: '测试游戏', totalCount: 2, unlockedCount: 1, achievements: [
    { apiName: 'first', achieved: true, unlockTime: '2026-01-01', description: '达成条件' },
    { apiName: 'second', hidden: true },
  ] }
  const html = await renderToString(Vue.h(achievements, { result }))
  for (const text of ['测试游戏', '1 / 2 · 50%', '隐藏', '达成条件', '2026-01-01', '导出 Excel', '复制概要']) assert.ok(html.includes(text), text)
})
