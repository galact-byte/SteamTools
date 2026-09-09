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
  const hit = SMIS_PLATS.find(x => x.id === p)
  return hit?.label || p || '—'
}

export function smisGameName(appId) {
  if (Number(appId) === 570) return 'Dota 2'
  if (Number(appId) === 730) return 'CS2'
  return '—'
}

export const SMIS_PLATS = [
  { id: 'buff', label: '网易 Buff', title: '网易 Buff' },
  { id: 'uuyp', label: '悠悠有品', title: '悠悠有品' },
  { id: 'c5', label: 'C5GAME', title: 'C5GAME' },
  { id: 'igxe', label: 'IGXE', title: 'IGXE' },
  { id: 'eco', label: 'ECOSteam', title: 'ECOSteam' },
]

export function smisModelOf(kind, quote) {
  if (kind === 'cash') return quote === 'buy' ? 3 : 2
  return quote === 'buy' ? 1 : 0
}

export function smisSteamCol(model) {
  return Number(model) === 1 ? 'Steam 最高求购价' : 'Steam 最低卖价'
}

export function smisSteamOtherCol(model) {
  return Number(model) === 1 ? 'Steam 最低卖价' : 'Steam 最高求购价'
}

export function smisPriceFilterLabel() {
  return 'Steam 价'
}

export function smisMatchName(it, q) {
  const s = String(q || '').trim().toLowerCase()
  if (!s) return true
  return String(it?.name || '').toLowerCase().includes(s)
    || String(it?.hashName || '').toLowerCase().includes(s)
}

export function smisPlatCol(model) {
  return Number(model) === 3 ? '平台最高求购价' : '平台最低卖价'
}

export function smisRatioCol(model) {
  return Number(model) <= 1 ? '挂刀比例' : '套现比例'
}

export function smisNetCol(model) {
  return Number(model) <= 1 ? '到手 Steam 余额' : '到手平台余额'
}

export function smisNetTip(model) {
  if (Number(model) <= 1) return '按平台价 ÷ 挂刀比例估算，已扣除 Steam 市场手续费，仅供参考'
  return '按 Steam 价 × 套现比例估算，已扣除相关手续费，仅供参考'
}

export function smisHint(model) {
  if (Number(model) <= 1) return '非正式接口。挂刀比例越小越划算。到手 Steam 余额已扣除交易手续费。新获得饰品有 7 天交易冷却，不要按即时比例下单。'
  return '非正式接口。套现比例表示 Steam 钱包能换回的平台资金。到手平台余额已扣除相关手续费。新获得饰品有 7 天交易冷却。'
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
