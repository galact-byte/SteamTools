# 实施与验证计划

## 启动门槛
- [x] 用户已批准实施并确认仅外观独立，随后 task.py start。
- [ ] 读取 frontend-design + reference、ui-ux-pro-max、test-driven-development、change-log；读取两个 context manifest。
- [ ] 补核 Wallhaven 官方 API 文档并将结果写入 research；若影响已批准范围，回到规划。

## 有序执行
0. 优先处理截图反馈：复现账号 `.card` 漏覆盖与侧栏可读性；先记录失败的样式/浏览器断言，再最小修复表面范围，保持弹窗实色。对比运行产物与当前源码，不以未验证的“旧版本”解释截图。全窗复验后再推进设置/市场。
1. 记录基线：保留前序 internal/wallhaven/client_test.go；运行已有红测确认缺实现。检查 AccountsView 外观依赖，确保其余六类设置及事件链不迁移。
2. RED：补 URL 重定向、超限 JSON/图片、取消、错误分页、错误内容等边界测试。GREEN：最小实现 Wallhaven 客户端与代理复用，不增加依赖。
3. RED：绑定/中间件受控下载、非法 ID/路径、保存失败保留旧壁纸测试。GREEN：接入 Wails 方法与缩略图专用路由，更新生成绑定。
4. 仅迁移外观到 AppearanceView，参考 Codeg 功能分区；其余六类设置原位验证，回归账号 CRUD/导入/备份，避免把迁移与新市场 bug 混在一起排查。
5. 接入市场组件与 useWallpaper 应用结果；验证加载、空态、错误、翻页、快速切分类、销毁后回调、重复应用。
6. 全范围 trellis-check：审查前序测试与全部本任务差异，不仅检查最后一块；修复后重新验证。
7. 亮/暗 × 无/有壁纸 × 三档窗口宽度检查，含侧栏、设置、账号列表和浮层；截图记录真实可读性，禁使用污染的现有 Vite dev 实例。
8. 更新本任务 verification.md、根 CHANGES.md（按 change-log）、必要 spec；提交前按 workflow 给一次提交清单确认，不自动推送/发布。

## 验证命令与证据
- `go test ./internal/wallhaven`：现有红测→全绿，补充失败分支。
- `go test ./...` 与 `go build ./...`。
- `cd frontend && npm run build`；先读 package.json，有已安装测试脚本则运行，无则使用现有工具或 Node 标准测试，不擅自安装。
- `wails build -platform windows/amd64`，记录产物路径。
- 用脚本核对所有 Icon name / icon / empty-icon 是否属于 Icon.vue PATHS。
- 使用构建后的 vite preview 独立端口与 Playwright，记录 mock 场景与真实联网场景的区别。
- Go httptest 使用真实图片 fixture + 临时目录验证搜索→下载→存图→读取；网络可用时做低频真实 Wallhaven 搜索/缩略图验证。
- 桌面真实应用会改用户壁纸，必须事前取得明确覆盖批准并备份；不可用时明确列为未验证，不声称完整桌面端到端通过。

## 回滚点
每步保留清晰 diff；不删除不明文件、不覆盖真实账号配置。测试若需要改真实存储先询问，优先临时目录隔离。连续三次同类修复失败，停止盲改并记录根因证据。
