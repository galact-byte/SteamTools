const PREFIX = 'steamtools-compare-cache:'
export const COMPARE_CACHE_TTL_MS = 60 * 60 * 1000

export function compareCacheKey(kind, payload) {
  const ids = String(payload?.steamIds || '').split(/[\s,;]+/).filter(Boolean).sort().join(',')
  const zero = payload?.includeZero ? '1' : '0'
  const appId = Number(payload?.appId) || 0
  return `${PREFIX}${kind}:${ids}|${zero}|${appId}`
}

export function readCompareCache(kind, payload) {
  if (!kind || !payload?.steamIds) return null
  try {
    const raw = localStorage.getItem(compareCacheKey(kind, payload))
    if (!raw) return null
    const parsed = JSON.parse(raw)
    if (!parsed?.data || !parsed.at) return null
    const ts = Date.parse(parsed.at)
    if (!Number.isFinite(ts) || Date.now() - ts > COMPARE_CACHE_TTL_MS) return null
    return parsed
  } catch {
    return null
  }
}

export function writeCompareCache(kind, payload, data) {
  if (!kind || !payload?.steamIds || data == null) return
  try {
    localStorage.setItem(compareCacheKey(kind, payload), JSON.stringify({
      at: new Date().toISOString(),
      data,
    }))
  } catch { /* quota */ }
}

export function cacheAgeText(iso) {
  const ts = Date.parse(iso || '')
  if (!Number.isFinite(ts)) return ''
  const mins = Math.max(1, Math.round((Date.now() - ts) / 60000))
  if (mins < 60) return `${mins} 分钟前`
  return `${Math.round(mins / 60)} 小时前`
}
