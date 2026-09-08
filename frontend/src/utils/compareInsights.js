import { formatPlaytime, playtimeOf, saveCentsOf, formatCents } from './compareFormat.js'
import { readValidGenreCache } from './genreCache.js'

export function overlapPct(part, total) {
  const t = Number(total) || 0
  if (!t) return '0%'
  return `${Math.round((Number(part) || 0) / t * 100)}%`
}

export function playtimeDeltaMin(row, ids) {
  const times = (ids || []).map(id => playtimeOf(row, id))
  if (!times.length) return 0
  return Math.max(...times) - Math.min(...times)
}

export function tagsOfApp(appId) {
  const map = readValidGenreCache()
  const rec = map[appId] || map[String(appId)] || map[`tag:${appId}`]
  const tags = rec?.tags || rec?.genres
  return Array.isArray(tags) ? tags.filter(Boolean) : []
}

export function uniqueTagsOf(rows) {
  const set = new Set()
  for (const r of rows || []) {
    for (const t of tagsOfApp(r.appId)) set.add(t)
  }
  return [...set].sort((a, b) => a.localeCompare(b, 'zh-CN'))
}

export function sumSaveByCurrency(rows) {
  const by = {}
  for (const r of rows || []) {
    if (r.isFree || r.priceFailed) continue
    const save = saveCentsOf(r)
    if (!save) continue
    const c = r.currency || '—'
    by[c] = (by[c] || 0) + save
  }
  const parts = Object.entries(by).map(([c, v]) => formatCents(v, c))
  return parts.join(' · ') || '—'
}

export function discountedRows(rows, minPct = 1) {
  return (rows || []).filter(r => (Number(r.discountPercent) || 0) >= minPct)
}

export function libraryHeadline(unionN, commonN, exclusiveTexts) {
  const pct = overlapPct(commonN, unionN)
  let s = `合计 ${unionN} 款，共同 ${commonN} 款，重合度 ${pct}`
  if (exclusiveTexts?.length) s += `。${exclusiveTexts.join('，')}`
  return s
}

export function wishlistHeadline(unionN, commonN, dealN, saveText, valueText) {
  return `共同愿望 ${commonN} / 合计 ${unionN}。打折 ${dealN} 款，优惠 ${saveText}，总预估 ${valueText}`
}

export function friendsHeadline(unionN, commonN, accountTexts) {
  let s = `好友合计 ${unionN}，共同 ${commonN}，重合度 ${overlapPct(commonN, unionN)}`
  if (accountTexts?.length) s += `。${accountTexts.join('，')}`
  return s
}

export function achievementHeadline(total, rateTexts, gap) {
  let s = `总成就 ${total || '—'}。${rateTexts.join('，') || '—'}`
  if (gap != null) s += `。解锁数差距 ${gap}`
  return s
}

export function playtimeHeadline(totalText, accountTexts) {
  let s = `合计时长 ${totalText}`
  if (accountTexts?.length) s += `。${accountTexts.join('，')}`
  return s
}

export function formatDelta(minutes) {
  const n = Number(minutes) || 0
  if (!n) return '持平'
  return formatPlaytime(n)
}

export function onlyUnlockedRows(okAccounts, sid) {
  const others = (okAccounts || []).filter(a => a.steamId !== sid)
  if (!others.length) return []
  const selfMiss = new Set((okAccounts.find(a => a.steamId === sid)?.missing || []).map(x => x.apiName))
  const otherSets = others.map(a => new Set((a.missing || []).map(x => x.apiName)))
  const pool = others[0].missing || []
  return pool.filter(item => {
    if (selfMiss.has(item.apiName)) return false
    return otherSets.every(set => set.has(item.apiName))
  })
}

export function allLockedRows(okAccounts) {
  if (!okAccounts?.length) return []
  const sets = okAccounts.map(a => new Set((a.missing || []).map(x => x.apiName)))
  return (okAccounts[0].missing || []).filter(item => sets.every(s => s.has(item.apiName)))
}
