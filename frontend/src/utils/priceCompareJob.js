import { reactive } from 'vue'
import {
  PeekCachedStorePrices,
  PeekCachedWishlistPrices,
  EnrichStorePrices,
  CancelOwnedEnrich,
  RefreshOwnedStore,
} from '../../wailsjs/go/main/App'
import { ownedStoreJob } from './ownedEnrich.js'
import { wishlistStoreJob } from './wishlistEnrich.js'
import { priceMapFromItems, realAppName, displayAppName } from './storePrices.js'
import { storeCC } from './regions.js'

export const priceCompareJob = reactive({
  busy: false,
  cancelRequested: false,
  progress: null,
  rows: [],
  ccs: [],
  currentCc: '',
  error: '',
})

export function storeChannelBusy() {
  return !!(ownedStoreJob.busy || wishlistStoreJob.busy)
}

export function compareOccupied() {
  return storeChannelBusy() || priceCompareJob.busy
}

export function compareBlockReason(selectedCount, ccCount) {
  if (storeChannelBusy() || priceCompareJob.busy) return '商店通道占用中'
  if (!(selectedCount > 0)) return '请先勾选游戏'
  if (ccCount < 2) return '请再勾选港/美/日或添加其它区服账号'
  return ''
}

function applyItems(cc, items) {
  const map = priceMapFromItems(items)
  priceCompareJob.rows = priceCompareJob.rows.map(r => {
    const it = map[r.appId]
    if (!it) return r
    return { ...r, name: realAppName(it.name) || r.name, byCc: { ...r.byCc, [cc]: it } }
  })
}

function missingFor(cc, ids) {
  const have = new Set()
  for (const r of priceCompareJob.rows) {
    if (r.byCc[cc] && !r.byCc[cc].pending) have.add(r.appId)
  }
  return ids.filter(id => !have.has(id))
}

function setProgress(i, n, cc) {
  priceCompareJob.currentCc = cc
  priceCompareJob.progress = { current: i, total: n, message: `正在查询 ${cc}（${i}/${n}）` }
}

async function peekCc(ids, cc, accountCc) {
  const data = await PeekCachedStorePrices(ids.join(','), cc)
  const items = data?.items || []
  const have = new Set(items.filter(it => it && !it.pending).map(it => it.appId))
  const miss = ids.filter(id => !have.has(id))
  if (!miss.length || storeCC(cc) !== storeCC(accountCc)) return items
  const extra = await PeekCachedWishlistPrices(miss.join(','), cc)
  return items.concat(extra?.items || [])
}

async function refreshCc(ids, cc) {
  const items = []
  for (const id of ids) {
    if (priceCompareJob.cancelRequested) break
    const data = await RefreshOwnedStore(id, cc)
    items.push(...(data?.items || []))
  }
  return items
}

async function fillCc(ids, cc, accountCc, force) {
  if (force) {
    applyItems(cc, await refreshCc(ids, cc))
    return
  }
  applyItems(cc, await peekCc(ids, cc, accountCc))
  const miss = missingFor(cc, ids)
  if (!miss.length || priceCompareJob.cancelRequested) return
  applyItems(cc, (await EnrichStorePrices(miss.join(','), cc))?.items || [])
}

async function runRegions(ids, regions, accountCc, force) {
  for (let i = 0; i < regions.length; i++) {
    if (priceCompareJob.cancelRequested) return
    setProgress(i, regions.length, regions[i])
    await fillCc(ids, regions[i], accountCc, force)
    setProgress(i + 1, regions.length, regions[i])
  }
}

function beginJob(games, regions) {
  priceCompareJob.busy = true
  priceCompareJob.cancelRequested = false
  priceCompareJob.error = ''
  priceCompareJob.ccs = regions
  priceCompareJob.rows = (games || []).map(g => ({
    appId: Number(g.appId),
    name: displayAppName(g) || `AppID ${g.appId}`,
    byCc: {},
  }))
}

function endJob(n) {
  const done = priceCompareJob.cancelRequested ? '已取消' : '对照完成'
  priceCompareJob.busy = false
  priceCompareJob.currentCc = ''
  priceCompareJob.progress = { current: n, total: n, message: done }
  priceCompareJob.cancelRequested = false
}

export async function cancelPriceCompare() {
  priceCompareJob.cancelRequested = true
  try { await CancelOwnedEnrich('store') } catch { /* ignore */ }
}

export function resetPriceCompare() {
  if (priceCompareJob.busy) cancelPriceCompare()
  priceCompareJob.rows = []
  priceCompareJob.ccs = []
  priceCompareJob.progress = null
  priceCompareJob.error = ''
  priceCompareJob.currentCc = ''
}

export async function runPriceCompare({ games, ccs, accountCc, force }) {
  const ids = (games || []).map(g => Number(g.appId)).filter(id => id > 0)
  const regions = [...new Set((ccs || []).map(storeCC))]
  if (!ids.length || !regions.length || priceCompareJob.busy || storeChannelBusy()) return
  beginJob(games, regions)
  try {
    await runRegions(ids, regions, accountCc, !!force)
  } catch (e) {
    priceCompareJob.error = e?.message || String(e)
  }
  endJob(regions.length)
}

export async function refreshPriceCompare(accountCc) {
  if (!priceCompareJob.rows.length || compareOccupied()) return
  await runPriceCompare({ games: priceCompareJob.rows, ccs: priceCompareJob.ccs, accountCc, force: true })
}
