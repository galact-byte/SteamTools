<script setup>
import { ref, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import {
  ExportOwnedGamesFromResultJSON,
  ExportOwnedGamesFromResultCSV,
} from '../../wailsjs/go/main/App'
import { isPrivateError } from '../utils/errorMapper.js'
import { logExport, logApp } from '../utils/errorLog.js'
import {
  ownedGenreJob,
  ensureGenreHooks,
  peekGenreCache,
  primaryGenre,
  genresOf,
  allGenreLabels,
  isGenreFailed,
  recOf,
} from '../utils/genreEnrich.js'
import { readSnapshots, diffSnapshots } from '../utils/librarySnapshots.js'
import { LAST_PLAYED_BUCKETS, PLAYTIME_BUCKETS, lastPlayedText, matchLastPlayed, matchUnplayedFree, matchUnplayedPaid, matchReviewTier } from '../utils/libraryStats.js'
import {
  readShowStorePref,
  writeShowStorePref,
  readShowReviewsPref,
  writeShowReviewsPref,
  realAppName,
  unnamedAppLabel,
} from '../utils/storePrices.js'
import {
  ownedStoreJob,
  ownedReviewJob,
  ensureOwnedEnrichHooks,
  refreshOneStore,
  refreshOneReview,
  overlayOwnedGame,
  storeItemOf,
  reviewItemOf,
  gamesForOwnedExport,
} from '../utils/ownedEnrich.js'
import { enqueueStoreTask, enqueueReviewTask, enqueueGenreTask } from '../utils/enrichTasks.js'
import { rememberGameNames } from '../utils/gameNameIndex.js'
import { familySharedGames, accountExtraCcs, uniqueAppIds, storeCcByAppId } from '../utils/familyLibrary.js'
import { catalogGroupsFromAccounts, pairCountOfGroups } from '../utils/storeCatalog.js'
import { formatAccountSelectLabel } from '../utils/accountCaption.js'
import { regionShort, storeCC } from '../utils/regions.js'
import { enrichIgnore, isIgnored, isIgnoredAny, unignoreApp, globalIgnoreAccount } from '../utils/enrichIgnore.js'
import { failKindOf, REGION_LABEL, NODATA_LABEL, REGION_TIP, NODATA_TIP, FETCH_FAIL_LABEL } from '../utils/failKind.js'
import {
  PRICE_COMPARE_MAX,
  PRICE_COMPARE_CC_MAX,
  accountRegions,
  selectFiltered,
  headerSelected,
  headerSelectTitle,
  readExtraCcs,
  writeExtraCcs,
  availableExtraCcs,
  mergeCompareCcs,
  compareRegionShort,
  extraCcFits,
  extraCcSlots,
} from '../utils/priceCompare.js'
import {
  runPriceCompare,
  compareBlockReason,
  resetPriceCompare,
} from '../utils/priceCompareJob.js'
import { steampyMatchJob, runSteampyMatch, cancelSteampyMatch, steampyHasToken, refreshSteampyToken } from '../utils/steampyMatch.js'
import { pyOff, pyPriceProps } from '../utils/steampy.js'
import { useVirtualList } from '../composables/useVirtualList.js'
import EmptyState from './EmptyState.vue'
import AppIdLink from './AppIdLink.vue'
import ExportPicker from './ExportPicker.vue'
import PriceText from './PriceText.vue'
import ProgressBar from './ProgressBar.vue'
import PriceComparePanel from './PriceComparePanel.vue'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
  steamId: { type: String, default: '' },
  accountId: { type: String, default: '' },
  region: { type: String, default: 'CN' },
  focus: { type: Object, default: null },
  accounts: { type: Array, default: () => [] },
})

const emit = defineEmits(['toast'])

const hideDLC = ref(false)
const onlyDLC = ref(false)
const hideZeroFree = ref(false)
const showStore = ref(readShowStorePref())
const showReviews = ref(readShowReviewsPref())
const onlyDiscounted = ref(false)
const onlyHighReviews = ref(false)
const minPlaytime = ref(0)
const maxPlaytime = ref(null)
const recentlyPlayedDays = ref(0)
const lastPlayedBucket = ref('')
const highlightAppId = ref(0)
const search = ref('')
const sortKey = ref('playtimeForever')
const sortDir = ref('desc')
const genreFilter = ref('')
const unplayedFree = ref(false)
const unplayedPaid = ref(false)
const reviewTierFilter = ref('')
const exportOpen = ref(false)
const histExportOpen = ref(false)
const histOpen = ref(false)
const snapA = ref(0)
const snapB = ref(1)
const snapshots = ref([])
const libTab = ref('owned')
const ctxMenu = ref(null)
const selected = ref(new Set())
const extraCcs = ref(readExtraCcs())
let largeStoreHinted = false
let largeReviewHinted = false
let largeGenreHinted = false

const rawGames = computed(() => props.result?.games || [])
const familyRaw = computed(() =>
  familySharedGames(props.accountId, rawGames.value, props.accounts)
)
const sourceRaw = computed(() => libTab.value === 'family' ? familyRaw.value : rawGames.value)
const accountCC = computed(() => storeCC(props.region || 'CN'))
const storeCcMap = computed(() =>
  storeCcByAppId(rawGames.value, familyRaw.value, props.accounts, props.region || 'CN')
)
const games = computed(() => {
  const ccMap = storeCcMap.value
  return sourceRaw.value.map(g =>
    overlayOwnedGame(g, showStore.value, showReviews.value, ccMap[g.appId] || accountCC.value)
  )
})
const histDiff = computed(() => {
  const list = snapshots.value
  if (!list[snapA.value] || !list[snapB.value]) return { added: [], removed: [] }
  const older = list[snapA.value]
  const newer = list[snapB.value]
  const [a, b] = new Date(older.at) <= new Date(newer.at) ? [older, newer] : [newer, older]
  return diffSnapshots(a, b)
})

const allGenres = computed(() => {
  void ownedGenreJob.map
  return allGenreLabels(sourceRaw.value.map(g => g.appId))
})

const filteredGames = computed(() => {
  let list = games.value
  if (unplayedFree.value) list = list.filter(matchUnplayedFree)
  if (unplayedPaid.value) list = list.filter(matchUnplayedPaid)
  if (reviewTierFilter.value) list = list.filter(g => matchReviewTier(g, reviewTierFilter.value))
  if (onlyDLC.value) list = list.filter(g => !!g.parentAppId)
  else if (hideDLC.value) list = list.filter(g => !g.parentAppId)
  if (hideZeroFree.value) list = list.filter(g => !(g.isFree && !(g.playtimeForever > 0)))
  if (minPlaytime.value > 0) list = list.filter(g => g.playtimeForever >= minPlaytime.value)
  if (maxPlaytime.value != null && maxPlaytime.value > 0) {
    list = list.filter(g => (g.playtimeForever || 0) < maxPlaytime.value)
  }
  if (lastPlayedBucket.value) {
    const bucket = LAST_PLAYED_BUCKETS.find(b => b.id === lastPlayedBucket.value)
    if (bucket) list = list.filter(g => matchLastPlayed(g, bucket))
  } else if (recentlyPlayedDays.value > 0) {
    const cutoff = Math.floor(Date.now() / 1000) - recentlyPlayedDays.value * 86400
    list = list.filter(g => g.rtimeLastPlayed >= cutoff)
  }
  if (genreFilter.value) {
    list = list.filter(g => genresOf(g.appId).includes(genreFilter.value))
  }
  if (showStore.value && onlyDiscounted.value) {
    list = list.filter(g => !!g.isDiscounted && !g.priceFailed && !g.unsupported)
  }
  if (showReviews.value && onlyHighReviews.value) {
    list = list.filter(g => (g.reviewRate || 0) >= 80 && !g.reviewFailed)
  }
  const q = search.value.trim().toLowerCase()
  if (q) {
    list = list.filter(g =>
      String(g.name || '').toLowerCase().includes(q) || String(g.appId).includes(q)
    )
  }
  const key = sortKey.value
  const dir = sortDir.value === 'asc' ? 1 : -1
  return [...list].sort((a, b) => {
    const va = sortValue(a, key)
    const vb = sortValue(b, key)
    if (va == null && vb == null) return 0
    if (va == null) return 1
    if (vb == null) return -1
    if (typeof va === 'number' && typeof vb === 'number') return (va - vb) * dir
    return String(va).localeCompare(String(vb), 'zh-CN') * dir
  })
})

const {
  scrollRef: tableWrapRef,
  slice: windowGames,
  start: virtStart,
  padTop,
  padBottom,
  onScroll: onTableScroll,
  scrollToIndex,
  scrollToTop,
} = useVirtualList(filteredGames, { rowHeight: 52, overscan: 12 })
const colCount = computed(() => {
  let n = 6
  if (libTab.value === 'family') n += 1
  if (showStore.value) n += 1
  if (steampyHasToken.value) n += 1
  if (showReviews.value) n += 2
  return n
})
const selectedCount = computed(() => selected.value.size)
const accountCcs = computed(() => accountRegions(props.accounts))
const extraChoices = computed(() => availableExtraCcs(accountCcs.value))
const compareCcs = computed(() => mergeCompareCcs(accountCcs.value, extraCcs.value))
const headerOn = computed(() => headerSelected(selected.value, filteredGames.value))
const headerIndet = computed(() => selectedCount.value > 0 && !headerOn.value)
const headerTitle = computed(() => headerSelectTitle(filteredGames.value))
const compareHint = computed(() => compareBlockReason(selectedCount.value, compareCcs.value.length))
const extraSlotLeft = computed(() => extraCcSlots(accountCcs.value))
const selectedGames = computed(() => {
  const ids = selected.value
  const list = []
  const seen = new Set()
  for (const g of filteredGames.value) {
    const id = Number(g.appId)
    if (!ids.has(id) || seen.has(id)) continue
    list.push(g)
    seen.add(id)
  }
  for (const g of games.value) {
    const id = Number(g.appId)
    if (!ids.has(id) || seen.has(id)) continue
    list.push(g)
  }
  return list
})

function sortValue(g, key) {
  if (key === 'reviewRate') return Number.isFinite(g.reviewRate) ? g.reviewRate : -1
  if (key === 'totalReviews') return g.totalReviews || 0
  if (key === 'priceCents') {
    if (g.isFree) return 0
    if (g.priceFailed || g.unsupported) return null
    return g.priceCents || 0
  }
  if (key === 'discountPercent') return g.discountPercent || 0
  return g[key]
}

const histRows = computed(() => [
  ...histDiff.value.added.map(g => ({ ...g, change: '新增' })),
  ...histDiff.value.removed.map(g => ({ ...g, change: '移除' })),
])
const histFields = [
  { key: 'change', label: '变化' },
  { key: 'name', label: '游戏名' },
  { key: 'appId', label: 'AppID' },
]
const exportRows = computed(() => gamesForOwnedExport(filteredGames.value, {
  showStore: showStore.value,
  showReviews: showReviews.value,
  region: props.region || 'CN',
}).map(r => ({ ...r, ownerText: ownerText(r) })))
const exportFields = computed(() => {
  const fields = [
    { key: 'name', label: '游戏名' },
    { key: 'appId', label: 'AppID' },
    { key: 'playtimeForever', label: '时长(分钟)', accessor: r => r.playtimeForever },
    { key: 'lastPlayed', label: '上次游玩' },
    { key: 'region', label: '区服' },
    { key: 'tags', label: '标签', accessor: r => isGenreFailed(r.appId) ? '' : (genresOf(r.appId).join(', ') || '') },
  ]
  if (libTab.value === 'family') fields.push({ key: 'ownerText', label: '拥有者' })
  if (showStore.value) {
    fields.push(
      { key: 'price', label: '当前价格', accessor: r => r.priceFailed ? '' : (r.price || '') },
      { key: 'initialPrice', label: '原价', accessor: r => r.priceFailed ? '' : (r.initialPrice || '') },
      { key: 'discountPercent', label: '折扣率', accessor: r => r.discountPercent ? `-${r.discountPercent}%` : '' },
      { key: 'currency', label: '货币' },
      { key: 'storeCachedAt', label: '商店缓存时间' },
    )
  }
  if (showReviews.value) {
    fields.push(
      { key: 'totalReviews', label: '总评测数' },
      { key: 'positivePercent', label: '好评率' },
      { key: 'totalPositive', label: '好评数' },
      { key: 'totalNegative', label: '差评数' },
      { key: 'reviewCachedAt', label: '评测缓存时间' },
    )
  }
  return fields
})

let skipScrollReset = false
watch(() => [
  search.value, sortKey.value, sortDir.value, hideDLC.value, onlyDLC.value, hideZeroFree.value,
  minPlaytime.value, maxPlaytime.value, recentlyPlayedDays.value, lastPlayedBucket.value,
  genreFilter.value, onlyDiscounted.value, onlyHighReviews.value, libTab.value,
  unplayedFree.value, unplayedPaid.value, reviewTierFilter.value,
], () => {
  if (skipScrollReset) return
  nextTick(scrollToTop)
})

function maybeLargeHint(count, kind) {
  if (count < 500) return
  if (kind === 'store' && largeStoreHinted) return
  if (kind === 'review' && largeReviewHinted) return
  if (kind === 'genre' && largeGenreHinted) return
  if (kind === 'store') largeStoreHinted = true
  else if (kind === 'review') largeReviewHinted = true
  else if (kind === 'genre') largeGenreHinted = true
  emit('toast', '游戏数量较多，补全预计耗时1-2分钟，请耐心等待')
}

function enrichAppIds() {
  return uniqueAppIds([rawGames.value, familyRaw.value])
}

function enrichOpts(extra = {}) {
  return {
    extraCcs: accountExtraCcs(props.accounts),
    familyIds: familyRaw.value.map(g => g.appId),
    ccById: storeCcMap.value,
    accounts: props.accounts,
    ...extra,
  }
}

function startStore(opts = {}) {
  if (!showStore.value) return
  const ids = enrichAppIds()
  if (!ids.length) return
  maybeLargeHint(pairCountOfGroups(catalogGroupsFromAccounts(props.accounts)) || ids.length, 'store')
  enqueueStoreTask(props.accountId, ids, props.region || 'CN', enrichOpts({ silent: !!opts.silent }))
}

function startReviews(opts = {}) {
  if (!showReviews.value) return
  const ids = enrichAppIds()
  if (!ids.length) return
  maybeLargeHint(pairCountOfGroups(catalogGroupsFromAccounts(props.accounts)) || ids.length, 'review')
  enqueueReviewTask(props.accountId, ids, props.region || 'CN', enrichOpts({ silent: !!opts.silent }))
}

watch(hideDLC, (on) => {
  if (on) onlyDLC.value = false
})

watch(showStore, (on) => {
  writeShowStorePref(on)
  if (on) startStore()
  else onlyDiscounted.value = false
})

watch(showReviews, (on) => {
  writeShowReviewsPref(on)
  if (on) startReviews()
  else onlyHighReviews.value = false
})

watch(() => props.region, () => {
  if (showStore.value) startStore({ silent: true })
  if (showReviews.value) startReviews({ silent: true })
})

watch(() => props.steamId, () => {
  snapshots.value = readSnapshots(props.steamId)
}, { immediate: true })

watch(() => props.result, () => {
  const list = props.result?.games || []
  rememberGameNames(list)
  selected.value = new Set()
  resetPriceCompare()
  if (!list.length) return
  rememberGameNames(familyRaw.value)
  peekGenreCache(enrichAppIds(), props.region || 'CN')
  if (showStore.value) startStore({ silent: true })
  if (showReviews.value) startReviews({ silent: true })
}, { immediate: true })

watch(() => props.accountId, () => {
  selected.value = new Set()
  resetPriceCompare()
})

function onDocClick() {
  ctxMenu.value = null
}

onMounted(() => {
  ensureOwnedEnrichHooks()
  ensureGenreHooks()
  refreshSteampyToken()
  document.addEventListener('click', onDocClick)
})
onUnmounted(() => {
  document.removeEventListener('click', onDocClick)
})

function startGenres() {
  const ids = enrichAppIds()
  if (!ids.length) {
    logApp('warn', 'owned', '游戏标签', '开始补全游戏标签，共0个游戏编号')
    return
  }
  maybeLargeHint(ids.length, 'genre')
  if (!showStore.value) {
    showStore.value = true
    return
  }
  enqueueGenreTask(props.accountId, ids, props.region || 'CN', enrichOpts())
}

function ownerLabel(o) {
  const acc = props.accounts.find(a => a.id === o.accountId || a.steamId === o.steamId)
  if (acc) return formatAccountSelectLabel(acc, props.accounts)
  if (o.name) return o.name
  return o.label || o.steamId || ''
}

function ownerText(g) {
  return (g.owners || []).map(o => ownerLabel(o)).join('、')
}

function applyFocus(f) {
  if (!f) return
  skipScrollReset = true
  hideDLC.value = false
  onlyDLC.value = !!f.dlcOnly
  hideZeroFree.value = false
  onlyDiscounted.value = !!f.discountOnly
  onlyHighReviews.value = false
  minPlaytime.value = f.minPlaytime || 0
  maxPlaytime.value = f.maxPlaytime == null ? null : f.maxPlaytime
  recentlyPlayedDays.value = 0
  lastPlayedBucket.value = f.lastPlayedBucket || ''
  genreFilter.value = f.genre || ''
  unplayedFree.value = !!f.unplayedFree
  unplayedPaid.value = !!f.unplayedPaid
  reviewTierFilter.value = f.reviewTier || ''
  search.value = f.search || (f.appId ? String(f.appId) : '')
  highlightAppId.value = f.appId || 0
  if (f.showStore || f.discountOnly || f.unplayedFree || f.unplayedPaid) showStore.value = true
  if (f.showReviews || f.reviewTier) showReviews.value = true
  nextTick(() => {
    skipScrollReset = false
    if (!f.appId) {
      scrollToTop()
      return
    }
    const idx = filteredGames.value.findIndex(g => g.appId === f.appId)
    if (idx >= 0) scrollToIndex(idx)
    else scrollToTop()
  })
}

watch(() => props.focus, (f) => applyFocus(f), { deep: true, immediate: true })

watch(recentlyPlayedDays, (days) => {
  if (days > 0) lastPlayedBucket.value = ''
})

function playtimeBucketHit() {
  const min = minPlaytime.value || 0
  const max = maxPlaytime.value
  return PLAYTIME_BUCKETS.find(b => {
    const maxMatch = b.max === Infinity ? !(max > 0) : max === b.max
    return b.min === min && maxMatch
  }) || null
}

const filterChips = computed(() => {
  const chips = []
  if (onlyDLC.value) chips.push({ id: 'dlcOnly', label: '仅追加内容' })
  else if (hideDLC.value) chips.push({ id: 'hideDLC', label: '过滤追加内容' })
  if (hideZeroFree.value) chips.push({ id: 'hideZeroFree', label: '过滤未玩过的免费游戏' })
  const bucket = playtimeBucketHit()
  if (bucket) {
    chips.push({ id: 'playtimeBucket', label: `时长 ${bucket.label}` })
  } else if (!(minPlaytime.value > 0) && maxPlaytime.value === 1) {
    if (!unplayedFree.value && !unplayedPaid.value) {
      chips.push({ id: 'maxPlaytime', label: '未玩过' })
    }
  } else {
    if (minPlaytime.value > 0) chips.push({ id: 'minPlaytime', label: `最低时长 ${minPlaytime.value} 分钟` })
    if (maxPlaytime.value != null && maxPlaytime.value > 0) {
      chips.push({ id: 'maxPlaytime', label: `最长不足 ${formatPlaytime(maxPlaytime.value)}` })
    }
  }
  if (lastPlayedBucket.value) {
    const lp = LAST_PLAYED_BUCKETS.find(b => b.id === lastPlayedBucket.value)
    chips.push({ id: 'lastPlayedBucket', label: `上次游玩：${lp?.label || lastPlayedBucket.value}` })
  } else if (recentlyPlayedDays.value > 0) {
    chips.push({ id: 'recentlyPlayedDays', label: `最近 ${recentlyPlayedDays.value} 天游玩` })
  }
  if (genreFilter.value) chips.push({ id: 'genre', label: `标签：${genreFilter.value}` })
  if (unplayedFree.value) chips.push({ id: 'unplayedFree', label: '未玩过的免费游戏' })
  if (unplayedPaid.value) chips.push({ id: 'unplayedPaid', label: '未玩过的付费游戏' })
  if (reviewTierFilter.value) chips.push({ id: 'reviewTier', label: `评测：${reviewTierFilter.value}` })
  if (onlyDiscounted.value) chips.push({ id: 'discount', label: '仅折扣' })
  if (onlyHighReviews.value) chips.push({ id: 'highReviews', label: '好评率≥80%' })
  const q = search.value.trim()
  if (q) chips.push({ id: 'search', label: `搜索：${q}` })
  return chips
})

function clearChip(id) {
  if (id === 'dlcOnly') onlyDLC.value = false
  else if (id === 'hideDLC') hideDLC.value = false
  else if (id === 'hideZeroFree') hideZeroFree.value = false
  else if (id === 'playtimeBucket') {
    minPlaytime.value = 0
    maxPlaytime.value = null
  } else if (id === 'minPlaytime') minPlaytime.value = 0
  else if (id === 'maxPlaytime') maxPlaytime.value = null
  else if (id === 'lastPlayedBucket') lastPlayedBucket.value = ''
  else if (id === 'recentlyPlayedDays') recentlyPlayedDays.value = 0
  else if (id === 'genre') genreFilter.value = ''
  else if (id === 'unplayedFree') unplayedFree.value = false
  else if (id === 'unplayedPaid') unplayedPaid.value = false
  else if (id === 'reviewTier') reviewTierFilter.value = ''
  else if (id === 'discount') onlyDiscounted.value = false
  else if (id === 'highReviews') onlyHighReviews.value = false
  else if (id === 'search') {
    search.value = ''
    highlightAppId.value = 0
  }
}

function clearFilters() {
  hideDLC.value = false
  onlyDLC.value = false
  hideZeroFree.value = false
  onlyDiscounted.value = false
  onlyHighReviews.value = false
  minPlaytime.value = 0
  maxPlaytime.value = null
  recentlyPlayedDays.value = 0
  lastPlayedBucket.value = ''
  genreFilter.value = ''
  unplayedFree.value = false
  unplayedPaid.value = false
  reviewTierFilter.value = ''
  search.value = ''
  highlightAppId.value = 0
}

function toggleSort(key) {
  if (sortKey.value === key) sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  else {
    sortKey.value = key
    sortDir.value = ['playtimeForever', 'appId', 'totalReviews', 'discountPercent', 'reviewRate'].includes(key)
      ? 'desc'
      : 'asc'
  }
}
function sortMark(key) {
  if (sortKey.value !== key) return ''
  return sortDir.value === 'asc' ? ' ↑' : ' ↓'
}
function formatPlaytime(minutes) {
  if (!minutes) return '0 分钟'
  const h = Math.floor(minutes / 60)
  const m = minutes % 60
  if (h === 0) return `${m} 分钟`
  return `${h} 小时 ${m} 分钟`
}
function iconURL(appId, hash) {
  if (!hash) return ''
  return `https://media.steampowered.com/steamcommunity/public/images/apps/${appId}/${hash}.jpg`
}
function tagsTitle(id) {
  if (genreIgnored(id)) return '已忽略补全'
  const rec = recOf(id)
  const kind = failKindOf(rec)
  if (kind === 'region') return REGION_TIP
  if (kind === 'nodata') return NODATA_TIP
  if (isGenreFailed(id)) return rec?.failReason || FETCH_FAIL_LABEL
  return genresOf(id).join('、')
}
function tagChips(id, max = 2) {
  const all = genresOf(id)
  return { shown: all.slice(0, max), more: Math.max(0, all.length - max) }
}
function reviewTip(g) {
  if (reviewIgnored(g) || reviewKind(g) || reviewPending(g) || g.reviewFailed) return ''
  return `好评 ${g.totalPositive || 0} · 差评 ${g.totalNegative || 0}`
}
function rateClass(n) {
  if (n >= 80) return 'good'
  if (n >= 50) return 'mid'
  if (n >= 0) return 'bad'
  return ''
}
function storePending(g) {
  const cc = storeCcMap.value[g.appId] || accountCC.value
  return showStore.value && ownedStoreJob.busy && !storeItemOf(g.appId, cc)
}
function reviewPending(g) {
  const cc = storeCcMap.value[g.appId] || accountCC.value
  return showReviews.value && ownedReviewJob.busy && !reviewItemOf(g.appId, cc)
}
function genrePending(id) {
  return (ownedGenreJob.busy || ownedStoreJob.busy) && !recOf(id)
}
function gameCc(g) {
  return storeCcMap.value[g.appId] || accountCC.value
}
function isIgnoredHere(type, appId, cc) {
  return isIgnored(type, appId, props.accountId) || isIgnored(type, appId, globalIgnoreAccount(cc))
}
function genreIgnored(id) {
  void enrichIgnore.rev
  const cc = storeCcMap.value[id] || accountCC.value
  if (!isIgnoredHere('genre', id, cc)) return false
  return genrePending(id) || isGenreFailed(id) || !primaryGenre(id)
}
function storeIgnored(g) {
  void enrichIgnore.rev
  if (!isIgnoredHere('store', g.appId, gameCc(g))) return false
  return storePending(g) || g.priceFailed || g.unsupported || (!g.price && !g.isFree)
}
function reviewIgnored(g) {
  void enrichIgnore.rev
  if (!isIgnoredHere('review', g.appId, gameCc(g))) return false
  return reviewPending(g) || g.reviewFailed || failKindOf({ failKind: g.reviewFailKind, failReason: g.reviewFailReason })
}
function rowIgnored(g) {
  void enrichIgnore.rev
  const cc = gameCc(g)
  return isIgnoredAny(g.appId, props.accountId) || isIgnoredAny(g.appId, globalIgnoreAccount(cc))
}
function storeKind(g) {
  return failKindOf({ failKind: g.storeFailKind, failReason: g.storeFailReason, unsupported: g.unsupported })
}
function reviewKind(g) {
  return failKindOf({ failKind: g.reviewFailKind, failReason: g.reviewFailReason })
}
function genreKind(id) {
  return failKindOf(recOf(id))
}
function rowRegionLocked(g) {
  return storeKind(g) === 'region' || reviewKind(g) === 'region' || genreKind(g.appId) === 'region'
}

function isPicked(id) {
  return selected.value.has(Number(id))
}

function clearSelected() {
  selected.value = new Set()
}

function onRowCheck(id, ev) {
  const n = Number(id)
  const on = !!ev?.target?.checked
  const next = new Set(selected.value)
  if (on) {
    if (next.size >= PRICE_COMPARE_MAX && !next.has(n)) {
      ev.target.checked = false
      emit('toast', `最多对照 ${PRICE_COMPARE_MAX} 款`)
      return
    }
    next.add(n)
  } else {
    next.delete(n)
  }
  selected.value = next
}

function onHeaderCheck(ev) {
  if (ev?.target?.checked) selected.value = selectFiltered(filteredGames.value)
  else clearSelected()
}

function extraOn(cc) {
  return extraCcs.value.includes(cc)
}

function extraBlocked(cc) {
  return !extraCcFits(accountCcs.value, extraCcs.value, cc)
}

function onExtraCheck(cc, ev) {
  const on = !!ev?.target?.checked
  if (!on) {
    extraCcs.value = writeExtraCcs(extraCcs.value.filter(c => c !== cc))
    return
  }
  if (!extraCcFits(accountCcs.value, extraCcs.value, cc)) {
    ev.target.checked = false
    emit('toast', `最多对照 ${PRICE_COMPARE_CC_MAX} 个区服（账号区已占 ${accountCcs.value.length} 个）`)
    return
  }
  extraCcs.value = writeExtraCcs([...extraCcs.value, cc])
}

async function startCompare() {
  const reason = compareHint.value
  if (reason) {
    emit('toast', reason)
    return
  }
  await runPriceCompare({
    games: selectedGames.value,
    ccs: compareCcs.value,
    accountCc: accountCC.value,
    force: false,
  })
}

async function startCdkMatch() {
  if (!steampyHasToken.value) {
    emit('toast', '请先在账号管理填写 SteamPy token')
    return
  }
  if (!selectedCount.value) {
    emit('toast', '请先勾选游戏')
    return
  }
  if (steampyMatchJob.busy) return
  await runSteampyMatch(selectedGames.value)
  if (steampyMatchJob.error) emit('toast', steampyMatchJob.error)
}

function cdkOf(g) {
  return steampyMatchJob.map[Number(g.appId)]
}

function onRowContext(e, g) {
  e.preventDefault()
  ctxMenu.value = { x: e.clientX, y: e.clientY, appId: g.appId, name: g.name, ignored: rowIgnored(g) }
}

function toastFn(msg) {
  emit('toast', msg)
}

function refreshStoreOne() {
  const id = ctxMenu.value?.appId
  ctxMenu.value = null
  if (!id) return
  showStore.value = true
  refreshOneStore(id, storeCcMap.value[id] || props.region || 'CN', toastFn)
}

function refreshReviewOne() {
  const id = ctxMenu.value?.appId
  ctxMenu.value = null
  if (!id) return
  showReviews.value = true
  refreshOneReview(id, props.region || 'CN', toastFn)
}

function unignoreOne() {
  const id = ctxMenu.value?.appId
  ctxMenu.value = null
  if (!id) return
  if (unignoreApp(id, props.accountId)) emit('toast', '已取消忽略')
}

function exportPayload() {
  const games = exportRows.value
  return {
    ...props.result,
    games,
    count: games.length,
    region: props.region || 'CN',
    exportedAt: new Date().toISOString(),
    includeStore: showStore.value,
    includeReviews: showReviews.value,
  }
}

async function exportJSON() {
  if (!filteredGames.value.length) return
  try {
    const path = await ExportOwnedGamesFromResultJSON(exportPayload())
    if (path) {
      logExport('owned', 'JSON', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('owned', 'JSON', false, e)
    emit('toast', e?.message || String(e))
  }
}
async function exportCSV() {
  if (!filteredGames.value.length) return
  try {
    const path = await ExportOwnedGamesFromResultCSV(exportPayload())
    if (path) {
      logExport('owned', 'CSV', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('owned', 'CSV', false, e)
    emit('toast', e?.message || String(e))
  }
}
</script>

<template>
  <div class="panel fill-viewport">
    <div v-if="loading && !result" class="loading-wrap">
      <div v-for="i in 6" :key="i" class="skeleton-row skeleton" />
    </div>
    <EmptyState v-else-if="error && !result" title="查询失败" :description="error" :private="isPrivateError(error)" />
    <EmptyState v-else-if="!result" title="尚未查询" description="选择账号后点击「查询」" />
    <template v-else>
      <div v-if="result.warning" class="info-banner">{{ result.warning }}</div>
      <div class="toolbar">
        <input v-model="search" type="search" class="search-input" placeholder="搜索游戏名 / 游戏编号" />
        <label v-if="onlyDLC" class="check"><input v-model="onlyDLC" type="checkbox" /> 仅追加内容</label>
        <label v-else class="check"><input v-model="hideDLC" type="checkbox" /> 过滤追加内容</label>
        <label class="check" title="勾选后隐藏从未玩过的免费游戏"><input v-model="hideZeroFree" type="checkbox" /> 过滤未玩过的免费游戏</label>
        <label class="min-pt">最低时长(分钟)<input v-model.number="minPlaytime" type="number" min="0" /></label>
        <label v-if="!lastPlayedBucket" class="min-pt">最近游玩(天)<input v-model.number="recentlyPlayedDays" type="number" min="0" placeholder="0=不限" /></label>
        <label class="min-pt">
          标签
          <select v-model="genreFilter" class="genre-filter">
            <option value="">全部</option>
            <option v-for="g in allGenres" :key="g" :value="g">{{ g }}</option>
          </select>
        </label>
      </div>
      <div v-if="filterChips.length" class="toolbar chips">
        <button
          v-for="c in filterChips"
          :key="c.id"
          type="button"
          class="filter-chip"
          :title="'移除：' + c.label"
          @click="clearChip(c.id)"
        >{{ c.label }} ×</button>
        <button type="button" class="btn" @click="clearFilters">清除筛选</button>
      </div>
      <div class="toolbar sub">
        <label class="check"><input v-model="showStore" type="checkbox" /> 显示商店信息</label>
        <label class="check"><input v-model="showReviews" type="checkbox" /> 显示评测数据</label>
        <label v-if="showStore" class="check"><input v-model="onlyDiscounted" type="checkbox" /> 仅折扣</label>
        <label v-if="showReviews" class="check"><input v-model="onlyHighReviews" type="checkbox" /> 好评率≥80%</label>
        <button
          type="button"
          class="btn"
          :disabled="!enrichAppIds().length"
          @click.prevent="startGenres"
        >补全价格与标签</button>
        <span v-if="sourceRaw.length && !allGenres.length && !ownedStoreJob.busy && !ownedGenreJob.busy" class="muted">勾选「显示商店信息」或点补全</span>
        <div class="export-actions">
          <button class="btn" :disabled="snapshots.length < 2" @click="histOpen = true">历史对比</button>
          <button class="btn" :disabled="!filteredGames.length" @click="exportJSON">导出 JSON</button>
          <button class="btn" :disabled="!filteredGames.length" @click="exportCSV">导出 CSV</button>
          <button class="btn" :disabled="!filteredGames.length" @click="exportOpen = true">导出 Excel</button>
        </div>
      </div>
      <div class="panel-head">
        <div class="lib-tabs">
          <button type="button" class="tab" :class="{ on: libTab === 'owned' }" @click="libTab = 'owned'">
            自己拥有 {{ rawGames.length }}
          </button>
          <button type="button" class="tab" :class="{ on: libTab === 'family' }" @click="libTab = 'family'">
            家庭共享 {{ familyRaw.length }}
          </button>
        </div>
        <span v-if="libTab === 'owned'">筛选后 {{ filteredGames.length }} 款</span>
        <span v-else>筛选后 {{ filteredGames.length }} 款</span>
      </div>
      <div v-if="steampyMatchJob.busy && steampyMatchJob.progress" class="price-progress">
        <ProgressBar
          :current="steampyMatchJob.progress.current || 0"
          :total="steampyMatchJob.progress.total || 0"
          :message="steampyMatchJob.progress.message || '正在匹配 CDK…'"
        />
      </div>
      <div v-if="filteredGames.length" class="toolbar">
        <span class="pick-count">已选 {{ selectedCount }}/{{ PRICE_COMPARE_MAX }}</span>
        <button type="button" class="btn" :disabled="!selectedCount" @click="clearSelected">清空</button>
        <button
          type="button"
          class="btn"
          :disabled="!!compareHint"
          :title="compareHint"
          @click="startCompare"
        >跨区对照</button>
        <button
          v-if="steampyHasToken"
          type="button"
          class="btn"
          :disabled="!selectedCount || steampyMatchJob.busy"
          title="勾选游戏后查询 SteamPy CDK 价"
          @click="startCdkMatch"
        >查 CDK 价</button>
        <span v-else class="muted" title="在账号管理填写 SteamPy token 后可查 CDK 价">CDK 需在账号管理填写 token</span>
        <button
          v-if="steampyMatchJob.busy"
          type="button"
          class="btn"
          @click="cancelSteampyMatch"
        >取消</button>
        <div class="extra-group">
          <span class="extra-label" title="对照会带上本机各区账号；港/美/日为额外区服">加对照区</span>
          <label
            v-for="cc in extraChoices"
            :key="cc"
            class="check extra"
            :class="{ dim: extraBlocked(cc) }"
            :title="extraBlocked(cc) ? `已满 ${PRICE_COMPARE_CC_MAX} 个区服，先取消其它加区` : `加入${compareRegionShort(cc)}对照`"
          >
            <input
              type="checkbox"
              :checked="extraOn(cc)"
              :disabled="extraBlocked(cc)"
              @change="onExtraCheck(cc, $event)"
            />
            {{ compareRegionShort(cc) }}
          </label>
          <span v-if="extraChoices.length && extraSlotLeft === 0" class="toolbar-note">账号区服已占满 {{ PRICE_COMPARE_CC_MAX }} 个名额</span>
        </div>
      </div>
      <PriceComparePanel :account-cc="accountCC" :accounts="accounts" @toast="emit('toast', $event)" />
      <div v-if="libTab === 'family' && !familyRaw.length" class="empty-state">
        <strong>暂无家庭共享游戏</strong>
        <p>家庭共享来自本机其他已添加账号的拥有游戏缓存（当前账号未拥有的部分）。请先查询其他账号的拥有游戏。</p>
      </div>
      <div v-else-if="filteredGames.length === 0" class="empty-state">
        <strong>无匹配游戏</strong>
        <p>尝试调整筛选条件</p>
      </div>
      <div v-else ref="tableWrapRef" class="table-wrap" @scroll.passive="onTableScroll">
        <table class="data-table">
          <thead>
            <tr>
              <th class="col-check">
                <input
                  type="checkbox"
                  :checked="headerOn"
                  :indeterminate.prop="headerIndet"
                  :disabled="!filteredGames.length"
                  :title="headerTitle"
                  @change="onHeaderCheck"
                />
              </th>
              <th style="width:48px"></th>
              <th class="sortable name-col" @click="toggleSort('name')">名称{{ sortMark('name') }}</th>
              <th v-if="libTab === 'family'" style="width:140px">拥有者</th>
              <th class="tags-col">标签</th>
              <th style="width:120px" class="sortable" @click="toggleSort('playtimeForever')">时长{{ sortMark('playtimeForever') }}</th>
              <th v-if="showStore" style="width:160px" class="sortable" @click="toggleSort('priceCents')">价格{{ sortMark('priceCents') }}</th>
              <th v-if="steampyHasToken" style="width:110px">CDK</th>
              <th v-if="showReviews" style="width:88px" class="sortable" @click="toggleSort('totalReviews')">总评{{ sortMark('totalReviews') }}</th>
              <th v-if="showReviews" style="width:88px" class="sortable" @click="toggleSort('reviewRate')">好评率{{ sortMark('reviewRate') }}</th>
              <th style="width:150px" class="sortable" @click="toggleSort('rtimeLastPlayed')">上次游玩{{ sortMark('rtimeLastPlayed') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="padTop" class="virt-pad" aria-hidden="true">
              <td :colspan="colCount" :style="{ height: padTop + 'px' }"></td>
            </tr>
            <tr
              v-for="(g, i) in windowGames"
              :key="g.appId"
              :data-appid="g.appId"
              :class="{ hl: highlightAppId === g.appId, even: ((virtStart + i) & 1) === 1 }"
              @contextmenu="onRowContext($event, g)"
            >
              <td class="col-check" @click.stop>
                <input type="checkbox" :checked="isPicked(g.appId)" @change="onRowCheck(g.appId, $event)" />
              </td>
              <td>
                <img v-if="g.imgIconUrl" class="game-icon" :src="iconURL(g.appId, g.imgIconUrl)" :alt="g.name" width="32" height="32" loading="lazy" decoding="async" />
              </td>
              <td class="name-cell">
                <AppIdLink plain :id="g.appId" @copied="emit('toast', `已复制游戏编号 ${$event}`)">
                  {{ realAppName(g.name) || unnamedAppLabel(g.appId) }}
                </AppIdLink>
                <span v-if="g.parentAppId" class="tag dlc">追加内容</span>
                <span v-else-if="g.isFree" class="tag free">免费</span>
                <span v-if="rowRegionLocked(g)" class="tag lock">锁区</span>
              </td>
              <td v-if="libTab === 'family'" class="muted nowrap">{{ ownerText(g) || '—' }}</td>
              <td class="tags-cell" :title="tagsTitle(g.appId) || undefined">
                <span v-if="genrePending(g.appId) && !genreIgnored(g.appId)">补全中</span>
                <span v-else-if="genreIgnored(g.appId)">—</span>
                <span v-else-if="genreKind(g.appId) === 'region'" :title="REGION_TIP">{{ REGION_LABEL }}</span>
                <span v-else-if="genreKind(g.appId) === 'nodata'" :title="NODATA_TIP">{{ NODATA_LABEL }}</span>
                <span v-else-if="isGenreFailed(g.appId)" class="fail-cell" :title="recOf(g.appId)?.failReason || FETCH_FAIL_LABEL">{{ FETCH_FAIL_LABEL }}</span>
                <span v-else-if="!genresOf(g.appId).length" class="muted">—</span>
                <span v-else class="tag-chips">
                  <span v-for="t in tagChips(g.appId).shown" :key="t" class="tag-chip">{{ t }}</span>
                  <span v-if="tagChips(g.appId).more" class="tag-more">+{{ tagChips(g.appId).more }}</span>
                </span>
              </td>
              <td class="nowrap">{{ formatPlaytime(g.playtimeForever) }}</td>
              <td v-if="showStore" class="nowrap">
                <span v-if="storePending(g) && !storeIgnored(g)" class="muted">{{ ownedStoreJob.busy ? '补全中' : '—' }}</span>
                <span v-else-if="storeIgnored(g)" class="muted" title="已忽略补全">—</span>
                <span v-else-if="storeKind(g) === 'region'" class="muted" :title="REGION_TIP">{{ REGION_LABEL }}</span>
                <span v-else-if="storeKind(g) === 'nodata'" class="muted" :title="NODATA_TIP">{{ NODATA_LABEL }}</span>
                <span v-else-if="g.unsupported" class="muted" :title="g.storeFailReason || '该区服暂不支持'">该区服暂不支持</span>
                <span v-else-if="g.priceFailed">
                  <PriceText failed :price="g.price" :price-cents="g.priceCents" :currency="g.currency" :is-free="g.isFree" />
                </span>
                <span v-else class="price-cell">
                  <PriceText
                    :price="g.price"
                    :price-cents="g.priceCents"
                    :currency="g.currency"
                    :is-free="g.isFree"
                    :low="!!g.isDiscounted"
                  />
                  <span v-if="g.isDiscounted && g.initialPrice && !g.isFree" class="strike">
                    <PriceText
                      :price="g.initialPrice"
                      :price-cents="g.initialCents"
                      :currency="g.currency"
                    />
                  </span>
                  <span v-if="g.isDiscounted && !g.priceFailed && !g.unsupported && !storeIgnored(g) && !storeKind(g)" class="disc-tag">-{{ g.discountPercent }}%</span>
                  <span v-if="g.storeFallback && g.storeCacheCc" class="tag cc" :title="'来自' + regionShort(g.storeCacheCc) + '缓存，非当前区服实时价'">{{ regionShort(g.storeCacheCc) }}</span>
                </span>
              </td>
              <td v-if="steampyHasToken">
                <span v-if="steampyMatchJob.busy && !cdkOf(g)" class="muted">匹配中</span>
                <template v-else-if="cdkOf(g)?.found">
                  <PriceText v-bind="pyPriceProps(cdkOf(g).game.keyPrice)" />
                  <span v-if="pyOff(cdkOf(g).game)" class="muted"> -{{ pyOff(cdkOf(g).game) }}%</span>
                </template>
                <span v-else-if="cdkOf(g)?.warning" class="muted">失败</span>
                <span v-else-if="cdkOf(g)" class="muted">未找到</span>
                <span v-else class="muted" title="勾选后点「查 CDK 价」">—</span>
              </td>
              <td v-if="showReviews" class="nowrap">
                <span v-if="reviewPending(g) && !reviewIgnored(g)" class="muted">{{ ownedReviewJob.busy ? '补全中' : '—' }}</span>
                <span v-else-if="reviewIgnored(g)" class="muted" title="已忽略补全">—</span>
                <span v-else-if="reviewKind(g) === 'region'" class="muted" :title="REGION_TIP">{{ REGION_LABEL }}</span>
                <span v-else-if="reviewKind(g) === 'nodata'" class="muted" :title="NODATA_TIP">{{ NODATA_LABEL }}</span>
                <span v-else-if="g.reviewFailed" class="fail-cell" :title="g.reviewFailReason || FETCH_FAIL_LABEL">{{ FETCH_FAIL_LABEL }}</span>
                <span v-else>{{ g.totalReviews || 0 }}</span>
              </td>
              <td v-if="showReviews" class="nowrap" :title="reviewTip(g) || undefined">
                <span v-if="reviewPending(g) && !reviewIgnored(g)" class="muted">{{ ownedReviewJob.busy ? '补全中' : '—' }}</span>
                <span v-else-if="reviewIgnored(g)" class="muted" title="已忽略补全">—</span>
                <span v-else-if="reviewKind(g) === 'region'" class="muted" :title="REGION_TIP">{{ REGION_LABEL }}</span>
                <span v-else-if="reviewKind(g) === 'nodata'" class="muted" :title="NODATA_TIP">{{ NODATA_LABEL }}</span>
                <span v-else-if="g.reviewFailed" class="fail-cell" :title="g.reviewFailReason || FETCH_FAIL_LABEL">{{ FETCH_FAIL_LABEL }}</span>
                <span v-else class="rate" :class="rateClass(g.reviewRate)">
                  {{ g.positivePercent || '—' }}
                  <span v-if="g.reviewFallback && g.reviewCacheCc" class="tag cc" :title="'来自' + regionShort(g.reviewCacheCc) + '缓存'">{{ regionShort(g.reviewCacheCc) }}</span>
                </span>
              </td>
              <td class="nowrap">{{ lastPlayedText(g) }}</td>
            </tr>
            <tr v-if="padBottom" class="virt-pad" aria-hidden="true">
              <td :colspan="colCount" :style="{ height: padBottom + 'px' }"></td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <ExportPicker
      :open="exportOpen"
      file-name="owned_games"
      :fields="exportFields"
      :rows="exportRows"
      @close="exportOpen = false"
      @toast="emit('toast', $event)"
    />
    <ExportPicker
      :open="histExportOpen"
      file-name="owned_history_diff"
      :fields="histFields"
      :rows="histRows"
      @close="histExportOpen = false"
      @toast="emit('toast', $event)"
    />

    <Teleport to="body">
      <div
        v-if="ctxMenu"
        class="ctx-menu"
        :style="{ left: ctxMenu.x + 'px', top: ctxMenu.y + 'px' }"
        @click.stop
      >
        <button type="button" @click="refreshStoreOne">刷新商店信息</button>
        <button type="button" @click="refreshReviewOne">刷新评测数据</button>
        <button v-if="ctxMenu.ignored" type="button" @click="unignoreOne">取消忽略</button>
      </div>
    </Teleport>

    <Teleport to="body">
      <div v-if="histOpen" class="modal-backdrop" @click.self="histOpen = false">
        <div class="modal">
          <header class="modal-head">
            <h3>游戏库历史对比</h3>
            <button type="button" class="close-btn" @click="histOpen = false">×</button>
          </header>
          <p class="hint">仅保留最近 10 次查询快照，数据只存在本机。</p>
          <div class="snap-row">
            <label>快照 A
              <select v-model.number="snapA">
                <option v-for="(s, i) in snapshots" :key="s.at" :value="i">{{ s.at }} · {{ s.appIds.length }} 款</option>
              </select>
            </label>
            <label>快照 B
              <select v-model.number="snapB">
                <option v-for="(s, i) in snapshots" :key="'b'+s.at" :value="i">{{ s.at }} · {{ s.appIds.length }} 款</option>
              </select>
            </label>
          </div>
          <div class="diff">
            <div>
              <h4>新增 {{ histDiff.added.length }}</h4>
              <ul>
                <li v-for="g in histDiff.added" :key="'a'+g.appId"><AppIdLink :id="g.appId" /> {{ g.name }}</li>
              </ul>
            </div>
            <div>
              <h4>移除 {{ histDiff.removed.length }}</h4>
              <ul>
                <li v-for="g in histDiff.removed" :key="'r'+g.appId"><AppIdLink :id="g.appId" /> {{ g.name }}</li>
              </ul>
            </div>
          </div>
          <footer class="modal-foot">
            <button type="button" class="btn" :disabled="!histRows.length" @click="histExportOpen = true">导出对比</button>
            <button type="button" class="btn" @click="histOpen = false">关闭</button>
          </footer>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.panel { display: flex; flex-direction: column; height: 100%; min-height: 0; min-width: 0; background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius); overflow: hidden; }
.toolbar { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; padding: 10px 16px; border-bottom: 1px solid var(--border); font-size: 13px; }
.toolbar.sub { padding-top: 8px; }
.toolbar.chips { padding-top: 8px; gap: 8px; }
.filter-chip {
  padding: 3px 8px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--accent-soft);
  color: var(--accent);
  font-size: 12px;
  cursor: pointer;
}
.filter-chip:hover { border-color: var(--accent); }
.search-input { min-width: 180px; flex: 1; max-width: 280px; padding: 6px 10px; border: 1px solid var(--border); border-radius: 8px; font-size: 12px; }
.check { display: flex; align-items: center; gap: 6px; cursor: pointer; }
.check.extra { display: inline-flex; font-size: 12px; font-weight: 400; color: var(--muted); }
.check.extra.dim { opacity: 0.55; cursor: not-allowed; }
.pick-count,
.extra-label,
.toolbar-note { font-size: 12px; color: var(--muted); white-space: nowrap; }
.extra-group {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-left: 4px;
  padding-left: 12px;
  border-left: 1px solid var(--border);
}
.col-check { width: 36px; text-align: center; }
.min-pt { display: flex; align-items: center; gap: 6px; font-size: 12px; color: var(--muted); }
.min-pt input, .min-pt select { width: 92px; padding: 4px 8px; border: 1px solid var(--border); border-radius: 6px; font-size: 12px; }
.min-pt select.genre-filter { width: 120px; }
.export-actions { margin-left: auto; display: flex; gap: 8px; flex-wrap: wrap; }
.btn { padding: 6px 12px; border-radius: 8px; background: var(--surface); border: 1px solid var(--border); font-size: 12px; }
.btn:disabled { opacity: 0.55; }
.panel-head { padding: 12px 16px; border-bottom: 1px solid var(--border); font-size: 13px; font-weight: 600; color: var(--muted); display: flex; align-items: center; justify-content: space-between; gap: 12px; flex-wrap: wrap; }
.lib-tabs { display: flex; gap: 6px; }
.tab { padding: 4px 10px; border-radius: 999px; border: 1px solid var(--border); background: var(--surface); font-size: 12px; font-weight: 650; color: var(--muted); }
.tab.on { color: var(--accent); background: var(--accent-soft); border-color: transparent; }
.price-cell { display: inline-flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.tag.cc { background: var(--accent-soft); color: var(--accent); }
.price-progress { display: flex; align-items: center; gap: 10px; padding: 10px 16px 0; }
.price-progress :deep(.progress-wrap) { margin-bottom: 8px; flex: 1; }
.table-wrap { flex: 1; min-height: 0; min-width: 0; overflow: auto; overflow-anchor: none; }
.data-table { min-width: 100%; border-collapse: separate; border-spacing: 0; }
.data-table th,
.data-table td { vertical-align: middle; }
.data-table tbody tr { height: 52px; }
.data-table tbody tr.even { background: var(--surface-2); }
.data-table tbody tr.virt-pad,
.data-table tbody tr.virt-pad:hover { height: auto; background: transparent; }
.data-table tbody tr.virt-pad td { padding: 0; border: 0; line-height: 0; font-size: 0; }
.nowrap { white-space: nowrap; }
.name-col { min-width: 180px; }
.name-cell { min-width: 180px; max-width: 320px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.name-cell :deep(.appid-link) { margin-right: 6px; }
.tags-col { min-width: 148px; }
.tags-cell { min-width: 148px; max-width: 240px; white-space: nowrap; overflow: hidden; }
.tag-chips { display: flex; flex-wrap: nowrap; gap: 4px; align-items: center; }
.tag-chip {
  display: inline-block;
  font-size: 11px;
  line-height: 1.3;
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--surface);
  border: 1px solid var(--border);
  color: var(--text);
  white-space: nowrap;
}
.tag-more { font-size: 11px; color: var(--muted); white-space: nowrap; }
.loading-wrap { padding: 16px; display: flex; flex-direction: column; gap: 10px; }
.skeleton-row { height: 40px; }
.tag { font-size: 10px; padding: 2px 6px; border-radius: 4px; }
.tag.dlc { background: #e8eaf6; color: #3949ab; }
.tag.free { background: #e8f5e9; color: #2e7d32; }
.tag.game { background: var(--surface-2); color: var(--muted); }
.tag.lock { background: var(--surface-2); color: var(--muted); }
.disc-tag { display: inline-block; font-size: 11px; font-weight: 700; color: #2e7d32; background: #e8f5e9; padding: 1px 6px; border-radius: 4px; }
.strike { color: var(--muted); text-decoration: line-through; font-size: 12px; }
.strike :deep(.now) { font-weight: 400; }
.fail-cell { color: var(--muted); font-size: 12px; cursor: help; }
.rate { font-weight: 700; }
.rate.good { color: var(--success); }
.rate.mid { color: var(--warn); }
.rate.bad { color: var(--danger); }
.sortable { cursor: pointer; user-select: none; }
.sortable:hover { color: var(--accent); }
.data-table tbody tr.hl { outline: 2px solid var(--accent); outline-offset: -2px; }
.info-banner { margin: 8px 16px 0; }
.warn-banner.enrich-banner { margin: 8px 16px 0; display: flex; align-items: center; justify-content: space-between; gap: 10px; }
.warn-banner.enrich-banner.network { background: var(--danger-soft); border-color: var(--danger-border); color: var(--danger); }
.warn-banner.enrich-banner.ratelimit { background: var(--warn-soft); }
.warn-banner.enrich-banner.empty { background: var(--accent-soft); border-color: var(--border); color: var(--accent); }
.empty-state { padding: 32px; text-align: center; color: var(--muted); }
.muted { color: var(--muted); font-size: 12px; }
.modal-backdrop { position: fixed; inset: 0; background: rgba(0,0,0,.45); display: grid; place-items: center; z-index: 110; }
.modal { width: min(720px, 94vw); max-height: 82vh; overflow: auto; background: var(--surface); border-radius: 12px; border: 1px solid var(--border); }
.modal-head { display: flex; justify-content: space-between; align-items: center; padding: 16px 18px 8px; }
.hint { padding: 0 18px 8px; font-size: 12px; color: var(--muted); }
.snap-row { display: flex; gap: 12px; padding: 0 18px 12px; flex-wrap: wrap; }
.snap-row select { margin-top: 4px; padding: 6px; border-radius: 6px; border: 1px solid var(--border); }
.diff { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; padding: 0 18px 12px; }
.diff h4 { font-size: 13px; margin-bottom: 6px; }
.diff ul { list-style: none; font-size: 12px; max-height: 240px; overflow: auto; }
.diff li { padding: 3px 0; }
.modal-foot { display: flex; justify-content: flex-end; gap: 8px; padding: 12px 18px; border-top: 1px solid var(--border); }
.close-btn { font-size: 22px; opacity: .6; }
</style>

<style>
.ctx-menu {
  position: fixed;
  z-index: 200;
  min-width: 160px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 8px;
  box-shadow: 0 8px 24px rgba(0,0,0,.18);
  padding: 4px;
}
.ctx-menu button {
  display: block;
  width: 100%;
  text-align: left;
  padding: 8px 12px;
  border: 0;
  background: transparent;
  font-size: 13px;
  border-radius: 6px;
  cursor: pointer;
}
.ctx-menu button:hover {
  background: var(--surface-2);
}
</style>
