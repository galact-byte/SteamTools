/**
 * @typedef {import('../types/compare').ComparePageConfig} ComparePageConfig
 */

const PUBLIC_HINT = '账号资料须公开；私密账号会跳过并提示，不中断批量流程。'

/** @type {Record<string, ComparePageConfig>} */
export const COMPARE_CONFIGS = {
  library: {
    minAccount: 2,
    showAppIdInput: false,
    showCheckbox: true,
    checkboxText: '包含未玩过的游戏（0 时长）',
    checkboxDefaultOn: true,
    actionBtnText: '开始比对',
    riskTip: '',
    isReverseApi: false,
    emptyTitle: '尚未比对游戏库',
    emptyDescription: '先勾选至少 2 个账号，再选择「库比对」后开始。优先使用本地已缓存的游戏库。',
    hint: PUBLIC_HINT + ' 库比对优先使用本地已缓存的游戏库。共同游戏为至少 2 个账号都有。',
  },
  wishlist: {
    minAccount: 2,
    showAppIdInput: false,
    showCheckbox: false,
    checkboxText: '',
    actionBtnText: '开始比对',
    riskTip: '价格/折扣来自商店接口，Steam 更新可能随时失效。',
    isReverseApi: true,
    emptyTitle: '尚未比对愿望单',
    emptyDescription: '选择至少 2 个公开愿望单账号。共同项为至少 2 个账号都有的游戏。',
    hint: PUBLIC_HINT,
  },
  achievement: {
    minAccount: 2,
    showAppIdInput: true,
    showCheckbox: false,
    checkboxText: '',
    actionBtnText: '开始比对',
    riskTip: '',
    isReverseApi: false,
    emptyTitle: '尚未比对成就',
    emptyDescription: '先选游戏再勾选至少 2 个账号。先看完成率差距，再下钻共同解锁（所有成功账号都已解锁）、仅该号解锁与都未解锁。',
    hint: PUBLIC_HINT + ' 共同解锁表示所有成功返回的账号都已解锁该成就。',
  },
  friends: {
    minAccount: 2,
    showAppIdInput: false,
    showCheckbox: false,
    checkboxText: '',
    actionBtnText: '开始比对',
    riskTip: '好友列表须公开；私密账号会跳过并提示，不中断批量流程。',
    isReverseApi: false,
    emptyTitle: '尚未比对好友',
    emptyDescription: '选择至少 2 个好友列表公开的账号。共同好友为至少 2 个账号都有的人。',
    hint: PUBLIC_HINT,
  },
  playtime: {
    minAccount: 2,
    showAppIdInput: false,
    showCheckbox: true,
    checkboxText: '包含未玩过的游戏（0 时长）',
    actionBtnText: '开始统计',
    riskTip: '',
    isReverseApi: false,
    emptyTitle: '尚未统计时长',
    emptyDescription: '选择至少 2 个公开游戏库账号，看合计时长与跨账号差。单账号图表请用「游戏统计」。',
    hint: PUBLIC_HINT,
  },
  inspect: {
    minAccount: 1,
    showAppIdInput: false,
    showCheckbox: false,
    checkboxText: '',
    actionBtnText: '批量查询',
    riskTip: '',
    isReverseApi: false,
    emptyTitle: '尚未检查账号',
    emptyDescription: '勾选账号后批量查看昵称、等级、游戏数、封禁。1 小时内同组账号可直接出上次结果。',
    hint: PUBLIC_HINT,
  },
}

export const COMPARE_HUB_KINDS = [
  { id: 'library', label: '库比对' },
  { id: 'wishlist', label: '愿望单比对' },
  { id: 'achievement', label: '成就比对' },
  { id: 'friends', label: '好友比对' },
  { id: 'playtime', label: '时长统计' },
]

export const COMPARE_PAGE_KIND = {
  wishcompare: 'wishlist',
  achcompare: 'achievement',
  friendcompare: 'friends',
  playtime: 'playtime',
}
