package steam

import "errors"

var (
	ErrInvalidSteamID      = errors.New("SteamID64 必须为 17 位数字")
	ErrInvalidVanityURL    = errors.New("自定义 ID 无效或不存在")
	ErrNetwork             = errors.New("网络请求失败")
	ErrTimeout             = errors.New("请求超时")
	ErrHTTP                = errors.New("HTTP错误")
	ErrForbidden           = errors.New("Web API Key 无效或权限不足")
	ErrWishlistUnavailable = errors.New("愿望单接口可能已失效，或该账号愿望单为私密")
	ErrWebKeyRequired      = errors.New("请填写 Web API Key 或先保存配置")
	ErrPrivateProfile      = errors.New("账号资料未公开，无法获取数据")
	ErrInvalidAppID        = errors.New("AppID 无效")
	ErrRateLimited         = errors.New("请求过于频繁，请稍后再试")
	ErrChartsUnavailable   = errors.New("榜单获取失败，请检查代理或稍后重试")
	ErrNewsUnavailable     = errors.New("新闻获取失败，请检查代理或稍后重试")
	ErrBansUnavailable     = errors.New("VAC信息查询失败，请检查网络或稍后重试")
	ErrBrowseUnavailable   = errors.New("商店浏览失败，请检查代理或稍后重试")
	ErrHumbleUnavailable   = errors.New("Humble 捆绑获取失败，请检查代理或稍后重试")
	ErrSteamPyNoToken      = errors.New("请先在「设置 → SteamPy」填写 token")
	ErrSteamPyAuth         = errors.New("SteamPy 未登录或 token 已失效，请重新填写")
	ErrSteamPyUnavailable  = errors.New("SteamPy 请求失败，请检查代理或稍后重试")
	ErrSmisAuth            = errors.New("SMIS 签名失效，站点可能改了鉴权")
	ErrSmisUnavailable     = errors.New("SMIS 请求失败，请检查代理或稍后重试")
	ErrSmisBadJSON         = errors.New("SMIS 请求格式无效")
)
