const PREFIX = 'steamtools-last-appid:'

function key(page, steamId) {
  return PREFIX + page + ':' + (steamId || 'none')
}

export function readLastAppId(page, steamId) {
  try {
    return localStorage.getItem(key(page, steamId)) || ''
  } catch {
    return ''
  }
}

export function writeLastAppId(page, steamId, appId) {
  if (!page || appId == null || appId === '') return
  try {
    localStorage.setItem(key(page, steamId), String(appId))
  } catch { /* ignore */ }
}
