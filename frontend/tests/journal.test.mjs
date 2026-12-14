import { test } from 'node:test'
import assert from 'node:assert/strict'
import { chapters, findGames, newBookmark, openRecord, goBack, pushPage, resetTrail } from '../src/utils/journal.js'

test('夹页按顺序返回，切章清空临时记录并还原筛选', () => {
  const a = newBookmark()
  a.list.query = 'portal'
  pushPage(a, 'list')
  openRecord(a, 'shelf', 620)
  pushPage(a, 'list')
  pushPage(a, 'settings')
  assert.equal(goBack(a), 'settings')
  assert.equal(goBack(a), 'list')
  assert.equal(a.selected, 620)
  assert.equal(goBack(a), 'shelf')
  assert.equal(a.list.query, 'portal')
  assert.equal(goBack(a), 'list')
  openRecord(a, 'book', 1)
  pushPage(a, 'list')
  resetTrail(a)
  assert.equal(a.list.query, 'portal')
  assert.equal(goBack(a), null)
})

test('六章、全库检索与完整编号优先，不改变数据源', () => {
  assert.deepEqual(Object.values(chapters), ['手账','展架','清单','统计','比对','工具'])
  const games = [1245620,1,2,3,620].map((appId,i) => ({ appId, name: i ? 'Game' : 'Hades', rtimeLastPlayed: i }))
  assert.deepEqual(findGames(games, '').map(g => g.appId), [620,3,2])
  assert.deepEqual(findGames(games, ' 620 ').map(g => g.appId), [620,1245620])
  assert.equal(findGames(games, 'hAdEs')[0].appId, 1245620)
  assert.equal(games[0].appId, 1245620)
})

test('连续查找只需返回一次，恢复原清单、滚动位置与选中项；账号独立', () => {
  const a = newBookmark(), b = newBookmark()
  Object.assign(a.list, { query: 'ABC', scroll: 123, filter: 'zero' })
  a.selected = 1
  openRecord(a, 'list', 2)
  openRecord(a, 'list', 3)
  assert.equal(a.list.filter, 'all')
  assert.equal(a.selected, 3)
  assert.equal(goBack(a), 'list')
  assert.equal(a.list.query, 'ABC')
  assert.equal(a.list.scroll, 123)
  assert.equal(a.selected, 1)
  assert.equal(goBack(a), null)
  assert.equal(b.list.query, '')
  openRecord(a, 'shelf', 18)
  assert.equal(goBack(a), 'shelf')
})
