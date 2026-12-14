import { reactive } from 'vue'
import { GetEggSettings, SaveEggSettings } from '../../wailsjs/go/main/App'

const PIN_KEY = 'steamtools-egg-pin'
const LAB_KEY = 'steamtools-egg-lab'
const STAT_KEY = 'steamtools-egg-stats'
const CLICK_GAP = 1200
const CLICK_NEED = 10

export const APP_VERSION = __APP_VERSION__
export const APP_BUILD_TIME = __APP_BUILD_TIME__

export const LAB_NAV_ITEMS = [
  { id: 'storebrowse', label: '实验‑商店浏览', icon: 'flask' },
  { id: 'adultonly', label: '实验‑成人商店', icon: 'lock', secret: true, navGroup: 'adult' },
  { id: 'hikari', label: '实验‑Hikari Field', icon: 'star', secret: true },
  { id: 'steamgal', label: '实验‑Steam Galgame', icon: 'gamepad', secret: true },
  { id: 'dlsite', label: '实验‑DLsite', icon: 'inbox', secret: true, navGroup: 'adult' },
  { id: 'bannedgames', label: '实验‑封禁下架', icon: 'shield', secret: true, navGroup: 'adult' },
]

const KONAMI = ['U', 'U', 'D', 'D', 'L', 'R', 'L', 'R', 'B', 'A', 'E']
const KONAMI_MS = 5000
const CELEBRATE_MS = 2600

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
  pinned: false,
  flavor: '',
  labNav: { storebrowse: false, adultonly: false, hikari: false, steamgal: false, dlsite: false, bannedgames: false },
  adultAck: false,
  adultUnlock: false,
  celebrate: false,
  fxGen: 0,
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
  syncKonami()
}

export function closeEgg() {
  egg.open = false
  syncKonami()
}

export function onCreditClick() {
  const now = Date.now()
  if (now - lastClick > CLICK_GAP) clicks = 0
  lastClick = now
  clicks += 1
  if (clicks < CLICK_NEED) return false
  clicks = 0
  if (!egg.pinned) setEggPinned(true)
  return true
}

export function setEggPinned(on) {
  egg.pinned = !!on
  persistEgg()
  syncKonami()
}

function eggPayload() {
  return {
    showLabNav: !!egg.labNav.storebrowse,
    labNav: { ...egg.labNav },
    adultAck: !!egg.adultAck,
    adultUnlock: !!egg.adultUnlock,
    pinned: !!egg.pinned,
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
  for (const it of LAB_NAV_ITEMS) {
    if (it.id === 'storebrowse') {
      egg.labNav.storebrowse = nav.storebrowse != null ? !!nav.storebrowse : !!s?.showLabNav
    } else {
      egg.labNav[it.id] = !!nav[it.id]
    }
  }
  egg.adultAck = !!s?.adultAck
  egg.adultUnlock = !!s?.adultUnlock
  egg.pinned = !!s?.pinned
  if (!egg.adultUnlock) {
    for (const it of LAB_NAV_ITEMS) {
      if (it.secret) egg.labNav[it.id] = false
    }
  }
  writeLocalEgg()
  syncKonami()
}

function isSecretLab(id) {
  return LAB_NAV_ITEMS.some(i => i.id === id && i.secret)
}

export function setLabNav(id, on) {
  if (!id) return
  if (isSecretLab(id) && !egg.adultUnlock) return
  egg.labNav[id] = !!on
  persistEgg()
}

export function setAdultAck(on) {
  egg.adultAck = !!on
  persistEgg()
}

export function visibleLabItems() {
  return LAB_NAV_ITEMS.filter(i => !i.secret || egg.adultUnlock)
}

export function labNavGroup(it) {
  return it?.navGroup || 'tools'
}

let konamiPos = 0
let konamiTimer = 0
let konamiUntil = 0
let celebrateTimer = 0

function konamiToken(e) {
  const c = String(e.code || '')
  if (c === 'ArrowUp') return 'U'
  if (c === 'ArrowDown') return 'D'
  if (c === 'ArrowLeft') return 'L'
  if (c === 'ArrowRight') return 'R'
  if (c === 'KeyB') return 'B'
  if (c === 'KeyA') return 'A'
  if (c === 'Enter') return 'E'
  const k = String(e.key || '').toLowerCase()
  if (k === 'arrowup') return 'U'
  if (k === 'arrowdown') return 'D'
  if (k === 'arrowleft') return 'L'
  if (k === 'arrowright') return 'R'
  if (k === 'b') return 'B'
  if (k === 'a') return 'A'
  if (k === 'enter') return 'E'
  return ''
}

function resetKonamiAttempt() {
  konamiPos = 0
  konamiUntil = 0
  if (konamiTimer) {
    clearTimeout(konamiTimer)
    konamiTimer = 0
  }
}

function armKonamiTimer() {
  if (konamiTimer) clearTimeout(konamiTimer)
  konamiUntil = Date.now() + KONAMI_MS
  konamiTimer = window.setTimeout(resetKonamiAttempt, KONAMI_MS)
}

function startCelebrate() {
  document.documentElement.classList.remove('egg-celebrate')
  egg.celebrate = false
  void document.documentElement.offsetWidth
  egg.fxGen += 1
  egg.celebrate = true
  const reduce = typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches
  if (!reduce) document.documentElement.classList.add('egg-celebrate')
  if (celebrateTimer) clearTimeout(celebrateTimer)
  celebrateTimer = window.setTimeout(() => {
    egg.celebrate = false
    document.documentElement.classList.remove('egg-celebrate')
    celebrateTimer = 0
  }, CELEBRATE_MS)
}

function isTypingTarget(el) {
  if (!el || el === document.body || el === document.documentElement) return false
  const tag = String(el.tagName || '').toLowerCase()
  if (egg.open && tag === 'input' && el.type === 'checkbox') return false
  if (tag === 'input' || tag === 'textarea' || tag === 'select') return true
  if (el.isContentEditable) return true
  return false
}

function onKonamiKey(e) {
  if (!egg.open && !egg.pinned) return
  if (isTypingTarget(e.target)) return
  if (e.repeat || e.altKey || e.ctrlKey || e.metaKey) return
  const step = konamiToken(e)
  if (!step) return
  if (konamiUntil && Date.now() > konamiUntil) resetKonamiAttempt()
  if (konamiPos > 0 || step === KONAMI[0]) e.preventDefault()
  if (step !== KONAMI[konamiPos]) {
    if (step === KONAMI[0]) {
      konamiPos = 1
      armKonamiTimer()
    } else {
      resetKonamiAttempt()
    }
    return
  }
  if (konamiPos === 0) armKonamiTimer()
  konamiPos += 1
  if (konamiPos < KONAMI.length) return
  if (!egg.adultUnlock) {
    egg.adultUnlock = true
    persistEgg()
  }
  startCelebrate()
  resetKonamiAttempt()
}

let konamiListening = false

function syncKonami() {
  const on = !!(egg.open || egg.pinned)
  if (on) {
    if (konamiListening) return
    window.addEventListener('keydown', onKonamiKey, true)
    konamiListening = true
    return
  }
  if (!konamiListening) return
  window.removeEventListener('keydown', onKonamiKey, true)
  konamiListening = false
  resetKonamiAttempt()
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
  syncKonami()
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
  for (const it of LAB_NAV_ITEMS) {
    if (it.secret) egg.labNav[it.id] = false
  }
}

readLocalEgg()
