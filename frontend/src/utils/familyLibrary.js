import { readQueryCache } from './queryCache.js'

export function ownedGamesFromCache(steamId) {
  const hit = readQueryCache('owned', steamId)
  return hit?.data?.games || []
}

export function familySharedGames(accountId, currentGames, accounts) {
  const owned = new Set((currentGames || []).map(g => Number(g.appId)).filter(id => id > 0))
  const byApp = new Map()
  for (const acc of accounts || []) {
    if (!acc || acc.id === accountId) continue
    mergeFamilyOwner(byApp, owned, acc)
  }
  return [...byApp.values()]
}

function mergeFamilyOwner(byApp, owned, acc) {
  for (const g of ownedGamesFromCache(acc.steamId)) {
    const id = Number(g.appId)
    if (!id || owned.has(id)) continue
    const rec = byApp.get(id) || { ...g, owners: [] }
    if (!rec.name && g.name) rec.name = g.name
    rec.owners = [...rec.owners, { accountId: acc.id, steamId: acc.steamId, label: acc.label || '' }]
    byApp.set(id, rec)
  }
}

export function accountExtraCcs(accounts) {
  return [...new Set((accounts || []).map(a => String(a.region || '').trim()).filter(Boolean))]
}

export function uniqueAppIds(lists) {
  const seen = new Set()
  const out = []
  for (const list of lists || []) {
    for (const g of list || []) {
      const id = Number(g?.appId ?? g)
      if (id > 0 && !seen.has(id)) {
        seen.add(id)
        out.push(id)
      }
    }
  }
  return out
}
