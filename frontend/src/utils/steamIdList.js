/**
 * @typedef {import('../types/compare').SteamIdToken} SteamIdToken
 * @typedef {import('../types/compare').SavedAccount} SavedAccount
 * @typedef {import('../types/compare').CompareFailure} CompareFailure
 */

const STEAM_ID_RE = /^\d{17}$/

/**
 * @param {string} raw
 * @returns {string[]}
 */
export function splitSteamIdInput(raw) {
  return String(raw || '')
    .split(/[\s,;]+/)
    .map(s => s.trim())
    .filter(Boolean)
}

/**
 * @param {string} id
 * @returns {{ valid: boolean, error: string }}
 */
export function validateSteamId64(id) {
  if (!id) return { valid: false, error: 'SteamID 为空' }
  if (!STEAM_ID_RE.test(id)) {
    if (/^\d+$/.test(id)) return { valid: false, error: `须为 17 位数字，当前 ${id.length} 位` }
    return { valid: false, error: 'SteamID64 必须为 17 位数字' }
  }
  return { valid: true, error: '' }
}

/**
 * @param {string} raw
 * @param {SavedAccount[]} [accounts]
 * @returns {SteamIdToken[]}
 */
export function parseSteamIdTokens(raw, accounts = []) {
  const parts = splitSteamIdInput(raw)
  const seen = new Set()
  const tokens = []
  for (const p of parts) {
    if (seen.has(p)) continue
    seen.add(p)
    const { valid, error } = validateSteamId64(p)
    const acc = accounts.find(a => a.steamId === p)
    tokens.push({
      steamId: p,
      valid,
      error,
      label: acc ? (acc.label || acc.steamId) : '',
    })
  }
  return tokens
}

/**
 * @param {SteamIdToken[]} tokens
 * @returns {string}
 */
export function tokensToText(tokens) {
  return tokens.map(t => t.steamId).join('\n')
}

/**
 * @param {object|null} result
 * @returns {CompareFailure[]}
 */
export function failuresFromResult(result) {
  if (!result) return []
  const out = []
  const list = result.accounts || result.rows || []
  for (const a of list) {
    if (!a || !a.status || a.status === 'ok') continue
    out.push({
      steamId: a.steamId || '',
      reason: a.message || (a.status === 'excluded' ? '账号资料私有或数据为空' : '请求失败'),
      kind: a.status,
    })
  }
  return out
}
