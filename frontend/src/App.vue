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
import JournalLeaves from './components/JournalLeaves.vue'
import SettingsLeaves from './components/SettingsLeaves.vue'
import AccountsView from './components/AccountsView.vue'
import { SETTINGS_TABS } from './utils/journal.js'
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
import JournalFrame from './components/JournalFrame.vue'
import EggMenu from './components/EggMenu.vue'
import Icon from './components/Icon.vue'
import { loadWallpaper } from './composables/useWallpaper.js'
import { loadFxRates, fxEnabled, fxMeta } from './composables/useFx.js'
import { egg, onCreditClick as tapAuthorCredit, bumpPage, bumpQuery, startEggClock, stopEggClock, hydrateEggSettings, LAB_NAV_ITEMS, labNavGroup } from './utils/egg.js'
import { bindTaskToast, setTaskAccount, suspendOtherAccountTasks } from './utils/taskCenter.js'
import { ensureTaskSystem } from './utils/enrichTasks.js'
import { rememberGameNames } from './utils/gameNameIndex.js'
import { COMPARE_PAGE_KIND } from './compareConfigs.js'
import { MINI_TOOLS, isMiniToolPage, miniNavItems } from './utils/minitools.js'

const fxOn = fxEnabled
const version = __APP_VERSION__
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

const noAccountPages = ['appearance', 'accounts', 'logs', 'about', 'news', 'players', 'humble', 'steampy', 'smis', 'storebrowse', 'adultonly', 'hikari', 'steamgal', 'dlsite', 'bannedgames', ...MINI_TOOLS.map(t => t.id)]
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

const page = ref('book')
const journalTools = computed(() => visibleNavGroups.value
  .filter(g => ['tools', 'utilities', 'adult'].includes(g.id)).flatMap(g => g.items))
const libraryHint = computed(() => {
  if (!fromCacheMap.value.owned) return ''
  const hit = readQueryCache('owned', currentSteamId())
  if (!hit) return ''
  const meta = inspectCache(hit, cacheTtlMs('owned'))
  return `${meta.expired ? '缓存已过期' : '本地缓存'} · ${meta.ageText}`
})
const ownedFocus = ref(null)
const accounts = ref([])
const activeAccountId = ref('')
const toasts = ref([])
const theme = ref(localStorage.getItem('steamtools-theme') || 'light')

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
const settingsSection = computed(() => SETTINGS_TABS.find(t => page.value === `prefs-${t.id}`)?.id)
const needsAccount = computed(() => !settingsSection.value && !noAccountPages.includes(page.value))
const playerPages = [...navGroups[0].items, navGroups[1].items.find(i => i.id === 'recent')]
const playerLeaf = computed(() => playerPages.some(item => item.id === page.value))
const toolPages = computed(() => journalTools.value.filter(i => !['achievements', 'minitools'].includes(i.id)))
const toolLeaf = computed(() => toolPages.value.some(i => i.id === page.value) || LAB_NAV_ITEMS.some(i => i.id === page.value))
const accountLabel = computed(() => {
  const account = accounts.value.find(a => a.id === activeAccountId.value)
  return account?.steamName || account?.label || account?.steamId || ''
})
function openSettings(id) {
  page.value = SETTINGS_TABS.some(t => t.id === id) ? `prefs-${id}` : id
}
const statusText = computed(() => {
  if (batchProgress.value?.total) {
    return `${batchProgress.value.message || '处理中'} (${batchProgress.value.current}/${batchProgress.value.total})`
  }
  if (cacheHint.value) return `${cacheHint.value.expired ? '缓存已过期' : '本地缓存'} · ${cacheHint.value.ageText}`
  return fxOn.value ? fxInfo.value.warning || '汇率仅供参考，以 Steam 结算为准。' : ''
})

function queryLibrary() {
  return runQuery('owned', () => GetOwnedGames())
}
function applyTheme() {
  document.documentElement.setAttribute('data-theme', theme.value === 'dark' ? 'dark' : 'light')
  localStorage.setItem('steamtools-theme', theme.value)
}


// 切换或编辑账号时使旧请求失效，避免晚到结果写回新账号缓存。
watch(() => `${activeAccountId.value}:${currentSteamId()}`, () => {
  setTaskAccount(activeAccountId.value)
  for (const id of [...cacheablePages, ...appCachePages]) {
    invalidateQuery(id)
    clearPageState(id)
  }
  lastAppIdMap.value = {}
  ownedFocus.value = null
  const sid = currentSteamId()
  if (!sid) return
  for (const id of ['owned', 'profile']) {
    const hit = readQueryCache(id, sid)
    if (hit) {
      setResult(id, hit.data)
      fromCacheMap.value[id] = true
    }
  }
}, { immediate: true, flush: 'sync' })

watch(() => `${LAB_NAV_ITEMS.map(i => !!egg.labNav[i.id]).join(',')}|${egg.adultUnlock}`, () => {
  const lab = LAB_NAV_ITEMS.find(i => i.id === page.value)
  if (lab && (!egg.labNav[lab.id] || (lab.secret && !egg.adultUnlock))) leaveLabPage()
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
  if (prev && prev !== p) {
    if (!inflightQueries.has(prev)) setLoading(prev, false)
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

function leaveLabPage() {
  page.value = 'tools'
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
  if (['book', 'list', 'stats', 'shelf'].includes(id)) return queryLibrary()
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
  if (id === 'accounts' || settingsSection.value) {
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
  offBatchProgress = EventsOn('batch-progress', onBatchProgress)
  window.addEventListener('keydown', onKeydown, true)
  try {
    await loadAccounts()
    if (accounts.value.length) {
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
    <JournalFrame v-model="page" :accounts="accounts" :active-id="activeAccountId" :tools="journalTools"
      :dark="theme === 'dark'" :results="results" :busy="!!loading.owned" :error="errors.owned" :hint="libraryHint"
      @query="queryLibrary" @batch="openOwnedFromStats" @credit="handleCreditClick"
      @compare="kind => { compareKind = kind; page = 'compare' }">
      <template #notice>
        <span v-if="statusText" role="status">{{ statusText }}</span>
        <button v-if="cacheHint && !pageBusy" @click="refreshCurrentPage">刷新</button>
      </template>
      <section class="content">
        <JournalLeaves :page="page" :title="pageTitle" :icon="pageIcon" :player="playerLeaf"
          :entries="playerLeaf ? playerPages : toolLeaf ? toolPages : null"
          :accounts="accounts" :active-id="activeAccountId" @change="handleAccountChange"
          @navigate="page = $event" @toast="showToast">
          <template #query>
            <button v-if="playerLeaf && page !== 'dashboard'" class="btn ghost" :disabled="pageBusy" @click="handleQuery(false)">
              <Icon name="refresh" :size="15" />{{ pageBusy ? '查询中' : '查询' }}
            </button>
          </template>
          <AccountsView
            v-if="page === 'accounts' || settingsSection"
            :section="settingsSection" @section-change="openSettings"
            @changed="onAccountsChanged"
            @toast="showToast"
            @navigate-compare="navigateToCompare"
            @monitor-changed="restartMonitor"
            @caches-cleared="onCachesCleared"
          />
          <AppearanceView
            v-else-if="page === 'appearance'"
            :theme="theme" :account-label="accountLabel" @section-change="openSettings"
            @theme-change="value => { theme = value; applyTheme() }"
            @toast="showToast"
          />
          <SettingsLeaves v-else-if="page === 'logs' || page === 'about'" :section="page" :tabs="SETTINGS_TABS" @section-change="openSettings">
            <LogsView v-if="page === 'logs'" @toast="showToast" />
            <template v-else>
              <div class="about-line">当前版本 <b>{{ version }}</b></div>
              <div class="about-line">开发与维护 <b>Galact</b></div>
              <div class="about-line">原项目作者 <b>SingSing</b></div>
              <div class="about-line">项目仓库 <b>galact-byte/SteamTools</b></div>
            </template>
          </SettingsLeaves>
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
          >
            <template #query><button class="btn ghost" :disabled="pageBusy" @click="queryLibrary">{{ pageBusy ? '查询中' : '查询' }}</button></template>
          </OwnedGamesView>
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
            @navigate="page = $event"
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
          >
            <template #query><button class="btn ghost" :disabled="pageBusy" @click="handleQuery(false)">{{ pageBusy ? '查询中' : '查询' }}</button></template>
          </WishlistView>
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
            @navigate="page = $event"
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
            @navigate="page = $event"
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
        </JournalLeaves>
      </section>

    </JournalFrame>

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
  position: relative;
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
