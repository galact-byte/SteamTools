export const REGION_PRESETS = [
  { code: 'CN', label: '国区(CN/¥)', short: '国区' },
  { code: 'HK', label: '港区(HK/HK$)', short: '港区' },
  { code: 'TW', label: '台区(TW/NT$)', short: '台区' },
  { code: 'US', label: '美区(US/$)', short: '美区' },
  { code: 'JP', label: '日区(JP/¥)', short: '日区' },
  { code: 'IN', label: '印度区(IN/₹)', short: '印区' },
  { code: 'RU', label: '俄区(RU/RUB)', short: '俄区' },
  { code: 'UA', label: '乌克兰区(UA/UAH)', short: '乌区' },
  { code: 'AR', label: '阿根廷区(AR/USD)', short: '阿区' },
  { code: 'TR', label: '土耳其区(TR/USD)', short: '土区' },
]

const REGION_CURRENCY = {
  CN: 'CNY', HK: 'HKD', TW: 'TWD', MO: 'MOP',
  US: 'USD', CA: 'CAD', MX: 'MXN', BR: 'BRL',
  AR: 'USD', CL: 'CLP', PE: 'PEN', CO: 'COP', UY: 'UYU', CR: 'CRC',
  GB: 'GBP', UK: 'GBP',
  EU: 'EUR', DE: 'EUR', FR: 'EUR', IT: 'EUR', ES: 'EUR', NL: 'EUR',
  BE: 'EUR', AT: 'EUR', IE: 'EUR', PT: 'EUR', FI: 'EUR', GR: 'EUR',
  SK: 'EUR', SI: 'EUR', LT: 'EUR', LV: 'EUR', EE: 'EUR', LU: 'EUR',
  CY: 'EUR', MT: 'EUR', HR: 'EUR',
  RU: 'RUB', UA: 'UAH', KZ: 'KZT', BY: 'BYN',
  TR: 'USD', IN: 'INR', PK: 'PKR', BD: 'BDT', LK: 'LKR', NP: 'NPR',
  JP: 'JPY', KR: 'KRW', AU: 'AUD', NZ: 'NZD',
  SG: 'SGD', MY: 'MYR', ID: 'IDR', TH: 'THB', PH: 'PHP', VN: 'VND',
  ZA: 'ZAR', NG: 'NGN', EG: 'EGP', KE: 'KES',
  AE: 'AED', SA: 'SAR', IL: 'ILS', KW: 'KWD', QA: 'QAR', BH: 'BHD',
  NO: 'NOK', SE: 'SEK', DK: 'DKK', CH: 'CHF', IS: 'ISK', PL: 'PLN',
  CZ: 'CZK', HU: 'HUF', RO: 'RON', BG: 'BGN',
}

export const FX_CURRENCY_ORDER = ['USD', 'EUR', 'RUB', 'HKD', 'TWD', 'JPY', 'UAH', 'INR']

export function currencyForRegion(region) {
  const c = REGION_CURRENCY[normalizeRegion(region)]
  return c || 'USD'
}

const PRESET_CODES = new Set(REGION_PRESETS.map(r => r.code))

export function normalizeRegion(code) {
  const s = String(code || '').trim().toUpperCase()
  if (!/^[A-Z]{2}$/.test(s)) return 'CN'
  return s
}

export function storeCC(region) {
  const r = normalizeRegion(region)
  return r === 'EU' ? 'DE' : r
}

export function isPresetRegion(code) {
  return PRESET_CODES.has(normalizeRegion(code))
}

export function regionLabel(code) {
  const c = normalizeRegion(code)
  return REGION_PRESETS.find(r => r.code === c)?.label || c
}

export function regionShort(code) {
  const c = normalizeRegion(code)
  return REGION_PRESETS.find(r => r.code === c)?.short || c
}
