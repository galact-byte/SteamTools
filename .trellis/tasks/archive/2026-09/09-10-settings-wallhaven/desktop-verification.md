# 真实桌面补验（2026-09-11）

## 最终结论（取代下方按时间保存的旧缺口清单）

用户随后明确以 Codeg 为准，拒绝新增透明度下限。因此低遮罩截图是自由调节行为的边界记录，不再以“任意图0%遮罩始终清楚”作为验收要求。Codeg 参考源码 commit `fc92037f0c8162561afc134f8d45411518e323e2`；本轮对齐 OKLCH 面板混色和8px磨砂，并修正可点击 chip 圆角、外观页说明。

此前功能缺口已经由下方时间线中的真实补验闭环：在线应用/重启/本地无损导入/动画拒绝/迁移/四种填充/清除。未改用户账号与壁纸，测试目录保留。

最终样式检查：`desktop-evidence/matrix.json` 是27导航入口×3宽度（900/1280/1920）×2主题×3背景状态，共486组DOM布局观测；18张matrix截图为账号管理代表场景，不声称486张逐一视觉验收。另运行27入口亮暗54张截图并查看六张联系表，涵盖表单空态、加载、真实公开列表与设置。私人账号数据态未全量验证。900px新闻表格子项越界属于内部横向滚动容器，不是整个页面溢出。账号弹窗实测背景为不透明 rgb(26,35,50)，公开证据 `modal-manual.png`；含本机账号的截图已移出提交目录。

最终验证：`go build ./...`、`go test ./...`、`node --test frontend/tests/*.test.mjs`（10/10）、`npm run build`、`wails build -platform windows/amd64`通过；33个静态引用图标键均存在（动态引用不计入该数字）。前端大包警告仍存在。

归档按当前批准范围完成，不表示所有第三方业务和私人账号状态均已测试。下方历史中的“暂不归档/尚未确认/确认缺陷”保留为调查过程，不作为最终状态。


## 环境与数据隔离

运行本仓库 `build/bin/SteamTools.exe`，启动时仅对测试子进程设置 APPDATA 为 `%TEMP%/SteamTools-qa-isolated`。测试账号列表为空；未修改用户原账号或原壁纸文件。测试目录由本轮新建，保留以供复查，无需覆盖或还原用户数据。WebView 的 localStorage 不保证随 APPDATA 完全隔离，因此本轮未进行旧配置迁移注入或主题持久化测试。

## 已确认

- 实际桌面打开壁纸市场，自动展示真实 Wallhaven 缩略图。
- 点击第一张图片后，实际 WebView 显示背景；后端隔离目录生成 `wallpaper.jpg`，4,455,320 字节。
- 关闭并重新启动测试进程后，账号管理页继续显示该背景，卡片与侧栏透明，浅色文字可辨。
- 实际系统文件选择框导入随机生成的静态 PNG，5,769,372 字节；落盘 `wallpaper.png` 与原图 SHA-256 均为 `DC8F1185464AF89B637AEF1EB93B3EE459B314F534DC928B1A20229108317F29`，确认 >5 MB 原图无损保存。
- `go test ./...` 和 Node 8/8 回归通过。
- `STEAMTOOLS_LIVE_WALLHAVEN=1 go test -run TestWallhavenLiveThumbnail -count=1 -v .` 通过：id=lydkg2，HTTP 200，image/jpeg，18,388 字节。

截图归档到本任务 `desktop-evidence/`：市场结果、在线应用、浅色外观、重启后账号页。完整桌面截图包含无关窗口/本机目录，不纳入版本控制。

## 最后补验结论（2026-09-11）

- 原生文件选择完成后，实际前端提示「不支持动图：动画壁纸会让界面明显卡顿」，原壁纸 stamp=1789058355250 保持不变。证据：animation-rejection.json/png。此前原生弹窗路径错误层遮挡造成选择未完成，已排除。
- 真实 Wallhaven lydkg2 复杂图在亮暗主题、0% 遮罩与30%面板下截图：real-light-low.png / real-dark-low.png。浅色说明文字与侧栏次级文字对比度不足，A6 未满足；这是确认缺陷而非证据不足。
- 2026-09-11 用户追加全量样式排查与修复，并授权全部通过后提交推送、有产品更新则发布。该对比度问题与整体样式验收共同处理；不得先归档成通过。

## 后续后台补验（2026-09-11）

发行版 Wails loader 会清除 WebView2 环境变量覆盖，因此仅设置 `WEBVIEW2_USER_DATA_FOLDER` 并不能保证隔离。改用本地测试构建：Go overlay 设置 `WebviewUserDataPath`，复制已安装 Wails 模块到 `.trellis/.runtime/wails-qa` 后仅增加本机调试端口 19333。产品源码及原模块缓存均未修改；这是带测试仪器的真实 Wails/Go 链路，不是发行 exe 原样测试，也没有 mock 绑定。

- 独立 WebView profile：`%TEMP%/SteamTools-qa-cdp`；后端沿用隔离 APPDATA。
- 四种填充经 DOM change 事件触发现有 UI 处理函数，真实 Go GetWallpaper 返回与 CSS 完全一致，见 `desktop-evidence/fill-results.json`。
- 点击移除后 Go 返回无 file、enabled=false，DOM 删除 --wp-image，见 `clear-results.json`。
- 在独立 profile 注入旧版 PNG data URL、dim=45、blur=3 后刷新，真实迁移得到 wallpaper.png、mask=0.45、blur=3，三个旧键均清除，见 `migration-results.json`。
- 亮暗主题 0% 遮罩/30% 面板截图已查看，见 qa-light-low.png / qa-dark-low.png。暗色使用随机噪声大图，亮色使用迁移生成的纯色图；因此只能证明这些输入下的渲染，不能声称复现了用户原图所有复杂内容的对比度。
- Go build、Go 全量测试、前端 8/8 测试再次通过。
- 动画文件对话框的后台输入尝试未产生前端错误提示；不能判为产品接受了动画，因为文件选择没有完成，原壁纸 stamp 保持不变。底层动画拒绝仍有单元测试，真实弹窗提示未确认。

## 尚未确认，不能勾选通过（以下旧清单由上述补验逐项缩小）

- 真实桌面深色主题与极低遮罩、四种填充、清除后恢复。
- 真实文件对话框的动画拒绝提示（底层拒绝有自动化覆盖）。
- 旧版本 localStorage 迁移（不得以模拟或新配置重启替代）。
- 本轮未复验所有账号业务交互和市场分页/分类。

## 工具边界

gameqa 截图与点击在本机 DPI 下不完全同尺度；截图尺寸为 1539×844，而实际桌面渲染范围更大。文件对话框不出现在主窗口后台截图中。全局 SendKeys 焦点不可靠，后续使用指定进程窗口下的控件操作。桌面键鼠保护再次报告用户活动，暂停进一步全局输入，不据此判断产品失败。任务暂不归档。
