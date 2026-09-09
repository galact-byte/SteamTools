# 统一按钮与设计 token

## Goal

建立设计系统层，消除「同一种控件在不同视图里长得不一样」这一最伤观感的问题。这是整个界面美化的地基，后续表单重构与工作区背景都依赖它。

## Background

审计数据（详见 `../09-09-ui-system/research-audit.md`）：

- `.btn` 在 **27 个组件里各自重复定义**：padding 10 种、font-size 4 种。同一个「保存」按钮在账号管理是 `8px 16px / 13px`，在成就比对是 `7px 14px / 12px`。
- `border-radius` 实际取值 11 种，**只有 24 处走 token，175 处硬编码**。
- `font-size` 15 种取值，含 `12.5px` 这类随手值。
- 标签类控件有 **10 种独立实现**：`.tag` / `.chip` / `.chips` / `.id-tag` / `.filter-chip` / `.hist-chip` / `.state-tag` / `.status-tag` / `.lvl` / `.badge` / `.mark`。

## Requirements

### R1 补全尺寸类 token

`style.css` 现有色彩 token 齐全，缺尺寸阶梯。新增圆角、字号、控件高度、间距四组，全部定义在 `:root`。

保留现有 `--radius` 名称不变（已有 24 处引用），作为阶梯中的一档。

### R2 统一 `.btn`

抽出唯一的全局 `.btn` 定义（基础 + `.primary` / `.danger` / `.ghost` / `.sm` / `.block` / `:disabled`），删除 27 个组件里的重复声明。

- 各组件只保留真正的布局特例（`align-self` / `width` / `grid-area` / `margin` 等），不保留尺寸与配色声明
- 表格行内、工具条等紧凑位置的按钮改用 `.btn.sm`，避免统一放大后撑破布局
- 用 `height` + flex 居中替代 padding 撑高，保证不同文字长度的按钮等高

### R3 统一标签类控件

抽出全局 `.chip`（含 `.chip.sm` 与语义变体），把 10 种各自为政的标签实现收敛过去。保持全圆角 —— 标签用 pill 是正确做法，规范只禁按钮用 pill。

### R4 清理 AI 味痕迹

- `.section-head h3::before` 的 `linear-gradient(180deg, #66c0f4, var(--accent))` 改实色（纯装饰性渐变）
- hover 位移 `transform: translateY(-Npx)` 6 处：改为背景/边框变化
- 模糊半径 > 12px 的大阴影 6 处：收敛到 token 阴影

## Constraints

- 只改样式，不改模板结构、不改任何行为逻辑
- 不引入新的前端依赖
- 颜色一律走 CSS 变量
- 全局 `.btn` 必须覆盖删除前已存在的全部变体，不得出现按钮退化为裸 `<button>`
- Vue scoped 样式不影响全局选择器命中组件内元素，这是本方案成立的前提

## Acceptance Criteria

- [ ] `style.css` 中存在圆角、字号、控件高度、间距四组 token
- [ ] 全项目 `.btn {` 定义仅剩 `style.css` 一处
- [ ] 全项目按钮 padding 写法收敛，不再有 10 种并行取值
- [ ] 各视图的按钮在同一档位下高度、字号、圆角一致
- [ ] 标签类控件收敛为统一实现
- [ ] 不再有纯装饰性渐变、hover 位移、超大阴影
- [ ] `npm run build` 通过
- [ ] `wails build -platform windows/amd64` 通过
- [ ] 逐视图核对按钮渲染正常，无退化为裸按钮、无布局溢出

## Notes

- 进度条有 5 套重复实现（`ProgressBar` / `StatsHBarChart` / `BadgesView` / `ProfileView` / `TaskCenter`），属组件层重构，本任务不处理。
- 27 处 `.btn` 高度同构（都是 `8px` 圆角 + `1px solid var(--border)` + `var(--surface)` 底），只有 padding 与字号有别，变体命名也一致，因此收敛风险可控。
