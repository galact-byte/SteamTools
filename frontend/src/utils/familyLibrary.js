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
    rec.owners = [...rec.owners, {
      accountId: acc.id,
      steamId: acc.steamId,
      label: acc.label || '',
      region: acc.region || '',
    }]
    byApp.set(id, rec)
  }
}

export function accountExtraCcs(accounts) {
  return [...new Set((accounts || []).map(a => String(a.region || '').trim()).filter(Boolean))]
}

export function ownerRegionOf(game, accounts, fallback) {
  for (const o of game?.owners || []) {
    const acc = (accounts || []).find(a => a.id === o.accountId || a.steamId === o.steamId)
    const r = String(acc?.region || o.region || '').trim()
    if (r) return r.toUpperCase()
  }
  return String(fallback || 'CN').toUpperCase()
}

export function storeCcByAppId(ownedGames, familyGames, accounts, currentCc) {
  const cur = String(currentCc || 'CN').toUpperCase() || 'CN'
  const map = {}
  for (const g of ownedGames || []) {
    const id = Number(g.appId)
    if (id > 0) map[id] = cur
  }
  for (const g of familyGames || []) {
    const id = Number(g.appId)
    if (id > 0) map[id] = ownerRegionOf(g, accounts, cur)
  }
  return map
}

export function groupIdsByCc(ids, ccById, defaultCc) {
  const fallback = String(defaultCc || 'CN').toUpperCase() || 'CN'
  const groups = {}
  for (const raw of ids || []) {
    const id = Number(raw)
    if (!(id > 0)) continue
    const cc = String(ccById?.[id] || ccById?.[String(id)] || fallback).toUpperCase()
    if (!groups[cc]) groups[cc] = []
    groups[cc].push(id)
  }
  return groups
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
