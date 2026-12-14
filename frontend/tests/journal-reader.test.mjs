import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { bundleTiers, readerWindow, loadedCover } from '../src/utils/toolReader.js'

test('新闻与榜单不主动外传游戏编号补图，只复用已加载资源', () => {
  const remote = 'https://example.org/game/header.jpg'
  assert.equal(loadedCover(remote), '')
  assert.equal(loadedCover(remote, { getEntriesByName: () => [{}] }), remote)
  assert.equal(loadedCover('data:image/webp;base64,AAAA'), 'data:image/webp;base64,AAAA')
  assert.equal(loadedCover(null), '')
})

const read = name => readFileSync(new URL(`../src/components/${name}.vue`, import.meta.url), 'utf8')

test('缩略图始终包含当前项，左右边界及空列表不越界', () => {
  assert.deepEqual(readerWindow([], 0), [])
  const rows = Array.from({ length: 10 }, (_, i) => i)
  for (const [i, start] of [[0,0],[4,2],[9,5]]) assert.deepEqual(readerWindow(rows, i).map(t => t.index), rows.slice(start,start+5))
})

test('无封面时以条目序号区分同前缀的标题，仍可查看完整标题', () => {
  const reader = read('ToolReader')
  assert.ok(reader.includes('t.row.rank ?? t.index + 1'))
  assert.ok(reader.includes(':title="label(t.row)"'))
})

test('档位累计去重，仅标记高于上一档的新增项目', () => {
  const a = { machineName: 'a', name: '甲' }, b = { machineName: 'b', name: '乙' }
  const tiers = bundleTiers([{ items: [a] }, { items: [a,b] }, { items: [{name:'丙'}] }])
  assert.deepEqual(tiers.map(t => t.games.length), [1,2,3])
  assert.deepEqual(tiers.map(t => t.games.filter(g => g.added).map(g => g.name)), [[],['乙'],['丙']])
  assert.equal(a.added, undefined)
})

test('任务双页保持源视图挂载，六项工具在右页原位切换', () => {
  const frame = read('JournalFrame')
  assert.match(frame, /id="task-pages"/)
  assert.match(frame, /taskCenter.open/)
  assert.doesNotMatch(read('JournalIndex'), /tools.value.slice/)
  for (const name of ['NewsView','PlayersOnlineView','HumbleBundlesView','SteampyCdkView','SmisExchangeView']) {
    assert.ok(read(name).includes('<ToolReader'), name)
    assert.doesNotMatch(read(name), /MarketDetail|<dialog/)
  }
})
