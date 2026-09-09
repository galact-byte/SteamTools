import { ownedGamesFromCache } from './familyLibrary.js'
import { storeCC } from './regions.js'
import { isIgnored, globalIgnoreAccount } from './enrichIgnore.js'

export const GLOBAL_TASK_ACCOUNT = 'all'

export function isGlobalTaskAccount(accountId) {
  const id = String(accountId || '')
  return id === GLOBAL_TASK_ACCOUNT || id.startsWith('all:')
}

export function accountStoreCc(acc) {
  return storeCC(acc?.region || 'CN')
}

export function enrichKey(appId, cc) {
  return `${Number(appId)}:${String(cc || 'CN').toUpperCase()}`
}

export function mergeCcGroups(a, b) {
  const out = {}
  for (const src of [a, b]) {
    for (const [cc, ids] of Object.entries(src || {})) {
      const key = String(cc || 'CN').toUpperCase()
      const set = new Set((out[key] || []).map(Number))
      for (const id of ids || []) {
        const n = Number(id)
        if (n > 0) set.add(n)
      }
      if (set.size) out[key] = [...set]
    }
  }
  return out
}

export function uniqueIdsFromGroups(groups) {
  const seen = new Set()
  const out = []
  for (const ids of Object.values(groups || {})) {
    for (const id of ids || []) {
      const n = Number(id)
      if (n > 0 && !seen.has(n)) {
        seen.add(n)
        out.push(n)
      }
    }
  }
  return out
}

export function pairCountOfGroups(groups) {
  let n = 0
  for (const ids of Object.values(groups || {})) n += (ids || []).length
  return n
}

export function groupsFromFailedItems(items) {
  const groups = {}
  for (const it of items || []) {
    const id = Number(it?.appId)
    if (!(id > 0)) continue
    const cc = String(it.cc || 'CN').toUpperCase()
    if (!groups[cc]) groups[cc] = []
    if (!groups[cc].includes(id)) groups[cc].push(id)
  }
  return groups
}

export function groupHint(groups) {
  const parts = Object.entries(groups || {})
    .filter(([, ids]) => ids?.length)
    .map(([cc, ids]) => `${cc} ${ids.length}`)
  if (!parts.length) return ''
  const games = uniqueIdsFromGroups(groups).length
  const pairs = pairCountOfGroups(groups)
  return `${games}款游戏 · ${pairs}个区服请求（${parts.join(' · ')}）`
}

function pairOwnersFromAccounts(accounts) {
  const owners = new Map()
  for (const acc of accounts || []) {
    if (!acc?.steamId) continue
    const cc = accountStoreCc(acc)
    for (const g of ownedGamesFromCache(acc.steamId)) {
      const id = Number(g.appId)
      if (!(id > 0)) continue
      const key = enrichKey(id, cc)
      const rec = owners.get(key) || { id, cc, accountIds: [] }
      if (!rec.accountIds.includes(acc.id)) rec.accountIds.push(acc.id)
      owners.set(key, rec)
    }
  }
  return owners
}

export function catalogGroupsFromAccounts(accounts) {
  const groups = {}
  for (const rec of pairOwnersFromAccounts(accounts).values()) {
    if (!groups[rec.cc]) groups[rec.cc] = []
    groups[rec.cc].push(rec.id)
  }
  return groups
}

function pairIgnored(type, rec) {
  if (isIgnored(type, rec.id, globalIgnoreAccount(rec.cc))) return true
  if (type === 'store' && isIgnored('genre', rec.id, globalIgnoreAccount(rec.cc))) return true
  const ids = rec.accountIds || []
  if (!ids.length) return false
  return ids.every(aid => {
    if (isIgnored(type, rec.id, aid)) return true
    return type === 'store' && isIgnored('genre', rec.id, aid)
  })
}

export function filterGroupsIgnored(groups, accounts, type) {
  const owners = pairOwnersFromAccounts(accounts)
  const out = {}
  for (const [cc, ids] of Object.entries(groups || {})) {
    const keep = []
    for (const id of ids || []) {
      const rec = owners.get(enrichKey(id, cc)) || { id: Number(id), cc, accountIds: [] }
      if (pairIgnored(type, rec)) continue
      keep.push(Number(id))
    }
    if (keep.length) out[cc] = keep
  }
  return out
}

export function needGroupsFrom(groups, needFn) {
  const out = {}
  for (const [cc, ids] of Object.entries(groups || {})) {
    const keep = needFn(ids, cc)
    if (keep.length) out[cc] = keep
  }
  return out
}

export function attachGenreNeed(storeGroups, genreIds, fallbackCc, catalog) {
  const have = new Set()
  for (const ids of Object.values(storeGroups || {})) {
    for (const id of ids || []) have.add(Number(id))
  }
  let out = storeGroups || {}
  for (const raw of genreIds || []) {
    const id = Number(raw)
    if (!(id > 0) || have.has(id)) continue
    const home = Object.entries(catalog || {}).find(([, ids]) => (ids || []).map(Number).includes(id))
    const cc = String((home && home[0]) || fallbackCc || 'CN').toUpperCase()
    out = mergeCcGroups(out, { [cc]: [id] })
    have.add(id)
  }
  return out
}
