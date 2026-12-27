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
import { loadWallpaper } from './composables/useWallpaper.js'
import { loadFxRates, fxEnabled, fxMeta } from './composables/useFx.js'
import { egg, onCreditClick as tapAuthorCredit, bumpPage, bumpQuery, startEggClock, stopEggClock, hydrateEggSettings } from './utils/egg.js'
import { bindTaskToast, setTaskAccount, suspendOtherAccountTasks } from './utils/taskCenter.js'
import { ensureTaskSystem } from './utils/enrichTasks.js'
import { rememberGameNames } from './utils/gameNameIndex.js'
import { COMPARE_PAGE_KIND } from './compareConfigs.js'
import DesktopShell from './components/DesktopShell.vue'
import DesktopLibraryView from './components/DesktopLibraryView.vue'
import DesktopDealsSpace from './components/DesktopDealsSpace.vue'
import DesktopCompareSpace from './components/DesktopCompareSpace.vue'
import DesktopProfileSpace from './components/DesktopProfileSpace.vue'
import DesktopToolsSpace from './components/DesktopToolsSpace.vue'
import DesktopSettingsSpace from './components/DesktopSettingsSpace.vue'
import DesktopGameDrawer from './components/DesktopGameDrawer.vue'
import DesktopAccountDrawer from './components/DesktopAccountDrawer.vue'
import EggLabPanel from './components/EggLabPanel.vue'
import EggMenu from './components/EggMenu.vue'
import ConfirmDialog from './components/ConfirmDialog.vue'
import './desktop.css'

const fxOn = fxEnabled
const fxInfo = fxMeta

const cacheablePages = ['dashboard', 'profile', 'owned', 'recent', 'wishlist', 'badges', 'friends', 'bans']
const appCachePages = ['achievements']
const QUERY_API = {
  dashboard: 'GetAccountsOverview',
  profile: 'GetPlayerSummary',
  owned: 'GetOwnedGames',
  recent: 'GetRecentlyPlayedGames',
  wishlist: 'GetWishlist',
  badges: 'GetBadges',
  friends: 'GetFriendList',
  bans: 'GetPlayerBans',
  achievements: 'GetPlayerAchievements',
  gamestats: 'GetUserStatsForGame',
}

// 顶层 6 空间状态：library | deals | compare | stats | tools | lab | settings
const space = ref('library')
const dealsTab = ref('wishlist')
const compareTab = ref('compare')
const compareKind = ref('library')
const profileTab = ref('gamestats')
const toolsTab = ref('players')
const settingsSection = ref('appearance')

const shellRef = ref(null)
const familyMode = ref(false)
const globalSearch = ref('')
const ambientUrl = ref('')
const drawerGame = ref(null)
const accountDrawerOpen = ref(false)

const ownedFocus = ref(null)
const accounts = ref([])
const activeAccountId = ref('')
const toasts = ref([])
const theme = ref(localStorage.getItem('steamtools-theme') || 'light')

const batchProgress = ref(null)
const comparePrefill = ref('')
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
let offBatchProgress = null

const { state: confirmState, confirm: appConfirm, settle: settleConfirm } = createConfirmState()
provideAppServices({ confirm: appConfirm, escapeTick, queryTick })

const activeAccount = computed(() => accounts.value.find(a => a.id === activeAccountId.value) || null)
const accountLabel = computed(() => activeAccount.value?.steamName || activeAccount.value?.label || activeAccount.value?.steamId || '')
const currentRegion = computed(() => activeAccount.value?.region || 'CN')
const activeAvatarUrl = computed(() => {
  const sid = currentSteamId()
  const p = results.value.profile
  if (sid && p?.steamId === sid && (p.avatarFull || p.avatar)) return p.avatarFull || p.avatar
  return ''
})
const dealsDiscountCount = computed(() => {
  const items = results.value.wishlist?.items || []
  return items.filter(it => Number(it.discountPercent) > 0).length
})
const currentBusy = computed(() => {
  if (space.value === 'library') return !!loading.value.owned
  if (space.value === 'deals') return !!(dealsTab.value === 'wishlist' ? loading.value.wishlist : (dealsTab.value === 'humble' ? loading.value.humble : false))
  if (space.value === 'stats') return !!loading.value[profileTab.value]
  if (space.value === 'tools') return !!(toolsTab.value === 'players' ? loading.value.players : (toolsTab.value === 'news' ? loading.value.news : false))
  return false
})
const statusText = computed(() => {
  if (batchProgress.value?.total) {
    return `${batchProgress.value.message || '处理中'} (${batchProgress.value.current}/${batchProgress.value.total})`
  }
  if (cacheHint.value) return `${cacheHint.value.expired ? '缓存已过期' : '本地缓存'} · ${cacheHint.value.ageText}`
  return fxOn.value ? fxInfo.value.warning || '' : ''
})

function currentSteamId() {
  return activeAccount.value?.steamId || ''
}

function cacheSteamId(pageId) {
  if (pageId === 'dashboard') {
    const ids = accounts.value.map(a => a.steamId).filter(Boolean).sort()
    return ids.length ? ids.join(',') : ''
  }
  return currentSteamId()
}

function hasActiveKey() {
  return !!activeAccount.value?.hasWebKey
}

function applyTheme() {
  document.documentElement.setAttribute('data-theme', theme.value === 'dark' ? 'dark' : 'light')
  localStorage.setItem('steamtools-theme', theme.value)
}

function toggleTheme() {
  theme.value = theme.value === 'dark' ? 'light' : 'dark'
  applyTheme()
}

function setLoading(id, v) { loading.value = { ...loading.value, [id]: v } }
function setError(id, v) { errors.value = { ...errors.value, [id]: v ? mapSteamError(v) : '' } }
function setResult(id, v) {
  results.value = { ...results.value, [id]: v }
  if (!v) return
  if (id === 'owned' || id === 'recent') rememberGameNames(v.games)
  if (id === 'wishlist') rememberGameNames(v.items)
}

function queryStillActive(id, seq) { return (queryEpoch[id] || 0) === seq }
function invalidateQuery(id) {
  queryEpoch[id] = (queryEpoch[id] || 0) + 1
  inflightQueries.delete(id)
  setLoading(id, false)
}

function clearPageState(pageId) {
  setResult(pageId, null)
  setError(pageId, '')
  fromCacheMap.value = { ...fromCacheMap.value, [pageId]: false }
  cacheHint.value = null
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
  }
}

function hydrateLastAppId(pageId) {
  const sid = currentSteamId() || 'none'
  const v = readLastAppId(pageId, sid)
  if (v) lastAppIdMap.value = { ...lastAppIdMap.value, [pageId]: v }
}

function hydrateFromCache(pageId) {
  hydrateLastAppId(pageId)
  if (appCachePages.includes(pageId)) {
    const sid = currentSteamId()
    const extra = lastAppIdMap.value[pageId] || readLastAppId(pageId, sid)
    if (extra) lastAppIdMap.value = { ...lastAppIdMap.value, [pageId]: extra }
    if (!sid || !extra) { clearPageState(pageId); return }
    const hit = readQueryCache(pageId, sid, String(extra))
    if (hit) applyCacheHit(pageId, hit)
    else clearPageState(pageId)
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

function scheduleAutoRefresh(pageId) {
  if (pageId === 'dashboard') {
    if (!accounts.value.length) return
  } else if (!hasActiveKey()) {
    return
  }
  const extra = lastAppIdMap.value[pageId] || ''
  const key = `${pageId}:${cacheSteamId(pageId)}:${extra}`
  if (autoRefreshOnce.has(key) || inflightQueries.has(pageId) || loading.value[pageId]) return
  autoRefreshOnce.add(key)
  Promise.resolve().then(() => queryDataPage(pageId, true))
}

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

function patchAccountSteamName(steamId, name) {
  const n = String(name || '').trim()
  if (!steamId || !n) return
  const next = accounts.value.map(a => (a.steamId === steamId && a.steamName !== n ? { ...a, steamName: n } : a))
  if (next.some((a, i) => a !== accounts.value[i])) accounts.value = next
}

function applySteamNameFromQuery(id, data) {
  if (id === 'profile') {
    patchAccountSteamName(data?.profile?.steamId || currentSteamId(), data?.profile?.personaName)
  } else if (id === 'dashboard') {
    for (const row of data?.accounts || []) {
      const acc = accounts.value.find(a => a.id === row.accountId)
      if (acc) patchAccountSteamName(acc.steamId, row.personaName)
    }
  } else if (id === 'bans') {
    patchAccountSteamName(data?.ban?.steamId || currentSteamId(), data?.ban?.personaName)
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

function applyQuerySuccess(id, data, cacheExtra) {
  setResult(id, data)
  fromCacheMap.value = { ...fromCacheMap.value, [id]: false }
  cacheHint.value = null
  writeCaches(id, data, cacheExtra)
  applySteamNameFromQuery(id, data)
  if (data?.warning && id !== 'bans') showToast(data.warning)
  if (id === 'dashboard' && data?.messages?.length) showToast(data.messages[0])
  if (id === 'wishlist') {
    logApp('info', 'wishlist', '愿望单解析', `共${data?.items?.length || 0}条愿望单项目`)
    logNameFailures('wishlist', data?.items || [])
  }
}

async function runQuery(id, fn, cacheExtra, background) {
  if (inflightQueries.has(id)) return
  if (!accounts.value.length && id !== 'dashboard') {
    showToast('请先添加 Steam 账号')
    openSettings('accounts')
    return
  }
  inflightQueries.add(id)
  const seq = queryEpoch[id] || 0
  setError(id, '')
  setLoading(id, true)
  try {
    const data = await fn()
    if (!queryStillActive(id, seq)) return
    applyQuerySuccess(id, data, cacheExtra)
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

async function queryDataPage(id, background = false) {
  if (id === 'gamestats') return runQuery('owned', () => GetOwnedGames(), null, background)
  if (id === 'achievements') {
    const n = parseInt(lastAppIdMap.value.achievements, 10)
    if (n > 0) return handleAchievementsQuery(n, background)
    return
  }
  return runQuery(id, async () => {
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

function queryLibrary() {
  return runQuery('owned', () => GetOwnedGames())
}

async function handleAchievementsQuery(appId, background = false) {
  await runQuery('achievements', () => GetPlayerAchievements(appId), appId, background)
}

async function handleGameStatsQuery(appId, background = false) {
  await runQuery('gamestats', () => GetUserStatsForGame(appId), appId, background)
}

/* ---------- 公开数据缓存（Steam 榜单 / 新闻 / Humble） ---------- */
const CHARTS_TTL_MS = 15 * 60 * 1000
const NEWS_TTL_MS = 30 * 60 * 1000
const hasChartsData = d => (d?.boards || []).some(b => (b.items || []).length > 0)
const hasNewsData = d => (d?.items || []).length > 0
const hasHumbleData = d => (d?.items || []).length > 0
const publicExpired = (d, ttl) => d?.cacheExpired || cacheExpiredByAt(d?.cachedAt, ttl)

async function enterChartsPage() {
  if (hasChartsData(results.value.players)) {
    if (publicExpired(results.value.players, CHARTS_TTL_MS)) await handleChartsQuery(true)
    return
  }
  try {
    const peeked = await PeekSteamCharts()
    if (hasChartsData(peeked)) {
      setResult('players', peeked)
      if (peeked.cacheExpired) await handleChartsQuery(true)
      return
    }
  } catch { /* fallback to network */ }
  await handleChartsQuery(false)
}

async function enterNewsPage() {
  if (hasNewsData(results.value.news)) {
    if (publicExpired(results.value.news, NEWS_TTL_MS)) await handleSteamNewsQuery(true)
    return
  }
  try {
    const peeked = await PeekSteamNews()
    if (hasNewsData(peeked)) {
      setResult('news', peeked)
      if (peeked.cacheExpired) await handleSteamNewsQuery(true)
      return
    }
  } catch { /* fallback to network */ }
  await handleSteamNewsQuery(false)
}

async function enterHumblePage() {
  if (hasHumbleData(results.value.humble)) {
    if (publicExpired(results.value.humble, NEWS_TTL_MS)) await handleHumbleQuery(true)
    return
  }
  try {
    const peeked = await PeekHumbleBundles()
    if (hasHumbleData(peeked)) {
      setResult('humble', peeked)
      if (peeked.cacheExpired) await handleHumbleQuery(true)
      return
    }
  } catch { /* fallback to network */ }
  await handleHumbleQuery(false)
}

async function runPublicQuery(id, fn, silent, errText) {
  if (silent && typeof silent === 'object') silent = false
  if (inflightQueries.has(id)) return
  inflightQueries.add(id)
  const seq = queryEpoch[id] || 0
  if (!silent) { setError(id, ''); setLoading(id, true) }
  try {
    const data = await fn()
    if (!queryStillActive(id, seq)) return
    setResult(id, data)
    setError(id, '')
    bumpQuery()
    if (!silent && data?.warning) showToast(data.warning)
  } catch (e) {
    if (!queryStillActive(id, seq)) return
    const msg = e?.message || errText
    if (!silent) { setError(id, msg); showToast(msg) }
  } finally {
    if (queryStillActive(id, seq)) {
      inflightQueries.delete(id)
      setLoading(id, false)
    }
  }
}

const handleChartsQuery = silent => runPublicQuery('players', () => GetSteamCharts(), silent, '榜单获取失败，请检查代理或稍后重试')
const handleSteamNewsQuery = silent => runPublicQuery('news', () => GetSteamNews(), silent, '新闻获取失败，请检查代理或稍后重试')
const handleHumbleQuery = silent => runPublicQuery('humble', () => GetHumbleBundles(), silent, 'Humble 捆绑获取失败，请检查代理或稍后重试')

/* ---------- 账号切换与空间导航 ---------- */
async function loadAccounts() {
  const st = await ListAccounts()
  const list = st.accounts || []
  accounts.value = list.map(a => {
    if (a?.steamName) return a
    const name = resolveSteamName(a, list)
    return name ? { ...a, steamName: name } : a
  })
  activeAccountId.value = st.activeAccountId || accounts.value[0]?.id || ''
}

async function handleAccountChange(id) {
  familyMode.value = false
  if (!id || id === activeAccountId.value) return
  try {
    await suspendOtherAccountTasks(id)
    await SetActiveAccount(id)
    activeAccountId.value = id
    await loadAccounts()
    hydrateActiveSpace()
  } catch (e) {
    showToast(e?.message || String(e))
  }
}

function hydrateActiveSpace() {
  const sid = currentSteamId()
  if (!sid) return
  hydrateFromCache('owned')
  hydrateFromCache('profile')
  hydrateFromCache('wishlist')
  if (space.value === 'stats') hydrateFromCache(profileTab.value)
}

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
  for (const id of ['owned', 'profile', 'wishlist']) {
    const hit = readQueryCache(id, sid)
    if (hit) {
      setResult(id, hit.data)
      fromCacheMap.value[id] = true
    }
  }
}, { immediate: true, flush: 'sync' })

watch([space, dealsTab, profileTab, toolsTab], ([sp, dt, pt, tt]) => {
  drawerGame.value = null
  if (sp !== 'lab') bumpPage(sp)
  if (sp === 'deals' && dt === 'wishlist') hydrateFromCache('wishlist')
  if (sp === 'deals' && dt === 'humble') enterHumblePage()
  if (sp === 'stats') hydrateFromCache(pt)
  if (sp === 'tools' && tt === 'players') enterChartsPage()
  if (sp === 'tools' && tt === 'news') enterNewsPage()
})

function openSettings(sec = 'appearance') {
  settingsSection.value = sec
  space.value = 'settings'
}

function navigateLegacy(target) {
  if (!target) return
  if (target === 'accounts' || target === 'appearance' || target === 'logs' || target === 'about' || target.startsWith('prefs-')) {
    openSettings(target)
    return
  }
  if (target === 'owned' || target === 'library' || target === 'book' || target === 'shelf' || target === 'list') {
    space.value = 'library'
    return
  }
  if (target === 'wishlist') { dealsTab.value = 'wishlist'; space.value = 'deals'; return }
  if (target === 'steampy') { dealsTab.value = 'steampy'; space.value = 'deals'; return }
  if (target === 'humble') { dealsTab.value = 'humble'; space.value = 'deals'; return }
  if (target === 'smis') { dealsTab.value = 'smis'; space.value = 'deals'; return }
  if (target === 'inspect') { compareTab.value = 'inspect'; space.value = 'compare'; return }
  if (target === 'compare' || COMPARE_PAGE_KIND[target]) {
    compareTab.value = 'compare'
    if (COMPARE_PAGE_KIND[target]) compareKind.value = COMPARE_PAGE_KIND[target]
    space.value = 'compare'
    return
  }
  if (['gamestats', 'recent', 'achievements', 'profile', 'badges', 'friends', 'bans', 'dashboard'].includes(target)) {
    profileTab.value = target
    space.value = 'stats'
    return
  }
  if (['players', 'news', 'levelcalc', 'storebrowse', 'adultonly', 'hikari', 'steamgal', 'dlsite', 'bannedgames'].includes(target)) {
    toolsTab.value = target
    space.value = 'tools'
    return
  }
  if (target === 'lab') { space.value = 'lab' }
}

function openAchievementsForApp(appId) {
  const n = parseInt(appId, 10)
  if (n > 0) {
    lastAppIdMap.value = { ...lastAppIdMap.value, achievements: String(n) }
    writeLastAppId('achievements', currentSteamId(), n)
    profileTab.value = 'achievements'
    space.value = 'stats'
    handleAchievementsQuery(n)
  }
}

function openOwnedFromStats(filter) {
  ownedFocus.value = { ...(filter || {}), t: Date.now() }
  space.value = 'library'
}

function navigateToCompare(targetPage, steamIds) {
  comparePrefill.value = steamIds || ''
  if (targetPage === 'inspect') {
    compareTab.value = 'inspect'
  } else {
    compareTab.value = 'compare'
    compareKind.value = COMPARE_PAGE_KIND[targetPage] || 'library'
  }
  space.value = 'compare'
}

async function openDashboardProfile(accountId) {
  if (accountId && accountId !== activeAccountId.value) await handleAccountChange(accountId)
  profileTab.value = 'profile'
  space.value = 'stats'
  await queryDataPage('profile')
}

async function onAccountsChanged() {
  const prev = activeAccountId.value
  await loadAccounts()
  if (activeAccountId.value && activeAccountId.value !== prev) {
    await suspendOtherAccountTasks(activeAccountId.value)
  }
  hydrateActiveSpace()
  restartMonitor()
  loadFxRates()
}

function onCachesCleared(kinds) {
  if (kinds?.query) {
    for (const id of [...cacheablePages, ...appCachePages]) clearPageState(id)
  }
  hydrateActiveSpace()
}

function refreshCurrentSpace() {
  if (space.value === 'library') return queryLibrary()
  if (space.value === 'deals') {
    if (dealsTab.value === 'wishlist') return queryDataPage('wishlist')
    if (dealsTab.value === 'humble') return handleHumbleQuery(false)
    return
  }
  if (space.value === 'stats') return queryDataPage(profileTab.value)
  if (space.value === 'tools') {
    if (toolsTab.value === 'players') return handleChartsQuery(false)
    if (toolsTab.value === 'news') return handleSteamNewsQuery(false)
    return
  }
  if (space.value === 'compare') { queryTick.value += 1; return }
  return queryLibrary()
}

function handleCreditClick() {
  if (tapAuthorCredit()) space.value = 'lab'
}

function onSearchInput(v) {
  globalSearch.value = v
  if (v && space.value !== 'library') space.value = 'library'
}

function onBatchProgress(data) {
  batchProgress.value = data
  if (data?.current >= data?.total) setTimeout(() => { batchProgress.value = null }, 800)
}

function onKeydown(e) {
  if (e.key === 'Escape') {
    if (confirmState.value.open) { settleConfirm(false); return }
    if (drawerGame.value) { drawerGame.value = null; return }
    if (accountDrawerOpen.value) { accountDrawerOpen.value = false; return }
    escapeTick.value += 1
    return
  }
  const tag = document.activeElement?.tagName
  if (e.key === '/' && tag !== 'INPUT' && tag !== 'TEXTAREA' && tag !== 'SELECT') {
    e.preventDefault()
    space.value = 'library'
    shellRef.value?.focusSearch?.()
    return
  }
  if (!(e.ctrlKey || e.metaKey)) return
  if (e.key === 'k' || e.key === 'K' || e.key === 'f' || e.key === 'F') {
    e.preventDefault()
    space.value = 'library'
    shellRef.value?.focusSearch?.()
    return
  }
  if (e.key === 'r' || e.key === 'R') {
    e.preventDefault()
    refreshCurrentSpace()
  }
}

/* ---------- 愿望单后台轮询监控 ---------- */
let monitorTimer = null
let monitorRunning = null
function restartMonitor() {
  if (monitorTimer) { clearInterval(monitorTimer); monitorTimer = null }
  const s = loadMonitorSettings()
  const running = !!(s.enabled && s.accountIds.length)
  if (monitorRunning !== running) {
    if (monitorRunning !== null || running) logApp('info', 'accounts', '折扣监控', running ? '已启动轮询' : '已停止')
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
      const data = await GetWishlistByAccountID(accId)
      for (const item of data.items || []) {
        if (shouldNotifyDeal({ ...settings, lastPrices }, accId, item)) {
          const msg = `${item.name} -${item.discountPercent || 0}% ${item.price || ''}`
          const url = `https://store.steampowered.com/app/${item.appId}`
          try { await ShowDesktopNotification('愿望单降价', msg, url) } catch { /* 降级应用内提示 */ }
          showToast(msg)
        }
        lastPrices[`${accId}:${item.appId}`] = {
          priceCents: item.priceCents || 0,
          discountPercent: item.discountPercent || 0,
          sig: dealSignature(accId, item),
        }
      }
    } catch (e) {
      logApiError('wishlist', 'GetWishlistByAccountID', e)
    }
  }
  saveMonitorSettings({ lastPrices })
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
    if (accounts.value.length) hydrateActiveSpace()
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
    <div class="app-bg" aria-hidden="true" />

    <DesktopShell
      ref="shellRef"
      v-model:space="space"
      :accounts="accounts"
      :active-id="activeAccountId"
      :family-mode="familyMode"
      :avatar-url="activeAvatarUrl"
      :dark="theme === 'dark'"
      :busy="currentBusy"
      :ambient-url="ambientUrl"
      :search-query="globalSearch"
      :deals-count="dealsDiscountCount"
      :status-text="statusText"
      :cache-hint="!!cacheHint"
      @update:search-query="onSearchInput"
      @select-account="handleAccountChange"
      @select-family="familyMode = true; space = 'library'"
      @open-account-drawer="accountDrawerOpen = true; drawerGame = null"
      @open-settings="openSettings"
      @refresh="refreshCurrentSpace"
      @toggle-theme="toggleTheme"
      @credit-click="handleCreditClick"
    >
      <!-- 空间 1：第一屏默认「游戏库」 -->
      <DesktopLibraryView
        v-if="space === 'library'"
        :result="results.owned"
        :loading="!!loading.owned"
        :error="errors.owned || ''"
        :steam-id="currentSteamId()"
        :account-id="activeAccountId"
        :region="currentRegion"
        :accounts="accounts"
        :family-mode="familyMode"
        :search-query="globalSearch"
        :focus="ownedFocus"
        @query="queryLibrary"
        @toast="showToast"
        @open-game="g => { accountDrawerOpen = false; drawerGame = g }"
        @open-achievements="openAchievementsForApp"
        @ambient-change="ambientUrl = $event"
        @open-accounts="openSettings('accounts')"
      />

      <!-- 空间 2：愿望单与淘折扣 -->
      <DesktopDealsSpace
        v-else-if="space === 'deals'"
        v-model:tab="dealsTab"
        :wishlist-result="results.wishlist"
        :wishlist-loading="!!loading.wishlist"
        :wishlist-error="errors.wishlist || ''"
        :humble-result="results.humble"
        :humble-loading="!!loading.humble"
        :humble-error="errors.humble || ''"
        :accounts="accounts"
        :account-id="activeAccountId"
        :region="currentRegion"
        @query-wishlist="queryDataPage('wishlist')"
        @refresh-humble="handleHumbleQuery(false)"
        @toast="showToast"
      />

      <!-- 空间 3：多号比对中心 -->
      <DesktopCompareSpace
        v-else-if="space === 'compare'"
        v-model:tab="compareTab"
        v-model:kind="compareKind"
        :accounts="accounts"
        :prefill-ids="comparePrefill"
        @toast="showToast"
        @navigate="navigateLegacy"
      />

      <!-- 空间 4：游玩统计与玩家档案 -->
      <DesktopProfileSpace
        v-else-if="space === 'stats'"
        v-model:tab="profileTab"
        :accounts="accounts"
        :active-id="activeAccountId"
        :steam-id="currentSteamId()"
        :region="currentRegion"
        :results="results"
        :loading="loading"
        :errors="errors"
        :last-app-id-map="lastAppIdMap"
        @change-account="handleAccountChange"
        @refresh-owned="queryLibrary"
        @query-page="queryDataPage($event)"
        @query-achievements="handleAchievementsQuery"
        @query-single-stats="handleGameStatsQuery"
        @open-owned="openOwnedFromStats"
        @open-profile="openDashboardProfile"
        @navigate="navigateLegacy"
        @cancel-dashboard="invalidateQuery('dashboard')"
        @toast="showToast"
      />

      <!-- 空间 5：发现与小工具（含已启用实验目录同级平铺直达） -->
      <DesktopToolsSpace
        v-else-if="space === 'tools'"
        v-model:tab="toolsTab"
        :results="results"
        :loading="loading"
        :errors="errors"
        :accounts="accounts"
        :active-id="activeAccountId"
        :region="currentRegion"
        @refresh-players="handleChartsQuery(false)"
        @refresh-news="handleSteamNewsQuery(false)"
        @toast="showToast"
      />

      <!-- 隐藏空间 6：隐藏实验室（未解锁前全界面零剧透） -->
      <EggLabPanel
        v-else-if="space === 'lab'"
        :accounts="accounts"
        @unpin="space = 'library'"
      />

      <!-- 外观与系统设置 -->
      <DesktopSettingsSpace
        v-else
        v-model:section="settingsSection"
        :theme="theme"
        :account-label="accountLabel"
        @theme-change="val => { theme = val; applyTheme() }"
        @accounts-changed="onAccountsChanged"
        @navigate-compare="navigateToCompare"
        @monitor-changed="restartMonitor"
        @caches-cleared="onCachesCleared"
        @toast="showToast"
      />

      <template #drawer>
        <DesktopGameDrawer
          :game="drawerGame"
          :accounts="accounts"
          @close="drawerGame = null"
          @open-achievements="openAchievementsForApp"
          @toast="showToast"
        />
        <DesktopAccountDrawer
          :open="accountDrawerOpen"
          :accounts="accounts"
          :active-id="activeAccountId"
          @close="accountDrawerOpen = false"
          @select-account="handleAccountChange"
          @open-settings="openSettings"
          @open-lab="space = 'lab'"
          @toast="showToast"
        />
      </template>
    </DesktopShell>

    <div v-if="toasts.length" class="toast-stack" role="status">
      <div v-for="t in toasts" :key="t.id" class="toast">{{ t.msg }}</div>
    </div>

    <EggMenu />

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

.app-bg {
  position: fixed;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  background-image: var(--wp-image, none);
  background-size: var(--wp-size, cover);
  background-position: var(--wp-position, center);
  background-repeat: var(--wp-repeat, no-repeat);
  transform: scale(var(--wp-scale, 1));
  filter: blur(var(--wp-blur, 0px));
}
.app-bg::after {
  content: '';
  position: absolute;
  inset: 0;
  background: color-mix(in srgb, var(--bg-solid) calc(var(--wp-mask, 0.70) * 100%), transparent);
}
html:not(.has-wallpaper) .app-bg { display: none; }

.toast-stack {
  position: fixed;
  left: 50%;
  transform: translateX(-50%);
  bottom: 14px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  z-index: 110;
  align-items: center;
  pointer-events: none;
}

.toast {
  background: var(--text);
  color: var(--surface);
  border: 1px solid color-mix(in srgb, var(--surface) 18%, transparent);
  padding: 8px 16px;
  border-radius: var(--radius-md);
  font-size: var(--fs-base);
  box-shadow: var(--shadow);
  max-width: min(400px, 46vw);
  overflow-wrap: anywhere;
}
</style>
