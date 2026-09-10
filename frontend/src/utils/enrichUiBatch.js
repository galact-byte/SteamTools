export const ENRICH_UI_FLUSH_MS = 1200
export const ENRICH_UI_FLUSH_N = 8

export function createEnrichUiBatch(flush) {
  let timer = 0
  let n = 0
  const self = {
    bump() {
      n += 1
      if (n >= ENRICH_UI_FLUSH_N) self.flush()
      else if (!timer) timer = setTimeout(() => self.flush(), ENRICH_UI_FLUSH_MS)
    },
    flush() {
      if (timer) {
        clearTimeout(timer)
        timer = 0
      }
      n = 0
      flush()
    },
  }
  return self
}
