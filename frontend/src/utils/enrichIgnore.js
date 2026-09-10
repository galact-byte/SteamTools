import { reactive } from 'vue'
import { FAIL_KIND_NODATA, FAIL_KIND_REGION, FAIL_KIND_REQUEST } from './failKind.js'

const KEY = 'steamtools-enrich-ignore'
const TYPES = ['store', 'review', 'genre']
const KINDS = [FAIL_KIND_REGION, FAIL_KIND_NODATA, FAIL_KIND_REQUEST]

export const enrichIgnore = reactive({ rev: 0 })

function load() {
  try {
    const parsed = JSON.parse(localStorage.getItem(KEY) || '{}')
    return parsed && typeof parsed === 'object' ? parsed : {}
  } catch {
    return {}
  }
}

let data = load()

function save() {
  try {
    localStorage.setItem(KEY, JSON.stringify(data))
  } catch { /* quota */ }
  enrichIgnore.rev++
}

function aidOf(accountId) {
  return accountId || 'none'
}

function asBuckets(raw) {
  if (Array.isArray(raw)) {
    return {
      [FAIL_KIND_REGION]: [...raw],
      [FAIL_KIND_NODATA]: [...raw],
      [FAIL_KIND_REQUEST]: [...raw],
    }
  }
  if (raw && typeof raw === 'object') {
    return {
      [FAIL_KIND_REGION]: Array.isArray(raw[FAIL_KIND_REGION]) ? raw[FAIL_KIND_REGION] : [],
      [FAIL_KIND_NODATA]: Array.isArray(raw[FAIL_KIND_NODATA]) ? raw[FAIL_KIND_NODATA] : [],
      [FAIL_KIND_REQUEST]: Array.isArray(raw[FAIL_KIND_REQUEST]) ? raw[FAIL_KIND_REQUEST] : [],
    }
  }
  return { [FAIL_KIND_REGION]: [], [FAIL_KIND_NODATA]: [], [FAIL_KIND_REQUEST]: [] }
}

function kindOf(failKind) {
  return KINDS.includes(failKind) ? failKind : FAIL_KIND_NODATA
}

function ensureType(accountId, type) {
  const aid = aidOf(accountId)
  if (!data[aid] || typeof data[aid] !== 'object') data[aid] = {}
  data[aid][type] = asBuckets(data[aid][type])
  return data[aid][type]
}

export function globalIgnoreAccount(cc) {
  return `all:${String(cc || 'CN').toUpperCase()}`
}

export function ignoredSet(type, accountId) {
  void enrichIgnore.rev
  const b = asBuckets(data[aidOf(accountId)]?.[type])
  return new Set([...b[FAIL_KIND_REGION], ...b[FAIL_KIND_NODATA], ...b[FAIL_KIND_REQUEST]].map(Number).filter(id => id > 0))
}

export function isIgnored(type, appId, accountId) {
  return ignoredSet(type, accountId).has(Number(appId))
}

export function isIgnoredAny(appId, accountId) {
  const id = Number(appId)
  return TYPES.some(type => isIgnored(type, id, accountId))
}

export function ignoreIds(type, ids, accountId, failKind) {
  const k = kindOf(failKind)
  const buckets = ensureType(accountId, type)
  const set = new Set((buckets[k] || []).map(Number).filter(id => id > 0))
  let added = 0
  for (const raw of ids || []) {
    const id = Number(raw)
    if (!(id > 0) || set.has(id)) continue
    set.add(id)
    added++
  }
  buckets[k] = [...set]
  data[aidOf(accountId)][type] = buckets
  save()
  return added
}

export function unignoreApp(appId, accountId) {
  const id = Number(appId)
  if (!(id > 0)) return false
  let changed = false
  const aid = aidOf(accountId)
  for (const type of TYPES) {
    const buckets = ensureType(accountId, type)
    for (const k of KINDS) {
      const cur = (buckets[k] || []).map(Number).filter(n => n > 0)
      const next = cur.filter(n => n !== id)
      if (next.length !== cur.length) {
        buckets[k] = next
        changed = true
      }
    }
    data[aid][type] = buckets
  }
  if (changed) save()
  return changed
}

export function filterIgnored(type, ids, accountId) {
  const skip = ignoredSet(type, accountId)
  return (ids || []).map(Number).filter(id => id > 0 && !skip.has(id))
}

export function filterIgnoredStoreOrGenre(ids, accountId) {
  return (ids || []).map(Number).filter(id =>
    id > 0 && !isIgnored('store', id, accountId) && !isIgnored('genre', id, accountId)
  )
}

export function hasIgnored(accountId) {
  void enrichIgnore.rev
  const rec = data[aidOf(accountId)]
  if (!rec || typeof rec !== 'object') return false
  return TYPES.some(type => {
    const b = asBuckets(rec[type])
    return KINDS.some(k => (b[k] || []).some(id => Number(id) > 0))
  })
}

export function clearIgnored(accountId) {
  const aid = aidOf(accountId)
  if (!data[aid]) return false
  delete data[aid]
  save()
  return true
}

export function isEmptyDataFail(reason) {
  const r = String(reason || '').trim()
  if (!r) return false
  if (r.includes('区域限制') || r.includes('本区未上架')) return true
  if (r.includes('真无数据') || r.includes('已下架')) return true
  if (r === '无数据' || r.includes('无数据')) return true
  if (r.includes('无评测')) return true
  if (r.includes('暂不支持')) return true
  return false
}
