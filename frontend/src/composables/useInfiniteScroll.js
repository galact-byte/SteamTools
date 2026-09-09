import { ref, watch, onMounted, onUnmounted, nextTick, unref } from 'vue'

/**
 * Observe a sentinel at the list bottom and call loadMore when it enters view.
 * hasMore / busy / disabled may be refs or computeds.
 */
export function useInfiniteScroll(loadMore, options = {}) {
  const sentinel = ref(null)
  const rootMargin = options.rootMargin || '160px'
  let observer = null
  let inflight = false

  function enabled() {
    if (options.hasMore != null && !unref(options.hasMore)) return false
    if (options.busy != null && unref(options.busy)) return false
    if (options.disabled != null && unref(options.disabled)) return false
    return true
  }

  async function tryLoad() {
    if (!enabled() || inflight) return
    inflight = true
    try {
      await loadMore()
    } finally {
      inflight = false
    }
  }

  function onIntersect(entries) {
    if (!entries[0]?.isIntersecting) return
    tryLoad()
  }

  function maybeLoadIfVisible() {
    nextTick(() => {
      if (!enabled()) return
      const el = sentinel.value
      if (!el) return
      const r = el.getBoundingClientRect()
      if (r.top < window.innerHeight + 160) tryLoad()
    })
  }

  function ensureObserver() {
    if (!observer) observer = new IntersectionObserver(onIntersect, { rootMargin, threshold: 0 })
    return observer
  }

  onMounted(() => {
    if (sentinel.value) ensureObserver().observe(sentinel.value)
  })
  onUnmounted(() => {
    observer?.disconnect()
    observer = null
  })
  watch(sentinel, (el, prev) => {
    if (prev) observer?.unobserve(prev)
    if (el) ensureObserver().observe(el)
    if (el) maybeLoadIfVisible()
  })
  watch(
    () => [
      options.hasMore != null ? unref(options.hasMore) : true,
      options.busy != null ? unref(options.busy) : false,
      options.disabled != null ? unref(options.disabled) : false,
    ],
    maybeLoadIfVisible,
  )

  return { sentinel }
}
