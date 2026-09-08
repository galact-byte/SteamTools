/**
 * @typedef {import('../types/tools').AppIdToken} AppIdToken
 * @typedef {import('../types/tools').AppIdParseOptions} AppIdParseOptions
 */

/**
 * @param {string} raw
 * @returns {string[]}
 */
export function splitAppIdInput(raw) {
  return String(raw || '')
    .split(/[\s,;]+/)
    .map(s => s.trim())
    .filter(Boolean)
}

/**
 * @param {string} id
 * @returns {{ valid: boolean, error: string }}
 */
export function validateAppId(id) {
  if (!id) return { valid: false, error: 'AppID 为空' }
  if (/^\d{17}$/.test(id)) {
    return { valid: false, error: '这是 SteamID64，请粘贴游戏 AppID' }
  }
  if (!/^\d+$/.test(id)) {
    return { valid: false, error: 'AppID 须为正整数' }
  }
  if (id.length > 10) {
    return { valid: false, error: 'AppID 过长' }
  }
  const n = Number(id)
  if (!Number.isInteger(n) || n <= 0) {
    return { valid: false, error: 'AppID 须为正整数' }
  }
  return { valid: true, error: '' }
}

/**
 * @param {string} raw
 * @param {AppIdParseOptions} [opts]
 * @returns {AppIdToken[]}
 */
export function parseAppIdTokens(raw, opts = {}) {
  const parts = splitAppIdInput(raw)
  const seen = new Set()
  const tokens = []
  let validCount = 0
  const limit = opts.single ? 1 : (opts.max || 0)
  for (const p of parts) {
    if (seen.has(p)) continue
    seen.add(p)
    let { valid, error } = validateAppId(p)
    if (valid && limit > 0 && validCount >= limit) {
      valid = false
      error = `超过上限 ${limit} 个`
    }
    if (valid) validCount++
    tokens.push({ appId: p, valid, error })
  }
  return tokens
}

/**
 * @param {AppIdToken[]} tokens
 * @returns {string}
 */
export function tokensToAppIdText(tokens) {
  return tokens.map(t => t.appId).join('\n')
}

/**
 * @param {AppIdToken[]} tokens
 * @returns {number[]}
 */
export function validAppIdNumbers(tokens) {
  return tokens.filter(t => t.valid).map(t => Number(t.appId))
}

/**
 * Store API 未命中时后端会填 Name: "AppID n" 且无封面。
 * @param {{ name?: string, headerImage?: string }} item
 */
export function isFailedStoreItem(item) {
  if (!item) return true
  const name = String(item.name || '')
  return !item.headerImage && /^AppID\s+\d+$/.test(name)
}

/**
 * @param {string} raw
 */
export function parseReviewPercent(raw) {
  const n = parseFloat(String(raw || '').replace('%', ''))
  return Number.isFinite(n) ? n : -1
}
