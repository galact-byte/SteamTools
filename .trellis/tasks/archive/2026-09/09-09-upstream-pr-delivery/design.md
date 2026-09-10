# PR #4 冲突维护设计

本轮恢复已有 PR 交付任务。PR 分支 `pr-workspace-experience`，旧基线 `6413d5d`，原提交 `9248f5b`；最新上游 `4052515`。

在既有独立工作区 `E:/vsCode/Programs/SteamTools-pr-workspace` 重放 PR 增量到最新上游，不合并 fork master，不引入本地发布与任务文件。保留原分支不改，创建本地候选分支，通过 cherry-pick --no-commit 重放，待用户确认后提交；最终更新远端需要明确批准及精确 force-with-lease。

保留上游 v1.3.0 封禁下架目录、愿望单价格补全、商店筛选行为，以及 PR 账号录入、统一图标/控件、设置与壁纸功能。双方绑定取并集。冲突若涉及无法同时保留的实质行为，先记录并询问，不整文件选 ours/theirs。

验证包含 Go 构建/测试、前端构建、Wails Windows 构建和图标引用检查；生成绑定格式噪声须收敛。当前 master 与其三个未跟踪文件保持不变。回退只需保留原 PR 分支和远端不变，不删除用户文件。
