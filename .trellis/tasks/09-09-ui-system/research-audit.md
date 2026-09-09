# 前端视觉审计（2026-09-09）

对 `frontend/src` 全量 17156 行做的量化审计。结论：界面「丑」和「AI 味」的根因不是遍地渐变发光，而是**没有设计系统层，每个组件各写各的**。

## 一、`.btn` 在 27 个文件里各自重复定义

这是最严重的一条。全仓没有共享的按钮样式，每个视图自己写一遍 `.btn { ... }`：

```
padding 取值：8px 14px(8) / 7px 14px(7) / 6px 12px(5) / 8px 16px(4)
              7px 10px(2) / 4px 10px(2) / 9px 16px(1) / 9px 14px(1) / 3px 8px(1) / 10px 14px(1)
font-size：   12px(37) / 13px(8) / 11px(2) / 18px(1)
```

同一个「保存」按钮在账号管理是 `8px 16px / 13px`，在成就比对是 `7px 14px / 12px`。用户在页面间切换时按钮会跳尺寸。

规范基线：按钮圆角 ≤ 10px、`line-height: 1` + 紧凑内边距、尺寸档位固定。

## 二、设计 token 形同虚设

`style.css` 里定义了 `--radius: 10px`，但：

```
border-radius 取值：8px(99) / 999px(30) / var(--radius)(24) / 12px(19)
                    10px(18) / 4px(17) / 6px(16) / 50%(9) / 2px(2) / 0(2) / 其他(2)
```

**只有 24 处走了 token，175 处硬编码。**

### 关于 `999px` 的更正

初判把 30 处 `999px` 记为「pill 形按钮，规范禁止」。逐处核对后**这个判断是错的**，需更正：

```
.tag / .chip / .chips / .id-tag / .filter-chip / .hist-chip
.state-tag / .status-tag / .lvl / .badge / .mark
.track / .fill / .bar / .bar-track / .bar-fill / .progress-track / .progress-fill
```

全部是标签、筹码和进度条，**没有一个是 `.btn`**。规范只禁「按钮用 pill 形状」，标签与进度条用全圆角是正确做法。这 30 处不需要改形状。

但它们暴露了同一个根因：标签类控件有 **10 种各自独立的实现**（`.tag` / `.chip` / `.id-tag` / `.filter-chip` / `.hist-chip` / `.state-tag` / `.status-tag` / `.lvl` / `.badge` / `.mark`），字号和内边距各不相同；进度条也有 **5 套重复实现**（`ProgressBar` / `StatsHBarChart` / `BadgesView` / `ProfileView` / `TaskCenter`）。问题始终是重复定义与尺寸不统一，不是圆角值本身。

字号同样散乱，15 种取值，甚至有 `12.5px`：

```
12px(222) / 13px(81) / 11px(55) / 22px(16) / 14px(14) / 10px(8)
16px(8) / 20px(4) / 15px(4) / 18px(3) / 32px / 28px / 26px / 12.5px
```

间距不符合 4/8 倍数系统的有 `7px 14px`、`6px 12px`、`9px 16px`、`3px 8px` 等。

## 三、SteamPy token 那段是真·样式失效，不只是审美问题

`AccountsView.vue:969-989`：

```html
<div class="stack">
  <p class="hint">从 steampy.com 登录后……（130 字连续说明）</p>
  <p class="cache-time">本机已保存 token</p>
  <label>
    SteamPy token
    <input v-model="pyToken" type="password" />
  </label>
  <div class="fx-actions">保存 / 测试连接 / 清除</div>
</div>
```

`.form label { display:flex; flex-direction:column; gap:6px }`（1367 行）只作用于 `.form` 容器内。这个 `<label>` 在 `.stack` 里，**样式根本没命中** —— 所以它是浏览器默认的 inline label，文字和输入框挤在一行、无间距、input 无宽度约束。这不是品味问题，是样式漏配。

信息层级也是倒的：130 字的说明排在最前最显眼，真正的操作（输入框）反而在中间被淹没。

同一批设置 tab 里，`.stack` / `.inline-fields` / `.fx-grid` / `.check-row` / `.proxy-modes` 各自定义了一套 label 排版，没有统一的「设置项」模式。

## 四、其余 AI 味 tell（数量可控）

| 项 | 数量 | 位置 |
|---|---|---|
| 渐变 | 12 处 | `App.vue`(5)、`EggMenu.vue`(4)、`style.css`(3) |
| hover `translateX/Y` 位移 | 6 处 | 规范禁止功能型 UI 用位移 hover |
| `box-shadow` 模糊半径 > 8px | 6 处 | 10/12/18/24px 各若干 |

这些是零散问题，逐个替换即可，不构成系统性缺陷。

## 五、设计语境判定

**功能型 UI**（工具 / 后台），标杆参照 Linear、Raycast、Stripe Dashboard、GitHub。

由此推出的硬约束：
- 不做 Hero、装饰文案、KPI 卡片网格
- 侧栏实色不浮动（现为 240-260px 基线，本项目 `--sidebar-w: 220px` 偏窄，可评估）
- hover 只做 opacity/color，100-200ms，不位移
- 圆角 8-12px 封顶，pill 全部替换
- 图标 16-20px 单色，无背景圈

### 与壁纸功能的冲突说明

规范把「浮动毛玻璃面板」列为 AI 味禁令，而工作区背景功能本质就是玻璃化。判定：**不冲突**。理由是壁纸为用户主动开启的可选功能、默认关闭；默认态仍是实色不透明的功能型外观。玻璃只在用户自己放了背景图之后出现，属于产品功能而非默认视觉风格。

## 六、修复优先级

1. **抽公共 `.btn`**（27 处重复 → 1 处定义 + 尺寸档位）— 收益最大，风险可控
2. **抽公共标签样式**（10 种 chip/tag 实现 → 1 套带变体）
3. **补全 token 并替换硬编码**（圆角 / 字号 / 间距 / 控件高度四套阶梯）
4. **设置面板统一为「设置项」模式**（修 SteamPy label 失效，纠正信息层级）
5. **添加账号改居中弹窗**
6. **工作区背景**（已单独规划，见 `09-09-workspace-background`）
7. **清理零散 tell**（渐变强调条 / 位移 hover / 大阴影）
8. 进度条 5 套重复实现 — 暂不动，属组件层重构，收益低于前几项，留作后续
