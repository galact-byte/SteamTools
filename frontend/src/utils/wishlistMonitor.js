const KEY = 'steamtools-wishlist-monitor'

const DEFAULTS = {
  enabled: false,
  intervalMinutes: 60,
  minDiscount: 1,
  accountIds: [],
  lastPrices: {},
}

export function loadMonitorSettings() {
  try {
    const parsed = JSON.parse(localStorage.getItem(KEY) || '{}')
    return { ...DEFAULTS, ...parsed, lastPrices: parsed.lastPrices || {} }
  } catch {
    return { ...DEFAULTS, lastPrices: {} }
  }
}

export function saveMonitorSettings(next) {
  const cur = loadMonitorSettings()
  const merged = { ...cur, ...next }
  try {
    localStorage.setItem(KEY, JSON.stringify(merged))
  } catch { /* quota */ }
  return merged
}

export function dealSignature(accountId, item) {
  return `${accountId}:${item.appId}:${item.discountPercent || 0}:${item.priceCents || 0}`
}

export function shouldNotifyDeal(settings, accountId, item) {
  const min = Number(settings.minDiscount) || 1
  const prev = settings.lastPrices[`${accountId}:${item.appId}`]
  const discounted = !!item.isDiscounted && (item.discountPercent || 0) >= min
  const dropped = prev && item.priceCents > 0 && prev.priceCents > 0 && item.priceCents < prev.priceCents
  if (!discounted && !dropped) return false
  const sig = dealSignature(accountId, item)
  return !prev || prev.sig !== sig
}
