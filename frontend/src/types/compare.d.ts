/**
 * 多账号比对页配置与账号标签类型。
 * 前端为 Vue SFC + JS，此文件供 IDE / 后续 TS 迁移使用。
 */

export interface SavedAccount {
  id: string
  label: string
  steamId: string
  hasWebKey?: boolean
  isActive?: boolean
  level?: number
  gameCount?: number
}

export interface SteamIdToken {
  steamId: string
  valid: boolean
  error: string
  label: string
}

export interface ComparePageConfig {
  minAccount: number
  showAppIdInput: boolean
  showCheckbox: boolean
  checkboxText: string
  actionBtnText: string
  riskTip: string
  isReverseApi: boolean
  emptyTitle: string
  emptyDescription: string
  hint: string
}

export interface CompareSubmitPayload {
  steamIds: string
  includeZero: boolean
  appId: number
  force?: boolean
}

export interface CompareFailure {
  steamId: string
  reason: string
  kind: 'failed' | 'excluded' | 'invalid' | string
}
