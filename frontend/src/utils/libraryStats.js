import { steamAmount, toCNY, formatCNY, ZERO_DEC, rateMissing } from '../composables/useFx.js'
import { displayAppName } from './storePrices.js'

export const PLAYTIME_BUCKETS = [
  { id: 'pt-0-1', label: '0-1小时', min: 0, max: 60 },
  { id: 'pt-1-10', label: '1-10小时', min: 60, max: 600 },
  { id: 'pt-10-100', label: '10-100小时', min: 600, max: 6000 },
  { id: 'pt-100-500', label: '100-500小时', min: 6000, max: 30000 },
  { id: 'pt-500', label: '500小时以上', min: 30000, max: Infinity },
]

export const LAST_PLAYED_BUCKETS = [
  { id: 'lp-7d', label: '近7天', minDays: 0, maxDays: 7 },
  { id: 'lp-30d', label: '近7–30天', minDays: 7, maxDays: 30 },
  { id: 'lp-90d', label: '近30–90天', minDays: 30, maxDays: 90 },
  { id: 'lp-180d', label: '近90天–半年', minDays: 90, maxDays: 180 },
  { id: 'lp-year', label: '半年以上', minDays: 180, maxDays: Infinity },
  { id: 'lp-never', label: '从未游玩', never: true },
]

export const SLEEPING_BUCKET_ID = 'lp-year'

export const REVIEW_TIERS = [
  '好评如潮',
  '特别好评',
  '多半好评',
  '褒贬不一',
  '多半差评',
  '差评如潮',
]

export function formatPlaytime(minutes) {
  const m = Math.max(0, Number(minutes) || 0)
  if (!m) return '0 分钟'
  const h = Math.floor(m / 60)
  const rest = m % 60
  if (h === 0) return `${rest} 分钟`
  if (!rest) return `${h} 小时`
  return `${h} 小时 ${rest} 分钟`
}

export function formatMoney(cents, currency) {
  const cur = String(currency || '').toUpperCase()
  const amount = steamAmount(cents, cur)
  const text = ZERO_DEC.has(cur) ? String(Math.round(amount)) : amount.toFixed(2)
  if (cur === 'CNY' || cur === 'RMB') return `¥${text}`
  if (!cur) return text
  return `${text} ${cur}`
}

export function pct(part, total) {
  if (!total) return '0%'
  return `${Math.round((part / total) * 1000) / 10}%`
}

function daysSince(ts) {
  if (!ts) return Infinity
  return (Date.now() / 1000 - ts) / 86400
}

export function reviewTier(rate, scoreDesc) {
  const s = String(scoreDesc || '')
  const table = [
    ['好评如潮', /overwhelmingly positive/i],
    ['特别好评', /very positive/i],
    ['多半好评', /mostly positive|^positive$/i],
    ['褒贬不一', /mixed/i],
    ['多半差评', /mostly negative|^negative$/i],
    ['差评如潮', /very negative|overwhelmingly negative/i],
  ]
  for (const [label, re] of table) {
    if (s.includes(label) || re.test(s)) return label
  }
  if (!(rate >= 0)) return null
  if (rate >= 95) return '好评如潮'
  if (rate >= 80) return '特别好评'
  if (rate >= 70) return '多半好评'
  if (rate >= 40) return '褒贬不一'
  if (rate >= 20) return '多半差评'
  return '差评如潮'
}

function rowPriceAmounts(g) {
  const current = g.isFree ? 0 : (g.priceCents || 0)
  let init = g.initialCents || 0
  if (!init && g.isDiscounted && g.discountPercent > 0 && current > 0) {
    init = Math.round(current / (1 - g.discountPercent / 100))
  }
  if (!init) init = current
  if (g.isFree) init = 0
  return { init, current, currency: String(g.currency || '').toUpperCase() }
}

function addCents(by, currency, cents) {
  const cur = currency || '—'
  by[cur] = (by[cur] || 0) + (cents || 0)
}

function formatGrouped(by) {
  const parts = Object.entries(by)
    .filter(([, v]) => v > 0)
    .map(([c, v]) => formatMoney(v, c === '—' ? '' : c))
  return parts.join(' · ')
}

function formatCnyTotal(n) {
  return n > 0 ? formatCNY(n) : '¥0.00'
}

function canConvert(currency) {
  const cur = String(currency || '').toUpperCase()
  if (!cur || cur === 'CNY' || cur === 'RMB') return true
  return !rateMissing(cur)
}

export function computeLibraryStats(games, genreMap, { fxOn, unify } = {}) {
  const list = games || []
  const total = list.length
  const totalMinutes = list.reduce((s, g) => s + (g.playtimeForever || 0), 0)
  const dlcCount = list.filter(g => g.parentAppId > 0).length
  const zeroCount = list.filter(g => !(g.playtimeForever > 0)).length
  const lp7 = LAST_PLAYED_BUCKETS.find(b => b.id === 'lp-7d')
  const recent7 = list.filter(g => matchLastPlayed(g, lp7)).length

  const overview = {
    total,
    totalMinutes,
    totalPlaytimeText: formatPlaytime(totalMinutes),
    avgMinutes: total ? Math.round(totalMinutes / total) : 0,
    avgPlaytimeText: total ? formatPlaytime(Math.round(totalMinutes / total)) : '0 分钟',
    dlcCount,
    zeroCount,
    zeroPct: pct(zeroCount, total),
    recent7,
  }

  const topPlaytime = [...list]
    .sort((a, b) => (b.playtimeForever || 0) - (a.playtimeForever || 0))
    .slice(0, 10)
    .map(g => ({
      appId: g.appId,
      name: displayAppName(g),
      minutes: g.playtimeForever || 0,
      text: formatPlaytime(g.playtimeForever),
      share: pct(g.playtimeForever || 0, totalMinutes),
      value: g.playtimeForever || 0,
    }))

  const playtimeBuckets = PLAYTIME_BUCKETS.map(b => {
    const count = list.filter(g => {
      const m = g.playtimeForever || 0
      return m >= b.min && m < b.max
    }).length
    return { ...b, count, value: count }
  })

  const typeCount = {}
  const tagCount = {}
  let tagged = 0
  for (const g of list) {
    const genres = genreMap?.[g.appId]?.tags || genreMap?.[g.appId]?.genres
      || genreMap?.[String(g.appId)]?.tags || genreMap?.[String(g.appId)]?.genres
      || []
    if (!genres.length) continue
    tagged += 1
    const primary = genres[0]
    typeCount[primary] = (typeCount[primary] || 0) + 1
    for (const t of genres) tagCount[t] = (tagCount[t] || 0) + 1
  }
  const typeBars = Object.entries(typeCount)
    .sort((a, b) => b[1] - a[1])
    .map(([label, count]) => ({ id: label, label, count, value: count }))
  const tagCloud = Object.entries(tagCount)
    .sort((a, b) => b[1] - a[1])
    .slice(0, 15)
    .map(([label, count]) => ({ label, count }))

  const priced = list.filter(g => !g.priceFailed && !g.unsupported && (g.isFree || g.priceCents > 0 || g.currency))
  const storeReady = priced.length
  const byInit = {}
  const byCurrent = {}
  let initialCnySum = 0
  let currentCnySum = 0
  let currency = ''
  let discountCount = 0
  let convertible = 0
  for (const g of priced) {
    const amt = rowPriceAmounts(g)
    if (!g.isFree && amt.currency) currency = currency || amt.currency
    addCents(byInit, amt.currency, amt.init)
    addCents(byCurrent, amt.currency, amt.current)
    if (g.isDiscounted) discountCount += 1
    if (fxOn && canConvert(amt.currency)) {
      initialCnySum += toCNY(amt.init, amt.currency || 'CNY')
      currentCnySum += toCNY(amt.current, amt.currency || 'CNY')
      convertible += 1
    }
  }
  const nativeInit = formatGrouped(byInit)
  const nativeCurrent = formatGrouped(byCurrent)
  const currencyKeys = Object.keys(byCurrent).filter(c => c && c !== '—')
  const singleCur = currencyKeys.length <= 1
  const showUnify = !!(fxOn && unify && convertible)
  const cnyInit = fxOn && convertible ? formatCnyTotal(initialCnySum) : ''
  const cnyCurrent = fxOn && convertible ? formatCnyTotal(currentCnySum) : ''
  let avgText = '—'
  let avgHint = ''
  if (storeReady) {
    if (showUnify) {
      avgText = formatCnyTotal(currentCnySum / storeReady)
      avgHint = singleCur ? formatMoney(Math.round((byCurrent[currencyKeys[0] || currency] || 0) / storeReady), currency) : ''
    } else if (singleCur) {
      avgText = formatMoney(Math.round((byCurrent[currencyKeys[0] || currency] || 0) / storeReady), currency)
      avgHint = fxOn && convertible ? `≈ ${formatCnyTotal(currentCnySum / storeReady)}` : ''
    } else if (fxOn && convertible) {
      avgText = '多种货币'
      avgHint = `≈ ${formatCnyTotal(currentCnySum / storeReady)}`
    } else {
      avgText = '多种货币'
    }
  }
  const value = {
    storeReady,
    currency,
    initialSum: Object.values(byInit).reduce((s, n) => s + n, 0),
    currentSum: Object.values(byCurrent).reduce((s, n) => s + n, 0),
    initialText: showUnify ? cnyInit : (nativeInit || formatMoney(0, currency)),
    currentText: showUnify ? cnyCurrent : (nativeCurrent || formatMoney(0, currency)),
    avgText,
    initialHint: showUnify
      ? (nativeInit && nativeInit !== cnyInit ? nativeInit : '')
      : (cnyInit && nativeInit !== cnyInit ? `≈ ${cnyInit}` : ''),
    currentHint: showUnify
      ? (nativeCurrent && nativeCurrent !== cnyCurrent ? nativeCurrent : '')
      : (cnyCurrent && nativeCurrent !== cnyCurrent ? `≈ ${cnyCurrent}` : ''),
    avgHint,
    initialCny: cnyInit,
    currentCny: cnyCurrent,
    discountCount,
    discountPct: pct(discountCount, storeReady || total),
  }

  const lastPlayed = LAST_PLAYED_BUCKETS.map(b => {
    const count = list.filter(g => matchLastPlayed(g, b)).length
    return { ...b, count, value: count }
  })

  const sleepBucket = LAST_PLAYED_BUCKETS.find(b => b.id === SLEEPING_BUCKET_ID)
  const sleeping = [...list]
    .filter(g => matchLastPlayed(g, sleepBucket))
    .sort((a, b) => (b.playtimeForever || 0) - (a.playtimeForever || 0))
    .slice(0, 10)
    .map(g => ({
      appId: g.appId,
      name: displayAppName(g),
      lastPlayed: lastPlayedText(g),
      minutes: g.playtimeForever || 0,
      text: formatPlaytime(g.playtimeForever),
    }))

  const zeroFree = list.filter(matchUnplayedFree).length
  const zeroPaid = list.filter(matchUnplayedPaid).length
  const gifts = {
    zeroFree,
    zeroPaid,
    zeroCount,
    zeroPct: pct(zeroCount, total),
  }

  const reviewed = list.filter(g => !g.reviewFailed && (g.reviewRate >= 0 || g.totalReviews > 0 || g.reviewScore))
  const tierCount = Object.fromEntries(REVIEW_TIERS.map(t => [t, 0]))
  for (const g of reviewed) {
    const t = reviewTier(g.reviewRate, g.reviewScore)
    if (t && tierCount[t] != null) tierCount[t] += 1
  }
  const reviewTiers = REVIEW_TIERS.map(label => ({
    id: label,
    label,
    count: tierCount[label],
    value: tierCount[label],
  }))
  const reviewRateTop = [...reviewed]
    .filter(g => g.reviewRate >= 0 && (g.totalReviews || 0) > 0)
    .sort((a, b) => (b.reviewRate - a.reviewRate) || ((b.totalReviews || 0) - (a.totalReviews || 0)))
    .slice(0, 10)
    .map(g => ({
      appId: g.appId,
      name: displayAppName(g),
      rate: g.reviewRate,
      percent: g.positivePercent || `${g.reviewRate}%`,
      reviews: g.totalReviews || 0,
      value: g.reviewRate,
    }))
  const reviewCountTop = [...reviewed]
    .sort((a, b) => (b.totalReviews || 0) - (a.totalReviews || 0))
    .slice(0, 10)
    .map(g => ({
      appId: g.appId,
      name: displayAppName(g),
      reviews: g.totalReviews || 0,
      percent: g.positivePercent || '',
      value: g.totalReviews || 0,
    }))

  return {
    overview,
    topPlaytime,
    playtimeBuckets,
    tagged,
    typeBars,
    tagCloud,
    value,
    lastPlayed,
    sleeping,
    gifts,
    reviewed: reviewed.length,
    reviewTiers,
    reviewRateTop,
    reviewCountTop,
  }
}

export function lastPlayedText(g) {
  if (!(g.playtimeForever > 0)) {
    return LAST_PLAYED_BUCKETS.find(b => b.never)?.label || '从未游玩'
  }
  return g.lastPlayed || '未知'
}

export function matchLastPlayed(g, bucket) {
  if (!bucket) return false
  if (bucket.never) return !(g.playtimeForever > 0)
  if (!(g.playtimeForever > 0)) return false
  const d = daysSince(g.rtimeLastPlayed)
  return d >= bucket.minDays && d < bucket.maxDays
}

export function matchUnplayedFree(g) {
  return !(g.playtimeForever > 0) && !!g.isFree
}

export function matchUnplayedPaid(g) {
  return !(g.playtimeForever > 0) && !g.isFree && !!(g.currency || g.priceCents > 0 || g.unsupported)
}

export function matchReviewTier(g, label) {
  if (!label || g.reviewFailed) return false
  if (!(g.reviewRate >= 0 || g.totalReviews > 0 || g.reviewScore)) return false
  return reviewTier(g.reviewRate, g.reviewScore) === label
}

export function buildStatsSheets(stats, extra = {}) {
  const ov = stats.overview || {}
  const sheets = [
    {
      name: '核心概览',
      headers: ['指标', '数值', '说明'],
      rows: [
        ['游戏总数', String(ov.total || 0), extra.account || ''],
        ['总游玩时长', ov.totalPlaytimeText || '', `${ov.totalMinutes || 0} 分钟`],
        ['平均单款时长', ov.avgPlaytimeText || '', ''],
        ['追加内容总数', String(ov.dlcCount || 0), ''],
        ['未玩过', String(ov.zeroCount || 0), ov.zeroPct || ''],
        ['近7天游玩数', String(ov.recent7 || 0), ''],
        ['区服', extra.region || '', extra.exportedAt || ''],
      ],
    },
    {
      name: '时长Top10',
      headers: ['游戏名', 'AppID', '时长', '占总时长'],
      rows: (stats.topPlaytime || []).map(r => [r.name, String(r.appId), r.text, r.share]),
    },
    {
      name: '时长区间',
      headers: ['区间', '游戏数'],
      rows: (stats.playtimeBuckets || []).map(r => [r.label, String(r.count)]),
    },
    {
      name: '游戏类型',
      headers: ['类型', '游戏数'],
      rows: (stats.typeBars || []).map(r => [r.label, String(r.count)]),
    },
    {
      name: '热门标签',
      headers: ['标签', '出现次数'],
      rows: (stats.tagCloud || []).map(r => [r.label, String(r.count)]),
    },
    {
      name: '价值估值',
      headers: ['指标', '数值'],
      rows: [
        ['原价总估值', stats.value?.initialText || ''],
        ['原价人民币', stats.value?.initialCny || ''],
        ['当前价总估值', stats.value?.currentText || ''],
        ['当前价人民币', stats.value?.currentCny || ''],
        ['平均单款价格', stats.value?.avgText || ''],
        ['折扣游戏数', String(stats.value?.discountCount || 0)],
        ['折扣占比', stats.value?.discountPct || ''],
        ['已补全商店数', String(stats.value?.storeReady || 0)],
      ],
    },
    {
      name: '活跃度',
      headers: ['区间', '游戏数'],
      rows: (stats.lastPlayed || []).map(r => [r.label, String(r.count)]),
    },
    {
      name: '沉睡游戏Top10',
      headers: ['游戏名', 'AppID', '上次游玩', '总时长'],
      rows: (stats.sleeping || []).map(r => [r.name, String(r.appId), r.lastPlayed, r.text]),
    },
    {
      name: '喜加一',
      headers: ['指标', '数值'],
      rows: [
        ['未玩过的免费游戏', String(stats.gifts?.zeroFree || 0)],
        ['未玩过的付费游戏', String(stats.gifts?.zeroPaid || 0)],
        ['未玩过合计', String(stats.gifts?.zeroCount || 0)],
        ['未玩过占比', stats.gifts?.zeroPct || ''],
      ],
    },
    {
      name: '评测等级',
      headers: ['等级', '游戏数'],
      rows: (stats.reviewTiers || []).map(r => [r.label, String(r.count)]),
    },
    {
      name: '好评率Top10',
      headers: ['游戏名', 'AppID', '好评率', '评测数'],
      rows: (stats.reviewRateTop || []).map(r => [r.name, String(r.appId), r.percent, String(r.reviews)]),
    },
    {
      name: '评测数Top10',
      headers: ['游戏名', 'AppID', '评测数', '好评率'],
      rows: (stats.reviewCountTop || []).map(r => [r.name, String(r.appId), String(r.reviews), r.percent]),
    },
  ]
  return sheets
}
