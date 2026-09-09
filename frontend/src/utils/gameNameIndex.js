const KEY = 'steamtools-game-names'
const names = new Map()
let persistTimer = 0

function usableName(name) {
  const n = String(name || '').trim()
  if (!n || /^AppID\s+\d+$/i.test(n) || /^游戏编号\s+\d+$/.test(n)) return ''
  return n
}

function load() {
  try {
    const parsed = JSON.parse(localStorage.getItem(KEY) || '{}')
    if (!parsed || typeof parsed !== 'object') return
    for (const [k, v] of Object.entries(parsed)) {
      const id = Number(k)
      const n = usableName(v)
      if (id > 0 && n) names.set(id, n)
    }
  } catch { /* ignore */ }
}

function persist() {
  clearTimeout(persistTimer)
  persistTimer = setTimeout(() => {
    try {
      const obj = {}
      for (const [id, n] of names) obj[id] = n
      localStorage.setItem(KEY, JSON.stringify(obj))
    } catch { /* quota */ }
  }, 200)
}

load()

export function rememberGameName(appId, name) {
  const id = Number(appId)
  const n = usableName(name)
  if (!(id > 0) || !n) return
  if (names.get(id) === n) return
  names.set(id, n)
  persist()
}

export function rememberGameNames(list) {
  let changed = false
  for (const g of list || []) {
    const id = Number(g?.appId ?? g?.appID)
    const n = usableName(g?.name)
    if (!(id > 0) || !n) continue
    if (names.get(id) === n) continue
    names.set(id, n)
    changed = true
  }
  if (changed) persist()
}

export function gameNameOf(appId) {
  return names.get(Number(appId)) || ''
}
