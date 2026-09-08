import { reactive } from 'vue'
import { GetEggSettings, SaveEggSettings } from '../../wailsjs/go/main/App'
import { ownedGamesFromCache } from './familyLibrary.js'

const PIN_KEY = 'steamtools-egg-pin'
const LAB_KEY = 'steamtools-egg-lab'
const STAT_KEY = 'steamtools-egg-stats'
const CLICK_GAP = 1200
const CLICK_NEED = 10

export const APP_VERSION = '0.1.0'
export const APP_BUILD_TIME = '2026-09-08'

export const LAB_NAV_ITEMS = [
  { id: 'storebrowse', label: '实验‑商店浏览', icon: '🧪' },
]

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
  flavor: '',
  labNav: { storebrowse: false },
  noGapEnrich: false,
  debugMode: false,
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

export function pickRandomOwned(accounts) {
  const games = []
  for (const a of accounts || []) {
    for (const g of ownedGamesFromCache(a.steamId)) {
      if (Number(g.appId) > 0) games.push(g)
    }
  }
  if (!games.length) return null
  return games[Math.floor(Math.random() * games.length)]
}

function eggPayload() {
  return {
    showLabNav: !!egg.labNav.storebrowse,
    labNav: { ...egg.labNav },
    noGapEnrich: !!egg.noGapEnrich,
    debugMode: !!egg.debugMode,
  }
}

function writeLocalEgg() {
  try { localStorage.setItem(LAB_KEY, JSON.stringify(eggPayload())) } catch { /* quota */ }
  writeFlag(PIN_KEY, !!egg.labNav.storebrowse)
}

function persistEgg() {
  writeLocalEgg()
  SaveEggSettings(eggPayload()).catch(() => {})
}

function applyEggDTO(s) {
  const nav = s?.labNav && typeof s.labNav === 'object' ? s.labNav : {}
  egg.labNav.storebrowse = nav.storebrowse != null ? !!nav.storebrowse : !!s?.showLabNav
  egg.noGapEnrich = !!s?.noGapEnrich
  egg.debugMode = !!s?.debugMode
  writeLocalEgg()
}

export function setLabNav(id, on) {
  if (!id) return
  egg.labNav[id] = !!on
  persistEgg()
}

export function setNoGap(on) {
  egg.noGapEnrich = !!on
  persistEgg()
}

export function setDebug(on) {
  egg.debugMode = !!on
  persistEgg()
}

export function setPin(on) {
  setLabNav('storebrowse', on)
}

export async function hydrateEggSettings() {
  try {
    const s = await GetEggSettings()
    if (s?.found) {
      applyEggDTO(s)
      return
    }
  } catch { /* ignore */ }
  persistEgg()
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

function readLocalEgg() {
  try {
    const p = JSON.parse(localStorage.getItem(LAB_KEY) || 'null')
    if (p && typeof p === 'object') {
      applyEggDTO(p)
      return
    }
  } catch { /* ignore */ }
  egg.labNav.storebrowse = readFlag(PIN_KEY)
}

readLocalEgg()
