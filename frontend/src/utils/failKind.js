export const FAIL_KIND_REGION = 'region'
export const FAIL_KIND_NODATA = 'nodata'
export const FAIL_KIND_REQUEST = 'request'

export const REGION_LABEL = '本区未上架'
export const NODATA_LABEL = '无数据'
export const REQUEST_LABEL = '该区服价格获取失败'
export const FETCH_FAIL_LABEL = '获取失败'
export const REGION_TIP = '该游戏未在本区服商店上架，切换其他区服可获取数据'
export const NODATA_TIP = '该游戏编号无对应商店数据，可能为已下架、追加内容、非游戏类应用'

export function failKindOf(it) {
  const k = String(it?.failKind || '').trim()
  if (k === FAIL_KIND_REGION || k === FAIL_KIND_NODATA) return k
  const r = String(it?.reason || it?.failReason || it?.storeFailReason || it?.reviewFailReason || '')
  if (r.includes('区域限制') || r.includes('本区未上架')) return FAIL_KIND_REGION
  if (r.includes('真无数据') || r.includes('已下架')) return FAIL_KIND_NODATA
  return ''
}

export function isClassifiedFail(it) {
  const k = failKindOf(it)
  return k === FAIL_KIND_REGION || k === FAIL_KIND_NODATA
}

export function isRegionFail(it) {
  return failKindOf(it) === FAIL_KIND_REGION
}

export function isNoDataFail(it) {
  return failKindOf(it) === FAIL_KIND_NODATA
}

export function classifyIgnoreKind(it) {
  const k = failKindOf(it)
  if (k === FAIL_KIND_REGION || k === FAIL_KIND_NODATA) return k
  return FAIL_KIND_REQUEST
}
