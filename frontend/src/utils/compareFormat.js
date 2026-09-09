import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'

export function formatPlaytime(minutes) {
  const n = Number(minutes) || 0
  if (!n) return '0 分钟'
  const h = Math.floor(n / 60)
  const m = n % 60
  if (h === 0) return `${m} 分钟`
  return `${h} 小时 ${m} 分钟`
}

export function storeAppUrl(appId) {
  return `https://store.steampowered.com/app/${appId}`
}

export function openStoreApp(appId) {
  if (!appId) return
  BrowserOpenURL(storeAppUrl(appId))
}

export function openSteamProfile(steamId) {
  if (!steamId) return
  BrowserOpenURL(`https://steamcommunity.com/profiles/${steamId}`)
}

export function cellOf(row, steamId) {
  return (row?.cells || []).find(c => c.steamId === steamId) || null
}

export function playtimeOf(row, steamId) {
  return cellOf(row, steamId)?.playtimeForever || 0
}

export function hasGameOf(row, steamId) {
  const cell = cellOf(row, steamId)
  if (cell) return !!cell.hasGame
  return ownerSteamIdsOf(row).includes(String(steamId))
}

export function formatOwnedPlaytime(row, steamId) {
  if (!hasGameOf(row, steamId)) return '—'
  return formatPlaytime(playtimeOf(row, steamId))
}

export function ownerSteamIdsOf(row) {
  const cells = row?.cells || []
  if (cells.length) return cells.filter(c => c.hasGame).map(c => String(c.steamId || '')).filter(Boolean)
  return (row?.inAccounts || []).map(id => String(id || '')).filter(Boolean)
}

export function ownerCountOf(row) {
  const cells = row?.cells || []
  if (cells.length) return cells.filter(c => c.hasGame).length
  return (row?.inAccounts || []).length
}

export function lastPlayedOf(row, steamId) {
  return cellOf(row, steamId)?.lastPlayed || ''
}

export function latestLastPlayed(row) {
  let best = ''
  for (const c of row?.cells || []) {
    if (!c.hasGame || !c.lastPlayed) continue
    if (c.lastPlayed > best) best = c.lastPlayed
  }
  return best
}

export function initialCentsOf(row) {
  const d = Number(row?.discountPercent) || 0
  const final = Number(row?.priceCents) || 0
  if (!final) return 0
  if (d <= 0 || d >= 100) return final
  return Math.round(final / (1 - d / 100))
}

export function saveCentsOf(row) {
  const init = initialCentsOf(row)
  const final = Number(row?.priceCents) || 0
  return Math.max(0, init - final)
}

const ZERO_DEC = new Set(['JPY', 'KRW', 'VND', 'CLP', 'ISK'])

export function formatCents(cents, currency) {
  if (!cents) return '—'
  const n = Number(cents) || 0
  const cur = String(currency || '').toUpperCase()
  if (ZERO_DEC.has(cur)) return currency ? `${n} ${cur}` : String(n)
  const text = (n / 100).toFixed(2)
  return currency ? `${text} ${currency}` : text
}

export function sumWishlistValue(rows) {
  const by = {}
  for (const r of rows || []) {
    if (r.isFree || r.priceFailed || !r.priceCents) continue
    const c = r.currency || '—'
    by[c] = (by[c] || 0) + Number(r.priceCents)
  }
  const parts = Object.entries(by).map(([c, v]) => formatCents(v, c))
  return parts.join(' · ') || '—'
}

export function sharePercent(part, total) {
  const t = Number(total) || 0
  if (!t) return '—'
  return `${((Number(part) || 0) / t * 100).toFixed(1)}%`
}

export function topRowsByAccount(rows, steamId, n = 10) {
  return [...(rows || [])]
    .filter(r => playtimeOf(r, steamId) > 0)
    .sort((a, b) => playtimeOf(b, steamId) - playtimeOf(a, steamId))
    .slice(0, n)
}
