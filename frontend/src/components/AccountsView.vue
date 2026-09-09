<script setup>
import { ref, computed, onMounted, watch, nextTick } from 'vue'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import {
  ListAccounts,
  AddAccount,
  UpdateAccount,
  DeleteAccount,
  SetActiveAccount,
  ResolveVanityURL,
  RefreshAccountCache,
  SaveAccountsBackupFile,
  ImportAccountsBackupFile,
  SavePlainTextFile,
  GetNetworkSettings,
  SaveNetworkSettings,
  TestProxyConnection,
  GetCacheStats,
  ClearLocalCaches,
  GetSteamPyStatus,
  SaveSteamPyToken,
  ClearSteamPyToken,
  TestSteamPyToken,
  HasGlobalWebKey,
  SetGlobalWebKey,
  ListLocalSteamAccounts,
  ImportLocalSteamAccounts,
} from '../../wailsjs/go/main/App'
import { mapSteamError } from '../utils/errorMapper.js'
import { formatAppLogText, logApp, maskSteamId, withQueryLog } from '../utils/errorLog.js'
import { loadMonitorSettings, saveMonitorSettings } from '../utils/wishlistMonitor.js'
import { useAppConfirm, useEscapeTick } from '../composables/useAppConfirm.js'
import EmptyState from './EmptyState.vue'
import RegionSelect from './RegionSelect.vue'
import Icon from './Icon.vue'
import EggLabPanel from './EggLabPanel.vue'
import { egg, setEggPinned } from '../utils/egg.js'
import { normalizeRegion, regionShort, currencyForRegion, FX_CURRENCY_ORDER } from '../utils/regions.js'
import { fxManual, fxMeta, fxRates, loadFxRates, refreshFxRates, saveFxManual } from '../composables/useFx.js'
import { frontendQueryCount, clearFrontendCaches } from '../utils/cacheClear.js'
import { wallpaper, pickWallpaperImage, clearWallpaper, setMask, setBlur, setPanel, setFillMode, setEnabled } from '../composables/useWallpaper.js'

const ratesMeta = fxMeta

const emit = defineEmits(['changed', 'toast', 'navigate-compare', 'monitor-changed', 'caches-cleared'])
const confirm = useAppConfirm()
const escapeTick = useEscapeTick()

const accounts = ref([])
const activeId = ref('')
const loading = ref(false)
const selectedIds = ref([])

const editingId = ref('')
const form = ref({ label: '', steamId: '', webKey: '', region: 'CN' })
const fieldErrors = ref({ label: '', steamId: '', webKey: '', general: '' })
const accountModalOpen = ref(false)
const accountTab = ref('import')

// 本机 Steam 登录记录（可选的导入加速路径，探测失败就静默降级到手动输入）
const localAvailable = ref(false)
const localMessage = ref('')
const localAccounts = ref([])
const localRegions = ref({})
const localPicked = ref([])
const localBusy = ref(false)

// 全局 Web API Key：填一次对所有账号生效
const globalKeyInput = ref('')
const globalKeyHas = ref(false)
const globalKeyBusy = ref(false)
const globalKeyHint = ref('')

const importOpen = ref(false)
const exportOpen = ref(false)
const backupPassword = ref('')
const backupPassword2 = ref('')
const backupPassError = ref('')
const monitor = ref(loadMonitorSettings())

watch(escapeTick, () => {
  selectedIds.value = []
  importOpen.value = false
  exportOpen.value = false
  accountModalOpen.value = false
})

const isEditing = computed(() => !!editingId.value)
const title = computed(() => (isEditing.value ? '编辑账号' : '添加账号'))
const webKeyPlaceholder = computed(() => {
  if (isEditing.value) return '留空则不修改'
  return globalKeyHas.value ? '留空则使用全局 Key' : '必填，保存后作为全局 Key'
})
const allSelected = computed(() => accounts.value.length > 0 && selectedIds.value.length === accounts.value.length)
const canCompare = computed(() => selectedIds.value.length >= 2)
const canInspect = computed(() => selectedIds.value.length >= 1)

async function reload() {
  const state = await ListAccounts()
  accounts.value = state.accounts || []
  activeId.value = state.activeAccountId || ''
}

onMounted(async () => {
  try { await reload() } catch (e) { emit('toast', e?.message || String(e)) }
  await loadFxRates()
  fillManualDraft()
  await loadNetwork()
  await loadCacheStats()
  await loadPyStatus()
  await loadGlobalKey()
})

function resetForm() {
  editingId.value = ''
  form.value = { label: '', steamId: '', webKey: '', region: 'CN' }
  fieldErrors.value = { label: '', steamId: '', webKey: '', general: '' }
}

function toggleSelectAll() {
  if (allSelected.value) selectedIds.value = []
  else selectedIds.value = accounts.value.map(a => a.id)
}

function startEdit(acc) {
  editingId.value = acc.id
  form.value = { label: acc.label || '', steamId: acc.steamId, webKey: '', region: acc.region || 'CN' }
  fieldErrors.value = { label: '', steamId: '', webKey: '', general: '' }
  accountTab.value = 'manual'
  accountModalOpen.value = true
}

// 打开添加账号弹窗：默认停在导入页，探测不到本机 Steam 时直接进手动输入
async function openAccountModal() {
  resetForm()
  accountModalOpen.value = true
  accountTab.value = 'import'
  await loadLocalAccounts()
  if (!localAvailable.value) accountTab.value = 'manual'
}

function closeAccountModal() {
  accountModalOpen.value = false
  resetForm()
  localPicked.value = []
  localRegions.value = {}
}

async function loadLocalAccounts() {
  localBusy.value = true
  try {
    const r = await ListLocalSteamAccounts()
    localAvailable.value = !!r?.available
    localMessage.value = r?.message || ''
    localAccounts.value = r?.accounts || []
    localPicked.value = localAccounts.value.filter(a => !a.alreadyAdded).map(a => a.steamId)
    // 本机 Steam 不记录商店地区，统一以默认区打底，由用户在列表里逐个改
    localRegions.value = Object.fromEntries(localAccounts.value.map(a => [a.steamId, 'CN']))
  } catch (e) {
    // 探测失败不弹错：导入只是加速路径，手动输入始终可用
    localAvailable.value = false
    localMessage.value = e?.message || String(e)
    localAccounts.value = []
  } finally {
    localBusy.value = false
  }
}

function toggleLocalPick(steamId) {
  const idx = localPicked.value.indexOf(steamId)
  if (idx >= 0) localPicked.value.splice(idx, 1)
  else localPicked.value.push(steamId)
}

function setLocalRegion(steamId, region) {
  localRegions.value = { ...localRegions.value, [steamId]: region }
}

async function confirmImportLocal() {
  if (!localPicked.value.length) return
  loading.value = true
  try {
    const r = await ImportLocalSteamAccounts(
      localPicked.value.map(id => ({ steamId: id, region: localRegions.value[id] || 'CN' })),
    )
    const n = r?.imported || 0
    logApp('info', 'accounts', '导入本机账号', `导入=${n} 跳过=${r?.skipped || 0}`)
    await reload()
    emit('changed')
    emit('toast', n > 0 ? `已导入 ${n} 个账号` : '没有新增账号')
    if (n > 0) closeAccountModal()
    else await loadLocalAccounts()
  } catch (e) {
    logApp('error', 'accounts', '导入本机账号', e)
    fieldErrors.value.general = mapSteamError(e)
  } finally {
    loading.value = false
  }
}

async function loadGlobalKey() {
  try {
    globalKeyHas.value = await HasGlobalWebKey()
  } catch {
    globalKeyHas.value = false
  }
}

async function saveGlobalKey() {
  const v = globalKeyInput.value.trim()
  if (!v) return
  globalKeyBusy.value = true
  globalKeyHint.value = ''
  try {
    await SetGlobalWebKey(v)
    globalKeyInput.value = ''
    globalKeyHas.value = true
    globalKeyHint.value = '已保存，所有账号均可使用'
    logApp('info', 'accounts', '保存全局 Web Key', '已更新')
    emit('toast', 'Web API Key 已保存')
    await reload()
  } catch (e) {
    globalKeyHint.value = mapSteamError(e)
  } finally {
    globalKeyBusy.value = false
  }
}

async function clearGlobalKey() {
  const ok = await confirm({
    title: '清除全局 Key',
    message: '清除后，未单独填写 Key 的账号将无法查询 Steam 数据。',
    danger: true,
  })
  if (!ok) return
  globalKeyBusy.value = true
  try {
    await SetGlobalWebKey('')
    globalKeyHas.value = false
    globalKeyInput.value = ''
    globalKeyHint.value = '已清除'
    await reload()
    emit('changed')
  } catch (e) {
    globalKeyHint.value = mapSteamError(e)
  } finally {
    globalKeyBusy.value = false
  }
}

function toggleSelect(id) {
  const idx = selectedIds.value.indexOf(id)
  if (idx >= 0) selectedIds.value.splice(idx, 1)
  else selectedIds.value.push(id)
}

function selectedSteamIds() {
  return selectedIds.value
    .map(id => accounts.value.find(a => a.id === id)?.steamId)
    .filter(Boolean)
    .join('\n')
}

function goCompare(page) {
  emit('navigate-compare', page, selectedSteamIds())
}

async function refreshCache(id) {
  loading.value = true
  try {
    await withQueryLog('accounts', '刷新缓存', 'RefreshAccountCache', () => RefreshAccountCache(id))
    await reload()
    emit('changed')
    emit('toast', '缓存已刷新')
  } catch (e) {
    emit('toast', e?.message || String(e))
  } finally {
    loading.value = false
  }
}

async function submit() {
  fieldErrors.value = { label: '', steamId: '', webKey: '', general: '' }
  if (!form.value.steamId.trim()) {
    fieldErrors.value.steamId = '请填写 SteamID64 或自定义 ID'
    return
  }
  // Key 不再是账号级必填项：已配置全局 Key 时直接复用
  if (!isEditing.value && !form.value.webKey.trim() && !globalKeyHas.value) {
    fieldErrors.value.webKey = '请填写 Web API Key（保存后将作为全局 Key 对所有账号生效）'
    return
  }
  loading.value = true
  try {
    const note = form.value.label.trim() || '未命名'
    if (isEditing.value) {
      await UpdateAccount(editingId.value, form.value.label.trim(), form.value.steamId.trim(), form.value.webKey.trim(), normalizeRegion(form.value.region))
      logApp('info', 'accounts', '编辑账号', `备注=${note}`)
      emit('toast', '账号已更新')
    } else {
      await AddAccount(form.value.label.trim(), form.value.steamId.trim(), form.value.webKey.trim(), normalizeRegion(form.value.region))
      logApp('info', 'accounts', '添加账号', `备注=${note}`)
      emit('toast', '账号已添加')
    }
    resetForm()
    accountModalOpen.value = false
    await loadGlobalKey()
    await reload()
    emit('changed')
  } catch (e) {
    logApp('error', 'accounts', isEditing.value ? '编辑账号' : '添加账号', e)
    fieldErrors.value.general = mapSteamError(e)
  } finally {
    loading.value = false
  }
}

async function remove(id) {
  const ok = await confirm({
    title: '删除账号',
    message: '确定删除该账号？本地保存的备注与 Key 将一并移除，且无法撤销。',
    danger: true,
  })
  if (!ok) return
  loading.value = true
  try {
    await DeleteAccount(id)
    selectedIds.value = selectedIds.value.filter(x => x !== id)
    if (editingId.value === id) resetForm()
    await reload()
    emit('changed')
    logApp('info', 'accounts', '删除账号', '已删除本地账号')
    emit('toast', '账号已删除')
  } catch (e) {
    logApp('error', 'accounts', '删除账号', e)
    emit('toast', e?.message || String(e))
  } finally {
    loading.value = false
  }
}

async function setActive(id) {
  loading.value = true
  try {
    await SetActiveAccount(id)
    activeId.value = id
    await reload()
    emit('changed')
    emit('toast', '已切换当前账号')
  } catch (e) {
    emit('toast', e?.message || String(e))
  } finally {
    loading.value = false
  }
}

async function resolveVanity() {
  const v = form.value.steamId.trim()
  if (!v || /^\d{17}$/.test(v)) return
  const key = form.value.webKey.trim()
  if (!key && !isEditing.value && !globalKeyHas.value) {
    fieldErrors.value.webKey = '解析自定义 ID 需先填写 Web Key'
    return
  }
  loading.value = true
  try {
    const r = await ResolveVanityURL(v, key)
    form.value.steamId = r.steamId
    logApp('info', 'accounts', '查询', `自定义ID已解析为 ${maskSteamId(r.steamId)}`)
    emit('toast', `已解析为 ${r.steamId}`)
  } catch (e) {
    logApp('error', 'accounts', '查询', e)
    fieldErrors.value.steamId = mapSteamError(e)
  } finally {
    loading.value = false
  }
}

function openKeyPage() {
  BrowserOpenURL('https://steamcommunity.com/dev/apikey')
}

async function exportBackup() {
  backupPassword.value = ''
  backupPassword2.value = ''
  backupPassError.value = ''
  exportOpen.value = true
}

function closeExportModal() {
  exportOpen.value = false
  resetBackupSecrets()
}

function closeImportModal() {
  importOpen.value = false
  resetBackupSecrets()
}

function resetBackupSecrets() {
  backupPassword.value = ''
  backupPassword2.value = ''
  backupPassError.value = ''
}

async function confirmExport() {
  const p = backupPassword.value.trim()
  if (p.length < 6) {
    backupPassError.value = '密码至少 6 位'
    return
  }
  if (p !== backupPassword2.value.trim()) {
    backupPassError.value = '两次密码不一致'
    return
  }
  exportOpen.value = false
  try {
    const path = await SaveAccountsBackupFile(p)
    if (path) {
      logApp('info', 'accounts', '导出', '账号备份已保存（Key 已加密）')
      emit('toast', `已导出：${path}`)
    }
  } catch (e) {
    emit('toast', e?.message || String(e))
  } finally {
    resetBackupSecrets()
  }
}

async function importBackup() {
  backupPassword.value = ''
  backupPassError.value = ''
  importOpen.value = true
}

async function doImport(merge) {
  importOpen.value = false
  const password = backupPassword.value.trim()
  if (!merge) {
    const ok = await confirm({
      title: '替换全部账号',
      message: '将清空当前全部账号，再用备份文件覆盖写入。此操作不可撤销，请确认已另行备份。',
      danger: true,
    })
    if (!ok) {
      resetBackupSecrets()
      return
    }
  }
  loading.value = true
  try {
    const r = await ImportAccountsBackupFile(merge, password)
    if (r) {
      logApp('info', 'accounts', '导入账号', `新增 ${r.added}，更新 ${r.updated}，跳过 ${r.skipped}`)
      emit('toast', `导入完成：新增 ${r.added}，更新 ${r.updated}，跳过 ${r.skipped}`)
      await reload()
      emit('changed')
    }
  } catch (e) {
    emit('toast', e?.message || String(e))
  } finally {
    loading.value = false
    resetBackupSecrets()
  }
}

async function exportErrorLog() {
  try {
    const path = await SavePlainTextFile('steamtools_app_log.txt', formatAppLogText(), '导出运行日志')
    if (path) {
      logApp('info', 'accounts', '导出', '运行日志已导出')
      emit('toast', `已导出：${path}`)
    }
  } catch (e) {
    emit('toast', e?.message || String(e))
  }
}

function persistMonitor() {
  const prev = loadMonitorSettings()
  saveMonitorSettings({
    enabled: monitor.value.enabled,
    intervalMinutes: monitor.value.intervalMinutes,
    minDiscount: monitor.value.minDiscount,
    accountIds: monitor.value.accountIds,
  })
  emit('monitor-changed')
  if (!!prev.enabled !== !!monitor.value.enabled) {
    logApp('info', 'accounts', '折扣监控', monitor.value.enabled ? '已启用' : '已停用')
  }
}

function hideEggDock() {
  setEggPinned(false)
  emit('toast', '已从账号管理隐藏，连点作者名 10 次可再次固定')
}

function toggleMonitorAccount(id) {
  const ids = [...monitor.value.accountIds]
  const i = ids.indexOf(id)
  if (i >= 0) ids.splice(i, 1)
  else ids.push(id)
  monitor.value = { ...monitor.value, accountIds: ids }
  persistMonitor()
}

function formatCachedAt(at) {
  if (!at) return ''
  try {
    return new Date(at).toLocaleString('zh-CN', { month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' })
  } catch { return '' }
}

const visibleFxCurrencies = computed(() => {
  const counts = {}
  for (const a of accounts.value) {
    const cur = currencyForRegion(a.region)
    if (!cur || cur === 'CNY') continue
    counts[cur] = (counts[cur] || 0) + 1
  }
  return Object.keys(counts).sort((a, b) => {
    const byCount = (counts[b] || 0) - (counts[a] || 0)
    if (byCount) return byCount
    const ia = FX_CURRENCY_ORDER.indexOf(a)
    const ib = FX_CURRENCY_ORDER.indexOf(b)
    const oa = ia < 0 ? 999 : ia
    const ob = ib < 0 ? 999 : ib
    if (oa !== ob) return oa - ob
    return a.localeCompare(b)
  })
})

const manualDraft = ref({})
const fxBusy = ref(false)
const netBusy = ref(false)
const netHint = ref('')
const netError = ref('')
const net = ref({
  enabled: true,
  mode: 'system',
  proxyUrl: '',
  timeoutSec: 20,
})
const cacheBusy = ref(false)
const wpError = ref('')
async function pickWallpaper() {
  wpError.value = ''
  const r = await pickWallpaperImage()
  if (r.ok) {
    if (wallpaper.file) emit('toast', '壁纸已应用')
  } else {
    wpError.value = r.message
  }
}
async function removeWallpaper() {
  wpError.value = ''
  const r = await clearWallpaper()
  if (r.ok) emit('toast', '壁纸已清除')
  else wpError.value = r.message
}
const pyToken = ref('')
const pyHas = ref(false)
const pyBusy = ref(false)
const pyHint = ref('')
const cacheStats = ref({
  store: 0, wishlist: 0, review: 0, genre: 0, failClass: 0, query: 0, browse: 0,
  news: 0, charts: 0, humble: 0, hikari: 0, steamgal: 0, dlsite: 0,
})
const settingsTab = ref('monitor')
const cachePick = ref({
  store: true,
  wishlist: true,
  review: true,
  genre: true,
  failClass: true,
  query: true,
  browse: true,
  news: true,
  charts: true,
  humble: true,
  hikari: true,
  steamgal: true,
  dlsite: true,
})
const SETTINGS_TABS = [
  { id: 'webkey', label: 'API Key' },
  { id: 'appearance', label: '外观' },
  { id: 'monitor', label: '折扣监控' },
  { id: 'proxy', label: '网络代理' },
  { id: 'steampy', label: 'SteamPy' },
  { id: 'fx', label: '汇率' },
  { id: 'cache', label: '本地缓存' },
]
const CACHE_GROUPS = [
  {
    id: 'steam',
    label: 'Steam 数据',
    kinds: [
      { key: 'store', label: '商店价格' },
      { key: 'wishlist', label: '愿望单价格' },
      { key: 'review', label: '评测' },
      { key: 'genre', label: '标签' },
      { key: 'failClass', label: '补全失败分类' },
      { key: 'query', label: '页面查询缓存' },
      { key: 'browse', label: '商店浏览' },
    ],
  },
  {
    id: 'extra',
    label: '工具与实验',
    kinds: [
      { key: 'news', label: '平台新闻' },
      { key: 'charts', label: '在线人数' },
      { key: 'humble', label: 'Humble' },
      { key: 'hikari', label: 'Hikari Field' },
      { key: 'steamgal', label: 'SteamGal' },
      { key: 'dlsite', label: 'DLsite' },
    ],
  },
]
const CACHE_KINDS = CACHE_GROUPS.flatMap(g => g.kinds)
const canClearCache = computed(() => CACHE_KINDS.some(k => cachePick.value[k.key]))
const someSelected = computed(() => selectedIds.value.length > 0 && !allSelected.value)

function fillManualDraft() {
  const d = { ...manualDraft.value }
  const keys = new Set([
    ...Object.keys(fxManual.value || {}),
    ...Object.keys(fxRates.value || {}),
    ...visibleFxCurrencies.value,
  ])
  for (const c of keys) {
    if (!c || c === 'CNY') continue
    const v = fxManual.value[c] || fxRates.value[c]
    d[c] = v ? Number(v).toFixed(4) : ''
  }
  manualDraft.value = d
}

watch(visibleFxCurrencies, (list) => {
  const d = { ...manualDraft.value }
  let changed = false
  for (const c of list) {
    if (d[c] != null && d[c] !== '') continue
    const v = fxManual.value[c] || fxRates.value[c]
    d[c] = v ? Number(v).toFixed(4) : ''
    changed = true
  }
  if (changed) manualDraft.value = d
})

async function onSaveManual() {
  fxBusy.value = true
  try {
    const out = { ...(fxManual.value || {}) }
    for (const c of visibleFxCurrencies.value) {
      const n = Number(manualDraft.value[c])
      if (n > 0) out[c] = n
      else delete out[c]
    }
    await saveFxManual(out)
    fillManualDraft()
    emit('toast', '手动汇率已保存')
  } catch (e) {
    emit('toast', e?.message || String(e))
  } finally {
    fxBusy.value = false
  }
}

async function onRefreshFx() {
  fxBusy.value = true
  try {
    await refreshFxRates()
    fillManualDraft()
    emit('toast', fxMeta.value.warning || '汇率已刷新')
  } catch (e) {
    emit('toast', e?.message || String(e))
  } finally {
    fxBusy.value = false
  }
}

function validateProxyUrl(raw) {
  const s = String(raw || '').trim()
  if (!s) return '请填写代理地址'
  try {
    const u = new URL(s)
    const scheme = (u.protocol || '').replace(':', '').toLowerCase()
    if (!['http', 'https', 'socks5', 'socks5h', 'socks'].includes(scheme)) {
      return '仅支持 http / https / socks5 代理'
    }
    if (!u.hostname) return '代理地址缺少主机'
    if (!u.port) return '代理地址请包含端口，示例 socks5://127.0.0.1:7890'
  } catch {
    return '代理地址格式无效，示例 http://127.0.0.1:7890'
  }
  return ''
}

async function loadNetwork() {
  try {
    const s = await GetNetworkSettings()
    net.value = {
      enabled: s.enabled !== false,
      mode: s.mode || 'system',
      proxyUrl: s.proxyUrl || '',
      timeoutSec: Math.min(60, Math.max(10, Number(s.timeoutSec) || 20)),
    }
  } catch (e) {
    emit('toast', e?.message || String(e))
  }
}

async function saveNetwork(opts = {}) {
  const quiet = !!opts.quiet
  netError.value = ''
  const url = String(net.value.proxyUrl || '').trim()
  if (net.value.enabled && net.value.mode === 'custom' && url) {
    const err = validateProxyUrl(url)
    if (err) {
      netError.value = err
      if (!quiet) emit('toast', err)
      return false
    }
  }
  let timeout = Number(net.value.timeoutSec) || 20
  if (timeout < 10) timeout = 10
  if (timeout > 60) timeout = 60
  net.value.timeoutSec = timeout
  netBusy.value = true
  try {
    const saved = await SaveNetworkSettings({
      enabled: !!net.value.enabled,
      mode: net.value.mode,
      proxyUrl: url,
      timeoutSec: timeout,
    })
    net.value = {
      enabled: saved.enabled !== false,
      mode: saved.mode || 'system',
      proxyUrl: saved.proxyUrl || '',
      timeoutSec: saved.timeoutSec || 20,
    }
    netHint.value = '代理设置已保存，后续新请求立即生效'
    logApp('info', 'accounts', '代理设置', `mode=${net.value.mode} timeout=${net.value.timeoutSec}s`)
    if (!quiet) emit('toast', '代理设置已保存')
    return true
  } catch (e) {
    const msg = mapSteamError(e)
    netError.value = msg
    if (!quiet) emit('toast', msg)
    return false
  } finally {
    netBusy.value = false
  }
}

async function testProxy() {
  netError.value = ''
  if (net.value.enabled && net.value.mode === 'custom') {
    const err = validateProxyUrl(net.value.proxyUrl)
    if (err) {
      netError.value = err
      emit('toast', err)
      return
    }
  }
  const ok = await saveNetwork({ quiet: true })
  if (!ok) return
  netBusy.value = true
  try {
    const r = await TestProxyConnection()
    netHint.value = r.message || ''
    if (r.ok) {
      logApp('info', 'accounts', '代理测试', `代理测试成功，代理地址 ${r.proxy || '直连'}`)
      emit('toast', r.message || '代理测试成功')
    } else {
      logApp('error', 'accounts', '代理测试', '代理测试失败，请检查代理地址是否正确')
      emit('toast', r.message || '代理测试失败，请检查代理地址是否正确')
    }
  } catch (e) {
    const msg = mapSteamError(e)
    logApp('error', 'accounts', '代理测试', e)
    emit('toast', msg)
  } finally {
    netBusy.value = false
  }
}

async function loadPyStatus() {
  try {
    const s = await GetSteamPyStatus()
    pyHas.value = !!s?.hasToken
  } catch { /* ignore */ }
}

async function savePyToken() {
  pyBusy.value = true
  pyHint.value = ''
  try {
    await SaveSteamPyToken(pyToken.value)
    pyToken.value = ''
    await loadPyStatus()
    pyHint.value = '已保存在本机，不会写入账号备份'
    emit('toast', 'SteamPy token 已保存')
    logApp('info', 'accounts', 'SteamPy', 'token 已保存')
  } catch (e) {
    emit('toast', mapSteamError(e))
  } finally {
    pyBusy.value = false
  }
}

async function testPyToken() {
  pyBusy.value = true
  pyHint.value = ''
  try {
    const typed = pyToken.value.trim()
    if (!typed && !pyHas.value) {
      pyHint.value = '请先粘贴 token'
      emit('toast', '请先粘贴 token')
      return
    }
    const r = await TestSteamPyToken(typed)
    if (r.ok && typed) {
      pyHint.value = '可用，尚未写入本机，请点保存'
      emit('toast', '可用，请点保存')
    } else {
      pyHint.value = r.message || ''
      emit('toast', r.message || (r.ok ? '可用' : '不可用'))
    }
  } catch (e) {
    emit('toast', mapSteamError(e))
  } finally {
    pyBusy.value = false
  }
}

async function clearPyToken() {
  const ok = await confirm({
    title: '清除 SteamPy token',
    message: '将删除本机加密保存的 SteamPy 登录 token。',
    danger: true,
  })
  if (!ok) return
  pyBusy.value = true
  try {
    await ClearSteamPyToken()
    pyToken.value = ''
    pyHas.value = false
    pyHint.value = '已清除'
    emit('toast', 'SteamPy token 已清除')
    logApp('info', 'accounts', 'SteamPy', 'token 已清除')
  } catch (e) {
    emit('toast', mapSteamError(e))
  } finally {
    pyBusy.value = false
  }
}

async function loadCacheStats() {
  try {
    const s = await GetCacheStats()
    cacheStats.value = { ...s, query: frontendQueryCount() }
  } catch { /* ignore */ }
}

function clearedCount(backend, query, kinds) {
  let n = 0
  for (const k of CACHE_KINDS) {
    if (!kinds[k.key]) continue
    n += k.key === 'query' ? query : (backend[k.key] || 0)
  }
  return n
}

async function runClearCache(kinds) {
  const backend = await ClearLocalCaches(kinds)
  const query = clearFrontendCaches(kinds)
  await loadCacheStats()
  emit('caches-cleared', kinds)
  const n = clearedCount(backend, query, kinds)
  emit('toast', n ? `已清理 ${n} 条缓存` : '所选缓存已是空的')
  logApp('info', 'accounts', '清理缓存', `n=${n}`)
}

async function onClearCache() {
  const kinds = { ...cachePick.value }
  if (!canClearCache.value) {
    emit('toast', '请先勾选要清理的缓存')
    return
  }
  const ok = await confirm({
    title: '清理本地缓存',
    message: '将删除已勾选的本地缓存，不可恢复。账号、代理、游戏名不受影响。清页面查询后，家庭共享需重新查询各账号库存。',
    danger: true,
  })
  if (!ok) return
  cacheBusy.value = true
  try {
    await runClearCache(kinds)
  } catch (e) {
    emit('toast', mapSteamError(e))
  } finally {
    cacheBusy.value = false
  }
}
</script>

<template>
  <div class="page">
    <section class="card list-card">
      <header class="card-head">
        <div class="card-title">
          <h3>已保存账号</h3>
          <span class="count">{{ accounts.length }} 个</span>
          <span v-if="selectedIds.length" class="count">已选 {{ selectedIds.length }}</span>
        </div>
        <div class="toolbar">
          <button type="button" class="btn sm primary" :disabled="loading" @click="openAccountModal">添加账号</button>
          <button type="button" class="btn sm" :disabled="loading" @click="exportBackup">导出</button>
          <button type="button" class="btn sm" :disabled="loading" @click="importBackup">导入</button>
          <button type="button" class="btn sm" :disabled="loading || !canCompare" title="请勾选至少 2 个账号" @click="goCompare('compare')">比对</button>
          <button type="button" class="btn sm" :disabled="loading || !canInspect" title="请勾选至少一个账号" @click="goCompare('inspect')">巡检</button>
          <button type="button" class="btn sm ghost" :disabled="loading" @click="exportErrorLog">导出日志</button>
        </div>
      </header>

      <EmptyState v-if="!accounts.length" title="暂无账号" description="点右上角「添加账号」从本机 Steam 导入，或导入备份" />

      <div v-else class="table-wrap">
        <table class="acc-table">
          <thead>
            <tr>
              <th class="col-check">
                <input
                  type="checkbox"
                  :checked="allSelected"
                  :indeterminate.prop="someSelected"
                  title="全选"
                  @change="toggleSelectAll"
                />
              </th>
              <th>备注</th>
              <th>SteamID64</th>
              <th>区服</th>
              <th class="num">等级</th>
              <th class="num">游戏</th>
              <th>密钥</th>
              <th>缓存时间</th>
              <th class="col-actions">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="a in accounts"
              :key="a.id"
              :class="{ active: a.id === activeId, selected: selectedIds.includes(a.id) }"
              @click="toggleSelect(a.id)"
            >
              <td class="col-check" @click.stop>
                <input
                  type="checkbox"
                  :checked="selectedIds.includes(a.id)"
                  @change="toggleSelect(a.id)"
                />
              </td>
              <td>
                <div class="acc-name-row">
                  <span class="acc-name">{{ a.label || a.steamId }}</span>
                  <span v-if="a.id === activeId" class="current-badge">当前</span>
                </div>
              </td>
              <td><code class="sid">{{ a.steamId }}</code></td>
              <td><span class="region-badge">{{ regionShort(a.region) }}</span></td>
              <td class="num">{{ a.cachedAt ? (a.level ?? 0) : '—' }}</td>
              <td class="num">{{ a.cachedAt ? (a.gameCount ?? 0) : '—' }}</td>
              <td><span class="chip tag" :class="{ ok: a.hasWebKey }">{{ a.hasWebKey ? '已保存' : '缺密钥' }}</span></td>
              <td class="cache-time">{{ a.cachedAt ? formatCachedAt(a.cachedAt) : '未缓存' }}</td>
              <td class="col-actions" @click.stop>
                <div class="acc-actions">
                  <button v-if="a.id !== activeId" type="button" class="icon-btn" title="设为当前" aria-label="设为当前账号" :disabled="loading" @click="setActive(a.id)"><Icon name="star" :size="15" /></button>
                  <button type="button" class="icon-btn" title="刷新缓存" aria-label="刷新缓存" :disabled="loading" @click="refreshCache(a.id)"><Icon name="refresh" :size="15" /></button>
                  <button type="button" class="icon-btn" title="编辑" aria-label="编辑账号" :disabled="loading" @click="startEdit(a)"><Icon name="edit" :size="15" /></button>
                  <button type="button" class="icon-btn" :class="{ on: monitor.accountIds.includes(a.id) }" title="监控愿望单折扣" aria-label="切换愿望单折扣监控" :disabled="loading" @click="toggleMonitorAccount(a.id)"><Icon name="percent" :size="15" /></button>
                  <button type="button" class="icon-btn danger" title="删除" aria-label="删除账号" :disabled="loading" @click="remove(a.id)"><Icon name="trash" :size="15" /></button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <div class="work-stack">
      <section class="card settings-card">
        <div class="tabs" role="tablist">
          <button
            v-for="t in SETTINGS_TABS"
            :key="t.id"
            type="button"
            class="tab"
            :class="{ on: settingsTab === t.id }"
            @click="settingsTab = t.id"
          >{{ t.label }}</button>
        </div>
        <div class="tab-body">
          <div v-if="settingsTab === 'webkey'" class="stack">
            <p class="cache-time">{{ globalKeyHas ? '本机已保存 Key' : '尚未填写 Key' }}</p>
            <a v-if="!globalKeyHas" class="key-banner" href="#" @click.prevent="openKeyPage">
              <span class="key-icon"><Icon name="key" :size="22" /></span>
              <div>
                <strong>申请 Steam Web API Key</strong>
                <p>前往 Steam 开发者页面申请（需登录 Steam）</p>
              </div>
              <span class="key-arrow"><Icon name="arrow-right" :size="18" /></span>
            </a>
            <label class="field">
              Web API Key
              <input
                v-model="globalKeyInput"
                type="password"
                autocomplete="off"
                :placeholder="globalKeyHas ? '输入新值可覆盖已保存的 Key' : '粘贴 Steam 开发者页面的 Key'"
              />
            </label>
            <div class="fx-actions">
              <button type="button" class="btn sm primary" :disabled="globalKeyBusy || !globalKeyInput.trim()" @click="saveGlobalKey">保存</button>
              <button type="button" class="btn sm" :disabled="globalKeyBusy || !globalKeyHas" @click="clearGlobalKey">清除</button>
            </div>
            <p v-if="globalKeyHint" class="cache-time">{{ globalKeyHint }}</p>
            <p class="hint">Key 是查询公开数据的调用凭证，不是登录凭证，填一次即对所有账号生效，加密保存在本机。个别账号需要单独的 Key 时，可在编辑账号里填写覆盖。</p>
          </div>
          <div v-else-if="settingsTab === 'appearance'" class="stack">
            <p class="hint">为你的个人面板换上喜欢的背景图。图片保存在本机配置目录，不上传、不联网。支持 PNG / JPEG / 静态 WebP，单张不超过 16 MB。</p>
            <div class="wp-actions">
              <button type="button" class="btn sm" @click="pickWallpaper"><Icon name="image" :size="14" /> 选择壁纸</button>
              <button type="button" class="btn sm" :disabled="!wallpaper.file" @click="removeWallpaper"><Icon name="trash" :size="14" /> 清除壁纸</button>
            </div>
            <p v-if="wpError" class="cache-time">{{ wpError }}</p>
            <template v-if="wallpaper.file">
              <label class="check-row">
                <input type="checkbox" :checked="wallpaper.enabled" @change="setEnabled($event.target.checked)" />
                显示背景图
              </label>
              <label class="wp-field">填充方式
                <select :value="wallpaper.fillMode" :disabled="!wallpaper.enabled" @change="setFillMode($event.target.value)">
                  <option value="cover">铺满（裁切边缘）</option>
                  <option value="contain">适应（完整显示）</option>
                  <option value="center">原尺寸居中</option>
                  <option value="tile">平铺</option>
                </select>
              </label>
              <label class="wp-slider">遮罩浓度 {{ Math.round(wallpaper.mask * 100) }}%
                <input type="range" min="0" max="100" step="2" :value="Math.round(wallpaper.mask * 100)" :disabled="!wallpaper.enabled" @input="setMask($event.target.value / 100)" />
              </label>
              <label class="wp-slider">面板不透明度 {{ Math.round(wallpaper.panel * 100) }}%
                <input type="range" min="15" max="100" step="5" :value="Math.round(wallpaper.panel * 100)" :disabled="!wallpaper.enabled" @input="setPanel($event.target.value / 100)" />
              </label>
              <label class="wp-slider">背景模糊 {{ wallpaper.blur }}px
                <input type="range" min="0" max="20" step="1" :value="wallpaper.blur" :disabled="!wallpaper.enabled" @input="setBlur($event.target.value)" />
              </label>
              <p class="hint">文字看不清时提高遮罩浓度或面板不透明度；两者都跟随当前主题色，深色主题下变暗、浅色主题下变亮。</p>
            </template>
          </div>
          <div v-else-if="settingsTab === 'monitor'" class="stack">
            <label class="check"><input v-model="monitor.enabled" type="checkbox" @change="persistMonitor" /> 启用监控（仅对开启了折扣监控的账号轮询）</label>
            <div class="inline-fields">
              <label class="min-pt">间隔(分钟) <input v-model.number="monitor.intervalMinutes" type="number" min="5" @change="persistMonitor" /></label>
              <label class="min-pt">折扣阈值(%) <input v-model.number="monitor.minDiscount" type="number" min="1" max="90" @change="persistMonitor" /></label>
            </div>
            <p class="hint">关闭总开关后不会轮询。降价达阈值时发送 Windows 桌面通知，点击通知可打开商店页。</p>
          </div>
          <div v-else-if="settingsTab === 'proxy'" class="stack">
            <p class="hint">Steam 接口与汇率共用同一出口。默认读 Windows 系统代理，仅保存在本机。</p>
            <label class="check-row">
              <input type="checkbox" v-model="net.enabled" @change="saveNetwork({ quiet: true })" />
              启用代理
            </label>
            <div class="proxy-modes">
              <label><input type="radio" value="system" v-model="net.mode" @change="saveNetwork({ quiet: true })" /> 使用系统代理</label>
              <label><input type="radio" value="custom" v-model="net.mode" @change="saveNetwork({ quiet: true })" /> 手动自定义代理</label>
              <label><input type="radio" value="direct" v-model="net.mode" @change="saveNetwork({ quiet: true })" /> 不使用代理（直连）</label>
            </div>
            <label v-if="net.mode === 'custom'" class="proxy-url-row">
              代理地址
              <input
                v-model="net.proxyUrl"
                type="text"
                class="proxy-url"
                placeholder="http://127.0.0.1:7890 或 socks5://127.0.0.1:7890"
                @blur="saveNetwork({ quiet: true })"
              />
            </label>
            <span v-if="netError" class="error">{{ netError }}</span>
            <label class="timeout-row">
              请求超时
              <input v-model.number="net.timeoutSec" type="number" min="10" max="60" step="1" @change="saveNetwork({ quiet: true })" />
              秒（10–60）
            </label>
            <div class="fx-actions">
              <button type="button" class="btn sm" :disabled="netBusy" @click="saveNetwork()">保存代理设置</button>
              <button type="button" class="btn sm primary" :disabled="netBusy" @click="testProxy">
                {{ netBusy ? '测试中…' : '测试代理连接' }}
              </button>
            </div>
            <p v-if="netHint" class="cache-time">{{ netHint }}</p>
          </div>
          <div v-else-if="settingsTab === 'steampy'" class="stack">
            <p class="cache-time">{{ pyHas ? '本机已保存 token' : '尚未填写 token' }}</p>
            <label class="field">
              SteamPy token
              <input
                v-model="pyToken"
                type="password"
                autocomplete="off"
                :placeholder="pyHas ? '留空则测试已保存的 token；输入新值后可先测试再保存' : '粘贴 bbsToken / accesstoken'"
              />
              <span class="field-hint">在 steampy.com 登录后，复制 Cookie 中的 bbsToken（与请求头 accesstoken 同值）。</span>
            </label>
            <div class="fx-actions">
              <button type="button" class="btn sm primary" :disabled="pyBusy || !pyToken.trim()" @click="savePyToken">保存</button>
              <button type="button" class="btn sm" :disabled="pyBusy || (!pyToken.trim() && !pyHas)" @click="testPyToken">
                {{ pyBusy ? '测试中…' : '测试连接' }}
              </button>
              <button type="button" class="btn sm" :disabled="pyBusy || !pyHas" @click="clearPyToken">清除</button>
            </div>
            <p v-if="pyHint" class="cache-time">{{ pyHint }}</p>
            <p class="hint">测试只验证、不保存，通过后再点保存。明文不落盘：本机用 Windows DPAPI 加密写入 steampy.json，不进入账号备份，页面也不回显。货架与详情每次实时请求，不缓存。</p>
          </div>
          <div v-else-if="settingsTab === 'fx'" class="stack">
            <p class="hint">填写「1 外币 ≈ 人民币」。接口失败时用此处或 12 小时内缓存。不上传账号数据。</p>
            <div v-if="visibleFxCurrencies.length" class="fx-grid">
              <label v-for="c in visibleFxCurrencies" :key="c">
                1 {{ c }} =
                <input v-model="manualDraft[c]" type="number" min="0" step="0.0001" />
                CNY
              </label>
            </div>
            <p v-else class="hint">添加外区账号后将显示对应货币汇率</p>
            <div class="fx-actions">
              <button type="button" class="btn sm" :disabled="fxBusy" @click="onRefreshFx">刷新公开汇率</button>
              <button type="button" class="btn sm primary" :disabled="fxBusy" @click="onSaveManual">保存手动汇率</button>
            </div>
            <p class="cache-time">来源 {{ ratesMeta.source || '—' }} · 更新 {{ ratesMeta.updatedAt || '尚未拉取' }}</p>
          </div>
          <div v-else class="stack">
            <p class="hint">按类型清理本机缓存。游戏名默认保留。清页面查询后，家庭共享需重新查询各账号库存。成人商店计入「商店浏览」。</p>
            <div class="cache-groups">
              <div v-for="g in CACHE_GROUPS" :key="g.id" class="cache-group">
                <h4>{{ g.label }}</h4>
                <div class="cache-grid">
                  <label v-for="k in g.kinds" :key="k.key" class="check-row">
                    <input v-model="cachePick[k.key]" type="checkbox" />
                    {{ k.label }}（{{ cacheStats[k.key] || 0 }}）
                  </label>
                </div>
              </div>
            </div>
            <div class="fx-actions">
              <button type="button" class="btn sm" :disabled="cacheBusy || !canClearCache" @click="onClearCache">
                {{ cacheBusy ? '清理中…' : '清理所选缓存' }}
              </button>
            </div>
          </div>
        </div>
      </section>
    </div>

    <section v-if="egg.pinned" class="card egg-dock">
      <header class="card-head">
        <h3>本机统计与实验功能</h3>
        <button type="button" class="link" @click="hideEggDock">从本页隐藏</button>
      </header>
      <p class="hint">连点侧栏作者名 10 次可再次打开浮动面板。隐藏后实验菜单开关仍保留。</p>
      <EggLabPanel embedded :accounts="accounts" />
    </section>

    <Teleport to="body">
      <div v-if="accountModalOpen" class="modal-backdrop" @click.self="closeAccountModal">
        <div class="modal modal-wide">
          <header class="modal-head">
            <h3>{{ title }}</h3>
            <button type="button" class="close-btn" @click="closeAccountModal">×</button>
          </header>

          <div v-if="!isEditing && localAvailable" class="tabs modal-tabs" role="tablist">
            <button type="button" class="tab" :class="{ on: accountTab === 'import' }" @click="accountTab = 'import'">从本机 Steam 导入</button>
            <button type="button" class="tab" :class="{ on: accountTab === 'manual' }" @click="accountTab = 'manual'">手动输入</button>
          </div>

          <div v-if="!isEditing && accountTab === 'import'" class="modal-body">
            <ul v-if="localAccounts.length" class="local-list">
              <li v-for="a in localAccounts" :key="a.steamId" class="local-row" :class="{ off: a.alreadyAdded }">
                <label class="local-item">
                  <input
                    type="checkbox"
                    :disabled="a.alreadyAdded"
                    :checked="localPicked.includes(a.steamId)"
                    @change="toggleLocalPick(a.steamId)"
                  />
                  <span class="local-text">
                    <span class="local-name">{{ a.personaName || a.accountName }}</span>
                    <span class="local-sub">{{ a.accountName }} · {{ a.steamId }}</span>
                  </span>
                </label>
                <span v-if="a.alreadyAdded" class="chip">已添加</span>
                <RegionSelect
                  v-else
                  compact
                  :model-value="localRegions[a.steamId] || 'CN'"
                  @update:modelValue="setLocalRegion(a.steamId, $event)"
                />
              </li>
            </ul>
            <p v-else-if="localBusy" class="field-hint">正在读取本机 Steam 登录记录…</p>
            <p class="field-hint">只读取本机 Steam 的登录记录文件，不会启动 Steam，也不涉及密码。Steam 不在本机保存账号商店地区，请自行选择。</p>
            <p v-if="fieldErrors.general" class="error">{{ fieldErrors.general }}</p>
          </div>

          <form v-else class="modal-body field-group" @submit.prevent="submit">
            <a v-if="!globalKeyHas" class="key-banner" href="#" @click.prevent="openKeyPage">
              <span class="key-icon"><Icon name="key" :size="22" /></span>
              <div>
                <strong>申请 Steam Web API Key</strong>
                <p>前往 Steam 开发者页面申请（需登录 Steam）</p>
              </div>
              <span class="key-arrow"><Icon name="arrow-right" :size="18" /></span>
            </a>
            <label class="field">
              备注名称（可选）
              <input v-model="form.label" type="text" placeholder="例如：主号 / 小号" :class="{ invalid: fieldErrors.label }" />
              <span v-if="fieldErrors.label" class="field-error">{{ fieldErrors.label }}</span>
            </label>
            <label class="field">
              SteamID64 / 自定义 ID
              <span class="row">
                <input v-model="form.steamId" type="text" placeholder="76561198xxxxxxxx 或自定义 URL 名" :class="{ invalid: fieldErrors.steamId }" />
                <button
                  v-if="form.steamId.trim() && !/^\d{17}$/.test(form.steamId.trim())"
                  type="button"
                  class="btn"
                  :disabled="loading"
                  @click="resolveVanity"
                >解析</button>
              </span>
              <span v-if="fieldErrors.steamId" class="field-error">{{ fieldErrors.steamId }}</span>
            </label>
            <RegionSelect v-model="form.region" />
            <label class="field">
              Web API Key{{ isEditing || globalKeyHas ? '（可选）' : '' }}
              <input
                v-model="form.webKey"
                type="password"
                :placeholder="webKeyPlaceholder"
                autocomplete="off"
                :class="{ invalid: fieldErrors.webKey }"
              />
              <span v-if="fieldErrors.webKey" class="field-error">{{ fieldErrors.webKey }}</span>
              <span class="field-hint">{{ globalKeyHas ? '已配置全局 Key，留空即可；填写则仅对本账号生效。' : '首次填写会保存为全局 Key，以后添加账号无需再填。' }}</span>
            </label>
            <p v-if="fieldErrors.general" class="error">{{ fieldErrors.general }}</p>
          </form>

          <footer class="modal-foot">
            <button type="button" class="btn" @click="closeAccountModal">取消</button>
            <button
              v-if="!isEditing && accountTab === 'import'"
              type="button"
              class="btn primary"
              :disabled="loading || !localPicked.length"
              @click="confirmImportLocal"
            >{{ loading ? '导入中…' : `导入所选（${localPicked.length}）` }}</button>
            <button v-else type="button" class="btn primary" :disabled="loading" @click="submit">
              {{ loading ? '保存中…' : (isEditing ? '保存修改' : '添加账号') }}
            </button>
          </footer>
        </div>
      </div>
    </Teleport>

    <Teleport to="body">
      <div v-if="exportOpen" class="modal-backdrop" @click.self="closeExportModal">
        <div class="modal">
          <header class="modal-head">
            <h3>导出账号备份</h3>
            <button type="button" class="close-btn" @click="closeExportModal">×</button>
          </header>
          <div class="modal-body">
            <p>Web API Key 会用密码加随机盐加密后写入文件，导入时需要同一密码。</p>
            <label class="modal-field">
              备份密码
              <input v-model="backupPassword" type="password" autocomplete="new-password" placeholder="至少 6 位" @keyup.enter="confirmExport" />
            </label>
            <label class="modal-field">
              确认密码
              <input v-model="backupPassword2" type="password" autocomplete="new-password" placeholder="再输入一次" @keyup.enter="confirmExport" />
            </label>
            <p v-if="backupPassError" class="field-error">{{ backupPassError }}</p>
          </div>
          <footer class="modal-foot">
            <button type="button" class="btn" @click="closeExportModal">取消</button>
            <button type="button" class="btn primary" :disabled="loading" @click="confirmExport">导出</button>
          </footer>
        </div>
      </div>
    </Teleport>

    <Teleport to="body">
      <div v-if="importOpen" class="modal-backdrop" @click.self="closeImportModal">
        <div class="modal">
          <header class="modal-head">
            <h3>导入账号备份</h3>
            <button type="button" class="close-btn" @click="closeImportModal">×</button>
          </header>
          <div class="modal-body">
            <p>请选择导入方式。替换全部会清空现有账号，属于高危操作。</p>
            <label class="modal-field">
              备份密码
              <input v-model="backupPassword" type="password" autocomplete="off" placeholder="加密备份必填，旧版明文备份可留空" />
            </label>
          </div>
          <footer class="modal-foot">
            <button type="button" class="btn" @click="closeImportModal">取消</button>
            <button type="button" class="btn" :disabled="loading" @click="doImport(true)">合并导入</button>
            <button type="button" class="btn danger" :disabled="loading" @click="doImport(false)">替换全部</button>
          </footer>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
  padding-bottom: 8px;
}

.card {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  box-shadow: var(--shadow);
  min-width: 0;
}

.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  padding: 14px 16px 12px;
  border-bottom: 1px solid var(--border);
}

.card-title { display: flex; align-items: center; gap: 10px; min-width: 0; }
.card-head h3 { font-size: 14px; font-weight: 700; }
.count { font-size: 12px; color: var(--muted); }
.toolbar { display: flex; flex-wrap: wrap; gap: 8px; }

.work-stack {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.list-card { overflow: hidden; }
.list-card :deep(.empty-state),
.list-card :deep(.empty) { padding: 28px 16px; }

.table-wrap { overflow: auto; }

.acc-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}

.acc-table th,
.acc-table td {
  padding: 7px 10px;
  text-align: left;
  border-bottom: 1px solid var(--border);
  vertical-align: middle;
  white-space: nowrap;
}

.acc-table th {
  background: var(--thead-bg);
  font-weight: 600;
  color: var(--muted);
  font-size: 11px;
  position: sticky;
  top: 0;
  z-index: 1;
}

.acc-table tbody tr { cursor: pointer; }
.acc-table tbody tr:hover { background: var(--row-hover); }
.acc-table tbody tr:nth-child(even) { background: var(--surface-2); }
.acc-table tbody tr:nth-child(even):hover { background: var(--row-hover); }
.acc-table tbody tr.active { background: var(--accent-soft); }
.acc-table tbody tr.selected { box-shadow: inset 3px 0 0 var(--accent); }
.acc-table tbody tr:last-child td { border-bottom: none; }

.col-check { width: 36px; text-align: center; }
.col-check input { cursor: pointer; }
.col-actions { width: 1%; }

.acc-actions { display: flex; align-items: center; gap: 4px; }

.acc-name-row { display: flex; align-items: center; gap: 8px; min-width: 0; }
.acc-name {
  font-weight: 600;
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 180px;
}

.sid {
  font-family: var(--mono);
  font-size: 11px;
  color: var(--muted);
}

.num {
  font-variant-numeric: tabular-nums;
  font-family: var(--mono);
  font-size: 12px;
  color: var(--text);
  text-align: right;
}

.acc-table th.num { text-align: right; }

.current-badge {
  font-size: 10px;
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--accent);
  color: #fff;
  font-weight: 600;
}

.region-badge {
  font-size: 10px;
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--surface-2);
  border: 1px solid var(--border);
  font-family: var(--mono);
  color: var(--muted);
  font-weight: 600;
}

.cache-time { font-size: 11px; color: var(--muted); white-space: nowrap; }

.tag {
  background: var(--danger-soft);
  border-color: transparent;
  color: var(--danger);
}
.tag .tag-ico { margin-top: -1px; }

.tag.ok { background: var(--success-soft); color: var(--success); }

.icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface);
  line-height: 1;
  color: var(--muted);
  transition: background 0.15s, color 0.15s, border-color 0.15s;
}

.icon-btn:hover:not(:disabled) {
  background: var(--accent-soft);
  color: var(--accent);
  border-color: var(--accent);
}

.icon-btn.danger:hover:not(:disabled) {
  background: var(--danger-soft);
  color: var(--danger);
  border-color: var(--danger);
}

.icon-btn.on { background: var(--accent-soft); color: var(--accent); border-color: var(--accent); }

.tabs {
  display: flex;
  gap: 0;
  border-bottom: 1px solid var(--border);
  padding: 0 8px;
}

.tab {
  padding: 10px 12px;
  font-size: 13px;
  color: var(--muted);
  border-bottom: 2px solid transparent;
  margin-bottom: -1px;
}

.tab.on { color: var(--accent); font-weight: 600; border-bottom-color: var(--accent); }

.tab-body { padding: 14px 16px 16px; }
.stack { display: flex; flex-direction: column; gap: 10px; }
/* 设置面板的输入框不随卡片拉通，避免宽屏下一条长空白条 */
.stack .field { max-width: 460px; }
.stack .key-banner { max-width: 620px; }
.inline-fields { display: flex; flex-wrap: wrap; gap: 12px; }
.cache-groups { display: flex; flex-direction: column; gap: 12px; }
.cache-group h4 {
  margin: 0 0 6px;
  font-size: 11px;
  font-weight: 700;
  color: var(--muted);
}
.cache-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 6px 12px;
}

.wp-actions { display: flex; flex-wrap: wrap; gap: 8px; }
.wp-field { display: flex; flex-direction: column; gap: 4px; font-size: 12px; color: var(--muted); }
.wp-field select { max-width: 220px; }
.wp-slider { display: flex; flex-direction: column; gap: 4px; font-size: 12px; color: var(--muted); }
.wp-slider input[type="range"] { width: 100%; accent-color: var(--accent); }
.wp-slider input[type="range"]:disabled { opacity: 0.5; }
.check { display: flex; align-items: center; gap: 6px; font-size: 12px; }
.min-pt { display: flex; align-items: center; gap: 8px; font-size: 12px; color: var(--muted); }
.min-pt input { width: 72px; padding: 4px 8px; border: 1px solid var(--border); border-radius: 6px; }

.modal-backdrop {
  position: fixed; inset: 0; background: rgba(0,0,0,.45); display: grid; place-items: center; z-index: 110;
}
.modal { width: min(420px, 92vw); background: var(--surface); border-radius: 12px; border: 1px solid var(--border); }
.modal-wide { width: min(520px, 94vw); }
.modal-tabs { padding: 0 18px; }
.modal-body.field-group { color: var(--text); }

.local-list {
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: var(--sp-1);
  margin-bottom: var(--sp-3);
  max-height: 260px;
  overflow: auto;
}
.local-row {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  padding: var(--sp-2);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}
.local-row:hover { border-color: var(--accent); }
.local-row.off { opacity: 0.6; }
.local-row.off:hover { border-color: var(--border); }
/* 地区下拉不能被 label 包住，否则点它会连带切换勾选 */
.local-item {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  flex: 1;
  min-width: 0;
  cursor: pointer;
}
.local-row.off .local-item { cursor: default; }
.local-row :deep(.region-select.compact) { min-width: 0; }
.local-row :deep(.region-select select) { min-width: 116px; }
.local-text { display: flex; flex-direction: column; gap: 2px; min-width: 0; flex: 1; }
.local-name { font-size: var(--fs-base); font-weight: 600; color: var(--text); }
.local-sub { font-family: var(--mono); font-size: var(--fs-xs); color: var(--muted); }
.modal-head { display: flex; justify-content: space-between; align-items: center; padding: 16px 18px 8px; }
.modal-body { padding: 0 18px 16px; font-size: 13px; color: var(--muted); line-height: 1.6; }
.modal-field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-top: 12px;
  font-size: 12px;
  font-weight: 600;
  color: var(--muted);
}
.modal-field input {
  padding: 9px 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  font-size: 13px;
}
.modal-foot { display: flex; justify-content: flex-end; gap: 8px; padding: 14px 18px; border-top: 1px solid var(--border); }
.close-btn { font-size: 22px; opacity: .6; }
.key-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  margin-top: 14px;
  background: var(--accent-soft);
  border: 1px solid var(--border);
  border-radius: 8px;
  text-decoration: none;
  color: var(--accent);
  font-size: 12px;
  font-weight: 600;
}

.key-banner:hover {
  border-color: var(--accent);
  background: var(--accent-soft);
}

.key-icon { display: inline-flex; color: var(--accent); }
.key-banner strong { font-size: 13px; display: block; }
.key-banner p { font-size: 11px; color: var(--muted); margin-top: 2px; }
.key-arrow { margin-left: auto; display: inline-flex; color: var(--accent); }

.form { display: flex; flex-direction: column; gap: 12px; }

.form label {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--muted);
}

.form input.invalid { border-color: var(--danger); }

.field-error {
  font-size: 11px;
  color: var(--danger);
  font-weight: 400;
}

.row { display: flex; gap: 8px; }
.row input { flex: 1; }

.error { color: var(--danger); font-size: 12px; }

.hint {
  font-size: 12px;
  color: var(--muted);
  line-height: 1.5;
}

.egg-dock { padding: 0 16px 12px; }
.egg-dock .card-head { margin: 0 -16px 8px; }
.egg-dock .hint { margin-bottom: 8px; }

.fx-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}
.fx-grid label {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  color: var(--muted);
}
.fx-grid input { width: 88px; }
.fx-actions { display: flex; gap: 8px; flex-wrap: wrap; }
.check-row,
.timeout-row,
.proxy-url-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: var(--muted);
}
.proxy-modes {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 12px;
}
.proxy-modes label { display: flex; align-items: center; gap: 6px; }
.proxy-url {
  flex: 1;
  min-width: 0;
  padding: 6px 8px;
  border: 1px solid var(--border);
  border-radius: 6px;
  font-size: 12px;
  font-family: var(--mono);
}
.timeout-row input {
  width: 64px;
  padding: 4px 6px;
  border: 1px solid var(--border);
  border-radius: 6px;
}

.link {
  font-size: 12px;
  color: var(--accent);
  padding: 0;
  background: none;
  border: none;
}
@media (max-width: 1100px) {
}
</style>
