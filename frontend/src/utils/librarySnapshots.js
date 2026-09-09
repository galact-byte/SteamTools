import { displayAppName } from './storePrices.js'

const PREFIX = 'steamtools-owned-snapshots:'
const MAX = 10

function key(steamId) {
  return PREFIX + steamId
}

export function readSnapshots(steamId) {
  if (!steamId) return []
  try {
    const parsed = JSON.parse(localStorage.getItem(key(steamId)) || '[]')
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

function sameSet(a, b) {
  if (a.length !== b.length) return false
  const sa = new Set(a)
  return b.every(id => sa.has(id))
}

export function pushOwnedSnapshot(steamId, games) {
  if (!steamId || !games) return
  const items = games.map(g => ({ appId: g.appId, name: g.name || '' }))
  const ids = items.map(g => g.appId)
  const list = readSnapshots(steamId)
  if (list[0] && sameSet(list[0].appIds || [], ids)) return
  list.unshift({
    at: new Date().toISOString(),
    appIds: ids,
    games: items,
  })
  try {
    localStorage.setItem(key(steamId), JSON.stringify(list.slice(0, MAX)))
  } catch { /* quota */ }
}

export function diffSnapshots(older, newer) {
  const oldIds = new Set(older?.appIds || [])
  const newIds = new Set(newer?.appIds || [])
  const names = {}
  for (const g of [...(older?.games || []), ...(newer?.games || [])]) {
    names[g.appId] = displayAppName(g)
  }
  const added = [...newIds].filter(id => !oldIds.has(id)).map(id => ({ appId: id, name: names[id] }))
  const removed = [...oldIds].filter(id => !newIds.has(id)).map(id => ({ appId: id, name: names[id] }))
  return { added, removed }
}
