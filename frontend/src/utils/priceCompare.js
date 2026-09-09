import { storeCC, regionShort } from './regions.js'
import { toCNY, rateMissing, fxEnabled } from '../composables/useFx.js'
import { isRegionFail, isNoDataFail, REGION_LABEL, NODATA_LABEL } from './failKind.js'

export const PRICE_COMPARE_MAX = 20
export const PRICE_COMPARE_CC_MAX = 8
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

export function priceComparable(cell) {
  if (!cell || cell.pending || cell.priceFailed || cell.unsupported) return false
  if (cell.isFree || isRegionFail(cell) || isNoDataFail(cell)) return false
  if (!(Number(cell.priceCents) > 0)) return false
  if (rateMissing(cell.currency)) return false
  return toCNY(cell.priceCents, cell.currency) > 0
}

export function cheapestCCs(byCc) {
  if (!fxEnabled.value) return new Set()
  const vals = []
  for (const [cc, cell] of Object.entries(byCc || {})) {
    if (!priceComparable(cell)) continue
    vals.push({ cc, cny: toCNY(cell.priceCents, cell.currency) })
  }
  if (vals.length < 2) return new Set()
  const min = Math.min(...vals.map(v => v.cny))
  const max = Math.max(...vals.map(v => v.cny))
  if (max - min < 0.05) return new Set()
  return new Set(vals.filter(v => Math.abs(v.cny - min) < 0.05).map(v => v.cc))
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
  if (cell.priceFailed || cell.unsupported) return '获取失败'
  if (cell.isFree) return '免费'
  return cell.price || ''
}
