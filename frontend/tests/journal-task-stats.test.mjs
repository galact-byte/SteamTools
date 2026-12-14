import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { transformSync } from 'esbuild'
import { compileScript, parse } from 'vue/compiler-sfc'
import * as Vue from 'vue'
import { renderToString } from 'vue/server-renderer'
import * as toolReader from '../src/utils/toolReader.js'

const tasks = Vue.ref([])
const center = Vue.reactive({ open: true })
const modules = {
  vue: Vue,
  './Icon.vue': () => null,
  '../utils/toolReader.js': toolReader,
  '../utils/storePrices.js': { displayAppName: g => g.name },
  '../utils/libraryStats.js': { formatPlaytime: m => `${m} 分钟` },
  '../composables/useAppConfirm.js': { useEscapeTick: () => Vue.ref(0), useAppConfirm: () => async () => false },
  '../utils/enrichIgnore.js': { enrichIgnore: {}, hasIgnored: () => false },
  '../utils/storeCatalog.js': { isGlobalTaskAccount: () => false },
  '../utils/taskCenter.js': {
    taskCenter: center, currentTasks: tasks, runningCount: Vue.computed(() => tasks.value.filter(t => ['running','pending','suspended'].includes(t.status)).length),
    hasFinishedHint: Vue.ref(false), hasFinished: Vue.ref(true), statusLabel: s => s, taskOutcomeView: () => ({}),
  },
}
function load(name) {
  const url = new URL(`../src/components/${name}.vue`, import.meta.url)
  const { descriptor } = parse(readFileSync(url, 'utf8'))
  const { content } = compileScript(descriptor, { id: name, inlineTemplate: true })
  const mod = {}
  new Function('module', 'require', transformSync(content, { format: 'cjs' }).code)(mod, id => modules[id] || {})
  return mod.exports.default
}
modules['./JournalArt.vue'] = load('JournalArt')
const Index = load('JournalIndex')
const Center = load('TaskCenter')
const Directory = load('ToolDirectory')

test('切换至实验工具后目录保留全部说明，仅选中当前工具，关闭实验入口后不留空行', async () => {
  const ids = ['news','players','humble','steampy','smis','levelcalc','storebrowse','hikari','steamgal','adultonly','dlsite','bannedgames']
  const items = ids.map(id => ({ id, label: id, icon: 'star' }))
  for (const selected of ['levelcalc', 'storebrowse', 'bannedgames']) {
    const html = await renderToString(Vue.h(Directory, { items, selected }))
    const rows = [...html.matchAll(/<button[^>]+data-tool="([^"]+)"[^>]*>[\s\S]*?<\/button>/g)]
    assert.deepEqual(rows.map(row => row[1]), ids)
    assert.deepEqual(rows.filter(row => row[0].includes('aria-pressed="true"')).map(row => row[1]), [selected])
    for (const [row, id] of rows) assert.match(row, /<small>[^<]+<\/small>/, id)
    assert.ok(html.includes('实验功能'))
  }
  const regular = await renderToString(Vue.h(Directory, { items: items.slice(0,6), selected: 'news' }))
  assert.doesNotMatch(regular, /实验功能|storebrowse/)
})

test('任务中心在书内分列未结束任务与历史，保留操作', async () => {
  tasks.value = ['running','pending','suspended','failed','canceled','success'].map(status => ({ status, taskId: status, taskName: `任务-${status}` }))
  const ctx = {}
  const header = await renderToString(Vue.h(Center), ctx)
  assert.ok(header.includes('任务中心 (3)'))
  const pages = ctx.teleports['#task-pages']
  assert.ok(pages)
  const [left, right] = pages.split('任务历史')
  for (const label of ['任务-running','任务-pending','任务-suspended','取消','继续补全']) assert.ok(left.includes(label), label)
  for (const label of ['任务-failed','任务-canceled','任务-success','运行日志','清空忽略列表','清空历史']) assert.ok(right.includes(label), label)
  assert.doesNotMatch(left, /任务-failed/)
  assert.doesNotMatch(right, /任务-running/)
})

test('没有任务时两页分别解释空态，关闭后不占用书页', async () => {
  tasks.value = []
  const ctx = {}
  const header = await renderToString(Vue.h(Center), ctx)
  assert.ok(header.includes('任务中心</span>'))
  assert.match(ctx.teleports['#task-pages'] || '', /暂无进行中的任务[\s\S]*暂无任务历史/)
  center.open = false
  const closed = {}
  await renderToString(Vue.h(Center), closed)
  assert.ok(!closed.teleports?.['#task-pages'])
})

test('代表游戏取最高时长，缺图用标题；条长相对榜首，文字按全库占比', async () => {
  const games = [30, 60, 0, 30].map((playtimeForever, appId) => ({ appId, playtimeForever, name: `游戏${appId}` }))
  const html = await renderToString(Vue.h(Index, { page: 'stats', games }))
  assert.match(html, /art-fallback[^>]*><em>游戏1<\/em>/)
  assert.match(html, /width:100%[\s\S]*50\.0%[\s\S]*width:50%[\s\S]*25\.0%/)
  assert.ok(html.includes('显示小时') && html.includes('游戏成就') && html.includes('详细统计'))
  assert.doesNotMatch(html, /游戏2|<img/)
})

test('未游玩时不显示代表作和占比', async () => {
  const html = await renderToString(Vue.h(Index, { page: 'stats', games: [{ playtimeForever: 0 }] }))
  assert.match(html, /暂无游玩记录/)
  assert.doesNotMatch(html, /NaN|玩得最多|显示小时|art-fallback/)
})
