import { currencyForRegion } from './regions.js'
import { fxEnabled, toCNY, formatCNY, rateMissing } from '../composables/useFx.js'

export const BROWSE_TYPES = [
  { id: 'game', label: '游戏', category1: '998' },
  { id: 'software', label: '软件', category1: '994' },
  { id: 'dlc', label: '追加内容', category1: '21' },
  { id: 'demo', label: '试玩游戏', category1: '10' },
  { id: 'music', label: '原声音轨', category1: '990' },
  { id: 'playtest', label: '游戏测试', category1: '989' },
  { id: 'video', label: '视频', category1: '992' },
  { id: 'mod', label: '模组', category1: '997' },
  { id: 'hardware', label: '硬件', category1: '993' },
]

export const DEFAULT_TYPE_IDS = ['game']

const ZERO_DEC = new Set(['JPY', 'KRW', 'VND', 'CLP', 'ISK'])

const PRICE_CAP = {
  CNY: 200, USD: 60, EUR: 60, GBP: 50, JPY: 10000, KRW: 80000,
  RUB: 3000, INR: 4000, HKD: 400, TWD: 2000, TRY: 2000, UAH: 2000,
}

const PRICE_STEP = { JPY: 100, KRW: 1000, VND: 1000, CLP: 100, ISK: 100 }

const SYM = {
  CNY: '¥', USD: '$', EUR: '€', GBP: '£', JPY: '¥', KRW: '₩',
  RUB: '₽', INR: '₹', HKD: 'HK$', TWD: 'NT$', TRY: '₺', UAH: '₴',
}

export function defaultTypeState() {
  const out = {}
  for (const t of BROWSE_TYPES) out[t.id] = t.id === 'game'
  return out
}

export function category1Of(state) {
  const ids = BROWSE_TYPES.filter(t => state?.[t.id]).map(t => t.category1)
  return ids.join(',')
}

export function currencyOfCC(cc) {
  return currencyForRegion(cc)
}

export function priceCapOf(cc) {
  return PRICE_CAP[currencyOfCC(cc)] || 60
}

export function priceStepOf(cc) {
  return PRICE_STEP[currencyOfCC(cc)] || 1
}

export function sliderMaxOf(cc) {
  return priceCapOf(cc) + priceStepOf(cc)
}

export function isAnyPrice(value, cc) {
  return Number(value) >= sliderMaxOf(cc)
}

export function steamMaxPriceOf(value, cc) {
  if (isAnyPrice(value, cc)) return ''
  const n = Number(value)
  if (!Number.isFinite(n) || n < 0) return ''
  if (n === 0) return 'free'
  return String(n)
}

export function formatNativePrice(value, cc) {
  const cur = currencyOfCC(cc)
  const n = Number(value) || 0
  const sym = SYM[cur] || (cur + ' ')
  if (ZERO_DEC.has(cur)) return `${sym}${Math.round(n)}`
  return `${sym}${n}`
}

export function capToCNY(value, cc) {
  const cur = currencyOfCC(cc)
  const n = Number(value) || 0
  if (!cur) return 0
  if (cur === 'CNY' || cur === 'RMB') return n
  if (!fxEnabled.value || rateMissing(cur)) return 0
  const cents = ZERO_DEC.has(cur) ? n : Math.round(n * 100)
  return toCNY(cents, cur)
}

export function formatCapCNY(value, cc) {
  if (!fxEnabled.value) return ''
  const cur = currencyOfCC(cc)
  if (!cur || cur === 'CNY' || rateMissing(cur)) return ''
  const cny = capToCNY(value, cc)
  return cny > 0 ? formatCNY(cny) : ''
}

/** Pure digits that are a Steam app id (no leading zeros / decimals). */
export function parseGameNumber(term) {
  const raw = String(term || '').trim()
  const id = Number(raw)
  if (!(id > 0) || !Number.isInteger(id) || String(id) !== raw) return 0
  return id
}

function realBrowseName(name, id) {
  const n = String(name || '').trim()
  if (!n || /^AppID\s+\d+$/i.test(n) || /^游戏编号\s+\d+$/.test(n)) return `游戏编号 ${id}`
  return n
}

export function cardFromBrowseDetails(detail, cc) {
  const id = Number(detail?.appId) || 0
  if (!(id > 0)) return null
  const price = String(detail.price || '')
  const isFree = price === '免费' || /^free to play$/i.test(price) || /^free$/i.test(price)
  const currency = currencyOfCC(cc)
  return {
    appId: id,
    name: realBrowseName(detail.name, id),
    capsule: detail.headerImage || '',
    price: isFree ? '免费' : price,
    priceCents: isFree ? 0 : parseDisplayCents(price, currency),
    initialPrice: '',
    initialCents: 0,
    discountPercent: 0,
    currency,
    isFree,
  }
}

/**
 * Max-price filter. Free (0) passes. Missing / unknown price is excluded.
 * When unify is on and rates exist, compare converted CNY against the slider's CNY equivalent.
 */
export function passesPriceCap(item, { cap, cc, unify }) {
  if (item?.isFree) return true
  const cents = Number(item?.cents) || 0
  if (!(cents > 0)) return false

  const cur = String(item?.currency || currencyOfCC(cc) || '').toUpperCase()
  if (unify && fxEnabled.value) {
    const capCny = capToCNY(cap, cc)
    if (capCny > 0) {
      const cny = toCNY(cents, cur)
      if (!(cny > 0)) return false
      return cny <= capCny + 0.005
    }
  }
  const amount = ZERO_DEC.has(cur) ? cents : cents / 100
  return amount <= (Number(cap) || 0)
}

export function parseDisplayCents(text, currency) {
  let s = String(text || '')
  if (!s) return 0
  s = s.replace(/[^\d.,]/g, '')
  if (!s) return 0
  const lastComma = s.lastIndexOf(',')
  const lastDot = s.lastIndexOf('.')
  if (lastComma >= 0 && lastDot >= 0) {
    if (lastComma > lastDot) {
      s = s.slice(0, lastComma).replace(/[.,]/g, '') + '.' + s.slice(lastComma + 1)
    } else {
      s = s.replace(/,/g, '')
    }
  } else if (lastComma >= 0) {
    const after = s.slice(lastComma + 1)
    s = after.length <= 2
      ? s.slice(0, lastComma).replace(/,/g, '') + '.' + after
      : s.replace(/,/g, '')
  } else if (lastDot >= 0) {
    const first = s.indexOf('.')
    if (first !== lastDot) {
      s = s.slice(0, lastDot).replace(/\./g, '') + '.' + s.slice(lastDot + 1)
    } else if (s.slice(lastDot + 1).length === 3 && !ZERO_DEC.has(String(currency || '').toUpperCase())) {
      s = s.replace(/\./g, '')
    }
  }
  const n = Number(s)
  if (!n) return 0
  const zero = ZERO_DEC.has(String(currency || '').toUpperCase())
  return zero ? Math.round(n) : Math.round(n * 100)
}
