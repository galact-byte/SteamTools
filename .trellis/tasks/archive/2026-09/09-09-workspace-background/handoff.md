# 工作区背景 / 外观设置 —— 交接状态

> 更新时间：2026-09-09　最后提交：`442318a`　工作区：Clean

## 一、已完成并提交

| 提交 | 内容 |
|---|---|
| `c555f39` | 壁纸后端存图（`internal/settings/wallpaper.go` 魔数校验 + `%AppData%/SteamTools/wallpaper.<ext>`）、`/__wallpaper` assetserver 中间件、4 个 wails 绑定、前端 `useWallpaper.js` 重写、主题感知遮罩、四种填充方式、导入账号地区选择 |
| `87bae90` | Trellis 任务文档记录实现落点与验证结果 |
| `442318a` | **侧栏跟随主题配色**（见下）+ 玻璃模糊增强 + 默认值调整 |

### 442318a 修的是什么

用户反馈：浅色主题 + 壁纸时，左侧栏文字看不清。

根因：侧栏原本是硬编码 Steam 深蓝渐变底 + 硬编码浅色字 `#c7d5e0`。开壁纸后 `style.css` 把侧栏底色改成跟随 `--surface`（浅色主题 = 白），**但文字还是浅色** → 浅字压白底，直接消失。

修法（对齐 Codeg：底和字一起跟主题走）：
- `App.vue` 侧栏 scoped 样式全部变量化：底 `--surface-2`、字 `--muted`/`--text`、边框 `--border`、hover `color-mix(--text 8%)`、active `color-mix(--accent 16%)` + `--accent` 文字与指示条
- `style.css` 壁纸态玻璃：面板 `blur(18px) saturate(1.2)`、侧栏 `blur(20px) saturate(1.2)`（原 8/12px 太弱，壁纸细节透出来跟文字打架）
- 默认值：遮罩 `0.82 → 0.70`、面板不透明度 `0.30 → 0.62`、面板下限 `0.05 → 0.15`（`wallpaper.go` `minPanelAlpha` + `useWallpaper.js` + AccountsView 滑块 `min=15`）

验证：`go build ./...` + `go test ./...` 全绿；`npm run build` 通过；`vite preview` 实测遮罩 0（最严苛）浅色主题下侧栏 `background: srgb(0.93,0.95,0.96)/0.8`、文字 `rgb(26,35,50)`、`backdrop-filter: blur(20px) saturate(1.2)`，截图确认全部可读。

## 二、用户提出但尚未实现的两件事

### 1. 独立设置页（对标 Codeg）

用户原话：
- 「你这个外观，不能像 codeg 那样弄一个单独的设置吗？」
- 「那个也不是只设置壁纸的，而且那个设置壁纸后还能看到其他内容」

现状：所有设置项挤在**账号管理页**的设置卡片里，7 个 tab（API Key / 外观 / 折扣监控 / 网络代理 / SteamPy / 汇率 / 本地缓存），入口埋得深。

Codeg 的形态（已摸底，见 `.trellis/tasks/09-09-workspace-background/` 相关记录）：独立设置外壳 `SettingsShell`，左侧竖排分类 nav（常规 / 外观 / 智能体 / MCP / Skills / 快捷键 / 版本控制 / 系统 / 消息渠道 / Web 服务 / 模型供应商），右侧内容区；外观页含主题外观、主题颜色、自定义样式、窗口缩放、字体、**工作区背景**（启用 / 图片 / 填充 / 遮罩不透明度 / 图片模糊 / 面板不透明度）。

建议落法：
- 新建 `frontend/src/components/SettingsView.vue`，把 AccountsView 里的设置卡片整块搬过去（含状态与方法），账号管理页只留账号相关
- 侧栏底部或顶栏加「设置」入口（独立视图，不是弹窗）
- 内部沿用左 nav + 右内容的两栏结构
- 注意：设置卡片在 AccountsView 里约 300-500 行，含 API Key / 代理 / SteamPy / 汇率 / 缓存 的状态与方法，抽离时要一并迁移，别漏 emit/props

### 2. 壁纸市场（Wallhaven）

用户原话：「还有不能也接个壁纸市场？」「codeg 用的 Wallhaven」

Wallhaven API v1 要点（实现前建议再核一次官方文档）：
- 搜索：`GET https://wallhaven.cc/api/v1/search?q=&categories=100&purity=100&sorting=toplist&page=1`
- `categories` 三位开关（general/anime/people），`purity` 三位（sfw/sketchy/nsfw）——**只开 sfw**，NSFW 才需要 API key
- 响应 `data[]`：`id` / `path`（原图直链）/ `thumbs.{small,large,original}` / `dimension_x,y` / `file_type`
- 限流约 45 req/min，需要节流与错误提示
- 缩略图域名 `th.wallhaven.cc`，WebView 里 `<img>` 直连可能遇到防盗链或代理问题；本项目已有 `internal/httpx`（含代理配置），**建议图片走 Go 后端拉取**，与现有网络代理设置一致

后端接入点已经现成：
- `internal/settings/wallpaper.go` 的 `SaveWallpaperImage(data []byte, ...)` 已做魔数校验（PNG/JPEG/静态 WebP、≤16MB、拒动画）
- 只需新增「按 URL 下载 → 交给 SaveWallpaperImage」的绑定，前端网格选图后调用即可

## 三、环境与踩坑备忘

- **别用当前的 dev server 做可视验证**：本机 5173-5177 有多个 vite 实例，HMR 状态会脏（曾出现 `:root` 变量全空、侧栏撑满整窗的假象，实际 CSS 完全正常）。正确做法：`npm run build` 后 `npx vite preview --port 4180`，再用 Playwright 验证。
- 浏览器里没有 wails 绑定，`ListLocalSteamAccounts` 等会报 `Cannot read properties of undefined`，属正常；壁纸要靠 `document.documentElement` 注入 `--wp-*` 变量模拟。
- 壁纸相关 CSS 变量：`--wp-image` / `--wp-mask` / `--wp-panel` / `--wp-blur` / `--wp-scale`，配合 `html.has-wallpaper` 类。
- 浮层（`.modal` / `.as-panel` / `.egg-card` / `#task-center-panel`）在壁纸下强制实色，不要给它们加半透。
- 验收必须跑 `wails build -platform windows/amd64` 出 exe 让用户实机验证——浏览器验证不能代替。
