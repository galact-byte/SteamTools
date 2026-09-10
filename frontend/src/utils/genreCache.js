const KEY = 'steamtools-genre-cache'
export const GENRE_TTL_MS = 7 * 24 * 60 * 60 * 1000

export function tagCacheKey(appId) {
  return `tag:${appId}`
}

export function readGenreCache() {
  try {
    const parsed = JSON.parse(localStorage.getItem(KEY) || '{}')
    return parsed && typeof parsed === 'object' ? parsed : {}
  } catch {
    return {}
  }
}

export function writeGenreCache(map) {
  try {
    localStorage.setItem(KEY, JSON.stringify(map || {}))
  } catch { /* quota */ }
}

let mem = null
let persistTimer = 0
const PERSIST_MS = 1500

function genreMem() {
  if (!mem) mem = readGenreCache()
  return mem
}

export function persistGenreCacheNow() {
  clearTimeout(persistTimer)
  persistTimer = 0
  const map = genreMem()
  const cleaned = {}
  for (const [key, rec] of Object.entries(map)) {
    if (!recTags(rec).length) continue
    const id = String(key).startsWith('tag:') ? String(key).slice(4) : key
    const n = Number(id)
    if (!Number.isFinite(n)) continue
    cleaned[tagCacheKey(n)] = {
      tags: recTags(rec),
      updateTime: recTimeMs(rec) || Date.now(),
      name: rec.name || '',
    }
  }
  mem = cleaned
  writeGenreCache(cleaned)
  return cleaned
}

function schedulePersistGenreCache() {
  if (persistTimer) return
  persistTimer = setTimeout(() => persistGenreCacheNow(), PERSIST_MS)
}

export function clearGenreLocalCache() {
  mem = {}
  clearTimeout(persistTimer)
  persistTimer = 0
  try { localStorage.removeItem(KEY) } catch { /* ignore */ }
}

function recTags(rec) {
  if (!rec || typeof rec !== 'object') return []
  const tags = rec.tags || rec.genres
  return Array.isArray(tags) ? tags.filter(Boolean) : []
}

function recTimeMs(rec) {
  if (rec?.updateTime) {
    const n = Number(rec.updateTime)
    if (!Number.isFinite(n) || n <= 0) return 0
    return n < 1e12 ? n * 1000 : n
  }
  if (!rec?.at) return 0
  const ts = new Date(rec.at).getTime()
  return Number.isNaN(ts) ? 0 : ts
}

export function isFreshGenreRec(rec) {
  return recTags(rec).length > 0
}

function toRec(item) {
  const tags = recTags(item).length ? recTags(item) : (item.genres || item.tags || [])
  const updateTime = item.updateTime || recTimeMs(item) || Date.now()
  return {
    tags,
    genres: tags,
    name: item.name || '',
    updateTime,
    at: item.cachedAt || item.at || new Date(updateTime).toISOString(),
  }
}

export function readValidGenreCache() {
  const src = genreMem()
  const out = {}
  for (const [key, rec] of Object.entries(src)) {
    if (!isFreshGenreRec(rec)) continue
    const id = String(key).startsWith('tag:') ? String(key).slice(4) : key
    const n = Number(id)
    if (!Number.isFinite(n) || n <= 0) continue
    const normalized = toRec({ ...rec, appId: n })
    out[n] = normalized
    out[String(n)] = normalized
    out[tagCacheKey(n)] = normalized
  }
  return out
}

export function mergeGenreItems(items) {
  if (!items?.length) return genreMem()
  const map = genreMem()
  let changed = false
  for (const item of items || []) {
    if (item?.appId == null || item.failed) continue
    const tags = item.tags || item.genres || []
    if (!tags.length) continue
    const rec = toRec({
      tags,
      genres: tags,
      name: item.name || '',
      cachedAt: item.cachedAt,
      updateTime: Date.now(),
    })
    map[tagCacheKey(item.appId)] = rec
    map[item.appId] = rec
    map[String(item.appId)] = rec
    changed = true
  }
  if (changed) schedulePersistGenreCache()
  return map
}

export function missingGenreIds(appIds) {
  return missingGenreIdsFromMap(appIds, readValidGenreCache())
}

export function missingGenreIdsFromMap(appIds, map) {
  const src = map || {}
  return (appIds || []).filter(id => {
    const rec = src[id] || src[String(id)] || src[tagCacheKey(id)]
    return !isFreshGenreRec(rec)
  })
}
