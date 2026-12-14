export const chapters = { book: '手账', shelf: '展架', list: '清单', stats: '统计', duel: '比对', tools: '工具' }

export const SETTINGS_TABS = [
  { id: 'webkey', label: 'API Key' },
  { id: 'monitor', label: '折扣监控' },
  { id: 'proxy', label: '网络代理' },
  { id: 'steampy', label: 'SteamPy' },
  { id: 'fx', label: '汇率' },
  { id: 'cache', label: '本地缓存' },
]

export function findGames(games, query, name = game => game.name || '') {
  const q = query.trim().toLowerCase()
  if (!q) return games.filter(g => g.rtimeLastPlayed > 0).sort((a, b) => b.rtimeLastPlayed - a.rtimeLastPlayed).slice(0, 3)
  const result = games.filter(g => String(g.appId).includes(q) || name(g).toLowerCase().includes(q))
  const exact = result.findIndex(g => String(g.appId) === q)
  if (exact > 0) result.unshift(result.splice(exact, 1)[0])
  return result
}

export function newBookmark() {
  return {
    chapter: 'book', sheet: 0, shelf: 0, selected: 0, trail: [],
    list: { query: '', filter: 'all', sort: 'hours', scroll: 0 },
  }
}

export function pushPage(mark, page) {
  mark.trail.push({ page })
}

export function openRecord(mark, page, appId, query = '') {
  // 连续搜索共享一次返回；嵌套夹页则各自保留来源。
  if (!mark.trail.at(-1)?.list) {
    mark.trail.push({ page, list: mark.list, selected: mark.selected, shelf: mark.shelf })
  }
  mark.selected = appId
  mark.list = { ...newBookmark().list, query }
}

export function goBack(mark) {
  if (!mark.trail.length) return null
  const { page, ...position } = mark.trail.pop()
  Object.assign(mark, position)
  return page
}

export function resetTrail(mark) {
  while (mark.trail.length) goBack(mark)
}
