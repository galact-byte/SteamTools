export function smisCover(url) {
  try {
    const u = new URL(String(url || ''))
    if (u.protocol === 'http:' || u.protocol === 'https:') return u.href
  } catch { /* ignore */ }
  return ''
}

const SMIS_HOSTS = new Set([
  'steamcommunity.com',
  'buff.163.com',
  'www.youpin898.com',
  'youpin898.com',
  'www.c5game.com',
  'c5game.com',
  'www.igxe.cn',
  'igxe.cn',
  'www.ecosteam.cn',
  'ecosteam.cn',
])

export function smisOpenUrl(url, open) {
  try {
    const u = new URL(String(url || ''))
    if (u.protocol !== 'https:') return
    const h = u.hostname.toLowerCase()
    if (SMIS_HOSTS.has(h) || h.endsWith('.steamcommunity.com')) open(u.href)
  } catch { /* ignore */ }
}

export function smisPriceProps(n) {
  const v = Number(n)
  if (!Number.isFinite(v) || v <= 0) return { price: '—', priceCents: 0, currency: 'CNY' }
  return { price: `¥${v.toFixed(2)}`, priceCents: Math.round(v * 100), currency: 'CNY' }
}

export function smisRatio(n) {
  const v = Number(n)
  if (!Number.isFinite(v)) return '—'
  return `${(v * 100).toFixed(1)}%`
}

export function smisWeek(n) {
  const v = Number(n)
  if (!Number.isFinite(v) || v === 0) return '—'
  const p = (v * 100).toFixed(2)
  return v > 0 ? `+${p}%` : `${p}%`
}

export function smisPlatName(p) {
  return ({ buff: 'Buff', uuyp: '悠悠有品', c5: 'C5', igxe: 'IGXE', eco: 'ECO' })[p] || p || '—'
}

export function smisGameName(appId) {
  if (Number(appId) === 570) return 'Dota 2'
  if (Number(appId) === 730) return 'CS2'
  return '—'
}

export const SMIS_PLATS = [
  { id: 'buff', label: 'Buff' },
  { id: 'uuyp', label: '悠悠有品' },
  { id: 'c5', label: 'C5' },
  { id: 'igxe', label: 'IGXE' },
  { id: 'eco', label: 'ECO' },
]

export function smisModelOf(kind, quote) {
  if (kind === 'cash') return quote === 'buy' ? 3 : 2
  return quote === 'buy' ? 1 : 0
}

export function smisSteamCol(model) {
  return Number(model) === 1 ? 'Steam 求购' : 'Steam 卖一'
}

export function smisPlatCol(model) {
  return Number(model) === 3 ? '平台求购' : '平台卖一'
}

export function smisHint(model) {
  if (Number(model) <= 1) return '非正式接口。挂刀比例越小越划算。新获得饰品有 7 天交易冷却，不要按即时比例下单。'
  return '非正式接口。套现比例是 Steam 钱包能换回的平台余额。新获得饰品有 7 天交易冷却。'
}

export function defaultSmisQuery() {
  return {
    page: 1,
    appId: '',
    model: 0,
    platforms: SMIS_PLATS.map(p => p.id),
    minPrice: 30,
    maxPrice: 5000,
    minQty: 50,
    minRate: 0,
    maxRate: 1.5,
    minutes: 120,
  }
}

export const SMIS_PLATS = [
  { id: 'buff', label: 'Buff' },
  { id: 'uuyp', label: '悠悠有品' },
  { id: 'c5', label: 'C5' },
  { id: 'igxe', label: 'IGXE' },
  { id: 'eco', label: 'ECO' },
]

export function smisModelOf(kind, quote) {
  if (kind === 'cash') return quote === 'buy' ? 3 : 2
  return quote === 'buy' ? 1 : 0
}

export function smisSteamCol(model) {
  return Number(model) === 1 ? 'Steam 求购' : 'Steam 卖一'
}

export function smisPlatCol(model) {
  return Number(model) === 3 ? '平台求购' : '平台卖一'
}

export function smisKindHint(model) {
  const m = Number(model)
  if (m >= 2) return '套现：Steam 钱包能换回多少平台余额。新饰品有 7 天冷却，不要按即时比例下单。'
  return '挂刀比例越小越划算。新获得饰品有 7 天交易冷却，不要按即时比例下单。'
}

export function defaultSmisQuery() {
  return {
    kind: 'hang',
    quote: 'sell',
    appId: '',
    platforms: SMIS_PLATS.map(p => p.id),
    minPrice: 30,
    maxPrice: 5000,
    minQty: 50,
    minRate: 0,
    maxRate: 1.5,
    minutes: 120,
  }
}
