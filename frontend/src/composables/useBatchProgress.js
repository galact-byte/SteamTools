import { ref, onMounted, onUnmounted } from 'vue'
import { EventsOn, EventsOff } from '../../wailsjs/runtime/runtime'

export function useBatchProgress() {
  const progress = ref(null)

  function onProgress(data) {
    progress.value = data
  }

  onMounted(() => EventsOn('batch-progress', onProgress))
  onUnmounted(() => EventsOff('batch-progress'))

  return progress
}
