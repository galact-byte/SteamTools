import { computed, nextTick, onMounted, onUnmounted, ref, unref, watch } from 'vue'

/**
 * Windowed list for a scrolling container. Only ~viewport rows stay in the DOM.
 * source may be a ref or computed. Row height must be uniform.
 */
export function useVirtualList(source, options = {}) {
  const rowHeight = options.rowHeight || 52
  const overscan = options.overscan ?? 10
  const scrollRef = ref(null)
  const scrollTop = ref(0)
  const viewportH = ref(480)

  const items = computed(() => unref(source) || [])

  const start = computed(() => {
    const s = Math.floor(scrollTop.value / rowHeight) - overscan
    return Math.max(0, s)
  })
  const end = computed(() => {
    const visible = Math.ceil((viewportH.value || rowHeight) / rowHeight) + overscan * 2
    return Math.min(items.value.length, start.value + Math.max(visible, overscan * 2 + 1))
  })
  const slice = computed(() => items.value.slice(start.value, end.value))
  const padTop = computed(() => start.value * rowHeight)
  const padBottom = computed(() => Math.max(0, items.value.length - end.value) * rowHeight)

  function read() {
    const el = scrollRef.value
    if (!el) return
    const top = el.scrollTop
    const h = el.clientHeight
    const row = Math.floor(top / rowHeight)
    const prevRow = Math.floor(scrollTop.value / rowHeight)
    if (row === prevRow && h === viewportH.value) return
    scrollTop.value = top
    viewportH.value = h
  }

  let raf = 0
  function onScroll() {
    if (raf) return
    raf = requestAnimationFrame(() => {
      raf = 0
      read()
    })
  }

  function scrollToIndex(index) {
    const el = scrollRef.value
    if (!el) return
    const max = Math.max(0, items.value.length - 1)
    const i = Math.max(0, Math.min(max, index))
    el.scrollTop = i * rowHeight
    scrollTop.value = el.scrollTop
    viewportH.value = el.clientHeight
  }

  function scrollToTop() {
    const el = scrollRef.value
    if (!el) return
    el.scrollTop = 0
    scrollTop.value = 0
    viewportH.value = el.clientHeight
  }

  let ro = null
  function bind(el) {
    ro?.disconnect()
    ro = null
    if (!el || typeof ResizeObserver === 'undefined') {
      nextTick(read)
      return
    }
    ro = new ResizeObserver(read)
    ro.observe(el)
    nextTick(read)
  }

  onMounted(() => {
    window.addEventListener('resize', read)
    bind(scrollRef.value)
  })
  onUnmounted(() => {
    window.removeEventListener('resize', read)
    ro?.disconnect()
    ro = null
    if (raf) cancelAnimationFrame(raf)
  })
  watch(scrollRef, (el) => bind(el))

  return {
    scrollRef,
    slice,
    start,
    end,
    padTop,
    padBottom,
    onScroll,
    scrollToIndex,
    scrollToTop,
    measure: read,
  }
}
