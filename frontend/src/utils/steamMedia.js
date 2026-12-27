const CDN = 'https://shared.fastly.steamstatic.com/store_item_assets/steam/apps'

export function posterUrl(appId) {
  const id = Number(appId)
  return id > 0 ? `${CDN}/${id}/library_600x900.jpg` : ''
}

export function heroUrl(appId) {
  const id = Number(appId)
  return id > 0 ? `${CDN}/${id}/library_hero.jpg` : ''
}

export function headerUrl(appId) {
  const id = Number(appId)
  return id > 0 ? `${CDN}/${id}/header.jpg` : ''
}

export function storePageUrl(appId) {
  const id = Number(appId)
  return id > 0 ? `https://store.steampowered.com/app/${id}` : 'https://store.steampowered.com/'
}

export function hoursText(minutes) {
  const mins = Number(minutes) || 0
  if (mins <= 0) return '未玩'
  const h = mins / 60
  return h >= 10 ? `${h.toFixed(1)} h` : `${h.toFixed(1)} h`
}

export function playedWhen(rtime) {
  const ts = Number(rtime) || 0
  if (!ts) return '尚未游玩'
  const days = Math.floor((Date.now() / 1000 - ts) / 86400)
  if (days <= 0) return '今天'
  if (days === 1) return '昨天'
  if (days < 7) return `${days} 天前`
  if (days < 30) return `${Math.floor(days / 7)} 周前`
  if (days < 365) return `${Math.floor(days / 30)} 月前`
  return `${Math.floor(days / 365)} 年前`
}
