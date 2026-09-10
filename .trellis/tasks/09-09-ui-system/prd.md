# 界面系统性美化：统一设计系统并去 AI 味

## Goal

把 SteamTools 前端从'每个组件各写各的'收敛到统一设计系统：消灭 27 个文件里重复定义的 .btn、统一圆角/间距/字号 token、重构设置面板与表单的信息层级，并完成工作区背景（壁纸）功能。目标是让界面像 Linear/Raycast 那类功能型工具，去掉 pill 按钮、散乱尺寸和裸露表单等 AI 味特征。

## Requirements

- 统一按钮、输入家族的尺寸与主题token；不新增重复按钮定义。
- 添加/编辑账号收敛为弹窗，外观独立页面，其余账号设置保留。
- 后端静态壁纸存储、Wallhaven来源及主题感知玻璃表面；按Codeg自由调节行为验收，不新增透明度下限。

## Acceptance Criteria

- [x] 设计Token、设置表单两个子任务已归档。
- [x] 工作区背景与独立外观的真实链路补验完成，证据见外观子任务 desktop-verification.md。
- [x] 样式收尾：27入口×18环境布局检查、亮暗截图巡检、Go与前端回归及Windows构建。
- [x] 记录边界：未穷尽私人账号数据态与第三方完整业务；极低遮罩可读性取决于图片，不作为自由调节能力的阻断。

## Notes

- Keep `prd.md` focused on requirements, constraints, and acceptance criteria.
- Lightweight tasks can remain PRD-only.
- For complex tasks, add `design.md` for technical design and `implement.md` for execution planning before `task.py start`.
