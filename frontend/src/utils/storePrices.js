import { logApp } from './errorLog.js'
import { inferPriceCurrency } from '../composables/useFx.js'
import { parseDisplayCents } from './storeBrowseFilter.js'
import { REQUEST_LABEL } from './failKind.js'

const FETCH_PRICES_KEY = 'steamtools-owned-fetch-prices'
const SHOW_STORE_KEY = 'steamtools-owned-show-store'
const SHOW_REVIEWS_KEY = 'steamtools-owned-show-reviews'
const FAIL_LOG_CAP = 50

export function unnamedAppLabel(appId) {
  const id = Number(appId)
  return id > 0 ? `游戏编号 ${id}` : ''
}

export function realAppName(name) {
  const n = String(name || '').trim()
  if (!n) return ''
  if (/^AppID\s+\d+$/i.test(n)) return ''
  if (/^游戏编号\s+\d+$/.test(n)) return ''
  return n
}

export function displayAppName(item) {
  const id = item?.appId ?? item?.id
  return realAppName(item?.name) || unnamedAppLabel(id)
}

export function fxPriceProps(text, currency) {
  const price = String(text || '').trim()
  const isFree = /免费|free to play|^free$/i.test(price)
  const cur = inferPriceCurrency(price, currency)
  return {
    price,
    priceCents: isFree ? 0 : parseDisplayCents(price, cur),
    currency: cur,
    isFree,
  }
}

export function readFetchPricesPref(page = 'owned') {
  const key = page === 'wishlist' ? 'steamtools-wishlist-fetch-prices' : FETCH_PRICES_KEY
  try {
    return localStorage.getItem(key) === '1'
  } catch {
    return false
  }
}

export function writeFetchPricesPref(on, page = 'owned') {
  const key = page === 'wishlist' ? 'steamtools-wishlist-fetch-prices' : FETCH_PRICES_KEY
  try {
    localStorage.setItem(key, on ? '1' : '0')
  } catch { /* ignore */ }
}

export function readOwnedTogglePref(key) {
  try {
    return localStorage.getItem(key) === '1'
  } catch {
    return false
  }
}

export function writeOwnedTogglePref(key, on) {
  try {
    localStorage.setItem(key, on ? '1' : '0')
  } catch { /* ignore */ }
}

export function readShowStorePref() {
  return readOwnedTogglePref(SHOW_STORE_KEY)
}

export function writeShowStorePref(on) {
  writeOwnedTogglePref(SHOW_STORE_KEY, on)
}

export function readShowReviewsPref() {
  return readOwnedTogglePref(SHOW_REVIEWS_KEY)
}

export function writeShowReviewsPref(on) {
  writeOwnedTogglePref(SHOW_REVIEWS_KEY, on)
}

export function mergePriceFields(game, detail) {
  if (!detail || detail.pending) return game
  const name = realAppName(detail.name) || game.name
  return {
    ...game,
    name,
    headerImage: detail.headerImage || game.headerImage || '',
    price: detail.price || '',
    priceCents: detail.priceCents || 0,
    currency: detail.currency || '',
    initialPrice: detail.initialPrice || '',
    initialCents: detail.initialCents || 0,
    discountPercent: detail.discountPercent || 0,
    isDiscounted: !!detail.isDiscounted,
    isFree: !!detail.isFree,
    priceFailed: !!detail.priceFailed,
    unsupported: !!detail.unsupported,
    storeFailReason: detail.failReason || game.failReason || '',
    storeFailKind: detail.failKind || game.failKind || '',
    storeCachedAt: detail.cachedAt || '',
    storeCacheCc: detail.cacheCc || '',
    storeFallback: !!detail.fallbackCache,
  }
}

export function priceMapFromItems(items) {
  const map = {}
  for (const it of items || []) {
    if (it?.appId == null || it.pending) continue
    map[it.appId] = it
  }
  return map
}

export function logPriceEnrichStart(page, count, label = '拥有游戏') {
  logApp('info', page, '商店价格', `开始补全${label}价格，共${count}个AppID`)
}

export function logNameFailures(page, items) {
  const failed = (items || []).filter(it => !realAppName(it?.name))
  for (const it of failed.slice(0, FAIL_LOG_CAP)) {
    logApp('warn', page, '游戏名称', `AppID ${it.appId} 无法获取游戏名称`)
  }
  if (failed.length > FAIL_LOG_CAP) {
    logApp('warn', page, '游戏名称', `另有 ${failed.length - FAIL_LOG_CAP} 个AppID 无法获取游戏名称`)
  }
}

export function logPriceEnrichFailures(page, items) {
  const failed = (items || []).filter(it => it?.priceFailed)
  if (!failed.length) return
  const reasons = {}
  for (const it of failed) {
    const r = it.failReason || REQUEST_LABEL
    reasons[r] = (reasons[r] || 0) + 1
  }
  const keys = Object.keys(reasons)
  if (failed.length > 3 && keys.length === 1) {
    logApp('warn', page, '商店价格', `${failed.length}个AppID ${keys[0]}`)
    return
  }
  for (const it of failed.slice(0, FAIL_LOG_CAP)) {
    logApp('warn', page, '商店价格', `AppID ${it.appId} ${it.failReason || REQUEST_LABEL}`)
  }
  if (failed.length > FAIL_LOG_CAP) {
    logApp('warn', page, '商店价格', `另有 ${failed.length - FAIL_LOG_CAP} 个AppID 价格获取失败`)
  }
}

export function collectFailedPriceItems(result) {
  const items = []
  const seen = new Set()
  const addRows = (rows) => {
    for (const row of rows || []) {
      const cells = row.cells || []
      const failed = !!row.priceFailed || cells.some(c => c.priceFailed)
      if (failed && !seen.has(row.appId)) {
        seen.add(row.appId)
        items.push({ appId: row.appId, priceFailed: true })
      }
    }
  }
  addRows(result?.intersection)
  addRows(result?.union)
  addRows(result?.items)
  addRows(result?.games)
  for (const b of result?.exclusive || []) {
    addRows(b.games)
    addRows(b.items)
  }
  return items
}

export function gamesForPriceExport(games, fetchPrices) {
  return (games || []).map(g => {
    const name = realAppName(g.name)
    if (!fetchPrices || g.priceFailed) {
      return { ...g, name, price: '', currency: '', priceCents: 0, priceFailed: false }
    }
    return { ...g, name }
  })
}
