import { ref, computed } from 'vue'
import { GetExchangeRates, RefreshExchangeRates, SaveManualRates } from '../../wailsjs/go/main/App'
import { logApp } from '../utils/errorLog.js'

const FX_KEY = 'steamtools-fx-enabled'
const UNIFY_KEY = 'steamtools-fx-unify'
export const ZERO_DEC = new Set(['JPY', 'KRW', 'VND', 'CLP', 'ISK'])

export const fxEnabled = ref(localStorage.getItem(FX_KEY) === '1')
export const fxUnify = ref(localStorage.getItem(UNIFY_KEY) === '1')
export const fxRates = ref({ CNY: 1 })
export const fxManual = ref({})
export const fxMeta = ref({ source: '', updatedAt: '', warning: '', requested: [], failed: [] })
export const fxReady = ref(false)

export const mergedRates = computed(() => ({ CNY: 1, ...fxRates.value }))

export function setFxEnabled(v) {
  fxEnabled.value = !!v
  localStorage.setItem(FX_KEY, v ? '1' : '0')
}

export function setFxUnify(v) {
  fxUnify.value = !!v
  localStorage.setItem(UNIFY_KEY, v ? '1' : '0')
}

export function steamAmount(cents, currency) {
  const n = Number(cents) || 0
  if (ZERO_DEC.has(String(currency || '').toUpperCase())) return n
  return n / 100
}

export function toCNY(cents, currency) {
  const cur = String(currency || 'CNY').toUpperCase()
  const amount = steamAmount(cents, cur)
  if (cur === 'CNY' || cur === 'RMB') return amount
  const rate = mergedRates.value[cur]
  if (!rate || rate <= 0) return 0
  return amount * rate
}

export function formatCNY(n) {
  if (!n || n <= 0) return ''
  return `¥${n.toFixed(2)}`
}

export function inferPriceCurrency(text, explicit) {
  const ex = String(explicit || '').toUpperCase()
  if (ex) return ex
  const s = String(text || '')
  if (/HK\$|HKD/i.test(s)) return 'HKD'
  if (/NT\$|TWD/i.test(s)) return 'TWD'
  if (/€|EUR/i.test(s)) return 'EUR'
  if (/£|GBP/i.test(s)) return 'GBP'
  if (/₽|RUB/i.test(s)) return 'RUB'
  if (/₹|INR/i.test(s)) return 'INR'
  if (/₩|KRW/i.test(s)) return 'KRW'
  if (/₺|TRY/i.test(s)) return 'TRY'
  if (/₴|UAH/i.test(s)) return 'UAH'
  if (/\$|USD/i.test(s)) return 'USD'
  if (/¥|￥|元|CNY|RMB/i.test(s)) return 'CNY'
  return ''
}

export function applyRatesDTO(dto) {
  if (!dto) return
  fxRates.value = dto.rates || { CNY: 1 }
  fxManual.value = dto.manual || {}
  fxMeta.value = {
    source: dto.source || '',
    updatedAt: dto.updatedAt || '',
    warning: dto.warning || '',
    requested: dto.requested || [],
    failed: dto.failed || [],
  }
  fxReady.value = true
}

function logFxPull(dto) {
  const list = (dto?.requested || []).join(',') || 'CN'
  logApp('info', 'fx', '汇率拉取', `按需拉取币种列表 [${list}]`)
  for (const c of dto?.failed || []) {
    logApp('warn', 'fx', '汇率拉取', `${c} 获取失败`)
  }
}

export function rateMissing(currency) {
  const cur = String(currency || '').toUpperCase()
  if (!cur || cur === 'CNY' || cur === 'RMB') return false
  const rate = mergedRates.value[cur]
  return !rate || rate <= 0
}

export async function loadFxRates() {
  try {
    const dto = await GetExchangeRates()
    applyRatesDTO(dto)
    logFxPull(dto)
  } catch (e) {
    logApp('error', 'fx', '汇率拉取', e)
    fxReady.value = true
  }
}

export async function refreshFxRates() {
  try {
    const dto = await RefreshExchangeRates()
    applyRatesDTO(dto)
    logFxPull(dto)
  } catch (e) {
    logApp('error', 'fx', '汇率拉取', e)
    throw e
  }
}

export async function saveFxManual(manual) {
  applyRatesDTO(await SaveManualRates(manual || {}))
}

export function lowestPriceIds(cells) {
  const vals = []
  for (const c of cells || []) {
    if (c.isFree || c.priceFailed || !(c.priceCents > 0)) continue
    const cny = toCNY(c.priceCents, c.currency)
    if (cny > 0) vals.push({ id: c.steamId, cny })
  }
  if (vals.length < 2) return new Set()
  const min = Math.min(...vals.map(v => v.cny))
  const max = Math.max(...vals.map(v => v.cny))
  if (max - min < 0.05) return new Set()
  return new Set(vals.filter(v => Math.abs(v.cny - min) < 0.05).map(v => v.id))
}
