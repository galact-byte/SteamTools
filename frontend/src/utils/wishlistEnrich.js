import { reactive } from 'vue'
import {
  EnrichWishlistPrices,
  CancelOwnedEnrich,
  PeekCachedStorePrices,
  PeekCachedWishlistPrices,
} from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { logApp } from './errorLog.js'
import { priceMapFromItems, logPriceEnrichStart } from './storePrices.js'
import { rememberGameNames } from './gameNameIndex.js'
import { logProxyUsage } from './ownedEnrich.js'
import { storeCC } from './regions.js'
import { isClassifiedFail, FAIL_KIND_REQUEST, REQUEST_LABEL } from './failKind.js'

export const wishlistStoreJob = reactive({
  busy: false,
  progress: null,
  map: {},
  cc: '',
  summary: '',
  kind: '',
  cancelRequested: false,
})

let hooked = false

export function ensureWishlistEnrichHooks() {
  if (hooked) return
  hooked = true
  EventsOn('wishlist-price-progress', (data) => {
    if (!data) return
    if (data.items?.length) applyWishlistItems(data.items)
    if (wishlistStoreJob.busy) wishlistStoreJob.progress = data
  })
}

function applyWishlistItems(items) {
  rememberGameNames(items)
  wishlistStoreJob.map = { ...wishlistStoreJob.map, ...priceMapFromItems(items) }
}

export async function peekWishlistCache(ids, cc) {
  ensureWishlistEnrichHooks()
  if (!ids?.length) return
  const region = storeCC(cc)
  if (wishlistStoreJob.cc && wishlistStoreJob.cc !== region) wishlistStoreJob.map = {}
  wishlistStoreJob.cc = region
  try {
    const data = await PeekCachedStorePrices(ids.join(','), region)
    applyWishlistItems(data?.items || [])
    const miss = ids.filter(id => !wishlistStoreJob.map[id])
    if (!miss.length) return
    const extra = await PeekCachedWishlistPrices(miss.join(','), region)
    applyWishlistItems(extra?.items || [])
  } catch { /* ignore */ }
}

export function failedWishlistStoreIds(ids) {
  return (ids || []).filter(id => {
    const it = wishlistStoreJob.map[id]
    if (!it || isClassifiedFail(it)) return false
    return !!(it.priceFailed || it.unsupported)
  })
}

export async function runWishlistStoreEnrich(ids, cc) {
  ensureWishlistEnrichHooks()
  const region = storeCC(cc)
  const target = (ids || []).map(Number).filter(id => id > 0)
  if (!target.length || wishlistStoreJob.busy) return
  if (wishlistStoreJob.cc && wishlistStoreJob.cc !== region) wishlistStoreJob.map = {}
  wishlistStoreJob.cc = region
  wishlistStoreJob.summary = ''
  wishlistStoreJob.kind = ''
  wishlistStoreJob.cancelRequested = false
  wishlistStoreJob.busy = true
  wishlistStoreJob.progress = {
    current: 0,
    total: 0,
    failed: 0,
    message: '等待商店通道…',
  }
  logPriceEnrichStart('wishlist', target.length, '愿望单')
  await logProxyUsage('wishlist', '愿望单价格')
  try {
    const data = await EnrichWishlistPrices(target.join(','), region)
    applyWishlistItems(data?.items || [])
    finishWishlistJob(target, data)
    return
  } catch (e) {
    logApp('warn', 'wishlist', '愿望单价格', e?.message || String(e))
  }
  finishWishlistJob(target, null)
}

function finishWishlistJob(ids, data) {
  const canceled = wishlistStoreJob.cancelRequested || String(data?.warning || '').includes('已取消')
  if (data?.kind === 'network' && !canceled) {
    wishlistStoreJob.busy = false
    wishlistStoreJob.kind = 'network'
    wishlistStoreJob.summary = data.warning || '当前网络无法连接Steam商店，请检查代理配置'
    wishlistStoreJob.progress = { current: 0, total: ids.length, failed: 0, message: wishlistStoreJob.summary }
    logApp('warn', 'wishlist', '愿望单价格', wishlistStoreJob.summary)
    return
  }
  const next = { ...wishlistStoreJob.map }
  if (!canceled) {
    for (const id of ids || []) {
      if (!next[id] || next[id].pending) {
        next[id] = { appId: id, priceFailed: true, failReason: REQUEST_LABEL, failKind: FAIL_KIND_REQUEST }
      }
    }
  }
  wishlistStoreJob.map = next
  const fail = (ids || []).filter(id => {
    const it = wishlistStoreJob.map[id]
    return it?.priceFailed && !isClassifiedFail(it)
  }).length
  const ok = (ids || []).filter(id => {
    const it = wishlistStoreJob.map[id]
    return it && !it.pending && !it.priceFailed && !it.unsupported
  }).length
  wishlistStoreJob.busy = false
  wishlistStoreJob.kind = canceled ? '' : (data?.kind || '')
  wishlistStoreJob.summary = canceled
    ? `已取消，已保存${ok}个，可继续补全`
    : (data?.warning || `补全完成：成功${ok}个，失败${fail}个`)
  wishlistStoreJob.progress = {
    current: ids.length,
    total: ids.length,
    failed: fail,
    message: wishlistStoreJob.summary,
  }
  logApp('info', 'wishlist', '愿望单价格', wishlistStoreJob.summary)
  wishlistStoreJob.cancelRequested = false
}

export async function cancelWishlistStoreEnrich() {
  wishlistStoreJob.cancelRequested = true
  try {
    await CancelOwnedEnrich('wishlist')
  } catch { /* ignore */ }
}
