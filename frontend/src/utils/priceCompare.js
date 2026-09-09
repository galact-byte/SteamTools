import { storeCC, regionShort } from './regions.js'
import { toCNY, rateMissing, fxEnabled, steamAmount, ZERO_DEC } from '../composables/useFx.js'
import { isRegionFail, isNoDataFail, REGION_LABEL, NODATA_LABEL, REQUEST_LABEL } from './failKind.js'

export const PRICE_COMPARE_MAX = 20
export const PRICE_COMPARE_CC_MAX = 12
export const EXTRA_COMPARE_CCS = ['HK', 'US', 'JP']
const EXTRA_KEY = 'steamtools-price-compare-extra-ccs'
const EXTRA_SHORT = { HK: '港区', US: '美区', JP: '日区' }

export function accountRegions(accounts) {
  const seen = new Set()
  const out = []
  for (const a of accounts || []) {
    const cc = storeCC(a.region || 'CN')
    if (!cc || seen.has(cc)) continue
    seen.add(cc)
    out.push(cc)
  }
  return out
}

export function selectFiltered(items, max = PRICE_COMPARE_MAX) {
  const next = new Set()
  for (const it of items || []) {
    const id = Number(it.appId)
    if (!(id > 0)) continue
    next.add(id)
    if (next.size >= max) break
  }
  return next
}

export function headerSelected(selected, items) {
  const ids = [...selectFiltered(items)]
  return ids.length > 0 && ids.every(id => selected.has(id))
}

export function headerSelectTitle(items, max = PRICE_COMPARE_MAX) {
  const n = (items || []).filter(it => Number(it.appId) > 0).length
  if (n > max) return `选满 ${max} 款`
  return '全选当前列表'
}

export function priceComparable(cell, useFx = fxEnabled.value) {
  if (!cell || cell.pending || cell.priceFailed || cell.unsupported) return false
  if (cell.isFree || isRegionFail(cell) || isNoDataFail(cell)) return false
  if (!(Number(cell.priceCents) > 0)) return false
  if (useFx) {
    if (rateMissing(cell.currency)) return false
    return toCNY(cell.priceCents, cell.currency) > 0
  }
  return true
}

function currencyGroup(cell, useFx) {
  if (useFx) return 'CNY'
  const cur = String(cell.currency || '').toUpperCase()
  if (cur === 'RMB') return 'CNY'
  return cur
}

function cellAmount(cell, useFx) {
  if (useFx) return toCNY(cell.priceCents, cell.currency)
  return steamAmount(cell.priceCents, cell.currency)
}

export function cheapestCCs(byCc) {
  const useFx = fxEnabled.value
  const groups = new Map()
  for (const [cc, cell] of Object.entries(byCc || {})) {
    if (!priceComparable(cell, useFx)) continue
    const g = currencyGroup(cell, useFx)
    if (!g) continue
    const v = cellAmount(cell, useFx)
    if (!(v > 0)) continue
    if (!groups.has(g)) groups.set(g, [])
    groups.get(g).push({ cc, v })
  }
  const out = new Set()
  for (const [g, vals] of groups) {
    if (vals.length < 2) continue
    const min = Math.min(...vals.map(x => x.v))
    const max = Math.max(...vals.map(x => x.v))
    const eps = (!useFx && ZERO_DEC.has(g)) ? 1 : 0.05
    if (max - min < eps) continue
    for (const x of vals) {
      if (Math.abs(x.v - min) < eps) out.add(x.cc)
    }
  }
  return out
}

export function compareRegionShort(cc) {
  const k = storeCC(cc)
  return EXTRA_SHORT[k] || regionShort(k)
}

export function readExtraCcs() {
  try {
    const arr = JSON.parse(localStorage.getItem(EXTRA_KEY) || '[]')
    if (!Array.isArray(arr)) return []
    return arr.map(storeCC).filter(c => EXTRA_COMPARE_CCS.includes(c))
  } catch {
    return []
  }
}

export function writeExtraCcs(ccs) {
  const list = [...new Set((ccs || []).map(storeCC))].filter(c => EXTRA_COMPARE_CCS.includes(c))
  try { localStorage.setItem(EXTRA_KEY, JSON.stringify(list)) } catch { /* ignore */ }
  return list
}

export function availableExtraCcs(accountCcs) {
  const have = new Set((accountCcs || []).map(storeCC))
  return EXTRA_COMPARE_CCS.filter(cc => !have.has(cc))
}

export function mergeCompareCcs(accountCcs, extraCcs, max = PRICE_COMPARE_CC_MAX) {
  const seen = new Set()
  const out = []
  for (const cc of [...(accountCcs || []), ...(extraCcs || [])]) {
    const k = storeCC(cc)
    if (!k || seen.has(k)) continue
    seen.add(k)
    out.push(k)
    if (out.length >= max) break
  }
  return out
}

export function extraCcFits(accountCcs, extraCcs, cc, max = PRICE_COMPARE_CC_MAX) {
  const k = storeCC(cc)
  if ((extraCcs || []).map(storeCC).includes(k)) return true
  return mergeCompareCcs(accountCcs, [...(extraCcs || []), k], max).includes(k)
}

export function extraCcSlots(accountCcs, max = PRICE_COMPARE_CC_MAX) {
  return Math.max(0, max - new Set((accountCcs || []).map(storeCC).filter(Boolean)).size)
}

export function accountsOfCc(accounts, cc) {
  const key = storeCC(cc)
  return (accounts || []).filter(a => storeCC(a.region || 'CN') === key)
}

export function ccHeaderText(cc, accounts) {
  const accs = accountsOfCc(accounts, cc)
  const names = accs.map(a => String(a.label || '').trim() || '未命名')
  const short = compareRegionShort(cc)
  if (!names.length) return `${short}（${storeCC(cc)}）`
  const acc = names.length > 2 ? `${names[0]} 等${names.length}个` : names.join('、')
  if (names.length === 1 && (acc === short || acc === `${short}号`)) return short
  return `${short} · ${acc}`
}

export function ccHasAccount(cc, accounts) {
  return accountsOfCc(accounts, cc).length > 0
}

export function cheapestOwnedHint(row, accounts) {
  for (const cc of cheapestCCs(row?.byCc)) {
    if (ccHasAccount(cc, accounts)) return '你有这个区的号'
  }
  return ''
}

export function exportPriceText(cell) {
  if (!cell) return ''
  if (isRegionFail(cell)) return REGION_LABEL
  if (isNoDataFail(cell)) return NODATA_LABEL
  if (cell.priceFailed || cell.unsupported) return REQUEST_LABEL
  if (cell.isFree) return '免费'
  return cell.price || ''
}
