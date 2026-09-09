export const XP_PER_SET = 100
export const MAX_TARGET_LEVEL = 5000

export function xpForLevel(level) {
  const n = Number(level)
  if (!Number.isFinite(n) || n < 1) return 0
  const band = Math.floor((n - 1) / 10)
  return (band + 1) * 100
}

export function bandOf(level) {
  const n = Math.max(1, Math.floor(Number(level) || 1))
  return Math.floor((n - 1) / 10)
}

export function xpNeeded(fromLevel, toLevel) {
  const from = Number(fromLevel)
  const to = Number(toLevel)
  if (!Number.isFinite(from) || !Number.isFinite(to) || to <= from) return 0
  let total = 0
  const end = Math.min(Math.floor(to), MAX_TARGET_LEVEL)
  for (let lv = Math.floor(from) + 1; lv <= end; lv++) {
    total += xpForLevel(lv)
  }
  return total
}

export function xpFromZero(level) {
  const n = Math.floor(Number(level) || 0)
  if (n <= 0) return 0
  return xpNeeded(0, n)
}

export function cardSetsNeeded(xp) {
  const n = Number(xp)
  if (!Number.isFinite(n) || n <= 0) return 0
  return Math.ceil(n / XP_PER_SET)
}

export function levelFromTotalXp(xp) {
  let remaining = Math.max(0, Math.floor(Number(xp) || 0))
  let level = 0
  while (level < MAX_TARGET_LEVEL) {
    const need = xpForLevel(level + 1)
    if (remaining < need) {
      return {
        level,
        intoLevel: remaining,
        xpForThisLevel: need,
        xpToNext: need - remaining,
        setsToNext: cardSetsNeeded(need - remaining),
      }
    }
    remaining -= need
    level++
  }
  return { level, intoLevel: 0, xpForThisLevel: 0, xpToNext: 0, setsToNext: 0 }
}

export function lookupByLevel(level) {
  const n = Math.floor(Number(level) || 0)
  if (n < 0 || n > MAX_TARGET_LEVEL) return null
  const xpThis = n <= 0 ? 0 : xpForLevel(n)
  const total = xpFromZero(n)
  return {
    level: n,
    band: n <= 0 ? 0 : bandOf(n),
    xpThisLevel: xpThis,
    xpFromZero: total,
    cardSets: cardSetsNeeded(total),
  }
}
