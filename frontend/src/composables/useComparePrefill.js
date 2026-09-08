import { ref, watch } from 'vue'
import { mapSteamError } from '../utils/errorMapper.js'

export function useComparePrefill(prefillProp) {
  const steamIds = ref('')
  watch(
    () => prefillProp,
    (v) => {
      if (v?.trim()) steamIds.value = v.trim()
    },
    { immediate: true }
  )
  return steamIds
}

export function handleCompareError(e, errorRef, emit) {
  const msg = mapSteamError(e)
  errorRef.value = msg
  emit('toast', msg)
}
