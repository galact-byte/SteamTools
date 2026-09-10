<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { EventsOn } from '../wailsjs/runtime/runtime'
import {
  ListAccounts,
  SetActiveAccount,
  GetPlayerSummary,
  GetOwnedGames,
  GetWishlist,
  GetBadges,
  GetPlayerAchievements,
  GetFriendList,
  GetPlayerBans,
  GetRecentlyPlayedGames,
  GetUserStatsForGame,
  GetSteamCharts,
  PeekSteamCharts,
  GetSteamNews,
  PeekSteamNews,
  GetHumbleBundles,
  PeekHumbleBundles,
  GetWishlistByAccountID,
  GetAccountsOverview,
  ShowDesktopNotification,
} from '../wailsjs/go/main/App'
import { mapSteamError } from './utils/errorMapper.js'
import { readQueryCache, writeQueryCache, inspectCache, cacheTtlMs, cacheExpiredByAt } from './utils/queryCache.js'
import { logApiError, logApp } from './utils/errorLog.js'
import { logNameFailures } from './utils/storePrices.js'
import { readLastAppId, writeLastAppId } from './utils/lastAppId.js'
import { pushOwnedSnapshot } from './utils/librarySnapshots.js'
import { resolveSteamName } from './utils/accountCaption.js'
import { loadMonitorSettings, saveMonitorSettings, shouldNotifyDeal, dealSignature } from './utils/wishlistMonitor.js'
import { createConfirmState, provideAppServices } from './composables/useAppConfirm.js'
import AccountBar from './components/AccountBar.vue'
import AccountsView from './components/AccountsView.vue'
import AppearanceView from './components/AppearanceView.vue'
import ProfileView from './components/ProfileView.vue'
import OwnedGamesView from './components/OwnedGamesView.vue'
import WishlistView from './components/WishlistView.vue'
import BadgesView from './components/BadgesView.vue'
import AchievementsView from './components/AchievementsView.vue'
import FriendsView from './components/FriendsView.vue'
import BansView from './components/BansView.vue'
import RecentGamesView from './components/RecentGamesView.vue'
import GameStatsView from './components/GameStatsView.vue'
import NewsView from './components/NewsView.vue'
import PlayersOnlineView from './components/PlayersOnlineView.vue'
import HumbleBundlesView from './components/HumbleBundlesView.vue'
import SteampyCdkView from './components/SteampyCdkView.vue'
import SmisExchangeView from './components/SmisExchangeView.vue'
import HikariFieldView from './components/HikariFieldView.vue'
import SteamGalView from './components/SteamGalView.vue'
import DlsiteView from './components/DlsiteView.vue'
import BannedGamesView from './components/BannedGamesView.vue'
import StoreBrowseView from './components/StoreBrowseView.vue'
import CompareHub from './components/CompareHub.vue'
import AccountInspectView from './components/AccountInspectView.vue'
import DashboardView from './components/DashboardView.vue'
import LogsView from './components/LogsView.vue'
import MiniToolsHost from './components/MiniToolsHost.vue'
import ConfirmDialog from './components/ConfirmDialog.vue'
import TaskCenter from './components/TaskCenter.vue'
import EggMenu from './components/EggMenu.vue'
import Icon from './components/Icon.vue'
import { loadWallpaper } from './composables/useWallpaper.js'
import { loadFxRates, fxEnabled, setFxEnabled, fxUnify, setFxUnify, fxMeta } from './composables/useFx.js'
import { egg, onCreditClick as tapAuthorCredit, bumpPage, bumpQuery, startEggClock, stopEggClock, hydrateEggSettings, LAB_NAV_ITEMS, labNavGroup } from './utils/egg.js'
import { bindTaskToast, setTaskAccount, suspendOtherAccountTasks } from './utils/taskCenter.js'
import { ensureTaskSystem } from './utils/enrichTasks.js'
import { rememberGameNames } from './utils/gameNameIndex.js'
import { COMPARE_PAGE_KIND } from './compareConfigs.js'
import { MINI_TOOLS, isMiniToolPage, miniNavItems } from './utils/minitools.js'

const fxOn = fxEnabled
const fxUnifyOn = fxUnify
const fxInfo = fxMeta

const navGroups = [
  {
    id: 'profile-info',
    label: '账号基础信息',
    items: [
      { id: 'dashboard', label: '账号总览', icon: 'dashboard' },
      { id: 'profile', label: '用户资料', icon: 'user' },
      { id: 'badges', label: '等级徽章', icon: 'award' },
      { id: 'bans', label: 'VAC 封禁', icon: 'shield' },
      { id: 'friends', label: '好友列表', icon: 'users' },
    ],
  },
  {
    id: 'library',
    label: '游戏库相关',
    items: [
      { id: 'owned', label: '拥有游戏', icon: 'gamepad' },
      { id: 'recent', label: '最近游玩', icon: 'history' },
      { id: 'gamestats', label: '游戏统计', icon: 'bar-chart' },
    ],
  },
  {
    id: 'compare',
    label: '多账号比对',
    items: [
      { id: 'compare', label: '多账号比对中心', icon: 'compare' },
      { id: 'inspect', label: '账号检查', icon: 'search' },
    ],
  },
  {
    id: 'wishlist',
    label: '愿望单',
    items: [{ id: 'wishlist', label: '愿望单', icon: 'heart' }],
  },
  {
    id: 'tools',
    label: '全局游戏工具',
    items: [
      { id: 'achievements', label: '游戏成就', icon: 'trophy' },
      { id: 'news', label: 'Steam 新闻', icon: 'newspaper' },
      { id: 'players', label: 'Steam 榜单', icon: 'trending-up' },
      { id: 'humble', label: 'Humble 捆绑', icon: 'gift' },
      { id: 'steampy', label: 'SteamPy CDK', icon: 'key' },
      { id: 'smis', label: '饰品挂刀', icon: 'swap' },
    ],
  },
  {
    id: 'utilities',
    label: '小工具',
    items: miniNavItems(),
  },
]

const accountsNav = { id: 'accounts', label: '账号管理', icon: 'settings' }
const appearanceNav = { id: 'appearance', label: '外观', icon: 'image' }
const logsNav = { id: 'logs', label: '运行日志', icon: 'clipboard' }
const visibleNavGroups = computed(() => {
  const extra = LAB_NAV_ITEMS.filter(i => egg.labNav[i.id] && (!i.secret || egg.adultUnlock))
  const toTools = extra.filter(i => labNavGroup(i) === 'tools')
  const toAdult = extra.filter(i => labNavGroup(i) === 'adult')
  let groups = navGroups
  if (toTools.length) {
    groups = groups.map(g => g.id !== 'tools' ? g : { ...g, items: [...g.items, ...toTools] })
  }
  if (toAdult.length) {
    groups = [...groups, { id: 'adult', label: '成人内容', items: toAdult }]
  }
  return groups
})
const allNavItems = computed(() => {
  const items = [accountsNav, appearanceNav, logsNav]
  visibleNavGroups.value.forEach(g => items.push(...g.items))
  const lab = LAB_NAV_ITEMS.find(i => i.id === page.value)
  if (lab && !items.some(i => i.id === lab.id)) items.push(lab)
  return items
})

const noAccountPages = ['appearance', 'accounts', 'logs', 'news', 'players', 'humble', 'steampy', 'smis', 'storebrowse', 'adultonly', 'hikari', 'steamgal', 'dlsite', 'bannedgames', ...MINI_TOOLS.map(t => t.id)]
const selfQueryPages = ['achievements']
const removedPages = { store: 'owned', reviews: 'owned', dossier: 'minitools', achievequery: 'minitools', appidlookup: 'minitools', steamidconv: 'minitools', badgecraft: 'minitools', xptable: 'levelcalc', cardfarm: 'minitools' }
const multiAccountPages = ['compare', 'inspect']
const cacheablePages = ['dashboard', 'profile', 'owned', 'recent', 'wishlist', 'badges', 'friends', 'bans']
const appCachePages = ['achievements']
const QUERY_API = {
  dashboard: 'GetAccountsOverview',
  profile: 'GetPlayerSummary', owned: 'GetOwnedGames', recent: 'GetRecentlyPlayedGames',
  wishlist: 'GetWishlist', badges: 'GetBadges', friends: 'GetFriendList', bans: 'GetPlayerBans',
  achievements: 'GetPlayerAchievements', gamestats: 'GetUserStatsForGame',
}

const page = ref('profile')
const ownedFocus = ref(null)
const accounts = ref([])
const activeAccountId = ref('')
const toasts = ref([])
const theme = ref(localStorage.getItem('steamtools-theme') || 'light')
const collapsedGroups = ref({})
const batchProgress = ref(null)
const comparePrefill = ref('')
const compareKind = ref('library')
const results = ref({})
const errors = ref({})
const loading = ref({})
const inflightQueries = new Set()
const queryEpoch = {}
const fromCacheMap = ref({})
const cacheHint = ref(null)
const lastAppIdMap = ref({})
const autoRefreshOnce = new Set()
const queryTick = ref(0)
const escapeTick = ref(0)
const steampyView = ref(null)
const smisView = ref(null)
let offBatchProgress = null
const { state: confirmState, confirm: appConfirm, settle: settleConfirm } = createConfirmState()
provideAppServices({ confirm: appConfirm, escapeTick, queryTick })

const pageTitle = computed(() => allNavItems.value.find(n => n.id === page.value)?.label || '')
const pageIcon = computed(() => allNavItems.value.find(n => n.id === page.value)?.icon || '')
const pageBusy = computed(() => !!loading.value[page.value])
const needsAccount = computed(() => !noAccountPages.includes(page.value))
const showQueryBar = computed(() => {
  if (page.value === 'dashboard' || page.value === 'gamestats') return false
  if (multiAccountPages.includes(page.value)) return false
  if (page.value === 'achievements') return true
  return needsAccount.value && !selfQueryPages.includes(page.value)
})
const statusText = computed(() => {
  if (batchProgress.value?.total) {
    return `${batchProgress.value.message || '处理中'} (${batchProgress.value.current}/${batchProgress.value.total})`
  }
  if (!needsAccount.value) return '无需登录 · 数据仅本地查询'
  return '无需登录 · 资料需公开 · 数据仅本地查询'
})

function groupContainsPage(group) {
  return !!group?.items?.some(i => i.id === page.value)
}
function isGroupCollapsed(groupId) {
  if (groupContainsPage(visibleNavGroups.value.find(g => g.id === groupId))) return false
  return collapsedGroups.value[groupId] !== false
}
function toggleGroup(groupId) {
  collapsedGroups.value = { ...collapsedGroups.value, [groupId]: !isGroupCollapsed(groupId) }
}
function applyTheme() {
  document.documentElement.setAttribute('data-theme', theme.value === 'dark' ? 'dark' : 'light')
  localStorage.setItem('steamtools-theme', theme.value)
}
function toggleTheme() {
  theme.value = theme.value === 'dark' ? 'light' : 'dark'
  applyTheme()
}

watch(activeAccountId, (id) => setTaskAccount(id), { immediate: true })

watch(() => `${LAB_NAV_ITEMS.map(i => !!egg.labNav[i.id]).join(',')}|${egg.adultUnlock}`, (now, prev) => {
  const lab = LAB_NAV_ITEMS.find(i => i.id === page.value)
  if (lab && (!egg.labNav[lab.id] || (lab.secret && !egg.adultUnlock))) leaveLabPage()
  if (now === prev) return
  const next = { ...collapsedGroups.value }
  let changed = false
  if (LAB_NAV_ITEMS.some(i => egg.labNav[i.id] && (!i.secret || egg.adultUnlock) && labNavGroup(i) === 'tools')) {
    next.tools = false
    changed = true
  }
  if (LAB_NAV_ITEMS.some(i => egg.labNav[i.id] && egg.adultUnlock && labNavGroup(i) === 'adult')) {
    next.adult = false
    changed = true
  }
  if (changed) collapsedGroups.value = next
})

watch(page, (p, prev) => {
  const hubKind = COMPARE_PAGE_KIND[p]
  if (hubKind) {
    compareKind.value = hubKind
    page.value = 'compare'
    return
  }
  if (removedPages[p]) {
    page.value = removedPages[p]
    return
  }
  visibleNavGroups.value.forEach(g => {
    if (g.items.some(i => i.id === p)) collapsedGroups.value = { ...collapsedGroups.value, [g.id]: false }
  })
  if (prev && prev !== p) {
    setLoading(prev, false)
    batchProgress.value = null
    bumpPage(p)
  }
  hydrateFromCache(p)
  if (p === 'gamestats' || p === 'achievements') hydrateFromCache('owned')
  if (inflightQueries.has(p)) setLoading(p, true)
  if (p === 'players') {
    enterChartsPage()
  }
  if (p === 'news') {
    enterNewsPage()
  }
  if (p === 'humble') {
    enterHumblePage()
  }
})

let toastSeq = 0
let lastToastMsg = ''
let lastToastAt = 0
function showToast(msg, duration) {
  const text = mapSteamError(msg)
  const now = Date.now()
  if (text && text === lastToastMsg && now - lastToastAt < 2800) return
  lastToastMsg = text
  lastToastAt = now
  const id = ++toastSeq
  toasts.value.push({ id, msg: text })
  if (toasts.value.length > 3) toasts.value.shift()
  const ms = Number(duration) > 0 ? Number(duration) : 3200
  setTimeout(() => { toasts.value = toasts.value.filter(t => t.id !== id) }, ms)
}

function handleCreditClick() {
  if (tapAuthorCredit()) showToast('已固定到账号管理，可在该页开关实验功能')
}

function currentSteamId() {
  return accounts.value.find(a => a.id === activeAccountId.value)?.steamId || ''
}
function cacheSteamId(pageId) {
  if (pageId === 'dashboard') {
    const ids = accounts.value.map(a => a.steamId).filter(Boolean).sort()
    return ids.length ? ids.join(',') : ''
  }
  return currentSteamId()
}
function hasActiveKey() {
  return !!accounts.value.find(a => a.id === activeAccountId.value)?.hasWebKey
}
function setLoading(id, v) { loading.value = { ...loading.value, [id]: v } }
function setError(id, v) { errors.value = { ...errors.value, [id]: v ? mapSteamError(v) : '' } }
function setResult(id, v) {
  results.value = { ...results.value, [id]: v }
  rememberFromResult(id, v)
}

function rememberFromResult(id, data) {
  if (!data) return
  if (id === 'owned' || id === 'recent') rememberGameNames(data.games)
  if (id === 'wishlist') rememberGameNames(data.items)
}
function queryStillActive(id, seq) {
  return (queryEpoch[id] || 0) === seq
}
function invalidateQuery(id) {
  queryEpoch[id] = (queryEpoch[id] || 0) + 1
  inflightQueries.delete(id)
  setLoading(id, false)
}

function applyCacheHit(pageId, hit) {
  setResult(pageId, hit.data)
  setError(pageId, '')
  fromCacheMap.value = { ...fromCacheMap.value, [pageId]: true }
  const meta = inspectCache(hit, cacheTtlMs(pageId))
  cacheHint.value = { expired: meta.expired, ageText: meta.ageText }
  if (meta.expired) {
    logApp('warn', pageId, '缓存命中', `已过期（${meta.ageText}），将后台刷新`)
    scheduleAutoRefresh(pageId)
  } else {
    logApp('info', pageId, '缓存命中', `使用本地缓存（${meta.ageText}）`)
  }
}

function clearPageState(pageId) {
  setResult(pageId, null)
  setError(pageId, '')
  fromCacheMap.value = { ...fromCacheMap.value, [pageId]: false }
  cacheHint.value = null
}

function hydrateFromCache(pageId) {
  hydrateLastAppId(pageId)
  if (appCachePages.includes(pageId)) {
    hydrateAppCache(pageId)
    return
  }
  if (!cacheablePages.includes(pageId)) {
    cacheHint.value = null
    return
  }
  const sid = cacheSteamId(pageId)
  const hit = readQueryCache(pageId, sid)
  if (hit) applyCacheHit(pageId, hit)
  else {
    clearPageState(pageId)
    if (pageId === 'dashboard') scheduleAutoRefresh(pageId)
  }
}

function hydrateLastAppId(pageId) {
  const sid = currentSteamId() || 'none'
  const v = readLastAppId(pageId, sid)
  if (v) lastAppIdMap.value = { ...lastAppIdMap.value, [pageId]: v }
}

function hydrateAppCache(pageId) {
  const sid = currentSteamId()
  const extra = lastAppIdMap.value[pageId] || readLastAppId(pageId, sid)
  if (extra) lastAppIdMap.value = { ...lastAppIdMap.value, [pageId]: extra }
  if (!sid || !extra) { clearPageState(pageId); return }
  const hit = readQueryCache(pageId, sid, String(extra))
  if (hit) applyCacheHit(pageId, hit)
  else clearPageState(pageId)
}

function scheduleAutoRefresh(pageId) {
  if (pageId === 'dashboard') {
    if (!accounts.value.length) return
  } else if (!hasActiveKey() && needsAccount.value) {
    return
  }
  const extra = lastAppIdMap.value[pageId] || ''
  const key = `${pageId}:${cacheSteamId(pageId)}:${extra}`
  if (autoRefreshOnce.has(key) || inflightQueries.has(pageId) || loading.value[pageId]) return
  autoRefreshOnce.add(key)
  Promise.resolve().then(() => refreshPage(pageId, true))
}

async function loadAccounts() {
  const state = await ListAccounts()
  const list = state.accounts || []
  accounts.value = list.map(a => {
    if (a?.steamName) return a
    const name = resolveSteamName(a, list)
    return name ? { ...a, steamName: name } : a
  })
  activeAccountId.value = state.activeAccountId || accounts.value[0]?.id || ''
}

async function handleAccountChange(id) {
  if (!id || id === activeAccountId.value) return
  try {
    clearPageState(page.value)
    if (page.value === 'gamestats') clearPageState('owned')
    await suspendOtherAccountTasks(id)
    await SetActiveAccount(id)
    activeAccountId.value = id
    await loadAccounts()
    hydrateFromCache(page.value)
    if (page.value === 'gamestats' || page.value === 'achievements') hydrateFromCache('owned')
  } catch (e) {
    showToast(e?.message || String(e))
  }
}

function applySteamNameFromQuery(id, data) {
  if (id === 'profile') {
    const name = data?.profile?.personaName
    const sid = data?.profile?.steamId || currentSteamId()
    patchAccountSteamName(sid, name)
    return
  }
  if (id === 'dashboard') {
    for (const row of data?.accounts || []) {
      const acc = accounts.value.find(a => a.id === row.accountId)
      if (acc) patchAccountSteamName(acc.steamId, row.personaName)
    }
    return
  }
  if (id === 'bans') {
    patchAccountSteamName(data?.ban?.steamId || currentSteamId(), data?.ban?.personaName)
  }
}

function patchAccountSteamName(steamId, name) {
  const n = String(name || '').trim()
  if (!steamId || !n) return
  const next = accounts.value.map(a => (
    a.steamId === steamId && a.steamName !== n ? { ...a, steamName: n } : a
  ))
  if (next.some((a, i) => a !== accounts.value[i])) accounts.value = next
}

function applyQuerySuccess(id, data, cacheExtra) {
  setResult(id, data)
  fromCacheMap.value = { ...fromCacheMap.value, [id]: false }
  cacheHint.value = page.value === id ? null : cacheHint.value
  writeCaches(id, data, cacheExtra)
  applySteamNameFromQuery(id, data)
  if (data?.warning && id !== 'bans') showToast(data.warning)
  if (id === 'dashboard' && data?.messages?.length) showToast(data.messages[0])
  if (id === 'wishlist') {
    const n = data?.items?.length || 0
    logApp('info', 'wishlist', '愿望单解析', `共${n}条愿望单项目`)
    logNameFailures('wishlist', data?.items || [])
  }
}

async function runQuery(id, fn, cacheExtra, background) {
  if (inflightQueries.has(id)) return
  if (!accounts.value.length && needsAccount.value && page.value !== 'dashboard') {
    logApp('warn', id, '查询', '未添加账号，已跳转账号管理')
    showToast('请先在「账号管理」中添加账号')
    page.value = 'accounts'
    return
  }
  inflightQueries.add(id)
  const seq = queryEpoch[id] || 0
  const action = background ? '后台刷新' : '查询'
  logApp('info', id, action, '开始')
  if (id === 'bans') {
    const sid = currentSteamId()
    logApp('info', id, 'GetPlayerBans', `GET https://api.steampowered.com/ISteamUser/GetPlayerBans/v1/?steamids=${sid}&key=[已脱敏]`)
  }
  setError(id, '')
  setLoading(id, true)
  try {
    const data = await fn()
    if (!queryStillActive(id, seq)) return
    applyQuerySuccess(id, data, cacheExtra)
    logApp('info', id, action, '成功')
    bumpQuery()
  } catch (e) {
    if (!queryStillActive(id, seq)) return
    logApiError(id, QUERY_API[id] || id, e)
    const raw = e?.message || String(e)
    const msg = id === 'bans' && !/Web API Key|WebKey|权限不足|Forbidden|403|请先添加账号/i.test(raw)
      ? 'VAC信息查询失败，请检查网络或稍后重试'
      : mapSteamError(e)
    setError(id, msg)
    if (id !== 'bans') showToast(msg)
  } finally {
    if (queryStillActive(id, seq)) {
      inflightQueries.delete(id)
      setLoading(id, false)
    }
  }
}

function writeCaches(id, data, cacheExtra) {
  const sid = cacheSteamId(id)
  if (cacheablePages.includes(id)) writeQueryCache(id, sid, data)
  if (appCachePages.includes(id) && cacheExtra) {
    writeLastAppId(id, sid, cacheExtra)
    writeQueryCache(id, sid, data, String(cacheExtra))
    lastAppIdMap.value = { ...lastAppIdMap.value, [id]: String(cacheExtra) }
  }
  if (id === 'owned') pushOwnedSnapshot(sid, data?.games || [])
}

async function handleQuery(background) {
  if (page.value === 'players') {
    await handleChartsQuery(!!background)
    return
  }
  if (page.value === 'news') {
    await handleSteamNewsQuery(!!background)
    return
  }
  if (page.value === 'gamestats') {
    await runQuery('owned', () => GetOwnedGames(), null, background)
    return
  }
  if (selfQueryPages.includes(page.value)) {
    if (!background) {
      logApp('warn', page.value, '查询', '未输入游戏编号，已取消')
      showToast('请在本页输入游戏编号后查询')
    }
    return
  }
  const id = page.value
  await runQuery(id, async () => {
    switch (id) {
      case 'dashboard': return GetAccountsOverview()
      case 'profile': return GetPlayerSummary()
      case 'owned': return GetOwnedGames()
      case 'recent': return GetRecentlyPlayedGames()
      case 'wishlist': return GetWishlist()
      case 'badges': return GetBadges()
      case 'friends': return GetFriendList()
      case 'bans': return GetPlayerBans()
      default: return null
    }
  }, null, background)
}

async function refreshPage(id, background) {
  const prev = page.value
  if (appCachePages.includes(id)) {
    const n = parseInt(lastAppIdMap.value[id], 10)
    if (!(n > 0)) return
    if (id === 'achievements') await handleAchievementsQuery(n, background)
    return
  }
  if (id === 'gamestats') {
    await runQuery('owned', () => GetOwnedGames(), null, background)
    return
  }
  if (prev !== id) return
  await handleQuery(background)
}

async function handleAchievementsQuery(appId, background) {
  await runQuery('achievements', () => GetPlayerAchievements(appId), appId, background)
}
async function handleGameStatsQuery(appId, background) {
  await runQuery('gamestats', () => GetUserStatsForGame(appId), appId, background)
}

const CHARTS_TTL_MS = 15 * 60 * 1000
const NEWS_TTL_MS = 30 * 60 * 1000

function hasChartsData(data) {
  return (data?.boards || []).some(b => (b.items || []).length > 0)
}

function hasNewsData(data) {
  return (data?.items || []).length > 0
}

function publicDataExpired(data, ttlMs) {
  if (data?.cacheExpired) return true
  return cacheExpiredByAt(data?.cachedAt, ttlMs)
}

async function enterChartsPage() {
  const mem = results.value.players
  if (hasChartsData(mem)) {
    if (publicDataExpired(mem, CHARTS_TTL_MS)) await handleChartsQuery(true)
    return
  }
  try {
    const peeked = await PeekSteamCharts()
    if (hasChartsData(peeked)) {
      setResult('players', peeked)
      setError('players', '')
      logApp('info', 'players', '缓存命中', peeked.cacheExpired ? '已过期，后台静默刷新' : '使用15分钟内缓存')
      if (peeked.cacheExpired) await handleChartsQuery(true)
      return
    }
  } catch (e) {
    logApp('warn', 'players', '读取榜单缓存', e?.message || String(e))
  }
  await handleChartsQuery(false)
}

async function enterNewsPage() {
  const mem = results.value.news
  if (hasNewsData(mem)) {
    if (publicDataExpired(mem, NEWS_TTL_MS)) await handleSteamNewsQuery(true)
    return
  }
  try {
    const peeked = await PeekSteamNews()
    if (hasNewsData(peeked)) {
      setResult('news', peeked)
      setError('news', '')
      logApp('info', 'news', '缓存命中', peeked.cacheExpired ? '已过期，后台静默刷新' : '使用30分钟内缓存')
      if (peeked.cacheExpired) await handleSteamNewsQuery(true)
      return
    }
  } catch (e) {
    logApp('warn', 'news', '读取新闻缓存', e?.message || String(e))
  }
  await handleSteamNewsQuery(false)
}

async function handleSteamNewsQuery(silent) {
  if (silent && typeof silent === 'object') silent = false
  if (inflightQueries.has('news')) {
    if (!silent) setLoading('news', true)
    return
  }
  inflightQueries.add('news')
  const seq = queryEpoch.news || 0
  if (!silent) {
    setError('news', '')
    setLoading('news', true)
    logApp('info', 'news', '刷新Steam官方新闻', '开始')
  } else {
    logApp('info', 'news', '静默刷新Steam官方新闻', '开始')
  }
  try {
    const data = await GetSteamNews()
    if (!queryStillActive('news', seq)) return
    setResult('news', data)
    setError('news', '')
    logApp('info', 'news', silent ? '静默刷新Steam官方新闻' : '刷新Steam官方新闻', '已更新')
    bumpQuery()
    if (!silent && data?.warning) showToast(data.warning)
  } catch (e) {
    if (!queryStillActive('news', seq)) return
    const msg = e?.message || '新闻获取失败，请检查代理或稍后重试'
    logApp('error', 'news', silent ? '静默刷新Steam官方新闻' : '刷新Steam官方新闻', msg)
    if (!silent) {
      setError('news', msg)
      showToast(msg)
    }
  } finally {
    if (queryStillActive('news', seq)) {
      inflightQueries.delete('news')
      setLoading('news', false)
    }
  }
}

function hasHumbleData(data) {
  return (data?.items || []).length > 0
}

async function enterHumblePage() {
  const mem = results.value.humble
  if (hasHumbleData(mem)) {
    if (publicDataExpired(mem, NEWS_TTL_MS)) await handleHumbleQuery(true)
    return
  }
  try {
    const peeked = await PeekHumbleBundles()
    if (hasHumbleData(peeked)) {
      setResult('humble', peeked)
      setError('humble', '')
      logApp('info', 'humble', '缓存命中', peeked.cacheExpired ? '已过期，后台静默刷新' : '使用30分钟内缓存')
      if (peeked.cacheExpired) await handleHumbleQuery(true)
      return
    }
  } catch (e) {
    logApp('warn', 'humble', '读取Humble缓存', e?.message || String(e))
  }
  await handleHumbleQuery(false)
}

async function handleHumbleQuery(silent) {
  if (silent && typeof silent === 'object') silent = false
  if (inflightQueries.has('humble')) {
    if (!silent) setLoading('humble', true)
    return
  }
  inflightQueries.add('humble')
  const seq = queryEpoch.humble || 0
  if (!silent) {
    setError('humble', '')
    setLoading('humble', true)
    logApp('info', 'humble', '刷新Humble捆绑', '开始')
  } else {
    logApp('info', 'humble', '静默刷新Humble捆绑', '开始')
  }
  try {
    const data = await GetHumbleBundles()
    if (!queryStillActive('humble', seq)) return
    setResult('humble', data)
    setError('humble', '')
    logApp('info', 'humble', silent ? '静默刷新Humble捆绑' : '刷新Humble捆绑', '已更新')
    bumpQuery()
    if (!silent && data?.warning) showToast(data.warning)
  } catch (e) {
    if (!queryStillActive('humble', seq)) return
    const msg = e?.message || 'Humble 捆绑获取失败，请检查代理或稍后重试'
    logApp('error', 'humble', silent ? '静默刷新Humble捆绑' : '刷新Humble捆绑', msg)
    if (!silent) {
      setError('humble', msg)
      showToast(msg)
    }
  } finally {
    if (queryStillActive('humble', seq)) {
      inflightQueries.delete('humble')
      setLoading('humble', false)
    }
  }
}

async function handleChartsQuery(silent) {
  if (silent && typeof silent === 'object') silent = false
  if (inflightQueries.has('players')) {
    if (!silent) setLoading('players', true)
    return
  }
  inflightQueries.add('players')
  const seq = queryEpoch.players || 0
  if (!silent) {
    setError('players', '')
    setLoading('players', true)
    logApp('info', 'players', '刷新Steam榜单数据', '开始')
  } else {
    logApp('info', 'players', '静默刷新Steam榜单数据', '开始')
  }
  try {
    const data = await GetSteamCharts()
    if (!queryStillActive('players', seq)) return
    setResult('players', data)
    setError('players', '')
    logApp('info', 'players', silent ? '静默刷新Steam榜单数据' : '刷新Steam榜单数据', '已更新')
    bumpQuery()
    if (!silent && data?.warning) showToast(data.warning)
  } catch (e) {
    if (!queryStillActive('players', seq)) return
    const msg = e?.message || '榜单获取失败，请检查代理或稍后重试'
    logApp('error', 'players', silent ? '静默刷新Steam榜单数据' : '刷新Steam榜单数据', msg)
    if (!silent) {
      setError('players', msg)
      showToast(msg)
    }
  } finally {
    if (queryStillActive('players', seq)) {
      inflightQueries.delete('players')
      setLoading('players', false)
    }
  }
}
function goManage() { page.value = 'accounts' }
function leaveLabPage() {
  page.value = accounts.value.length ? 'owned' : 'accounts'
}
function openOwnedFromStats(filter) {
  ownedFocus.value = { ...(filter || {}), t: Date.now() }
  page.value = 'owned'
}
function navigateToCompare(targetPage, steamIds) {
  comparePrefill.value = steamIds
  if (targetPage === 'inspect') {
    page.value = 'inspect'
    return
  }
  compareKind.value = COMPARE_PAGE_KIND[targetPage] || 'library'
  page.value = 'compare'
}
async function onAccountsChanged() {
  const prev = activeAccountId.value
  await loadAccounts()
  if (activeAccountId.value && activeAccountId.value !== prev) {
    await suspendOtherAccountTasks(activeAccountId.value)
  }
  hydrateFromCache(page.value)
  restartMonitor()
  loadFxRates()
}

function onCachesCleared(kinds) {
  if (kinds?.query) {
    for (const id of cacheablePages) clearPageState(id)
    for (const id of appCachePages) clearPageState(id)
  }
  hydrateFromCache(page.value)
  if (page.value === 'gamestats' || page.value === 'achievements') hydrateFromCache('owned')
}

function onBatchProgress(data) {
  batchProgress.value = data
  if (data?.current >= data?.total) setTimeout(() => { batchProgress.value = null }, 800)
}

async function openDashboardProfile(accountId) {
  if (accountId && accountId !== activeAccountId.value) await handleAccountChange(accountId)
  page.value = 'profile'
  await handleQuery()
}
async function openDashboardNav(target, accountId) {
  if (!target) return
  if (accountId && accountId !== activeAccountId.value) await handleAccountChange(accountId)
  page.value = target
}

async function openProfileNav(target, extra) {
  if (!target) return
  if (target === 'achievements') {
    const n = parseInt(extra, 10)
    if (n > 0) {
      lastAppIdMap.value = { ...lastAppIdMap.value, achievements: String(n) }
      writeLastAppId('achievements', currentSteamId(), n)
      page.value = 'achievements'
      await handleAchievementsQuery(n)
      return
    }
  }
  page.value = target
}

function refreshCurrentPage() {
  const id = page.value
  if (id === 'players') {
    handleChartsQuery(false)
    return
  }
  if (id === 'news') {
    handleSteamNewsQuery(false)
    return
  }
  if (id === 'humble') {
    handleHumbleQuery(false)
    return
  }
  if (selfQueryPages.includes(id) || multiAccountPages.includes(id)) {
    queryTick.value += 1
    return
  }
  if (id === 'steampy') {
    steampyView.value?.loadList?.(1)
    return
  }
  if (id === 'smis') {
    smisView.value?.loadList?.(1)
    return
  }
  if (id === 'accounts') {
    loadAccounts()
    return
  }
  if (id === 'logs') return
  handleQuery()
}

function onKeydown(e) {
  if (e.key === 'Escape') {
    if (confirmState.value.open) { settleConfirm(false); return }
    escapeTick.value += 1
    return
  }
  if (!(e.ctrlKey || e.metaKey)) return
  if (e.key === 'r' || e.key === 'R') {
    e.preventDefault()
    refreshCurrentPage()
    return
  }
  if (e.key === 'f' || e.key === 'F') {
    e.preventDefault()
    document.querySelector('.content .search-input, .content input[type=search]')?.focus()
  }
}

let monitorTimer = null
let monitorRunning = null
function restartMonitor() {
  if (monitorTimer) { clearInterval(monitorTimer); monitorTimer = null }
  const s = loadMonitorSettings()
  const running = !!(s.enabled && s.accountIds.length)
  if (monitorRunning !== running) {
    if (monitorRunning !== null || running) {
      logApp('info', 'accounts', '折扣监控', running ? '已启动轮询' : '已停止')
    }
    monitorRunning = running
  }
  if (!running) return
  const ms = Math.max(5, Number(s.intervalMinutes) || 60) * 60 * 1000
  runMonitorOnce()
  monitorTimer = setInterval(runMonitorOnce, ms)
}

async function runMonitorOnce() {
  const settings = loadMonitorSettings()
  if (!settings.enabled || !settings.accountIds.length) return
  const lastPrices = { ...settings.lastPrices }
  for (const accId of settings.accountIds) {
    try {
      await pollWishlistAccount(settings, accId, lastPrices)
    } catch (e) {
      logApiError('wishlist', 'GetWishlistByAccountID', e)
    }
  }
  saveMonitorSettings({ lastPrices })
}

async function pollWishlistAccount(settings, accId, lastPrices) {
  const data = await GetWishlistByAccountID(accId)
  for (const item of data.items || []) {
    if (shouldNotifyDeal({ ...settings, lastPrices }, accId, item)) {
      const msg = `${item.name} -${item.discountPercent || 0}% ${item.price || ''}`
      const url = `https://store.steampowered.com/app/${item.appId}`
      try { await ShowDesktopNotification('愿望单降价', msg, url) } catch { /* 降级为应用内提示 */ }
      showToast(msg)
    }
    lastPrices[`${accId}:${item.appId}`] = {
      priceCents: item.priceCents || 0,
      discountPercent: item.discountPercent || 0,
      sig: dealSignature(accId, item),
    }
  }
}

onMounted(async () => {
  applyTheme()
  loadWallpaper()
  startEggClock()
  await hydrateEggSettings()
  bindTaskToast(showToast)
  ensureTaskSystem()
  navGroups.forEach(g => { collapsedGroups.value[g.id] = true })
  offBatchProgress = EventsOn('batch-progress', onBatchProgress)
  window.addEventListener('keydown', onKeydown, true)
  try {
    await loadAccounts()
    if (!accounts.value.length) page.value = 'accounts'
    else {
      hydrateFromCache(page.value)
      if (page.value === 'players') enterChartsPage()
      if (page.value === 'news') enterNewsPage()
      if (page.value === 'humble') enterHumblePage()
    }
  } catch (e) {
    showToast(e?.message || String(e))
  }
  restartMonitor()
  loadFxRates()
})

onUnmounted(() => {
  stopEggClock()
  if (typeof offBatchProgress === 'function') offBatchProgress()
  window.removeEventListener('keydown', onKeydown, true)
  if (monitorTimer) clearInterval(monitorTimer)
})
</script>

<template>
  <div class="shell">
    <div class="app-bg" aria-hidden="true"></div>
    <aside class="sidebar">
      <div class="brand">
        <div class="brand-mark" aria-hidden="true">
          <img src="/steam-icon.svg" alt="" class="brand-icon" />
        </div>
        <div>
          <div class="brand-name">SteamTools</div>
          <div class="brand-sub">Steam 本地查询</div>
        </div>
      </div>

      <nav class="nav">
        <button type="button" class="nav-item pinned" :class="{ active: page === 'appearance' }" @click="page = 'appearance'">
          <span class="nav-icon"><Icon name="image" :size="17" /></span><span>外观</span>
        </button>
        <button
          class="nav-item pinned"
          :class="{ active: page === accountsNav.id }"
          @click="page = accountsNav.id"
        >
          <span class="nav-icon"><Icon :name="accountsNav.icon" :size="17" /></span>
          <span>{{ accountsNav.label }}</span>
        </button>
        <button
          class="nav-item pinned"
          :class="{ active: page === logsNav.id }"
          @click="page = logsNav.id"
        >
          <span class="nav-icon"><Icon :name="logsNav.icon" :size="17" /></span>
          <span>{{ logsNav.label }}</span>
        </button>

        <div v-for="group in visibleNavGroups" :key="group.id" class="nav-group">
          <button type="button" class="nav-group-head" @click="toggleGroup(group.id)">
            <span class="group-chevron" :class="{ open: !isGroupCollapsed(group.id) }">›</span>
            <span>{{ group.label }}</span>
          </button>
          <div v-show="!isGroupCollapsed(group.id)" class="nav-group-items">
            <button
              v-for="item in group.items"
              :key="item.id"
              class="nav-item nested"
              :class="{ active: page === item.id, lab: LAB_NAV_ITEMS.some(i => i.id === item.id) }"
              @click="page = item.id"
            >
              <span class="nav-icon"><Icon :name="item.icon" :size="17" /></span>
              <span>{{ item.label }}</span>
            </button>
          </div>
        </div>
      </nav>

      <div class="sidebar-credit">
        <span class="credit-name" @click="handleCreditClick">作者 SingSing</span>
      </div>
    </aside>

    <div class="main-col">
      <main class="main">
        <header class="topbar">
          <div>
            <h1><Icon v-if="pageIcon" :name="pageIcon" :size="22" class="page-ico" /><span>{{ pageTitle }}</span></h1>
            <p class="top-sub">
              <template v-if="page === 'accounts'">统一管理 SteamID 与 Web API Key</template>
              <template v-else-if="page === 'appearance'">调整主题与工作区背景，浏览在线壁纸</template>
              <template v-else-if="page === 'logs'">本机保存的查询、导出与账号操作记录，不会上传</template>
              <template v-else-if="page === 'gamestats'">基于当前账号游戏库的本地统计分析，补全价格/标签/评测后可展开更多维度</template>
              <template v-else-if="multiAccountPages.includes(page)">在本页勾选已保存账号发起比对，任务在后台运行，可随时切换页面</template>
              <template v-else-if="page === 'players'">无需账号与 Web API Key，获取 Steam 官方公开榜单数据，支持刷新。</template>
              <template v-else-if="page === 'news'">无需账号与 Web API Key，获取 Steam 官方公开平台新闻，支持刷新。</template>
              <template v-else-if="page === 'humble'">无需账号与 Web API Key。读取 Humble 当前游戏捆绑，价格跟随站点地区。</template>
              <template v-else-if="page === 'steampy'">无需 Steam 账号。在账号管理填写 SteamPy token 后浏览国区 CDK 货架，不含下单与取码。</template>
              <template v-else-if="page === 'smis'">无需账号。实时读取 smis.club 饰品倒余额，仅 CS2 / Dota 2，比例仅供参考。</template>
              <template v-else-if="page === 'hikari'">无需账号。读取 Hikari Field 官网视觉小说货架，价格为人民币。</template>
              <template v-else-if="page === 'steamgal'">无需账号。读取 SteamGalgame 公开目录，含首页、折扣中与免费。</template>
              <template v-else-if="page === 'dlsite'">无需账号。读取 DLsite 公开商品：新作、排行、搜索与番号，不含登录与已购。</template>
              <template v-else-if="page === 'bannedgames'">无需账号。该分区为 Steam 成人向封禁下架目录，仅限年满 18 岁。</template>
              <template v-else-if="page === 'storebrowse' || page === 'adultonly'">无需账号与密钥。实验性商店浏览，接口可能限流。</template>
              <template v-else-if="isMiniToolPage(page)">Steam 小工具。账号相关请求由后端携带 Web API Key，页面不暴露密钥。</template>
              <template v-else-if="page === 'achievements'">优先使用当前账号已缓存的游戏库选择游戏，也可手动输入游戏编号。游戏未开放成就接口时会失败。</template>
              <template v-else-if="selfQueryPages.includes(page)">选择账号（如需）并在本页输入游戏编号查询</template>
              <template v-else>选择账号后点击「查询」</template>
            </p>
          </div>
          <div class="top-actions">
            <label class="fx-toggle">
              <input type="checkbox" :checked="fxOn" @change="setFxEnabled($event.target.checked)" />
              汇率换算
            </label>
            <label
              v-if="fxOn"
              class="fx-toggle"
              title="开启后各页价格以人民币为主显示，原币种附在旁边"
            >
              <input type="checkbox" :checked="fxUnifyOn" @change="setFxUnify($event.target.checked)" />
              统一为人民币
            </label>
            <TaskCenter :accounts="accounts" />
            <button type="button" class="theme-toggle" :title="theme === 'dark' ? '切换浅色' : '切换深色'" :aria-label="theme === 'dark' ? '切换浅色主题' : '切换深色主题'" @click="toggleTheme">
              <Icon :name="theme === 'dark' ? 'sun' : 'moon'" :size="18" />
            </button>
          </div>
        </header>

        <p v-if="fxOn" class="fx-disclaimer">仅供参考，实际以 Steam 结算为准。汇率为实时参考价，不上传账号数据。</p>
        <p v-if="fxOn && fxInfo.warning" class="fx-disclaimer warn">{{ fxInfo.warning }}</p>

        <AccountBar
          v-if="showQueryBar"
          :accounts="accounts"
          :active-id="activeAccountId"
          :busy="pageBusy"
          :show-query="page !== 'achievements'"
          :need-account-badge="page === 'achievements'"
          @change="handleAccountChange"
          @query="() => handleQuery(false)"
          @manage="goManage"
          @toast="showToast"
        />

        <div
          v-if="cacheHint"
          class="cache-notice"
          :class="{ expired: cacheHint.expired }"
        >
          <span v-if="cacheHint.expired">
            本地缓存已过期（距今 {{ cacheHint.ageText }}），已展示旧数据并尝试后台刷新。
          </span>
          <span v-else>
            当前为本地缓存数据，距今 {{ cacheHint.ageText }}，点击刷新获取最新
          </span>
          <button type="button" class="link" @click="refreshCurrentPage">刷新</button>
        </div>

        <section class="content" :class="{ fill: page === 'owned' }">
          <AccountsView
            v-if="page === 'accounts'"
            @changed="onAccountsChanged"
            @toast="showToast"
            @navigate-compare="navigateToCompare"
            @monitor-changed="restartMonitor"
            @caches-cleared="onCachesCleared"
          />
          <AppearanceView
            v-else-if="page === 'appearance'"
            :theme="theme"
            @theme-change="value => { theme = value; applyTheme() }"
            @toast="showToast"
          />
          <LogsView
            v-else-if="page === 'logs'"
            @toast="showToast"
          />
          <DashboardView
            v-else-if="page === 'dashboard'"
            :accounts="accounts"
            :result="results.dashboard"
            :loading="loading.dashboard"
            :error="errors.dashboard"
            @open-profile="openDashboardProfile"
            @navigate="openDashboardNav"
            @refresh="() => handleQuery(false)"
            @cancel="() => invalidateQuery('dashboard')"
          />
          <ProfileView
            v-else-if="page === 'profile'"
            :result="results.profile"
            :owned-result="results.owned"
            :wishlist-result="results.wishlist"
            :steam-id="currentSteamId()"
            :accounts="accounts"
            :region="accounts.find(a => a.id === activeAccountId)?.region || 'CN'"
            :loading="loading.profile"
            :error="errors.profile"
            @toast="showToast"
            @navigate="openProfileNav"
          />
          <OwnedGamesView
            v-else-if="page === 'owned'"
            :result="results.owned"
            :loading="loading.owned"
            :error="errors.owned"
            :steam-id="currentSteamId()"
            :account-id="activeAccountId"
            :region="accounts.find(a => a.id === activeAccountId)?.region || 'CN'"
            :focus="ownedFocus"
            :accounts="accounts"
            @toast="showToast"
          />
          <CompareHub
            v-else-if="page === 'compare'"
            :accounts="accounts"
            :prefill-ids="comparePrefill"
            :initial-kind="compareKind"
            @update:kind="compareKind = $event"
            @toast="showToast"
            @navigate="page = $event"
          />
          <AccountInspectView
            v-else-if="page === 'inspect'"
            :accounts="accounts"
            :prefill-ids="comparePrefill"
            @toast="showToast"
          />
          <RecentGamesView
            v-else-if="page === 'recent'"
            :result="results.recent"
            :loading="loading.recent"
            :error="errors.recent"
          />
          <WishlistView
            v-else-if="page === 'wishlist'"
            :result="results.wishlist"
            :loading="loading.wishlist"
            :error="errors.wishlist"
            :accounts="accounts"
            :account-id="activeAccountId"
            :region="accounts.find(a => a.id === activeAccountId)?.region || 'CN'"
            @toast="showToast"
          />
          <BadgesView
            v-else-if="page === 'badges'"
            :result="results.badges"
            :loading="loading.badges"
            :error="errors.badges"
            :steam-id="currentSteamId()"
            @toast="showToast"
          />
          <AchievementsView
            v-else-if="page === 'achievements'"
            :result="results.achievements"
            :loading="loading.achievements"
            :error="errors.achievements"
            :initial-app-id="lastAppIdMap.achievements || ''"
            :steam-id="currentSteamId()"
            :owned-result="results.owned"
            @query-app="handleAchievementsQuery"
            @toast="showToast"
          />
          <GameStatsView
            v-else-if="page === 'gamestats'"
            :owned-result="results.owned"
            :owned-loading="loading.owned"
            :owned-error="errors.owned"
            :accounts="accounts"
            :active-id="activeAccountId"
            :steam-id="currentSteamId()"
            :region="accounts.find(a => a.id === activeAccountId)?.region || 'CN'"
            :single-result="results.gamestats"
            :single-loading="loading.gamestats"
            :single-error="errors.gamestats"
            :initial-app-id="lastAppIdMap.gamestats || ''"
            @change-account="handleAccountChange"
            @refresh-owned="() => runQuery('owned', () => GetOwnedGames())"
            @query-single="handleGameStatsQuery"
            @open-owned="openOwnedFromStats"
            @toast="showToast"
          />
          <FriendsView
            v-else-if="page === 'friends'"
            :result="results.friends"
            :loading="loading.friends"
            :error="errors.friends"
            @toast="showToast"
          />
          <BansView
            v-else-if="page === 'bans'"
            :result="results.bans"
            :loading="loading.bans"
            :error="errors.bans"
            :steam-name="accounts.find(a => a.id === activeAccountId)?.steamName || ''"
          />
          <NewsView
            v-else-if="page === 'news'"
            :result="results.news"
            :loading="loading.news"
            :error="errors.news"
            @refresh="handleSteamNewsQuery(false)"
            @toast="showToast"
          />
          <PlayersOnlineView
            v-else-if="page === 'players'"
            :result="results.players"
            :loading="loading.players"
            :error="errors.players"
            @refresh="handleChartsQuery(false)"
            @toast="showToast"
          />
          <HumbleBundlesView
            v-else-if="page === 'humble'"
            :result="results.humble"
            :loading="loading.humble"
            :error="errors.humble"
            @refresh="handleHumbleQuery(false)"
            @toast="showToast"
          />
          <SteampyCdkView
            v-else-if="page === 'steampy'"
            ref="steampyView"
            @toast="showToast"
          />
          <SmisExchangeView
            v-else-if="page === 'smis'"
            ref="smisView"
            @toast="showToast"
          />
          <HikariFieldView
            v-else-if="page === 'hikari'"
            @toast="showToast"
            @leave="leaveLabPage"
          />
          <SteamGalView
            v-else-if="page === 'steamgal'"
            @toast="showToast"
            @leave="leaveLabPage"
          />
          <DlsiteView
            v-else-if="page === 'dlsite'"
            @toast="showToast"
            @leave="leaveLabPage"
          />
          <BannedGamesView
            v-else-if="page === 'bannedgames'"
            @toast="showToast"
            @leave="leaveLabPage"
          />
          <MiniToolsHost
            v-else-if="isMiniToolPage(page)"
            :tool="page"
            :accounts="accounts"
            :active-id="activeAccountId"
            @navigate="page = $event"
          />
          <StoreBrowseView
            v-else-if="page === 'storebrowse' || page === 'adultonly'"
            :key="page"
            :mode="page === 'adultonly' ? 'adultonly' : 'store'"
            :accounts="accounts"
            :active-id="activeAccountId"
            :region="accounts.find(a => a.id === activeAccountId)?.region || 'CN'"
            @toast="showToast"
            @leave="leaveLabPage"
          />
        </section>
      </main>

      <footer class="statusbar">
        <span>{{ statusText }}</span>
        <span v-if="batchProgress?.steamId" class="status-detail">{{ batchProgress.steamId }}</span>
      </footer>
    </div>

    <div v-if="toasts.length" class="toast-stack">
      <div v-for="t in toasts" :key="t.id" class="toast">{{ t.msg }}</div>
    </div>

    <EggMenu :accounts="accounts" />

    <ConfirmDialog
      :open="confirmState.open"
      :title="confirmState.title"
      :message="confirmState.message"
      :danger="confirmState.danger"
      @confirm="settleConfirm(true)"
      @cancel="settleConfirm(false)"
    />
  </div>
</template>

<style scoped>
.shell {
  display: grid;
  grid-template-columns: var(--sidebar-w) 1fr;
  height: 100%;
  min-height: 0;
  overflow: hidden;
}

/* 自设壁纸层：固定铺满窗口，位于内容之下 */
.app-bg {
  position: fixed;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  background-image: var(--wp-image, none);
  background-size: var(--wp-size, cover);
  background-position: var(--wp-position, center);
  background-repeat: var(--wp-repeat, no-repeat);
  /* 模糊会把边缘虚化漏出底色，按模糊半径略放大补偿；不模糊时不放大，避免无谓裁切 */
  transform: scale(var(--wp-scale, 1));
  filter: blur(var(--wp-blur, 0px));
}
.app-bg::after {
  content: '';
  position: absolute;
  inset: 0;
  background: color-mix(in srgb, var(--bg-solid) calc(var(--wp-mask, 0.82) * 100%), transparent);
}
html:not(.has-wallpaper) .app-bg { display: none; }
.sidebar, .main-col { position: relative; z-index: 1; }
html.has-wallpaper .topbar { position: relative; z-index: 1; }

.main-col {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  height: 100%;
  overflow: hidden;
}

.sidebar {
  display: flex;
  flex-direction: column;
  min-height: 0;
  background: var(--surface-2);
  color: var(--text);
  padding: 20px 14px;
  border-right: 1px solid var(--border);
  overflow-x: hidden;
  overflow-y: auto;
}

.brand {
  display: flex;
  gap: 12px;
  align-items: center;
  padding: 4px 8px 16px;
  flex-shrink: 0;
}

.brand-mark {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  overflow: hidden;
  flex-shrink: 0;
  background: var(--sidebar-mark-bg);
}

.brand-icon {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.brand-name { font-size: 16px; font-weight: 700; }
.brand-sub { font-size: 12px; opacity: 0.65; margin-top: 2px; }

.nav {
  display: flex;
  flex-direction: column;
  gap: 4px;
  flex: 1;
}

.nav-group { margin-top: 4px; }

.nav-group-head {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  margin-top: 6px;
  padding: 8px 10px 6px;
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--muted);
  text-align: left;
  border-top: 1px solid var(--border);
}

.nav-group-head:hover { color: var(--text); }

.group-chevron {
  display: inline-block;
  transition: transform 0.15s;
  font-size: 14px;
}

.group-chevron.open { transform: rotate(90deg); }

.nav-group-items {
  display: flex;
  flex-direction: column;
  gap: 1px;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 8px;
  text-align: left;
  padding: 8px 10px;
  border-radius: 8px;
  color: var(--muted);
  font-size: 13px;
  transition: background 0.15s, color 0.15s;
  position: relative;
}

.nav-item.nested { padding-left: 22px; font-size: 12.5px; }

.nav-item.pinned {
  margin-bottom: 6px;
  font-weight: 600;
  color: var(--text);
}

.nav-item:hover {
  background: color-mix(in srgb, var(--text) 8%, transparent);
  color: var(--text);
}

.nav-item.active {
  background: color-mix(in srgb, var(--accent) 16%, transparent);
  color: var(--accent);
  font-weight: 600;
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--accent) 30%, transparent);
}

.nav-item.active::before {
  content: '';
  position: absolute;
  left: -14px;
  top: 6px;
  bottom: 6px;
  width: 3px;
  border-radius: 0 3px 3px 0;
  background: var(--accent);
  box-shadow: 0 0 8px color-mix(in srgb, var(--accent) 55%, transparent);
}

.nav-icon {
  width: 20px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: inherit;
  opacity: 0.9;
}
.nav-item.active .nav-icon { opacity: 1; color: var(--accent); }
.nav-item:hover .nav-icon { color: var(--accent); }

.sidebar-credit {
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding: 10px 8px 2px;
  font-size: 10px;
  line-height: 1.45;
  color: var(--muted);
  flex-shrink: 0;
}
.credit-name { cursor: inherit; }

.main {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  min-width: 0;
  overflow: hidden;
  background:
    radial-gradient(1200px 400px at 10% -10%, rgba(102,192,244,0.08), transparent 55%),
    var(--bg);
}

.topbar {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  padding: 18px 28px 6px;
  flex-shrink: 0;
}

.topbar h1 {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 22px;
  font-weight: 700;
}
.topbar h1 .page-ico {
  color: var(--accent);
  flex: 0 0 auto;
}

.top-sub {
  margin-top: 4px;
  color: var(--muted);
  font-size: 13px;
}

.top-actions { display: flex; align-items: center; gap: 12px; }
.fx-toggle {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--muted);
  font-weight: 600;
}
.fx-disclaimer {
  margin: 0 28px 8px;
  font-size: 11px;
  color: var(--muted);
  line-height: 1.4;
  flex-shrink: 0;
}
.fx-disclaimer.warn { color: var(--warn); }

.theme-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 7px 10px;
  border-radius: 8px;
  background: var(--surface);
  border: 1px solid var(--border);
  color: var(--muted);
  line-height: 1;
  transition: background 0.15s, color 0.15s;
}
.theme-toggle:hover { color: var(--text); }

.theme-toggle:hover { background: var(--surface-2); }

.cache-notice {
  margin: 0 28px 10px;
  padding: 8px 14px;
  border-radius: 8px;
  background: var(--warn-soft);
  border: 1px solid var(--warn);
  color: var(--warn);
  font-size: 12px;
  display: flex;
  gap: 12px;
  align-items: center;
  flex-wrap: wrap;
  flex-shrink: 0;
}

.cache-notice.expired {
  background: var(--danger-soft);
  border-color: var(--danger-border);
  color: var(--danger);
}

.cache-notice .link {
  margin-left: auto;
  color: var(--accent);
  background: none;
  border: none;
  font-size: 12px;
  font-weight: 600;
}

.content {
  flex: 1;
  min-height: 0;
  min-width: 0;
  padding: 0 28px 16px;
  overflow-x: hidden;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
}

.content > * {
  flex: 1 0 auto;
  min-width: 0;
  width: 100%;
  max-width: 100%;
  box-sizing: border-box;
}

.content.fill {
  overflow: hidden;
}
.content.fill > * {
  flex: 1 1 0%;
  min-height: 0;
  overflow: hidden;
}

.statusbar {
  height: var(--statusbar-h);
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 0 16px;
  font-size: 11px;
  color: var(--muted);
  background: var(--surface);
  border-top: 1px solid var(--border);
  flex-shrink: 0;
}

.status-detail {
  margin-left: auto;
  font-family: var(--mono);
  font-size: 10px;
  opacity: 0.75;
}

.toast-stack {
  position: fixed;
  right: 24px;
  bottom: calc(var(--statusbar-h) + 16px);
  display: flex;
  flex-direction: column;
  gap: 8px;
  z-index: 70;
  align-items: flex-end;
}

.toast {
  background: #1a2332;
  color: #fff;
  padding: 12px 16px;
  border-radius: 10px;
  font-size: 13px;
  box-shadow: var(--shadow);
  max-width: 360px;
}
</style>
