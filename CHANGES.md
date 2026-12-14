# 修改记录 — SteamTools

## 2026-12-14 — 玩家手账与 Windows 版本校验（v0.3.0）

### 背景与目标
- 用手账、展架、清单、统计、比对和工具六个书签替换侧栏。账号、资料、愿望单与设置使用双页，批量游戏清单使用跨页表格。

### 影响与兼容性
- 沿用现有账号、缓存和壁纸存储。隔离配置下先后运行 v0.2.4、v0.3.0 和 v0.2.4，账号列表、当前账号、壁纸参数和图片均保留。
- Windows 安装包沿用原安装目录和卸载键。版本号统一取自 `wails.json`；标签与版本号不一致或任一安装验证失败都会阻止发布。

### 文件与实现
| 操作 | 路径 | 说明 |
|---|---|---|
| 新增、修改 | `frontend/src/`、`frontend/tests/` | 章节导航、搜索、翻页、账号切换、双页业务视图与回归测试 |
| 修改 | `internal/steam/errors.go` | 错误提示指向新的设置路径 |
| 新增、修改 | `wails.json`、`frontend/vite.config.js`、`build/windows/`、`.github/workflows/release.yml` | 统一版本来源，校验安装后主程序、卸载记录和卸载结果 |

### 验证
- `node --test frontend/tests/*.test.mjs` 69 项通过。`npm --prefix frontend run build`、`go build ./...`、`go test ./...`、`wails build -platform windows/amd64` 通过。静态引用的 16 种图标均有定义。
- 浏览器使用模拟数据，73 项交互、18 项边界检查通过；覆盖 6 档窗口的浅色、深色和壁纸，以及 2,000 款游戏的示例库。隔离 WebView2 测试构建通过 17 项检查，覆盖账号、设置、缓存与重启恢复。

### 已知限制与后续
- 未用私人账号逐项验证第三方在线服务。Windows 安装和卸载由 Actions 在候选提交上验证，不能以本地便携版启动结果代替。

## 2026-09-11 — Codeg 外观对齐与桌面验收收尾（v0.2.4）

- `frontend/src/style.css`：面板 OKLCH 混色、8px 磨砂；可点击 chip 使用控件圆角，静态标签不变。
- `frontend/src/App.vue`：独立外观页使用正确说明。
- `frontend/tests/`：补充并更新回归，10/10通过；Go build/test、前端构建、Wails Windows构建通过。
- 真实桌面在线应用、重启、本地原图落盘、动画拒绝、迁移、四种填充证据，以及27入口×18环境的布局记录存于外观任务桌面验收记录。
- 配置/接口兼容不变；回退上一版本无需迁移。极低遮罩不保证任意壁纸对比度，遵循用户选择的Codeg自由调节标准，不引入透明度下限。
- 尚未覆盖所有私人账号数据态及外部服务完整业务流程；布局矩阵不代表这些业务均通过。

## PR #4 冲突维护与上游 v1.3.0 同步、fork v0.2.3 发布

### 背景与目标
- PR 候选 `fix/pr4-upstream-v130` 基于上游 `4052515` 重放原 PR `9248f5b`，解决 5 个冲突文件，保留账号录入及工作区外观。
- 本地 master 合并同一上游，额外的 RELEASE_NOTES.md 冲突保留 fork 原发行说明；未创建新发行版。

### 文件与实现
| 操作 | 路径 | 说明 |
|---|---|---|
| 新增 | frontend/src/components/BannedGamesView.vue、internal/steam/banned_games*.go | 上游封禁下架目录；前端适配合法 SVG 图标、主题变量和全局按钮 |
| 修改 | frontend/src/App.vue、utils/egg.js、components/StoreBrowseView.vue | 同时保留外观入口与新增目录、上游商店筛选行为 |
| 修改 | internal/steam/wishlist_compare*.go、charts*.go、frontend/src/utils/compareJobs.js | 上游愿望单区服补价及榜单并行请求 |
| 修改 | app.go、internal/models/types.go、frontend/wailsjs/go/ | 接入上游接口，保留本地接口并收敛绑定生成噪声 |
| 修改 | main.go、wails.json | 上游默认窗口尺寸与安装器产品版本 |

### 影响与兼容性
- 保留 fork 发布流程、原发布说明、账号和壁纸功能；不改真实账号配置/存图。
- PR 候选已提交为 0041689 并推送；master 合并提交为 a4772db。原 PR 9248f5b、原 master 78b0c29 仍可定位原版本。禁止用硬重置清除用户文件。

### 验证
- 两工作区 `go build ./...`、`go test -count=1 ./...`、`npm run build`、`node --test tests/*.test.mjs`：通过，前端各 8/8。
- master `wails build -platform windows/amd64`：通过；PR 最终候选 `wails build -platform windows/amd64 -skipbindings -nosyncgomod -m`：通过（此前完整生成绑定构建也通过）。
- 两工作区各 59 个静态/元数据图标引用合法，`git diff --cached --check` 通过，未解决冲突列表为空。

### 已知限制与后续
- 用户已批准提交、推送及发布；PR 已通过精确 force-with-lease 更新。v0.2.3 使用人工维护的 RELEASE_NOTES.md，通过标签触发正式 Release；CI 及资产回读结果以 GitHub 实际状态为准。
- 本轮未执行真实桌面视觉/交互与 Wallhaven 联网验证。
- 前端单 chunk 超过 500 KiB，构建非阻断警告。
- 本轮未改接口设计或新增合并之外的行为；已评估 spec 更新，无新增代码契约需要记录。
