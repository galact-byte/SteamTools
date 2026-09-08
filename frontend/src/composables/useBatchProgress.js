import { ref, onMounted, onUnmounted } from 'vue'
import { EventsOn } from '../../wailsjs/runtime/runtime'

export function useBatchProgress(kind = '') {
  const progress = ref(null)
  let off = null

  function onProgress(data) {
    if (kind && data?.kind !== kind) return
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
