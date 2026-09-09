# 工作区背景：主题感知遮罩、可调面板玻璃与后端存图

## Goal

参考 Codeg（`E:\Codeg`，Tauri + Next.js）的「工作区背景」实现，重做本项目的壁纸/外观功能，并顺带修掉账号管理里「添加账号」没有弹窗的观感问题。

两个交付项共用 `frontend/src/components/AccountsView.vue`，因此合并在同一任务内完成、一次验证，避免并行任务改同一文件产生冲突。

## 参考实现（已从 Codeg 静态产物中读出）

背景层：两个 `pointer-events-none absolute inset-0 -z-10` 的兄弟层。

```js
// 图片层
{ backgroundImage: `url("${url}")`, backgroundSize: fill.size,
  backgroundRepeat: fill.repeat, filter: blur ? `blur(${blur}px)` : undefined }
// 遮罩层 —— 用主题背景色淡化，不是黑色
{ backgroundColor: `color-mix(in oklch, var(--background) ${Math.round(mask*100)}%, transparent)` }
```

面板玻璃：属性挂在 `html` 上，靠一个 alpha 变量驱动一组表面类。

```js
documentElement.setAttribute('data-workspace-bg', 'on')
documentElement.style.setProperty('--ws-surface-alpha', panelOpacity)
```
```css
[data-workspace-bg=on] .ws-surface-card {
  background-color: color-mix(in oklch, var(--card) calc(var(--ws-surface-alpha) * 100%), transparent);
  backdrop-filter: blur(var(--ws-surface-blur));   /* 8px */
}
```

Codeg 默认值：遮罩 `0.82`、面板不透明度 `0.30`、模糊 `0`、填充方式 `cover`、上限 16 MB / 4000 万像素、图片存后端（`background_set` / `background_read`），前端持 blob URL。

## Requirements

### R1 遮罩改为主题感知

- 现状 `App.vue:1370` 写死 `.app-bg::after { background: rgba(8, 12, 18, var(--wp-dim)) }`，是纯深色。浅色主题下开壁纸会把整个界面压黑。
- 改为从主题背景色派生：`color-mix(in srgb, var(--bg-base) calc(var(--wp-mask) * 100%), transparent)`。
- 语义随之反转：现在的「暗度」（越大越黑）改为「遮罩不透明度」（越大越向主题背景色淡化、文字对比越清晰）。旧的 `steamtools-wp-dim` 值需迁移，不能让老用户升级后背景突变。

### R2 面板不透明度可调，且玻璃覆盖所有表面

- 现状只有 `.panel`（style.css:56）和 `.sidebar`（App.vue:1377）变半透明，且用固定 alpha 的 `--glass-surface`，不可调。表格头 `--thead-bg`、`.card`、`.topbar`、tab 条仍不透明，导致「只有一半界面在玻璃化」。
- 新增「面板不透明度」滑块（默认 30%，对齐 Codeg）。
- 覆盖面通过重定义主题色变量实现，而不是给三十多个组件逐个加类（详见 design.md）。
- 浮层（`.modal`、下拉、tooltip、右键菜单）必须保持不透明，否则叠在内容上不可读。

### R3 填充方式可选

- 现状写死 `background-size: cover` + `transform: scale(1.06)`。
- 提供四种：覆盖 / 适应 / 居中 / 平铺。

### R4 图片改由 Go 后端存储

- 现状：canvas 降采样成 JPEG dataURL 塞 localStorage，配额不足时按 2560/1920/1366 三档逐级压缩重试（`useWallpaper.js`）。画质有损，且仍可能三档全失败。
- 改为后端存：复用 `runtime.OpenFileDialog`（已用于 `app.go:462`）选图 → 拷贝到 `settings.ConfigDir()` 下 → 前端只在 localStorage 存文件名与参数，图片数据经绑定方法读取。
- 去掉降采样与配额重试逻辑。
- 大小上限 16 MB；超限明确报错，不静默压缩。

### R5 只接受静态图

- 允许 PNG / JPEG / WebP。
- 拒绝 GIF、APNG、动画 WebP：全屏动图每帧重绘背景层，并连带触发所有 `backdrop-filter` 面板重算，WebView2 上会掉帧。
- 拒绝时给出明确提示，不是静默失败。

### R6 「添加账号」改居中弹窗

- 现状：`focusForm()`（AccountsView.vue:105）只做 `scrollIntoView`，表单卡片常驻页面底部占版面；`startEdit()` 同理。
- 改为居中模态框，复用本文件既有的导出/导入备份弹窗模式（`Teleport` + `.modal-backdrop` + `.modal` + `.modal-field`，1038-1086 行），不引入新依赖、不新建组件。
- 新增与编辑共用同一个弹窗，标题沿用既有的 `title` computed（添加账号 / 编辑账号）。
- 提交成功后关闭；失败时保持打开并显示字段错误。
- 空列表时 `EmptyState` 的文案「在下方表单添加 Steam 账号」需同步修改，否则指向一个已不存在的位置。

## Constraints

- 颜色一律走 CSS 变量，不写硬编码色（项目规则）。
- 所有图标位传 `Icon.vue` PATHS 的图标键，不传 emoji。
- 不引入新的前端依赖。
- 壁纸图片不上传、不联网，仅存本机。
- `color-mix()` 需 Chromium 111+；Wails 用系统 WebView2 Runtime，需提供 `@supports` 回退。
- 保持既有壁纸设置的入口位置（账号管理 → 设置 → 外观 tab）。

## Acceptance Criteria

- [ ] 浅色主题下开启壁纸，界面不被压黑；遮罩滑块调到最大时界面接近无壁纸时的浅色外观
- [ ] 深色主题下开启壁纸，遮罩滑块行为与浅色主题对称（向深色背景淡化）
- [ ] 面板不透明度滑块能实时改变侧栏、卡片、面板、表头、topbar、tab 条的透明度
- [ ] 模态框、下拉菜单等浮层在任意面板不透明度下都保持不透明可读
- [ ] 四种填充方式各自表现正确（覆盖裁切 / 适应留边 / 居中原尺寸 / 平铺重复）
- [ ] 选择一张 >5 MB 的 PNG 能成功设为壁纸且不掉画质（旧实现会被 localStorage 配额挡住）
- [ ] 选择 GIF 被拒绝并提示原因；动画 WebP 同样被拒绝
- [ ] 重启应用后壁纸与全部参数保持
- [ ] 清除壁纸后界面完全回到无壁纸状态，不残留半透明
- [ ] 从旧版本（localStorage base64 + dim）升级后壁纸仍在、观感不突变
- [ ] 点「添加账号」弹出居中模态框；点编辑弹出同一模态框且带回填数据
- [ ] 弹窗提交成功后关闭并刷新列表；校验失败时保持打开并显示字段错误
- [ ] 账号列表为空时的引导文案与新的弹窗交互一致
- [ ] `go build ./...`、`go test ./...`、`npm run build`、`wails build -platform windows/amd64` 全部通过
- [ ] 所有 `<Icon name=>` / `icon=` / `empty-icon=` 均存在于 `Icon.vue` 的 PATHS

## Notes

- 方案 B（后端存图）已由用户拍板；方案 C（用 Steam 游戏封面当壁纸）已否决 —— 库内 hero 图比例与质量参差，不值当。
- 不做壁纸市场（Codeg 代理 Wallhaven 那部分），超出本次范围。
