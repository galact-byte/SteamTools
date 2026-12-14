export const toolDescriptions = {
  news: '读游戏资讯与社区特辑', players: '看热销与在线排行', humble: '浏览组合包与价格档位',
  steampy: '查激活码价格与折扣', smis: '对比平台报价与到手价', levelcalc: '算升级经验和卡牌套数',
  storebrowse: '按标签和价格筛选游戏', hikari: '查看中文游戏与人民币售价', steamgal: '浏览视觉小说与游戏详情',
  adultonly: '筛选成人向商店条目', dlsite: '浏览作品与价格信息', bannedgames: '查封禁和下架记录',
}

// 新闻、榜单不因翻页发起新的远程取图请求，复用与展架相同的会话资源。
export function loadedCover(src, timing = performance) {
  if (!src) return ''
  return src.startsWith('data:image/') || timing.getEntriesByName(src, 'resource').length ? src : ''
}

export function readerWindow(rows, index) {
  const start = Math.max(0, Math.min(index - 2, rows.length - 5))
  return rows.slice(start, start + 5).map((row, i) => ({ row, index: start + i }))
}

// 两种来源分别提供每档增量和累计清单，按商品标识去重后再比较。
export function bundleTiers(tiers) {
  const seen = new Map()
  return (tiers || []).map((tier, i) => {
    const added = []
    for (const game of tier.items || []) {
      const key = game.machineName || game.name
      if (!key || seen.has(key)) continue
      seen.set(key, game)
      added.push(key)
    }
    const games = [...seen].map(([key, game]) => ({ ...game, added: i > 0 && added.includes(key) }))
    return { ...tier, games: games.sort((a, b) => Number(b.added) - Number(a.added)) }
  })
}
