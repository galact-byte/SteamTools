# 验证记录 — 工作区背景

提交：`c555f39`

## 实现落点

| 层 | 文件 | 说明 |
|---|---|---|
| 后端存图 | `internal/settings/wallpaper.go` | 魔数校验 + 落盘到 `%AppData%/SteamTools/wallpaper.<ext>`，参数钳位 |
| 后端测试 | `internal/settings/wallpaper_test.go` | `DetectImageKind` / `SaveWallpaperImage` / 参数钳位 |
| 供图 | `main.go` | assetserver `Middleware` 处理 `/__wallpaper`，带 stamp 破缓存 + immutable 强缓存 |
| 绑定 | `app.go` | `GetWallpaper` / `SaveWallpaperSettings` / `ChooseWallpaperImage` / `ClearWallpaperImage` / `ImportWallpaperDataURL` |
| 样式 | `frontend/src/style.css` | `--bg-solid` 分层；遮罩 `color-mix(in srgb, var(--bg-solid) X%, transparent)`；`--wp-panel` 驱动面板玻璃 |
| 状态 | `frontend/src/composables/useWallpaper.js` | 全量接后端，旧 localStorage base64 首启迁移 |
| 界面 | `AccountsView.vue` 外观 tab | 选择/清除壁纸、显示开关、填充方式、遮罩浓度、面板不透明度、背景模糊 |

## 与旧实现的差异（缺陷修复）

1. 遮罩原为硬编码 `rgba(8,12,18,dim)`，浅色主题开壁纸整屏压黑 → 现由主题色派生。
2. 玻璃原只覆盖 `.panel` / `.sidebar` 且颜色硬编码深色 → 现覆盖主内容面板、顶栏、侧栏、表头，颜色跟随主题、透明度可调。
3. 填充方式原写死 cover + `scale(1.06)` → 现四种可选。
4. 存储原走 localStorage base64（需降采样 + 配额逐级压缩，掉画质）→ 现后端存原图。
5. 浮层（弹窗 / `.as-panel` / `.egg-card` / 任务中心）强制实色，避免半透叠半透糊成一片。

## 自动化验证

- `go build ./...` 通过
- `go test ./...` 全绿（credential / settings / steam / steamlocal）
- `wails build -platform windows/amd64` 通过，`build/bin/SteamTools.exe` 16.4 MB
- 图标键比对：无缺失（`ToolShell.vue` 的 `emptyIcon` 为 props 名，属脚本误报）

## 可视验证（Playwright，dev server + 注入测试图）

| 场景 | 结论 |
|---|---|
| 浅色主题 mask 0.82 | 遮罩往白淡化，未压黑；面板玻璃与文字对比度正常 |
| 暗色主题 mask 0.82 | 遮罩往深色淡化，正常 |
| 暗色 mask 0.35 + panel 0.55 | 弱遮罩下壁纸清晰可见，界面文字仍可读 |
| 平铺填充 | 背景按图块重复，生效 |
| 添加账号弹窗 | `getComputedStyle` 背景 `rgb(26,35,50)` 无 alpha，实色 |
| 外观 tab | 六项控件全部渲染：2 按钮 + 1 勾选 + 1 下拉 + 3 滑块 |

## 待真机验收

浏览器 dev 环境没有 Wails 绑定，以下需在 `build/bin/SteamTools.exe` 内确认：

1. 「选择壁纸」调起系统文件对话框并落盘，重启后仍在
2. 选中 GIF / 动画 WebP 时被拒绝并给出提示
3. 旧版 localStorage 壁纸自动迁移
