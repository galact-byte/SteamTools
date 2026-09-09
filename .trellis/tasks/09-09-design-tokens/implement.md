# 执行计划：统一按钮与设计 token

## 阶段一 · 加不删（安全基线）

- [ ] 1.1 `style.css` `:root` 补四组 token（圆角 / 字号 / 控件高度 / 间距）
- [ ] 1.2 `style.css` 新增全局 `.btn` 基础 + `.sm` / `.lg` / `.primary` / `.danger` / `.ghost` / `.block` / `:disabled`
- [ ] 1.3 `style.css` 新增全局 `.chip` + 语义变体
- [ ] 1.4 构建验证 —— 此时界面应**无任何变化**（组件内 scoped 规则特异性更高仍生效）

> 验证：`npm run build`；界面无变化即基线正确。若此时已有变化，说明某处按钮原本就没有局部定义，记录下来。

## 阶段二 · 逐文件删除局部定义

按依赖从轻到重推进，每批构建一次。

- [ ] 2.1 **轻量组件**（仅 `.btn` + `:disabled`，无变体）
      `AchievementCompareView` / `DashboardView` / `FriendsCompareView` / `FriendsView` /
      `LibraryCompareView` / `OwnedGamesView` / `PlaytimeStatsView` / `PriceComparePanel` /
      `WishlistCompareView` / `WishlistView`
- [ ] 2.2 构建验证
- [ ] 2.3 **含 `.primary` 变体**
      `AccountBar` / `AccountMultiSelect` / `CompareShell` / `ConfirmDialog` / `DlsiteView` /
      `ExportPicker` / `GameStatsView` / `HikariFieldView` / `HumbleBundlesView` / `NewsView` /
      `PlayersOnlineView` / `SteamGalView` / `SteampyCdkView`
- [ ] 2.4 构建验证
- [ ] 2.5 **结构特殊**（选择器非独立 `.btn` 或含布局特例）
      `MiniToolFrame`（保留 `align-self`）/ `StoreBrowseView` / `TaskCenter`
- [ ] 2.6 **最重**：`AccountsView`（含 `.sm` / `.ghost` / `.block` / `.danger` 全套变体）
- [ ] 2.7 构建验证
- [ ] 2.8 全局搜索确认 `.btn {` 仅剩 `style.css` 一处

## 阶段三 · 档位校准

- [ ] 3.1 扫描表格行内、工具条位置的按钮，补 `.btn.sm`
- [ ] 3.2 弹窗主操作按钮补 `.btn.lg`
- [ ] 3.3 标签类控件收敛到全局 `.chip`
- [ ] 3.4 清理 AI 味痕迹：
      - `.section-head h3::before` 渐变改实色
      - hover `transform: translateY()` 6 处改背景变化
      - 模糊半径 > 12px 的阴影 6 处收敛到 token

## 阶段四 · 验证

- [ ] 4.1 `npm run build`
- [ ] 4.2 `go build ./...`
- [ ] 4.3 `go test ./...`
- [ ] 4.4 `wails build -platform windows/amd64`
- [ ] 4.5 脚本核对所有 `<Icon name=>` / `icon=` / `empty-icon=` 均存在于 `Icon.vue` PATHS
- [ ] 4.6 启动产物，逐视图核对按钮渲染：无裸按钮、无布局溢出、暗色主题正常
- [ ] 4.7 孤立 CSS 类检查，清理删除后无引用的残留规则

## 回滚点

- 阶段一后：`git checkout -- frontend/src/style.css`
- 阶段二各批次后：`git checkout -- <具体文件>`，单文件粒度互不影响
- 整体：本任务不改模板结构与逻辑，任何时候可整体 `git checkout -- frontend/src/`

## 验证命令

```bash
# 确认局部定义已清空
grep -rn "\.btn\s*{" --include="*.vue" frontend/src/

# 确认 padding 收敛
grep -rhoE "padding: *[0-9]+px [0-9]+px" --include="*.vue" frontend/src/ | sort | uniq -c | sort -rn | head

# 构建
cd frontend && npm run build
```
