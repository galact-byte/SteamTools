import { readQueryCache } from './queryCache.js'

const COMMUNITY_CDN = 'https://community.cloudflare.steamstatic.com/public/images/badges'

/** 无 AppID 的社区 / 活动徽章（API badgeid → 中文名） */
const SPECIAL_BADGES = {
  1: '忠实用户',
  2: '社区大使',
  8: '土豆袋',
  13: 'Steam 寻宝',
  14: 'Steam 夏令营',
  15: '2011 节日特卖',
  16: '2012 夏季特卖',
  17: '2012 节日特卖',
  18: 'Steam 夏日探险',
  19: 'Steam 夏日探险',
  20: 'Steam 夏日探险',
  21: '社区贡献者',
  22: '社区赞助者',
  23: 'Steam Awards',
  24: '2018 冬促收藏',
  25: 'Salien 入侵',
  26: '春节活动',
  27: '春季大扫除',
  28: 'Steam 大奖',
  29: 'Steam 大奖提名委员会',
  30: 'Steam 大奖',
  31: 'Steam 大奖提名委员会',
  32: 'Steam 大奖',
  33: 'Steam 大奖提名委员会',
  34: 'Steam 大奖',
  35: 'Steam 大奖提名委员会',
  36: 'Steam 大奖',
  37: 'Steam 大奖提名委员会',
}

function specialIcon(badgeId, level) {
  const lv = Math.max(1, Number(level) || 1)
  if (badgeId === 1) return `${COMMUNITY_CDN}/02_years/steamyears${lv}_80.png`
  if (badgeId === 2) return `${COMMUNITY_CDN}/01_community/community0${Math.min(lv, 3)}_80.png`
  if (badgeId === 8) return `${COMMUNITY_CDN}/03_potato/potato_80.png`
  return ''
}

export function formatXP(n) {
  return Number(n || 0).toLocaleString('zh-CN')
}

/** 升到 level 所需 XP（从 level-1 到 level） */
export function xpForLevel(level) {
  if (level <= 0) return 0
  return Math.ceil(level / 10) * 100
}

export function totalXpToReach(level) {
  let xp = 0
  for (let i = 1; i <= level; i++) xp += xpForLevel(i)
  return xp
}

export function ownedBadgeNames(steamId) {
  const hit = readQueryCache('owned', steamId)
  const names = {}
  const icons = {}
  for (const g of hit?.data?.games || []) {
    if (!g?.appId) continue
    if (g.name) names[g.appId] = g.name
    if (g.imgIconUrl) {
      icons[g.appId] = `https://media.steampowered.com/steamcommunity/public/images/apps/${g.appId}/${g.imgIconUrl}.jpg`
    }
  }
  return { names, icons }
}

export function isGameBadge(b) {
  return Number(b?.appId) > 0
}

export function badgeHref(b, steamId) {
  if (Number(b?.appId) > 0) return `https://store.steampowered.com/app/${b.appId}`
  if (steamId) return `https://steamcommunity.com/profiles/${steamId}/badges`
  return 'https://steamcommunity.com/my/badges'
}

export function badgeIcon(b, ownedIcons) {
  const appId = Number(b?.appId) || 0
  if (appId) {
    if (ownedIcons?.[appId]) return ownedIcons[appId]
    return `https://shared.akamai.steamstatic.com/store_item_assets/steam/apps/${appId}/capsule_184x69.jpg`
  }
  return specialIcon(b?.badgeId, b?.level)
}

export function badgeDisplayName(b, ownedNames) {
  const appId = Number(b?.appId) || 0
  if (appId) {
    const n = ownedNames?.[appId]
    if (n) return Number(b?.borderColor) === 1 ? `${n}（闪亮）` : n
    return Number(b?.borderColor) === 1 ? `游戏徽章（闪亮）` : '游戏徽章'
  }
  return SPECIAL_BADGES[b?.badgeId] || `活动徽章 #${b?.badgeId ?? ''}`
}

export function badgeTags(b) {
  const tags = []
  const level = Number(b?.level) || 0
  const appId = Number(b?.appId) || 0
  const scarcity = Number(b?.scarcity) || 0
  if (Number(b?.borderColor) === 1) tags.push({ id: 'foil', label: '闪亮' })
  if (appId && level >= 5) tags.push({ id: 'max', label: '满级' })
  if (!appId && b?.badgeId === 1 && level >= 10) tags.push({ id: 'veteran', label: '资深' })
  if (!appId && b?.badgeId === 2 && level >= 3) tags.push({ id: 'leader', label: '领袖' })
  if (scarcity > 0 && scarcity < 10000) tags.push({ id: 'rare', label: '稀有' })
  return tags
}

export function levelProgress(result) {
  const badges = result?.badges || []
  const level = Number(result?.playerLevel) || 0
  const summed = badges.reduce((s, b) => s + (Number(b.xp) || 0), 0)
  let totalXP = Number(result?.playerXp) || 0
  if (!totalXP) totalXP = summed

  const apiRemain = Number(result?.playerXpNeededToLevelUp) || 0
  const apiStart = Number(result?.playerXpNeededCurrentLevel) || 0

  let into = 0
  let remain = 0
  let nextNeed = 0

  if (apiRemain > 0 && apiStart >= 0 && apiStart <= totalXP) {
    into = Math.max(0, totalXP - apiStart)
    remain = apiRemain
    nextNeed = totalXP + apiRemain
  } else {
    const start = totalXpToReach(level)
    const span = xpForLevel(level + 1)
    into = Math.max(0, totalXP - start)
    remain = Math.max(0, span - into)
    nextNeed = start + span
  }

  const span = into + remain
  const pct = span > 0 ? Math.min(100, Math.round((into / span) * 100)) : (level > 0 ? 100 : 0)
  return { level, totalXP, nextNeed, remain, pct }
}
