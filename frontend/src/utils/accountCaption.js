/**
 * Saved account note + SteamID caption for compare UIs.
 * Unknown / empty-note IDs render as SteamID only.
 */

import { readQueryCache, shortSteamId } from './queryCache.js'
import { normalizeRegion } from './regions.js'

export function accountNote(steamId, accounts = [], noteOverride) {
  const fromResult = String(noteOverride || '').trim()
  if (fromResult) return fromResult
  const acc = (accounts || []).find(a => a && a.steamId === steamId)
  return String(acc?.label || '').trim()
}

export function formatAccountCaption(steamId, accounts = [], noteOverride) {
  const id = String(steamId || '')
  if (!id) return ''
  const note = accountNote(id, accounts, noteOverride)
  if (!note) return id
  return `${note}(${id})`
}

/** Compact label for chips, tabs, and table headers. Full ID stays in tooltips. */
export function shortAccountLabel(steamId, accounts = [], noteOverride) {
  const note = accountNote(steamId, accounts, noteOverride)
  if (note) return note
  const id = String(steamId || '')
  return shortSteamId(id) || id
}

export function exclusiveTabLabel(steamId, accounts = [], noteOverride) {
  return `${shortAccountLabel(steamId, accounts, noteOverride)} 独有`
}

function isRealSteamName(name, steamId) {
  const n = String(name || '').trim()
  if (!n) return false
  if (steamId && n === steamId) return false
  if (/^7656119\d{10}$/.test(n)) return false
  return true
}

export function resolveSteamName(account, accounts = []) {
  const steamId = account?.steamId || ''
  const direct = account?.steamName || account?.personaName
  if (isRealSteamName(direct, steamId)) return String(direct).trim()
  if (steamId) {
    const profile = readQueryCache('profile', steamId)
    const fromProfile = profile?.data?.profile?.personaName
    if (isRealSteamName(fromProfile, steamId)) return String(fromProfile).trim()
  }
  const ids = (accounts || []).map(a => a.steamId).filter(Boolean).sort().join(',')
  if (ids) {
    const dash = readQueryCache('dashboard', ids)
    const row = (dash?.data?.accounts || []).find(r =>
      r?.accountId === account?.id || r?.steamId === steamId
    )
    if (isRealSteamName(row?.personaName, steamId)) return String(row.personaName).trim()
  }
  return ''
}

export function formatAccountSelectLabel(account, accounts = []) {
  const meta = accountSelectMeta(account, accounts)
  return meta.sub ? `${meta.title} · ${meta.sub}` : meta.title
}

export function accountAvatarUrl(account, accounts = []) {
  const steamId = account?.steamId || ''
  if (steamId) {
    const profile = readQueryCache('profile', steamId)
    const fromProfile = profile?.data?.profile?.avatarFull
    if (fromProfile) return String(fromProfile)
  }
  const ids = (accounts || []).map(a => a.steamId).filter(Boolean).sort().join(',')
  if (ids) {
    const dash = readQueryCache('dashboard', ids)
    const row = (dash?.data?.accounts || []).find(r =>
      r?.accountId === account?.id || r?.steamId === steamId
    )
    if (row?.avatarFull) return String(row.avatarFull)
  }
  return ''
}

export function accountOnlineState(account) {
  const steamId = account?.steamId || ''
  if (!steamId) return ''
  const profile = readQueryCache('profile', steamId)
  return String(profile?.data?.profile?.onlineState || '').trim()
}

export function accountSelectMeta(account, accounts = []) {
  const note = String(account?.label || '').trim() || '未命名'
  const steamId = String(account?.steamId || '')
  const sidShort = shortSteamId(steamId)
  const title = sidShort ? `${note} · ${sidShort}` : note
  const region = account?.region ? normalizeRegion(account.region) : ''
  const state = accountOnlineState(account)
  const bits = []
  if (region) bits.push(`区服：${region}`)
  if (state) bits.push(state)
  const initial = Array.from(note)[0] || '?'
  return {
    title,
    sub: bits.join(' / '),
    tooltip: steamId ? `${note} · ${steamId}` : note,
    avatar: accountAvatarUrl(account, accounts),
    initial,
  }
}
