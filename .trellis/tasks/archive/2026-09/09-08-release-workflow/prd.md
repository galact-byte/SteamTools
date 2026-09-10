# GitHub 发布工作流：Windows 便携版 + 安装包发布

## 最终验收与方案变更

用户后续批准将初版「仅 draft、不触发发布」调整为：推送 `v*` 标签自动创建正式 Release（`draft: false`），普通分支推送不发布，手动运行仅生成构建 artifact。以下旧章节保留为初始需求历史，以本节最终约定为准。

- [x] `.github/workflows/release.yml` 已实现 Windows/amd64 便携版与 NSIS 安装包构建，NSIS 失败允许仅发布便携版。
- [x] 正文取自人工维护的 `RELEASE_NOTES.md`；README 已说明实际触发条件和发布行为。
- [x] 经用户批准发布 v0.2.3，工作流 `34494166798` 成功，便携版与安装包步骤均成功。
- [x] 已回读正式 Release（非草稿、非预发布），资产为 `SteamTools-v0.2.3-windows-amd64.exe`（16,231,936 字节）与 `SteamTools-v0.2.3-setup.exe`（8,637,505 字节）。
- [x] 本任务是 fork master 上的发布管线建设，没有独立 PR；上游 PR #3 的标签读取兼容修复归属已归档的上游交付任务。

验证依据：https://github.com/galact-byte/SteamTools/actions/runs/34494166798 ，https://github.com/galact-byte/SteamTools/releases/tag/v0.2.3 。用户已批准本轮归档；无须再次发布或改动代码。

## 初始方案（历史）

## 背景

SteamTools 是 Wails v2（Go + Vue3）的 **Windows 专属**桌面应用，远端 `github.com/galact-byte/SteamTools`，此前**无任何 CI/CD**。需要一条 GitHub Actions 工作流，在远端自动构建并发布安装包。

## 目标

推送版本标签（或手动触发）时，自动在 GitHub 上构建 Windows 产物并创建 **draft** Release；发布说明取自仓库内人工维护的 `RELEASE_NOTES.md`。

## 范围（In Scope）

1. `.github/workflows/release.yml`：
   - 触发：push tag `v*`，另加 `workflow_dispatch` 手动触发。
   - 运行环境：`windows-latest`。
   - 步骤：checkout → setup-go(1.25) → setup-node(20) → 安装 wails CLI(v2.12.0，与 go.mod 对齐) → 安装 NSIS → `wails build -platform windows/amd64 -nsis -clean` → 归置产物 → 创建 **draft** Release 上传产物。
   - 产物：便携版 `SteamTools-<tag>-windows-amd64.exe` + NSIS 安装包。
   - Release 正文：`body_path: RELEASE_NOTES.md`；`draft: true`（人工审阅后手动发布）。
   - 权限：`contents: write`。
2. `RELEASE_NOTES.md`：人工维护的面向用户发布说明（首版 + 维护指引），按 ✨新增 / 🛠️修复与优化 / 🔄兼容性 组织。

## 非目标（Out of Scope）

- 不做多平台（应用 Windows 专属）。
- 不做代码签名 / 公证（无证书）。
- 不自动发布正式 Release（仅 draft，正式发布由人工点）。
- 本任务**不推送、不打标签、不触发工作流**——仅新增文件。

## 约束

- 遵循 AGENTS.md §9：Release 说明必须人工编写面向用户，不用自动提交列表；发布/推送需人工批准。
- wails / go 版本与 `go.mod`（go 1.25.0、wails v2.12.0）对齐，避免 CLI 与库不匹配。

## 验收标准

- [ ] `.github/workflows/release.yml` 存在，YAML 合法，触发/步骤/产物/权限与本 PRD 一致。
- [ ] `RELEASE_NOTES.md` 存在，含首版面向用户说明 + "推送标签前更新"维护指引。
- [ ] 工作流构建命令与项目实际（wails.json 的 install/build、产物名）匹配；NSIS 已在 runner 安装并可被 wails 调用。
- [ ] 未推送、未打标签、未触发发布（由用户掌控）。

## 备注

- 首次真实发布验证需用户推送一个 `v*` 标签后在 Actions 查看；本地无法完整跑 GitHub runner，交付时会说明这一未验证项。
