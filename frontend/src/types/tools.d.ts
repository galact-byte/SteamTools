/**
 * 全局游戏工具页：AppID 输入与查询壳类型。
 * 前端为 Vue SFC + JS，此文件供 IDE 使用。
 */

export interface AppIdToken {
  appId: string
  valid: boolean
  error: string
}

export interface AppIdParseOptions {
  max?: number
  single?: boolean
}

export interface ToolFailure {
  steamId?: string
  id?: string
  reason: string
  kind?: string
}
