# 向上游拆分提交两个纯净 PR 分支

## 本轮：PR #4 上游冲突维护

用户已批准沿用任务并继续处理。当前 PR 为 `pr-workspace-experience`，范围已扩展为账号录入及工作区外观（含必要 Go 后端与绑定）；下方为最初交付历史，不再代表本轮文件限制。

验收：基于最新上游保留双方功能，解决全部冲突；候选 diff 不混入 fork 发布/任务杂项；Go、前端、Wails 构建和测试通过；提交及远端更新前另行确认。上游实际合并状态仅在推送后回读，不能用本地验证冒充。

## 背景

本地 fork `galact-byte/SteamTools` 的 `master` 已包含：融合上游 + 界面美化 + 发布工作流，历史交织（含 merge 提交、`.gitignore`/README/RELEASE_NOTES 等混杂）。要向上游 `xingxing559/SteamTools` 提两个**互不相干、基于上游最新**的纯净 PR。

## 目标

1. 修正 `.gitignore`：按 AGENTS.md §9 让 `.trellis`（workflow/config/spec/tasks/workspace）纳入版本控制，只忽略 runtime/backup/developer（`.trellis/.gitignore` 已处理）；`.gitattributes` 也纳入。提交到 `master` 并推送。
2. 基于 `upstream/master` 生成两个纯净分支，各自 `diff` 相对 `upstream/master` **只含本关注点**：
   - `pr-release-workflow`：仅 `.github/workflows/release.yml` + `RELEASE_NOTES.md`
   - `pr-ui-beautify`：仅 `frontend/src/**`（统一线性图标 `Icon.vue` + 自设壁纸 `useWallpaper.js` + 账号管理布局 + 视觉强化）
3. 推送两分支到 `origin`，供分别向上游提 PR。

## 约束

- 两分支互不包含对方内容，也**不含** `.trellis/`、`AGENTS.md`、`.agents/`、`.pi/`、merge 提交、`.gitignore`/README 杂项。
- 不改动 `upstream/master` 已有内容之外的东西；beautify 分支里对 `egg.js`/`style.css`/`StoreBrowseView.vue` 等的改动，相对上游应只体现"我方美化增量"（合并时已与上游调和）。
- **不自动创建上游 PR**（外部动作，留待人工/主会话复核后再开）。

## 验收标准

- [ ] `git diff --stat upstream/master..pr-release-workflow` 仅列出 `.github/workflows/release.yml`、`RELEASE_NOTES.md`。
- [ ] `git diff --stat upstream/master..pr-ui-beautify` 仅列出 `frontend/src/**`。
- [ ] 两分支已推送到 `origin`；`master` 上 `.trellis` 已版本控制、`.gitignore` 符合 §9。
- [ ] 未创建上游 PR（由主会话复核后处理）。
