export const MINI_TOOLS = [
  { id: 'minitools', label: '小工具首页', icon: 'toolbox', hub: true, desc: 'Steam 常用查询与计算器' },
  { id: 'levelcalc', label: '等级经验', icon: 'calculator', desc: '升级计算、等级查经验、经验反查等级' },
]

export const MINI_TOOL_PAGE_IDS = MINI_TOOLS.map(t => t.id)

export function isMiniToolPage(id) {
  return MINI_TOOL_PAGE_IDS.includes(id)
}

export function miniToolOf(id) {
  return MINI_TOOLS.find(t => t.id === id) || MINI_TOOLS[0]
}

export function miniToolEntries() {
  return MINI_TOOLS.filter(t => !t.hub)
}

export function miniNavItems() {
  const tools = miniToolEntries()
  if (tools.length < 2) return tools.map(t => ({ id: t.id, label: t.label, icon: t.icon }))
  return MINI_TOOLS.map(t => ({ id: t.id, label: t.hub ? '小工具首页' : t.label, icon: t.icon }))
}
