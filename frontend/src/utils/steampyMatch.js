import { reactive, ref } from 'vue'
import { MatchSteamPyByApp, GetSteamPyStatus } from '../../wailsjs/go/main/App'
import { PRICE_COMPARE_MAX } from './priceCompare.js'
import { realAppName } from './storePrices.js'

export const steampyHasToken = ref(false)

export const steampyMatchJob = reactive({
  busy: false,
  cancelRequested: false,
  progress: null,
  map: {},
  error: '',
})

export async function refreshSteampyToken() {
  try {
    steampyHasToken.value = !!(await GetSteamPyStatus())?.hasToken
  } catch {
    steampyHasToken.value = false
  }
  return steampyHasToken.value
}

export function cancelSteampyMatch() {
  steampyMatchJob.cancelRequested = true
}

export async function runSteampyMatch(games) {
  const list = (games || []).slice(0, PRICE_COMPARE_MAX)
  if (!list.length || steampyMatchJob.busy) return
  if (!(await refreshSteampyToken())) {
    steampyMatchJob.error = '请先在「设置 → SteamPy」填写 token'
    return
  }
  steampyMatchJob.cancelRequested = false
  steampyMatchJob.busy = true
  steampyMatchJob.error = ''
  try {
    for (let i = 0; i < list.length; i++) {
      if (steampyMatchJob.cancelRequested) break
      const it = list[i]
      const appId = Number(it.appId)
      steampyMatchJob.progress = { current: i + 1, total: list.length, message: `正在匹配 CDK（${i + 1}/${list.length}）` }
      const name = realAppName(it.name) || it.name || ''
      try {
        const r = await MatchSteamPyByApp(appId, name)
        steampyMatchJob.map = { ...steampyMatchJob.map, [appId]: r }
      } catch (e) {
        const msg = e?.message || String(e)
        steampyMatchJob.map = { ...steampyMatchJob.map, [appId]: { appId, found: false, warning: msg } }
        steampyMatchJob.error = msg
        if (/token|未登录|填写 SteamPy/i.test(msg)) break
      }
    }
  } finally {
    steampyMatchJob.busy = false
    steampyMatchJob.progress = null
  }
}
