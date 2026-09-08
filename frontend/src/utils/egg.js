import { reactive } from 'vue'
import { ownedGamesFromCache } from './familyLibrary.js'
import { GetEggSettings, SaveEggSettings } from '../../wailsjs/go/main/App'

const PIN_KEY = 'steamtools-egg-pin'
const RETRO_KEY = 'steamtools-egg-retro'
const APPID_KEY = 'steamtools-egg-appid'
const STAT_KEY = 'steamtools-egg-stats'
const CLICK_GAP = 1200
const CLICK_NEED = 10

export const APP_VERSION = '0.1.0'
export const APP_BUILD_TIME = '2026-09-08'

const FLAVORS = [
  '库比钱包先空。',
  '愿望单比实际游玩更长。',
  '0 时长也是一种拥有。',
  '折扣结束才想起来。',
  '再查一次，数字不会变少。',
  '私密资料，公开的是心。',
]

export const egg = reactive({
  open: false,
  pin: false,
  retro: false,
  forceAppId: false,
  flavor: '',
})

let clicks = 0
let lastClick = 0
let clockAt = Date.now()
let clockTimer = 0

function readFlag(key) {
  try { return localStorage.getItem(key) === '1' } catch { return false }
}

function writeFlag(key, on) {
  try { localStorage.setItem(key, on ? '1' : '0') } catch { /* quota */ }
}

export function readStats() {
  try {
    const p = JSON.parse(localStorage.getItem(STAT_KEY) || '{}')
    return {
      queries: Number(p.queries) || 0,
      enrich: Number(p.enrich) || 0,
      runMs: Number(p.runMs) || 0,
      pages: p.pages && typeof p.pages === 'object' ? p.pages : {},
    }
  } catch {
    return { queries: 0, enrich: 0, runMs: 0, pages: {} }
  }
}

function writeStats(s) {
  try { localStorage.setItem(STAT_KEY, JSON.stringify(s)) } catch { /* quota */ }
}

function addStat(key, n) {
  const s = readStats()
  s[key] = (Number(s[key]) || 0) + (Number(n) || 0)
  writeStats(s)
}

export function bumpQuery() {
  addStat('queries', 1)
}

export function bumpEnrich(n) {
  const v = Number(n) || 0
  if (v > 0) addStat('enrich', v)
}

export function bumpPage(id) {
  if (!id) return
  const s = readStats()
  s.pages[id] = (Number(s.pages[id]) || 0) + 1
  writeStats(s)
}

export function topPages(pages) {
  return Object.entries(pages || {}).sort((a, b) => b[1] - a[1]).slice(0, 3)
}

export function formatRun(ms) {
  const m = Math.max(0, Math.floor((Number(ms) || 0) / 60000))
  if (m < 60) return `${m} 分钟`
  return `${Math.floor(m / 60)} 小时 ${m % 60} 分钟`
}

export function localStorageBytes() {
  let n = 0
  try {
    for (let i = 0; i < localStorage.length; i++) {
      const k = localStorage.key(i)
      n += (k?.length || 0) + (localStorage.getItem(k)?.length || 0)
    }
  } catch { /* ignore */ }
  return n * 2
}

export function formatBytes(n) {
  const v = Number(n) || 0
  if (v < 1024) return `${v} B`
  if (v < 1048576) return `${(v / 1024).toFixed(1)} KB`
  return `${(v / 1048576).toFixed(1)} MB`
}

export function pickFlavor() {
  return FLAVORS[Math.floor(Math.random() * FLAVORS.length)]
}

export function openEgg() {
  egg.flavor = pickFlavor()
  egg.open = true
}

export function closeEgg() {
  egg.open = false
}

export function onCreditClick() {
  const now = Date.now()
  if (now - lastClick > CLICK_GAP) clicks = 0
  lastClick = now
  clicks += 1
  if (clicks < CLICK_NEED) return
  clicks = 0
  openEgg()
}

export function setPin(on) {
  egg.pin = !!on
  writeFlag(PIN_KEY, egg.pin)
  SaveEggSettings(egg.pin).catch(() => {})
}

export async function hydrateEggSettings() {
  try {
    const s = await GetEggSettings()
    if (s?.found) {
      egg.pin = !!s.showLabNav
      writeFlag(PIN_KEY, egg.pin)
      if (egg.pin) egg.open = true
      return
    }
  } catch { /* ignore */ }
  if (egg.pin) SaveEggSettings(true).catch(() => {})
}

export function setRetro(on) {
  egg.retro = !!on
  writeFlag(RETRO_KEY, egg.retro)
}

export function setForceAppId(on) {
  egg.forceAppId = !!on
  writeFlag(APPID_KEY, egg.forceAppId)
}

export function pickRandomOwned(steamId) {
  const list = ownedGamesFromCache(steamId)
  if (!list.length) return null
  return list[Math.floor(Math.random() * list.length)]
}

function flushRun() {
  const n = Date.now() - clockAt
  clockAt = Date.now()
  if (n > 0) addStat('runMs', n)
}

export function startEggClock() {
  clockAt = Date.now()
  if (clockTimer) clearInterval(clockTimer)
  clockTimer = setInterval(flushRun, 30000)
}

export function stopEggClock() {
  flushRun()
  if (clockTimer) clearInterval(clockTimer)
  clockTimer = 0
}

egg.pin = readFlag(PIN_KEY)
egg.retro = readFlag(RETRO_KEY)
egg.forceAppId = readFlag(APPID_KEY)
if (egg.pin) egg.open = true
if (typeof document !== 'undefined' && egg.retro) {
  document.documentElement.setAttribute('data-theme', 'steam')
}
