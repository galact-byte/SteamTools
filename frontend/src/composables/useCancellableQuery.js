import { ref, onUnmounted } from 'vue'

export function useCancellableQuery() {
  const loading = ref(false)
  let seq = 0

  function cancel() {
    seq += 1
    loading.value = false
  }

  onUnmounted(cancel)

  async function run(fn) {
    const my = ++seq
    loading.value = true
    try {
      const data = await fn()
      if (my !== seq) return undefined
      return data
    } catch (e) {
      if (my !== seq) return undefined
      throw e
    } finally {
      if (my === seq) loading.value = false
    }
  }

  return { loading, cancel, run }
}
