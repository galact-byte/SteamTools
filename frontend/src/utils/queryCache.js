const PREFIX = 'steamtools-query-cache:'
export const CACHE_TTL_MS = 24 * 60 * 60 * 1000
const PAGE_TTL_MS = {
  bans: 60 * 60 * 1000,
}

export function cacheTtlMs(page) {
  return PAGE_TTL_MS[page] || CACHE_TTL_MS
}

function key(page, steamId, extra) {
  let k = PREFIX + page + ':' + steamId
  if (extra) k += ':' + extra
  return k
}

export function readQueryCache(page, steamId, extra) {
  if (!page || !steamId) return null
  try {
    const raw = localStorage.getItem(key(page, steamId, extra))
    if (!raw) return null
    const parsed = JSON.parse(raw)
    if (!parsed || parsed.data == null) return null
    return parsed
  } catch {
    return null
  }
}

export function writeQueryCache(page, steamId, data, extra) {
  if (!page || !steamId || data == null) return
  try {
    localStorage.setItem(key(page, steamId, extra), JSON.stringify({
      at: new Date().toISOString(),
      data,
    }))
  } catch { /* quota / private mode */ }
}

export function inspectCache(parsed, ttlMs = CACHE_TTL_MS) {
  if (!parsed?.at) return { hours: 0, expired: true, ageText: '' }
  const ts = new Date(parsed.at).getTime()
  if (Number.isNaN(ts)) return { hours: 0, expired: true, ageText: '' }
  const ms = Date.now() - ts
  const hours = Math.max(0, ms / 3600000)
  const expired = ms > ttlMs
  let ageText = `${Math.round(hours * 10) / 10} 小时`
  if (hours < 1) ageText = `${Math.max(1, Math.round(hours * 60))} 分钟`
  return { hours, expired, ageText }
}

export function formatUpdatedAgo(iso) {
  if (!iso) return ''
  const ts = new Date(iso).getTime()
  if (Number.isNaN(ts)) return ''
  const mins = Math.max(0, Math.round((Date.now() - ts) / 60000))
  if (mins < 1) return '数据更新于刚刚'
  if (mins < 60) return `数据更新于 ${mins} 分钟前`
  const hours = Math.round(mins / 60)
  if (hours < 24) return `数据更新于 ${hours} 小时前`
  const days = Math.max(1, Math.round(hours / 24))
  return `数据更新于 ${days} 天前`
}

export function cacheExpiredByAt(iso, ttlMs) {
  const ts = Date.parse(iso || '')
  if (!Number.isFinite(ts)) return true
  return Date.now() - ts > ttlMs
}

export function countQueryCache() {
  let n = 0
  for (let i = 0; i < localStorage.length; i++) {
    const k = localStorage.key(i)
    if (k && k.startsWith(PREFIX)) n++
  }
  return n
}

export function clearQueryCache() {
  const keys = []
  for (let i = 0; i < localStorage.length; i++) {
    const k = localStorage.key(i)
    if (k && k.startsWith(PREFIX)) keys.push(k)
  }
  for (const k of keys) localStorage.removeItem(k)
  return keys.length
}

export function listPageCacheData(page, steamId) {
  if (!page || !steamId) return []
  const base = PREFIX + page + ':' + steamId
  const extra = base + ':'
  const out = []
  for (let i = 0; i < localStorage.length; i++) {
    const k = localStorage.key(i)
    if (!k || (k !== base && !k.startsWith(extra))) continue
    try {
      const parsed = JSON.parse(localStorage.getItem(k) || 'null')
      if (parsed?.data != null) out.push(parsed.data)
    } catch { /* ignore */ }
  }
  return out
}

export function shortSteamId(id) {
  if (!id) return ''
  if (id.length <= 8) return id
  return id.slice(0, 4) + '…' + id.slice(-4)
}
