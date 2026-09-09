export function pyCover(url) {
  try {
    const u = new URL(String(url || ''))
    if (u.protocol === 'http:' || u.protocol === 'https:') return u.href
  } catch { /* ignore */ }
  return ''
}

export function pyOpenUrl(url, open) {
  try {
    const u = new URL(String(url || ''))
    if (u.protocol !== 'https:') return
    const h = u.hostname.toLowerCase()
    if (h === 'steampy.com' || h === 'www.steampy.com' || h === 'store.steampowered.com' || h.endsWith('.steampowered.com')) {
      open(u.href)
    }
  } catch { /* ignore */ }
}

export function pyDetailUrl(gameId) {
  const id = String(gameId || '').trim()
  if (!/^\d{8,32}$/.test(id)) return ''
  return `https://steampy.com/cdkDetail?name=cn&gameId=${id}`
}

export function pyPriceProps(n) {
  const v = Number(n)
  if (!Number.isFinite(v) || v <= 0) return { price: '—', priceCents: 0, currency: 'CNY' }
  return { price: `¥${v.toFixed(2)}`, priceCents: Math.round(v * 100), currency: 'CNY' }
}

export function pyOff(it) {
  const ori = Number(it?.oriPrice)
  const key = Number(it?.keyPrice)
  if (!(ori > 0) || !(key > 0) || key >= ori) return 0
  return Math.round((1 - key / ori) * 100)
}

export function pyLooksLikeGameId(q) {
  return /^\d{12,32}$/.test(String(q || '').trim())
}

export function pyLooksLikeAppId(q) {
  return /^\d{1,11}$/.test(String(q || '').trim())
}

export function pyMatchesQuery(it, q) {
  const s = String(q || '').trim().toLowerCase()
  if (!s) return true
  const name = String(it?.name || '').toLowerCase()
  const nameEn = String(it?.nameEn || '').toLowerCase()
  if (name.includes(s) || nameEn.includes(s)) return true
  if (String(it?.appId ?? '') === s) return true
  if (String(it?.gameId ?? '') === s) return true
  return false
}
