import { countQueryCache, clearQueryCache } from './queryCache.js'
import { clearGenreLocalCache } from './genreCache.js'
import { ownedStoreJob, ownedReviewJob } from './ownedEnrich.js'
import { ownedGenreJob } from './genreEnrich.js'
import { wishlistStoreJob } from './wishlistEnrich.js'

function stripMapFail(map) {
  const next = {}
  for (const [k, v] of Object.entries(map || {})) {
    next[k] = v ? { ...v, failKind: '' } : v
  }
  return next
}

export function resetEnrichMemory(kinds) {
  if (kinds.store) ownedStoreJob.map = {}
  if (kinds.review) ownedReviewJob.map = {}
  if (kinds.wishlist) wishlistStoreJob.map = {}
  if (kinds.genre) {
    ownedGenreJob.map = {}
    clearGenreLocalCache()
  }
  if (kinds.failClass) {
    ownedStoreJob.map = stripMapFail(ownedStoreJob.map)
    ownedReviewJob.map = stripMapFail(ownedReviewJob.map)
    ownedGenreJob.map = stripMapFail(ownedGenreJob.map)
  }
}

export function frontendQueryCount() {
  return countQueryCache()
}

export function clearFrontendCaches(kinds) {
  resetEnrichMemory(kinds)
  return kinds.query ? clearQueryCache() : 0
}
