const KEY = 'steamtools-compare-recent'

function loadAll() {
  try {
    const parsed = JSON.parse(localStorage.getItem(KEY) || '{}')
    return parsed && typeof parsed === 'object' ? parsed : {}
  } catch {
    return {}
  }
}

export function readRecent(kind) {
  const rec = loadAll()[kind]
  if (!rec?.steamIds) return null
  return rec
}

export function writeRecent(kind, payload) {
  if (!kind || !payload?.steamIds) return
  const all = loadAll()
  all[kind] = {
    steamIds: String(payload.steamIds).trim(),
    includeZero: !!payload.includeZero,
    appId: Number(payload.appId) || 0,
    at: new Date().toISOString(),
  }
  try {
    localStorage.setItem(KEY, JSON.stringify(all))
  } catch { /* quota */ }
}

export function recentLabel(steamIds, accounts) {
  const ids = String(steamIds || '').split(/[\s,;]+/).filter(Boolean)
  if (!ids.length) return ''
  const names = ids.map(id => {
    const acc = (accounts || []).find(a => a.steamId === id)
    return acc?.label || acc?.steamName || id.slice(-4)
  })
  return names.join('、')
}
