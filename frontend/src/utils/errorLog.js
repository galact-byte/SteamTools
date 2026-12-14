import { ref } from 'vue'
import { bumpQuery } from './egg.js'
import { chapters, SETTINGS_TABS } from './journal.js'

const OLD_KEY = 'steamtools-error-log'
const KEY = 'steamtools-app-log'
const MAX = 300

export const appLogTick = ref(0)

export const PAGE_LABELS = {
  ...chapters,
  ...Object.fromEntries(SETTINGS_TABS.map(({ id, label }) => [`prefs-${id}`, label])),
  appearance: '外观', about: '关于 SteamTools',
  dashboard: '账号总览', profile: '用户资料', badges: '等级徽章', bans: 'VAC 封禁',
  friends: '好友列表', owned: '拥有游戏', recent: '最近游玩', gamestats: '游戏统计',
  compare: '多账号比对中心', wishcompare: '愿望单比对', achcompare: '成就比对',
  friendcompare: '好友比对', playtime: '时长统计', inspect: '账号检查',
  wishlist: '愿望单', achievements: '游戏成就',
  news: 'Steam 新闻', players: 'Steam 榜单', humble: 'Humble 捆绑', steampy: 'SteamPy CDK', smis: '饰品挂刀', store: '游戏信息', reviews: '游戏评测',
  storebrowse: '实验‑商店浏览',
  adultonly: '实验‑成人商店',
  hikari: '实验‑Hikari Field',
  steamgal: '实验‑Steam Galgame',
  dlsite: '实验‑DLsite',
  bannedgames: '实验‑封禁下架',
  accounts: '账号管理', logs: '运行日志', fx: '汇率',
  minitools: '小工具', levelcalc: '等级经验',
}

const PAGE_ALIASES = {
  owned_games: 'owned', owned_history_diff: 'owned', library_compare: 'compare',
  wishlist_compare: 'wishcompare', playtime_stats: 'playtime',
  achievement_compare: 'achcompare', friends_compare: 'friendcompare',
  account_inspect: 'inspect', 'store-lookup': 'store',
  dossier: 'minitools', achievequery: 'minitools', appidlookup: 'minitools',
  steamidconv: 'minitools', badgecraft: 'minitools', xptable: 'levelcalc', cardfarm: 'minitools',
}

export function pageLabel(id) {
  const mapped = PAGE_ALIASES[id] || id
  return PAGE_LABELS[mapped] || id || ''
}

export function maskSteamId(id) {
  const s = String(id || '')
  if (s.length <= 8) return s
  return s.slice(0, 4) + '…' + s.slice(-4)
}

export function sanitizeErrorText(s) {
  return String(s || '')
    .replace(/7656119\d{10}/g, m => maskSteamId(m))
    .replace(/[0-9a-fA-F]{32}/g, '[key]')
    .replace(/(web\s*api\s*key|webkey|api[_-]?key)[=:：]\s*[^&\s,;]+/gi, '$1=[已脱敏]')
}

export function parseStatusCode(err) {
  const msg = typeof err === 'string' ? err : (err?.message || String(err || ''))
  const m = msg.match(/\b(?:HTTP\s*)?([1-5]\d{2})\b/i)
  return m ? Number(m[1]) : 0
}

function errText(err) {
  if (typeof err === 'string') return err
  return err?.message || String(err || '')
}

function migrateOld() {
  try {
    const old = JSON.parse(localStorage.getItem(OLD_KEY) || '[]')
    if (!Array.isArray(old) || !old.length) return []
    return old.map(e => ({
      at: e.at || new Date().toISOString(),
      level: 'error',
      page: e.page || '',
      action: e.api || '接口失败',
      summary: e.summary || '',
    }))
  } catch {
    return []
  }
}

let inited = false
function ensureInit() {
  if (inited) return
  inited = true
  try {
    const parsed = JSON.parse(localStorage.getItem(KEY) || 'null')
    if (Array.isArray(parsed)) return
  } catch { /* ignore */ }
  const migrated = migrateOld()
  try {
    localStorage.setItem(KEY, JSON.stringify(migrated))
    if (migrated.length) localStorage.removeItem(OLD_KEY)
  } catch { /* quota */ }
}

export function readAppLog() {
  ensureInit()
  try {
    const parsed = JSON.parse(localStorage.getItem(KEY) || '[]')
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

export function readErrorLog() {
  return readAppLog()
}

function persist(list) {
  while (list.length > MAX) list.shift()
  try { localStorage.setItem(KEY, JSON.stringify(list)) } catch { /* quota */ }
  appLogTick.value += 1
}

function normLevel(level) {
  const v = String(level || 'info').toLowerCase()
  if (v === 'warn' || v === 'warning') return 'warn'
  if (v === 'error' || v === 'err') return 'error'
  return 'info'
}

export function logApp(level, page, action, summary) {
  const entry = {
    at: new Date().toISOString(),
    level: normLevel(level),
    page: sanitizeErrorText(page || ''),
    action: sanitizeErrorText(action || ''),
    summary: sanitizeErrorText(errText(summary)).slice(0, 200),
  }
  const list = readAppLog()
  list.push(entry)
  persist(list)
}

export function logApiError(page, apiName, err) {
  const msg = errText(err) || '未知错误'
  const status = parseStatusCode(err)
  logApp('error', page, apiName || '接口失败', status ? `HTTP ${status} ${msg}` : msg)
}

export async function withQueryLog(page, action, apiName, fn) {
  logApp('info', page, action, '开始')
  try {
    const data = await fn()
    logApp('info', page, action, '成功')
    bumpQuery()
    return data
  } catch (e) {
    logApiError(page, apiName, e)
    throw e
  }
}

export function logExport(page, kind, ok, err) {
  if (ok) logApp('info', page, '导出', `${kind} 已保存`)
  else logApp('error', page, '导出', err || `${kind} 失败`)
}

export function clearAppLog() {
  try { localStorage.setItem(KEY, '[]') } catch { /* quota */ }
  appLogTick.value += 1
}

export function formatAppLogText() {
  const list = readAppLog()
  if (!list.length) return '暂无运行日志\n'
  return list.map(e => {
    const lv = String(e.level || 'info').toUpperCase()
    return `[${e.at}] ${lv} 页面=${pageLabel(e.page)} 动作=${e.action}\n  ${e.summary}`
  }).join('\n\n') + '\n'
}

export function formatErrorLogText() {
  return formatAppLogText()
}
