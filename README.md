# SteamTools

面向 Windows 的本地 Steam 查询桌面应用。用自己的 Steam Web API Key 查看账号资料、游戏库、愿望单，并支持多账号比对、商店信息补全和导出。也可浏览 Humble 捆绑、SteamPy CDK 与饰品挂刀参考价。数据保存在本机，不上传账号。

## 下载

Windows 便携版与 NSIS 安装包见 [Releases](https://github.com/galact-byte/SteamTools/releases)（由 GitHub Actions 自动构建）。也可按下方「快速开始」自行构建。

## 功能

**账号管理**

- 多账号（SteamID64 / 自定义 URL 名、区服、Web API Key）；加密导出 / 导入备份
- 网络代理：系统代理、自定义 `http://` / `socks5://`，或直连；可用「测试代理连接」探测 Steam API 与商店
- SteamPy token：本机 DPAPI 加密保存，不进入账号备份、页面不回显
- 按类型清理本地缓存（商店价格、愿望单价格、评测、标签等）
- 账号备份：密码加密导出 / 导入

**账号基础信息**

- 账号总览、用户资料、等级徽章、VAC 封禁、好友列表

**游戏库**

- 拥有游戏：筛选、补全商店价格 / 评测 / 标签，导出 JSON、CSV、Excel
- 最近游玩
- 游戏统计：时长分布、类型与标签、折扣与评测等图表（补全数据后维度更全）

**多账号比对**

- 比对中心：库、愿望单、成就、好友、时长（先出结论再下钻）
- 同组账号 1 小时内可直接出上次结果，「刷新比对」才会重新请求
- 账号检查：批量查看昵称、等级、游戏数、封禁与注册时间

比对依赖对方资料公开；私密账号会跳过并提示，不会中断整批请求。

**愿望单**

- 浏览愿望单；折扣达阈值时发送 Windows 桌面通知
- 跨区服比价（补全商店价格后）

**全局游戏工具**

- 按 AppID 查询游戏成就
- Steam 公开新闻、官方榜单（无需账号与 Key）
- Humble 游戏捆绑（无需账号与 Key；价格跟随站点地区）
- SteamPy 国区 CDK：浏览货架、按名搜索、查看最低 CDK 价（需 token；不提供下单与取码）
- 饰品挂刀：读取 smis.club 公开倒余额列表（CS2 / Dota 2，无需登录；比例仅供参考）

**小工具**

- 等级经验：升级计算、等级查经验、经验反查等级

**其它**

- 任务中心：后台补全商店信息、评测、标签，支持重试失败项
- 汇率换算（公开汇率，仅供参考）
- 浅色 / 深色主题；界面采用统一线性图标，随明暗主题自适应
- 自设壁纸：本地图片作背景，暗度 / 模糊可调，仅存本机
- 运行日志仅保存在本机

## 使用前须知

1. 打开 **账号管理**，申请 [Steam Web API Key](https://steamcommunity.com/dev/apikey)（需登录 Steam）。
2. 填写 SteamID64 或自定义 ID、Key，并选择商店区服。
3. 在对应页面选择账号后点击 **查询**。新闻、榜单、Humble、挂刀无需账号；SteamPy CDK 需先保存 token。
4. 访问 Steam 受限时，在账号管理中配置网络代理，并用「测试代理连接」探测 `api.steampowered.com` 与 `store.steampowered.com`。

部分 Steam 资料（游戏库、愿望单、好友等）需设为公开，否则接口会失败或被跳过。商店价格、评测、标签来自 Steam 商店接口，已下架或无商店页的 AppID 可能显示「无数据」。Humble / SteamPy / 挂刀为非正式或第三方公开页，接口变更可能导致个别功能失效。Steam 接口变更同理。

## 环境要求

- Windows 10 / 11（系统代理、凭据保护、桌面通知按 Windows 实现）
- [Go](https://go.dev/dl/) 1.25+
- [Node.js](https://nodejs.org/) 18+（前端构建）
- [Wails v2](https://wails.io/) CLI

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

## 快速开始

```bash
# 安装前端依赖
cd frontend
npm install
cd ..

# 开发（热重载）
wails dev

# 打包（便携版 exe）
wails build

# 打包并生成 NSIS 安装包
wails build -nsis
```

产物在 `build/bin/`。正式发布的产物由 GitHub Actions 在推送 `v*` 标签时自动构建（见 `.github/workflows/release.yml`）。

## 数据与隐私

配置目录（Windows）：`%AppData%\SteamTools`

| 文件 | 内容 |
| --- | --- |
| `accounts.json` | 账号列表；Web API Key 经 Windows DPAPI 加密后写入 |
| `network.json` | 代理设置 |
| `steampy.json` | SteamPy token；DPAPI 加密，不进入账号备份 |
| `store_prices.json` | 商店 / 愿望单价格缓存 |
| `store_reviews.json` | 评测缓存 |
| `app_genres.json` | 类型与标签缓存 |
| `fx.json` | 汇率缓存 |
| 其它 | Humble、新闻、榜单、封禁、游戏名、补全失败分类等 |

查询与导出记录只写本机日志，不会上传。汇率、挂刀比例为公开参考价，实际结算以 Steam / 对应站点为准。SteamPy 货架每次实时请求，不落本地货架缓存。

## 技术栈

- 后端：[Go](https://go.dev/) + [Wails v2](https://wails.io/)
- 前端：[Vue 3](https://vuejs.org/) + [Vite](https://vitejs.dev/)
- Steam Web API、商店 `appdetails` / 评测接口、部分未文档化服务（如愿望单）
- 第三方公开页：Humble Bundle、SteamPy、smis.club

## 目录结构

```
SteamTools/
├── app.go / extra*.go / main.go  # Wails 绑定与窗口入口
├── internal/
│   ├── steam/                    # Steam / 商店 / 第三方请求
│   ├── settings/                 # 账号与 SteamPy 配置
│   ├── httpx/                    # HTTP 客户端与代理
│   ├── credential/               # Key / token 加密存储
│   ├── fx/                       # 汇率
│   └── models/                   # 共享数据结构
├── frontend/src/                 # Vue 页面与组件
└── build/                        # Wails 打包资源与输出
```
