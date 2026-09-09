# 技术设计：工作区背景

## 一、核心决策：用变量重定义代替表面类

Codeg 是 Tailwind 项目，只能给每个需要玻璃化的元素挂 `.ws-surface-card` 之类的类，四个变体逐处标注。

本项目是原生 CSS 变量体系，全仓约 30 个组件、上百处直接写 `background: var(--surface)` / `var(--surface-2)` / `var(--thead-bg)`。若照搬类方案，需逐处加类，改动面巨大且极易漏。

**改为：把主题色拆成 `-base` 原始值与派生值两层，开启壁纸时只重定义派生值。**

```css
:root {
  --bg-base: #f3f5f8;
  --surface-base: #ffffff;
  --surface-2-base: #eef2f6;
  --thead-bg-base: #f8fafc;

  --bg: var(--bg-base);
  --surface: var(--surface-base);
  --surface-2: var(--surface-2-base);
  --thead-bg: var(--thead-bg-base);
}

[data-theme="dark"] {
  --bg-base: #0f1419;
  --surface-base: #1a2332;
  --surface-2-base: #243044;
  --thead-bg-base: #1e2a3a;
}

html.has-wallpaper {
  --bg: transparent;
  --surface:   color-mix(in srgb, var(--surface-base)   calc(var(--wp-panel) * 100%), transparent);
  --surface-2: color-mix(in srgb, var(--surface-2-base) calc(var(--wp-panel) * 100%), transparent);
  --thead-bg:  color-mix(in srgb, var(--thead-bg-base)  calc(var(--wp-panel) * 100%), transparent);
}
```

所有已经用 `var(--surface)` 的组件自动获得半透明，**零组件改动**，且滑块调 `--wp-panel` 时全局实时联动。

### 代价与对策

| 风险 | 对策 |
|---|---|
| 浮层（modal / 下拉 / tooltip）也会变透明，叠在内容上不可读 | 浮层显式改用 `var(--surface-base)`。范围有限：`ConfirmDialog.vue`、`AccountsView.vue` 的两个备份弹窗、`AccountSelect` / `AccountMultiSelect` / `RegionSelect` / `ExportPicker` / `EggMenu` 的浮层面板 |
| 嵌套表面（`.card` 内含 `--surface-2` 子块）透明度叠加，比单层更实 | 可接受，Codeg 同样存在；默认 30% 下实测确认可读即可 |
| `backdrop-filter` 若跟随变量下放到每个元素，会有几十个模糊层，GPU 开销大 | blur **不进变量**，只由类控制，仅加在顶层容器：`.card` / `.panel` / `.sidebar` / `.topbar` |

### `color-mix()` 回退

`color-mix()` 需 Chromium 111+。Wails 用系统 WebView2 Runtime，绝大多数环境满足，但不做假设：

```css
@supports not (background: color-mix(in srgb, white 50%, transparent)) {
  html.has-wallpaper {
    --surface: var(--glass-surface);   /* 沿用现有固定 alpha 行为 */
    ...
  }
}
```

用 `in srgb` 而非 Codeg 的 `in oklch`：本项目色值全是 hex（sRGB），srgb 插值结果正确且兼容面更宽。

## 二、背景层

保留现有 `.app-bg` 单元素 + `::after` 遮罩的结构（比 Codeg 的两个兄弟 div 更省一个节点），只改内容：

```css
.app-bg {
  position: fixed; inset: 0; z-index: 0; pointer-events: none;
  background-image: var(--wp-image, none);
  background-position: center;
  background-size: var(--wp-size, cover);
  background-repeat: var(--wp-repeat, no-repeat);
  filter: blur(var(--wp-blur, 0px));
}
.app-bg::after {
  content: ''; position: absolute; inset: 0;
  background: color-mix(in srgb, var(--bg-base) calc(var(--wp-mask) * 100%), transparent);
}
```

### 填充方式

去掉写死的 `transform: scale(1.06)`（它在 contain / center / tile 下会破坏构图）。

| 值 | `--wp-size` | `--wp-repeat` |
|---|---|---|
| `cover` 覆盖 | `cover` | `no-repeat` |
| `contain` 适应 | `contain` | `no-repeat` |
| `center` 居中 | `auto` | `no-repeat` |
| `tile` 平铺 | `auto` | `repeat` |

### 模糊时的边缘露底

`filter: blur()` 会让图层边缘透出底色。原实现靠 `scale(1.06)` 掩盖，但那对非 cover 模式无效。改为按模糊半径外扩：

```css
.app-bg { inset: calc(var(--wp-blur, 0px) * -2); }
```

仅在 `cover` / `tile` 下外扩有意义；`contain` / `center` 本来就留边，外扩无副作用。

## 三、后端存图

### 存储位置

`settings.ConfigDir()`（`%AppData%/SteamTools/`）下 `wallpaper.<ext>`，与 `egg.json` / `accounts.json` 同级。单文件，换图即覆盖，不做历史版本。

### 前端如何拿到图片：AssetServer Middleware，不走 IPC

16 MB 图片经 base64 走 IPC 约 21 MB，启动时会明显卡顿。改为在 `main.go` 给 assetserver 挂 middleware：

```go
AssetServer: &assetserver.Options{
    Assets:     assets,
    Middleware: wallpaperMiddleware,
},
```

middleware 拦截 `/__wallpaper` 前缀，直接以文件流返回；其余请求透传给内嵌资源。前端只需：

```css
background-image: url("/__wallpaper?v=<stamp>")
```

好处：浏览器原生解码、走 HTTP 缓存、无 IPC 序列化、无 base64 膨胀。`?v=` 带修改时间戳用于换图后破缓存。

### 绑定方法

沿用 `internal/settings/egg.go` 的 load/save 结构，新增 `internal/settings/wallpaper.go`：

```go
func (a *App) LoadWallpaperSettings() models.WallpaperSettings
func (a *App) SaveWallpaperSettings(s models.WallpaperSettings) error
func (a *App) PickWallpaperFile() (models.WallpaperSettings, error)  // OpenFileDialog + 校验 + 落盘
func (a *App) ClearWallpaper() error
```

`models.WallpaperSettings`：

```go
type WallpaperSettings struct {
    Enabled  bool    `json:"enabled"`
    File     string  `json:"file"`      // 文件名，空表示无壁纸
    Stamp    int64   `json:"stamp"`     // 修改时间戳，用于破缓存
    Mask     float64 `json:"mask"`      // 0-1，遮罩不透明度
    Blur     int     `json:"blur"`      // 0-24 px
    Panel    float64 `json:"panel"`     // 0-1，面板不透明度
    FillMode string  `json:"fillMode"`  // cover|contain|center|tile
}
```

参数改存后端 JSON（与图片同一份配置），不再散落在三个 localStorage 键。

### 格式校验：按魔数嗅探，不信扩展名

`PickWallpaperFile` 读取文件头判定，拒绝动图：

| 格式 | 判定 | 处置 |
|---|---|---|
| PNG | `\x89PNG\r\n\x1a\n` | 接受；但若后续 chunk 出现 `acTL` 则是 APNG，拒绝 |
| JPEG | `\xFF\xD8\xFF` | 接受 |
| WebP | `RIFF....WEBP` | 需再看第 12-15 字节：`VP8 ` / `VP8L` 接受；`VP8X` 需检查 flags 第 1 位（animation），置位则拒绝 |
| GIF | `GIF87a` / `GIF89a` | 拒绝，提示不支持动图 |
| 其他 | — | 拒绝 |

大小上限 16 MB，超限直接报错，不做压缩。

### 旧数据迁移

`useWallpaper.js` 首次加载时，若后端返回无壁纸而 localStorage 仍有旧键：

- `steamtools-wallpaper`（base64 dataURL）→ 解码后交后端落盘
- `steamtools-wp-dim`（0-80，越大越黑）→ 语义反转为 `mask`。旧 dim 是黑色遮罩的 alpha，新 mask 是主题色遮罩的比例，视觉上都表示「压制强度」，直接取 `dim/100` 即可保持观感连续
- `steamtools-wp-blur` → 原样搬到 `blur`
- 迁移成功后清除三个旧键，只做一次

`panel` 与 `fillMode` 无旧值，取默认 `0.30` / `cover`。

## 四、设置面板

位置不变（账号管理 → 设置 → 外观 tab）。控件顺序对齐 Codeg，每项下方一行说明：

1. 启用背景图（开关）
2. 图片：缩略图 + 更换 / 移除
3. 填充方式（下拉，4 项）
4. 遮罩不透明度（滑块 0-95%，默认 82%）—— 数值越高，图片越向主题背景色淡化，文字对比越清晰
5. 图片模糊（滑块 0-24 px，默认 0）
6. 面板不透明度（滑块 5-100%，默认 30%）—— 侧栏、面板与标签栏的不透明程度，越低透出的图片越多

「选择壁纸」改为调后端 `PickWallpaperFile`（系统文件对话框），移除 `<input type="file">` 与 canvas 降采样路径。

## 五、添加账号弹窗

复用本文件既有的备份弹窗模式，不新建组件、不加依赖。

```
formOpen = ref(false)

focusForm()  → openCreate():  resetForm(); formOpen = true
startEdit(a) → 回填 form;      formOpen = true          // 去掉 scrollIntoView
submit() 成功 → formOpen = false
```

模板改动：把现有 `<section class="card form-card">` 整块移入 `<Teleport to="body"><div class="modal-backdrop" @click.self="closeForm">`，外层套 `.modal`，表头用 `.modal-head` + 既有 `title` computed，按钮行改 `.modal-foot`。

页面上原表单卡片位置随之空出，`formCard` ref 与 `scrollIntoView` 一并移除。

`EmptyState` 文案「在下方表单添加 Steam 账号，或导入备份」→「点上方"添加账号"，或导入备份」。

弹窗背景用 `var(--surface-base)`（见第一节浮层对策），保证开壁纸时不透明。

## 六、涉及文件

| 文件 | 改动 |
|---|---|
| `frontend/src/style.css` | 拆 `-base` 变量层；`html.has-wallpaper` 派生块；`@supports` 回退 |
| `frontend/src/App.vue` | `.app-bg` 与 `::after` 重写；`.sidebar` / `.topbar` 玻璃类；移除写死的 scale 与深色遮罩 |
| `frontend/src/composables/useWallpaper.js` | 重写：接后端、去 canvas 降采样与配额重试、加 `panel` / `fillMode`、旧数据迁移 |
| `frontend/src/components/AccountsView.vue` | 外观 tab 六项控件；添加账号改弹窗；浮层用 `-base` 色 |
| `frontend/src/components/ConfirmDialog.vue` 等浮层组件 | `var(--surface)` → `var(--surface-base)` |
| `internal/models/*.go` | 新增 `WallpaperSettings` |
| `internal/settings/wallpaper.go` | 新增：load / save / 落盘 / 魔数校验 |
| `extra.go` 或 `app.go` | 四个绑定方法 |
| `main.go` | assetserver middleware |

## 七、不做的事

- 壁纸市场（Codeg 代理 Wallhaven）—— 超出范围
- 用 Steam 游戏封面当壁纸 —— 已否决
- 动图支持 —— 已否决，性能代价不划算
- 多张壁纸轮换 / 每个页面不同壁纸 —— 未提出，YAGNI
