# 执行计划 · 拆分上游 PR 分支

## 当前维护步骤（优先于下方历史）

1. 已确认最新上游 `4052515`，PR 原提交 `9248f5b`，5 个冲突文件。
2. 在已有 PR 工作区新建候选分支，以最新上游为基线，cherry-pick --no-commit 原 PR 提交，逐块保留双方意图；不提交、不推送。
3. 运行 `go build ./...`、`go test ./...`、前端 `npm run build`、`wails build -platform windows/amd64`、图标键引用检查，收敛自动生成噪声，审查相对最新上游 diff。
4. 用户追加要求：随后将最新上游同步至本地 master，保留本地外观功能和未跟踪文件，运行同等验证。维护性同步无需另建任务。
5. 汇总两工作区候选改动，提交和远端推送前取得明确批准；PR 历史重建需精确 force-with-lease。未经推送不能声称 GitHub 冲突已消除。

---


> 全部在 `E:/vsCode/Programs/SteamTools` 下操作。git 推送走本地凭据管理器（https），
> 遇到 `SSL_ERROR_SYSCALL` 属代理偶发，**重试 3-5 次**即可（`for i in 1..5; git push ... && break; sleep 3`）。
> 起点已知：`upstream/master`=3c9676d，`master` 含全部改动，工作区 `.gitignore` 已按 §9 编辑待提交。

## 步骤 1：master 上把 .trellis 纳入版本控制（修 §9）

```bash
git checkout master
git add .gitignore .gitattributes .trellis
git status --short | head            # 确认只加了 .gitignore/.gitattributes/.trellis（runtime 已被 .trellis/.gitignore 排除）
git commit -m "chore: 按 AGENTS.md §9 版本控制 .trellis 与 .gitattributes（仅忽略 runtime/backup/developer）"
# 重试推送
for i in 1 2 3 4 5; do git push origin master && break; sleep 3; done
```

## 步骤 2：pr-release-workflow（仅工作流 + 说明）

```bash
git checkout -b pr-release-workflow upstream/master
git checkout master -- .github/workflows/release.yml RELEASE_NOTES.md
git add -A
git commit -m "ci: add GitHub Actions release workflow for Windows (portable exe + NSIS) with maintained RELEASE_NOTES"
git diff --stat upstream/master..pr-release-workflow   # 必须只有这两个文件
for i in 1 2 3 4 5; do git push -u origin pr-release-workflow && break; sleep 3; done
```

## 步骤 3：pr-ui-beautify（仅前端美化）

```bash
git checkout -b pr-ui-beautify upstream/master
git checkout master -- frontend/src/
git add -A
git commit -m "feat(ui): unify line-style SVG icons, add local wallpaper, rework account-manager layout, a11y"
git diff --stat upstream/master..pr-ui-beautify        # 必须只有 frontend/src/**
for i in 1 2 3 4 5; do git push -u origin pr-ui-beautify && break; sleep 3; done
```

## 步骤 4：收尾

```bash
git checkout master
git branch -vv
```
报告：两分支的 `git diff --stat upstream/master..<branch>` 结果，确认关注点纯净、无越界文件。

## 禁止

- 不要 `gh pr create`（外部动作，留给主会话复核后开）。
- 不要把 `.trellis/`、`AGENTS.md`、`.agents/`、`.pi/` 带进两个 PR 分支（它们基于 upstream/master，本就不含；`git checkout master -- <限定路径>` 也不会引入）。
