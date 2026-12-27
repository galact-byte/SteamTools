<script setup>
import { SETTINGS_TABS } from '../utils/journal.js'
import SettingsLeaves from './SettingsLeaves.vue'
import { validateSteamId64 } from '../utils/steamIdList.js'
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
import { egg, setEggPinned } from '../utils/egg.js'
import { normalizeRegion, regionShort, currencyForRegion, FX_CURRENCY_ORDER } from '../utils/regions.js'
import { fxEnabled, fxUnify, setFxEnabled, setFxUnify, fxManual, fxMeta, fxRates, loadFxRates, refreshFxRates, saveFxManual } from '../composables/useFx.js'
import { frontendQueryCount, clearFrontendCaches } from '../utils/cacheClear.js'

const ratesMeta = fxMeta

const props = defineProps({ section: { type: String, default: 'accounts' } })
const emit = defineEmits(['changed', 'toast', 'navigate-compare', 'monitor-changed', 'caches-cleared', 'section-change'])
const confirm = useAppConfirm()
const escapeTick = useEscapeTick()

const accounts = ref([])
const activeId = ref('')
const detailId = ref('')
const active = computed(() => accounts.value.find(a => a.id === activeId.value))
const detail = computed(() => accounts.value.find(a => a.id === detailId.value) || active.value || accounts.value[0])
watch(activeId, () => { detailId.value = '' })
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

const editorOpen = computed(() => accountModalOpen.value || exportOpen.value || importOpen.value)
const editorHeading = ref(null)
let editorTrigger = null
let localRequest = 0

watch(editorOpen, open => {
  if (open) editorTrigger = document.activeElement
}, { flush: 'sync' })
watch(editorHeading, heading => heading?.focus(), { flush: 'post' })
watch([editorOpen, loading], async ([open, pending]) => {
  if (open || pending || !editorTrigger) return
  await nextTick()
  editorTrigger?.focus()
  editorTrigger = null
})

function closeEditor() {
  closeAccountModal()
  importOpen.value = false
  exportOpen.value = false
  resetBackupSecrets()
}
watch(() => props.section, closeEditor)
watch(escapeTick, () => {
  if (editorOpen.value) return closeEditor()
  selectedIds.value = []
})

const isEditing = computed(() => !!editingId.value)
const title = computed(() => {
  if (exportOpen.value) return '导出账号备份'
  if (importOpen.value) return '导入账号备份'
  if (isEditing.value) return '编辑账号'
  return accountTab.value === 'import' ? '本机导入' : '添加账号'
})
watch(() => [form.value.steamId, form.value.webKey], () => { fieldErrors.value.webKey = '' })
const webKeyPlaceholder = computed(() => {
  if (isEditing.value) return '留空则不修改'
  return globalKeyHas.value ? '留空则使用全局 Key' : '使用 17 位 SteamID64 可留空'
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

async function openAccountModal(tab) {
  resetForm()
  accountModalOpen.value = true
  accountTab.value = tab
  localAvailable.value = false
  localAccounts.value = []
  await loadLocalAccounts()
}

function closeAccountModal() {
  localRequest++
  localBusy.value = false
  accountModalOpen.value = false
  resetForm()
  localPicked.value = []
  localRegions.value = {}
}

async function loadLocalAccounts() {
  const request = ++localRequest
  localBusy.value = true
  localPicked.value = []
  try {
    const r = await ListLocalSteamAccounts()
    if (request !== localRequest) return
    localAvailable.value = !!r?.available
    localMessage.value = r?.message || ''
    localAccounts.value = r?.accounts || []
    localPicked.value = localAccounts.value.filter(a => !a.alreadyAdded).map(a => a.steamId)
    // 本机 Steam 不记录商店地区，统一以默认区打底，由用户在列表里逐个改
    localRegions.value = Object.fromEntries(localAccounts.value.map(a => [a.steamId, 'CN']))
  } catch (e) {
    if (request !== localRequest) return
    // 探测失败不弹错：导入只是加速路径，手动输入始终可用
    localAvailable.value = false
    localMessage.value = e?.message || String(e)
    localAccounts.value = []
  } finally {
    if (request === localRequest) {
      localBusy.value = false
      if (!localAvailable.value) accountTab.value = 'manual'
    }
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
  if (!isEditing.value && !form.value.webKey.trim() && !globalKeyHas.value && !validateSteamId64(form.value.steamId.trim()).valid) {
    fieldErrors.value.webKey = '解析自定义 ID 需先填写 Web Key'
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
  if (!v || validateSteamId64(v).valid) return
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
    await nextTick()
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
const pyToken = ref('')
const pyHas = ref(false)
const pyBusy = ref(false)
const pyHint = ref('')
const cacheStats = ref({
  store: 0, wishlist: 0, review: 0, genre: 0, failClass: 0, query: 0, browse: 0,
  news: 0, charts: 0, humble: 0, hikari: 0, steamgal: 0, dlsite: 0, bannedgames: 0,
})
const settingsTab = computed(() => SETTINGS_TABS.find(t => t.id === props.section)?.id)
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
  bannedgames: true,
})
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
      { key: 'bannedgames', label: '封禁下架' },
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
  <div :class="settingsTab ? 'settings-host' : 'leaf-pair'">
    <template v-if="!settingsTab">
    <section class="leaf" :inert="editorOpen || undefined">
      <header class="leaf-head"><h1>切换账号</h1><Icon name="users" :size="24" /></header>
      <div class="leaf-body">
        <EmptyState v-if="!accounts.length" title="暂无账号" description="在右页添加账号、从本机导入或恢复备份" />
        <div v-for="a in accounts" :key="a.id" class="account-line">
          <input type="checkbox" :aria-label="`勾选 ${a.label || a.steamId}`" :checked="selectedIds.includes(a.id)" @change="toggleSelect(a.id)" />
          <div class="leaf-lines">
            <button type="button" :class="{ marked: a.id === activeId }" :disabled="loading"
              :aria-current="a.id === activeId ? 'true' : undefined" :title="a.id === activeId ? '查看当前账号' : '设为当前账号'"
              @click="a.id === activeId ? detailId = a.id : setActive(a.id)">
              <Icon name="user" :size="18" /><strong>{{ a.label || a.steamId }}</strong>
              <span v-if="a.id === activeId">当前</span><span v-else-if="a.cachedAt">{{ a.gameCount ?? 0 }} 款</span>
            </button>
          </div>
          <button type="button" class="btn ghost" :aria-pressed="detail?.id === a.id" :aria-label="`管理 ${a.label || a.steamId}`" @click="detailId = a.id">管理</button>
        </div>
      </div>
      <footer class="leaf-foot account-actions" v-if="accounts.length">
        <label class="check"><input type="checkbox" :checked="allSelected" :indeterminate.prop="someSelected" @change="toggleSelectAll" />全选（{{ selectedIds.length }}/{{ accounts.length }}）</label>
        <button type="button" class="btn sm" :disabled="loading || !canCompare" title="请勾选至少 2 个账号" @click="goCompare('compare')">比对</button>
        <button type="button" class="btn sm" :disabled="loading || !canInspect" title="请勾选至少一个账号" @click="goCompare('inspect')">巡检</button>
      </footer>
    </section>
    <section v-show="!editorOpen" class="leaf">
      <header class="leaf-head"><h2>账号管理</h2><Icon name="settings" :size="24" /></header>
      <div class="leaf-body">
        <div class="account-actions">
          <button type="button" class="btn ghost" :disabled="loading" @click="openAccountModal('manual')">添加账号</button>
          <button type="button" class="btn ghost" :disabled="loading" @click="openAccountModal('import')">本机导入</button>
        </div>
        <template v-if="detail">
          <div class="account-summary">
            <div>{{ detail.id === activeId ? '当前账号' : '管理账号' }}<strong>{{ detail.label || detail.steamId }}</strong></div>
            <div><code>{{ detail.steamId }}</code><span>{{ regionShort(detail.region) }} · {{ detail.hasWebKey ? '已保存密钥' : '缺密钥' }}</span></div>
            <div v-if="detail.cachedAt">{{ detail.level ?? 0 }} 级 · {{ detail.gameCount ?? 0 }} 款游戏<span>缓存于 {{ formatCachedAt(detail.cachedAt) }}</span></div>
            <div v-else>未缓存</div>
          </div>
          <div class="account-actions">
            <button type="button" class="btn ghost" :disabled="loading" @click="startEdit(detail)">编辑账号</button>
            <button type="button" class="btn ghost" :disabled="loading" @click="refreshCache(detail.id)">刷新缓存</button>
            <button type="button" class="btn ghost" :disabled="loading" @click="remove(detail.id)">移出手账</button>
            <label class="check"><input type="checkbox" :checked="monitor.accountIds.includes(detail.id)" :disabled="loading" @change="toggleMonitorAccount(detail.id)" />监控愿望单折扣</label>
          </div>
        </template>
        <div class="account-actions">
          <button type="button" class="btn ghost" :disabled="loading" @click="exportBackup">备份账号</button>
          <button type="button" class="btn ghost" :disabled="loading" @click="importBackup">恢复备份</button>
          <button type="button" class="btn ghost" :disabled="loading" @click="exportErrorLog">导出日志</button>
        </div>
        <div v-if="egg.pinned" class="account-actions">
          <button type="button" class="btn ghost" @click="emit('section-change', 'lab')">实验室 〉</button>
          <button type="button" class="btn ghost" title="保留已启用的实验功能" @click="hideEggDock">从本页隐藏</button>
        </div>
      </div>
      <footer class="leaf-foot"><button type="button" class="btn ghost" @click="emit('section-change', 'appearance')">设置 〉</button></footer>
    </section>
    </template>
  <SettingsLeaves v-if="settingsTab" :section="settingsTab" :tabs="SETTINGS_TABS" :account-label="active?.label || active?.steamId" @section-change="emit('section-change', $event)">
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
            <label class="check"><input type="checkbox" :checked="fxEnabled" @change="setFxEnabled($event.target.checked)" />显示参考汇率</label>
            <label class="check"><input type="checkbox" :checked="fxUnify" @change="setFxUnify($event.target.checked)" />统一币种</label>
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
  </SettingsLeaves>

    <section v-else-if="editorOpen" class="leaf account-editor" aria-labelledby="editor-title">
      <header class="leaf-head">
        <h2 id="editor-title" ref="editorHeading" tabindex="-1">{{ title }}</h2>
        <button type="button" class="btn ghost" @click="closeEditor">返回账号管理</button>
      </header>
      <template v-if="accountModalOpen">
          <div v-if="!isEditing && localAvailable" class="tabs" role="group" aria-label="添加方式">
            <button type="button" class="tab" :aria-pressed="accountTab === 'import'" :class="{ on: accountTab === 'import' }" @click="accountTab = 'import'">从本机 Steam 导入</button>
            <button type="button" class="tab" :aria-pressed="accountTab === 'manual'" :class="{ on: accountTab === 'manual' }" @click="accountTab = 'manual'">手动输入</button>
          </div>

          <div v-if="!isEditing && accountTab === 'import'" class="leaf-body">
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
                    <span v-if="a.accountName && a.personaName && a.accountName !== a.personaName" class="local-sub">{{ a.accountName }}</span>
                    <span class="local-sub">{{ a.steamId }}</span>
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

          <form v-else class="leaf-body field-group" @submit.prevent="submit">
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
                  v-if="form.steamId.trim() && !validateSteamId64(form.steamId.trim()).valid"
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
              Web API Key{{ isEditing || globalKeyHas || validateSteamId64(form.steamId.trim()).valid ? '（可选）' : '（解析自定义 ID 时必填）' }}
              <input
                v-model="form.webKey"
                type="password"
                :placeholder="webKeyPlaceholder"
                autocomplete="off"
                :class="{ invalid: fieldErrors.webKey }"
              />
              <span v-if="fieldErrors.webKey" role="alert" class="field-error">{{ fieldErrors.webKey }}</span>
              <span class="field-hint">{{ globalKeyHas ? '已配置全局 Key，留空即可；填写则仅对本账号生效。' : '首次填写会保存为全局 Key，以后添加账号无需再填。' }}</span>
            </label>
            <p v-if="fieldErrors.general" class="error">{{ fieldErrors.general }}</p>
          </form>

          <footer class="leaf-foot">
            <button type="button" class="btn" @click="closeEditor">取消</button>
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
      </template>
      <template v-else-if="exportOpen">
          <div class="leaf-body">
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
          <footer class="leaf-foot">
            <button type="button" class="btn" @click="closeEditor">取消</button>
            <button type="button" class="btn primary" :disabled="loading" @click="confirmExport">导出</button>
          </footer>
      </template>
      <template v-else>
          <div class="leaf-body">
            <p>请选择导入方式。替换全部会清空现有账号，属于高危操作。</p>
            <label class="modal-field">
              备份密码
              <input v-model="backupPassword" type="password" autocomplete="off" placeholder="加密备份必填，旧版明文备份可留空" />
            </label>
          </div>
          <footer class="leaf-foot">
            <button type="button" class="btn" @click="closeEditor">取消</button>
            <button type="button" class="btn" :disabled="loading" @click="doImport(true)">合并导入</button>
            <button type="button" class="btn danger" :disabled="loading" @click="doImport(false)">替换全部</button>
          </footer>
      </template>
    </section>
  </div>
</template>

<style scoped>
.account-line { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: center; gap: 8px; }
.account-line .leaf-lines button { display: flex; gap: 8px; align-items: center; width: 100%; min-height: 44px; }
.account-line strong { flex: 1; text-align: left; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.account-line [aria-pressed="true"] { text-decoration: underline; }
.account-summary { display: grid; gap: 8px; padding-block: 14px; overflow-wrap: anywhere; }
.account-summary > div { display: flex; justify-content: space-between; flex-wrap: wrap; gap: 4px 10px; }
.account-summary > div:not(:first-child), .cache-time { font-size: clamp(13.5px, calc(var(--unit) * 1.22), 15.5px); color: var(--muted); line-height: 1.5; }
.account-actions { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.leaf-body .account-actions { border-block-end: 1px solid var(--line); padding-block: 10px; }
.leaf-body .account-actions + .account-actions { padding-block-start: 12px; }
.account-actions button.ghost { color: var(--page-accent); padding-inline: 6px; font-size: clamp(14.5px, calc(var(--unit) * 1.32), 17px); }
.account-actions .check { font-size: clamp(14px, calc(var(--unit) * 1.26), 16px); }
.stack { padding-block: 12px; overflow-wrap: anywhere; }

.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  padding: 14px 16px 12px;
  border-bottom: 1px solid var(--border);
}

.card-head h3 { font-size: 15.5px; font-weight: 700; }

.tabs {
  display: flex;
  gap: 0;
  border-bottom: 1px solid var(--border);
  padding: 0 8px;
}

.tab {
  padding: 10px 12px;
  font-size: 14.5px;
  color: var(--muted);
  border-bottom: 2px solid transparent;
  margin-bottom: -1px;
}

.tab.on { color: var(--accent); font-weight: 600; border-bottom-color: var(--accent); }

.stack { display: flex; flex-direction: column; gap: 12px; }
/* 设置面板的输入框不随卡片拉通，避免宽屏下一条长空白条 */
.stack .field { max-width: 460px; }
.stack .key-banner { max-width: 620px; }
.inline-fields { display: flex; flex-wrap: wrap; gap: 12px; }
.cache-groups { display: flex; flex-direction: column; gap: 12px; }
.cache-group h4 {
  margin: 0 0 6px;
  font-size: 13px;
  font-weight: 700;
  color: var(--muted);
}
.cache-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 156px), 1fr));
  gap: 8px 12px;
}

.wp-actions { display: flex; flex-wrap: wrap; gap: 8px; }
.wp-field { display: flex; flex-direction: column; gap: 4px; font-size: 13.5px; color: var(--muted); }
.wp-field select { max-width: 220px; }
.wp-slider { display: flex; flex-direction: column; gap: 4px; font-size: 13.5px; color: var(--muted); }
.wp-slider input[type="range"] { width: 100%; accent-color: var(--accent); }
.wp-slider input[type="range"]:disabled { opacity: 0.5; }
.check { display: flex; align-items: center; gap: 6px; font-size: 14px; }
.min-pt { display: flex; align-items: center; gap: 8px; font-size: 14px; color: var(--muted); }
.min-pt input { width: 76px; padding: 4px 8px; border: 1px solid var(--border); border-radius: 6px; }

.settings-host { display: contents; }
.account-editor .leaf-body { font-size: 14.5px; line-height: 1.6; padding: 4px; }
.account-editor .leaf-foot { justify-content: flex-end; gap: 8px; flex-wrap: wrap; }
.account-editor button { min-height: 44px; }
.account-editor input { min-width: 0; }
.account-editor .field-group > * { flex-shrink: 0; }

.local-list {
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: var(--sp-1);
  margin-bottom: var(--sp-3);
  padding: 0;
}
.local-row {
  display: flex;
  flex-wrap: wrap;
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
  flex: 1 1 164px;
  min-width: 0;
  cursor: pointer;
}
.local-row.off .local-item { cursor: default; }
.local-row :deep(.region-select.compact) { min-width: 0; }
.local-row :deep(.region-select select) { min-width: 116px; }
.local-text { display: flex; flex-direction: column; gap: 2px; min-width: 0; flex: 1; }
.local-name { font-size: var(--fs-base); font-weight: 600; color: var(--text); }
.local-sub { font-family: var(--mono); font-size: var(--fs-xs); color: var(--muted); }
.modal-field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-top: 12px;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--muted);
}
.modal-field input {
  padding: 9px 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  font-size: 14.5px;
}
.key-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
  margin-top: 14px;
  background: var(--accent-soft);
  border: 1px solid var(--border);
  border-radius: 8px;
  text-decoration: none;
  color: var(--accent);
  font-size: 13.5px;
  font-weight: 600;
}

.key-banner:hover {
  border-color: var(--accent);
  background: var(--accent-soft);
}

.key-icon { display: inline-flex; color: var(--accent); }
.key-banner strong { font-size: 14.5px; display: block; }
.key-banner p { font-size: 12.5px; color: var(--muted); margin-top: 2px; }
.key-arrow { margin-left: auto; display: inline-flex; color: var(--accent); }

.form { display: flex; flex-direction: column; gap: 12px; }

.form label {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--muted);
}

.form input.invalid { border-color: var(--danger); }

.field-error {
  font-size: 12.5px;
  color: var(--danger);
  font-weight: 400;
}

.row { display: flex; gap: 8px; }
.row input { flex: 1; }

.error { color: var(--danger); font-size: 13.5px; }

.hint {
  font-size: 13.5px;
  color: var(--muted);
  line-height: 1.55;
}


.fx-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 196px), 1fr));
  gap: 8px;
}
.fx-grid label {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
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
  font-size: 13.5px;
  color: var(--muted);
}
.proxy-modes {
  display: flex;
  flex-direction: column;
  gap: 8px;
  font-size: 14px;
}
.proxy-modes label { display: flex; align-items: center; gap: 6px; }
.proxy-url {
  flex: 1;
  min-width: 0;
  padding: 6px 8px;
  border: 1px solid var(--border);
  border-radius: 6px;
  font-size: 13.5px;
  font-family: var(--mono);
}
.timeout-row input {
  width: 68px;
  padding: 4px 6px;
  border: 1px solid var(--border);
  border-radius: 6px;
}

.link {
  font-size: 13.5px;
  color: var(--accent);
  padding: 0;
  background: none;
  border: none;
}

</style>
