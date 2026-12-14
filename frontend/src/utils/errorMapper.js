const ERROR_MAP = [
  [/榜单获取失败/i, '榜单获取失败，请检查代理或稍后重试'],
  [/SteamGalgame 获取失败/i, 'SteamGalgame 获取失败，请检查代理或稍后重试'],
  [/DLsite 获取失败/i, 'DLsite 获取失败，请检查代理或稍后重试'],
  [/Hikari Field .*获取失败/i, 'Hikari Field 货架获取失败，请检查代理或稍后重试'],
  [/Humble 捆绑获取失败/i, 'Humble 捆绑获取失败，请检查代理或稍后重试'],
  [/新闻获取失败/i, '新闻获取失败，请检查代理或稍后重试'],
  [/代理连接异常|请检查代理配置/i, '网络请求失败，代理连接异常，请检查代理配置'],
  [/直连访问Steam|请开启代理/i, '网络请求失败，直连访问Steam接口失败，请开启代理'],
  [/Web API Key|WebKey|web key/i, '请在「设置 → API Key」保存有效的 Web API Key'],
  [/权限不足|Forbidden|403/i, 'Web API Key 无效或权限不足，请检查 Key 是否正确'],
  [/429|Rate.?Limit|过于频繁/i, 'Steam 请求过于频繁，请稍后再试'],
  [/401|资料私有|未公开|private profile|无权访问/i, '账号资料私有，无法获取数据'],
  [/愿望单/i, '愿望单接口可能已失效，或该账号愿望单为私密'],
  [/VAC信息查询失败|GetPlayerBans/i, 'VAC信息查询失败，请检查网络或稍后重试'],
  [/SteamID64|17 位/i, 'SteamID64 必须为 17 位数字'],
  [/AppID/i, 'AppID 无效，请输入正确的游戏 ID'],
  [/请先添加账号|NoAccounts/i, '请先在「账号管理」中添加账号'],
  [/账号不存在/i, '所选账号不存在，请刷新账号列表'],
  [/代理地址格式无效/i, '代理地址格式无效，示例 http://127.0.0.1:7890'],
]

export function mapSteamError(err) {
  if (!err) return '未知错误'
  const msg = typeof err === 'string' ? err : (err.message || String(err))
  if (/SteamPy|SMIS/.test(msg)) return msg
  if (/成功|已保存|已更新|已启用|已停用|已启动|已停止|已删除|已复制/.test(msg)) return msg
  for (const [pattern, friendly] of ERROR_MAP) {
    if (pattern.test(msg)) return friendly
  }
  if (msg.length > 120) return msg.slice(0, 120) + '…'
  return msg
}

export function isPrivateError(msg) {
  return /未公开|资料私有|Private|private|401|无权访问/i.test(msg || '')
}
