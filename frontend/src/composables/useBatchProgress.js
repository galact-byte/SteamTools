import { ref, unref, onMounted, onUnmounted } from 'vue'
import { EventsOn } from '../../wailsjs/runtime/runtime'

export function useBatchProgress(kind = '') {
  const progress = ref(null)
  let off = null

  function currentKind() {
    return typeof kind === 'function' ? kind() : unref(kind)
  }

  function onProgress(data) {
    const k = currentKind()
    if (k && data?.kind !== k) return
    progress.value = data
  }

  onMounted(() => {
    off = EventsOn('batch-progress', onProgress)
  })
  onUnmounted(() => {
    if (typeof off === 'function') off()
  })

  return progress
}
