import { readQueryCache, listPageCacheData } from './queryCache.js'
import { computeLibraryStats, formatPlaytime, pct } from './libraryStats.js'
import { gameNameOf } from './gameNameIndex.js'
import { displayAppName, realAppName, unnamedAppLabel } from './storePrices.js'

export function pageData(page, steamId) {
  if (!steamId) return null
  return readQueryCache(page, steamId)?.data || null
}

export function ownedGamesOf(steamId, live) {
  return live?.games || pageData('owned', steamId)?.games || []
}

export function hoursCardText(minutes) {
  const m = Math.max(0, Number(minutes) || 0)
  if (!m) return '0 小时'
  if (m < 60) return `${m} 分钟`
  return `${Math.floor(m / 60)} 小时`
}

export function accountAgeText(dateStr) {
  const start = Date.parse(String(dateStr || '').slice(0, 10))
  if (!Number.isFinite(start)) return ''
  const then = new Date(start)
  const now = new Date()
  let months = (now.getFullYear() - then.getFullYear()) * 12 + (now.getMonth() - then.getMonth())
  if (now.getDate() < then.getDate()) months -= 1
  if (months < 1) return '不足1个月'
  const y = Math.floor(months / 12)
  const mo = months % 12
  if (y && mo) return `${y}年${mo}个月`
  if (y) return `${y}年`
  return `${mo}个月`
}

export function playerLevelOf(steamId, accounts) {
  const badges = pageData('badges', steamId)
  if (badges && badges.playerLevel != null) return badges.playerLevel
  const acc = (accounts || []).find(a => a.steamId === steamId)
  if (acc?.cachedAt && acc.level != null) return acc.level
  return null
}

export function wishlistCountOf(steamId, live) {
  const data = live || pageData('wishlist', steamId)
  if (!data) return null
  return data.count ?? (data.items || []).length
}

function pushUnlocks(list, data) {
  const game = realAppName(data.gameName) || gameNameOf(data.appId) || unnamedAppLabel(data.appId)
  for (const a of data.achievements || []) {
    if (!a.achieved || !a.unlockTime) continue
    list.push({
      name: a.displayName || a.apiName,
      game,
      appId: data.appId,
      at: a.unlockTime,
    })
  }
}

export function collectAchievements(steamId) {
  const packs = listPageCacheData('achievements', steamId)
  if (!packs.length) return null
  let unlocked = 0
  let total = 0
  const recent = []
  for (const data of packs) {
    unlocked += Number(data.unlockedCount) || 0
    total += Number(data.totalCount) || 0
    pushUnlocks(recent, data)
  }
  recent.sort((a, b) => String(b.at).localeCompare(String(a.at)))
  const rate = total ? Math.round((unlocked / total) * 100) : 0
  return { gameCount: packs.length, unlocked, total, rate, recent: recent.slice(0, 3) }
}

export function recentPlayed(games, n = 3) {
  return [...(games || [])]
    .filter(g => g.rtimeLastPlayed > 0)
    .sort((a, b) => (b.rtimeLastPlayed || 0) - (a.rtimeLastPlayed || 0))
    .slice(0, n)
}

export function topPlaytimeRows(games, n = 5) {
  return [...(games || [])]
    .filter(g => g.playtimeForever > 0)
    .sort((a, b) => (b.playtimeForever || 0) - (a.playtimeForever || 0))
    .slice(0, n)
    .map(g => ({
      appId: g.appId,
      name: realAppName(g.name) || gameNameOf(g.appId) || displayAppName(g),
      text: formatPlaytime(g.playtimeForever),
    }))
}

export function topTagRows(games, genreMap, n = 5) {
  const stats = computeLibraryStats(games || [], genreMap)
  const den = stats.tagged || 0
  if (!den) return []
  return (stats.typeBars || []).slice(0, n).map(t => ({
    ...t,
    text: `${t.count} · ${pct(t.count, den)}`,
  }))
}

export function friendBoard(steamId, accounts) {
  const data = pageData('friends', steamId)
  if (!data) return null
  const friends = data.friends || []
  const avatars = friends.filter(f => f.avatarFull).slice(0, 12)
  return {
    count: data.count ?? friends.length,
    avatars,
    mutual: mutualCount(steamId, accounts, friends),
  }
}

function mutualCount(steamId, accounts, friends) {
  const others = (accounts || []).filter(a => a.steamId && a.steamId !== steamId)
  const union = new Set()
  let hit = false
  for (const acc of others) {
    const list = pageData('friends', acc.steamId)?.friends
    if (!list) continue
    hit = true
    for (const f of list) union.add(f.steamId)
  }
  if (!hit) return null
  return friends.filter(f => union.has(f.steamId)).length
}
