const KEY = 'steamtools-appid-history'
const MAX = 10

/**
 * @returns {number[]}
 */
export function readAppIdHistory() {
  try {
    const arr = JSON.parse(localStorage.getItem(KEY) || '[]')
    if (!Array.isArray(arr)) return []
    return arr.map(n => Number(n)).filter(n => n > 0).slice(0, MAX)
  } catch {
    return []
  }
}

/**
 * @param {number[]} ids
 * @returns {number[]}
 */
export function pushAppIdHistory(ids) {
  const prev = readAppIdHistory()
  const next = []
  const seen = new Set()
  for (const id of [...ids, ...prev]) {
    const n = Number(id)
    if (!(n > 0) || seen.has(n)) continue
    seen.add(n)
    next.push(n)
    if (next.length >= MAX) break
  }
  try {
    localStorage.setItem(KEY, JSON.stringify(next))
  } catch { /* quota */ }
  return next
}

export function clearAppIdHistory() {
  try {
    localStorage.removeItem(KEY)
  } catch { /* ignore */ }
  return []
}
