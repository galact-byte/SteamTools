# 设置面板与表单重构

## Goal

修掉账号管理里表单类界面的三类问题：样式漏配、信息层级倒置、录入成本过高。

## Requirements

### R1 修复 SteamPy token 的 label 样式失效

`AccountsView.vue:969-989`，`.form label { display:flex; flex-direction:column; gap:6px }`（1367 行）只作用于 `.form` 容器内，而该 `<label>` 位于 `.stack` 中，**样式未命中** —— 退化为浏览器默认 inline label，文字与输入框挤在一行、无间距、input 无宽度约束。

这是漏配不是审美问题，优先修。

### R2 统一设置项排版模式

同一批设置 tab 里存在五套各自独立的 label 排版：`.stack` / `.inline-fields` / `.fx-grid` / `.check-row` / `.proxy-modes`。收敛为一致的「设置项」模式（标题 + 说明 + 控件 + 状态反馈的固定结构）。

### R3 纠正信息层级

SteamPy tab 把 130 字说明排在最前最显眼，真正的操作控件被淹没在中间。改为操作优先、说明退居次要（折叠或弱化）。

### R4 添加账号改居中弹窗

- 现状 `focusForm()`（AccountsView.vue:105）只做 `scrollIntoView`，表单卡片常驻页面底部占版面；`startEdit()` 同理。
- 改为居中模态框，复用本文件既有的导出/导入备份弹窗模式（`Teleport` + `.modal-backdrop` + `.modal` + `.modal-field`，1038-1086 行），不新建组件、不加依赖。
- 新增与编辑共用同一弹窗，标题沿用既有 `title` computed。
- 提交成功后关闭；校验失败保持打开并显示字段错误。
- `EmptyState` 文案「在下方表单添加 Steam 账号」需同步修改。

### R5 从本地 Steam 客户端一键导入账号

**目的：消除手填 SteamID。**

**定位：导入是可选的加速路径，手动输入是唯一保底路径。** 降级链：

```
检测到 loginusers.vdf  → 列出账号，勾选即可（零输入）
       ↓ 没装 / 没登录过 / 文件读不到
手动输入 SteamID 或自定义 URL 名 → ResolveSteamIDInput 解析
```

未检测到 Steam 时导入入口不显示或置灰带说明，**不弹错误框打断流程**，静默降级；手动输入框始终存在。

> 注：R5 与 R6 解决的不是同一个问题（R5 除手抄 SteamID，R6 除重复填 key），**不是替代关系**。未安装 Steam 的用户同样需要 R6。

已验证可行（开发机实测）：

- Steam 安装路径取自注册表 `HKCU\Software\Valve\Steam` 的 `SteamPath`（实测值 `f:/steam`）
- `<SteamPath>/config/loginusers.vdf` 为明文 VDF，含全部登录过的账号：

```
"users" {
  "76561199210813937" {
    "AccountName"  "galactrpg"
    "PersonaName"  "旧味清欢"
    "Timestamp"    "1788878440"
  }
  ...
}
```

- 键名即 SteamID64；`PersonaName` 可直接作为备注默认值；`Timestamp` 可用于按最近登录排序

要求：

- 提供「从 Steam 导入」入口，列出检测到的账号供勾选，已存在的账号标记为「已添加」并禁用
- 该文件不含任何凭据，只读不写
- Steam 未安装、注册表缺失、文件不存在或解析失败时，明确提示并回落到手动输入，不报错崩溃
- 手动输入路径必须保留（用于查询非本机登录过的账号）

### R6 Web API Key 改为全局共享

**目的：把「每个账号填一次 key」降为「全局填一次」。**

依据：后端 `GetPlayerSummary(id, webKey)` 等方法中 id 与 webKey 是独立参数，key 仅为 API 调用凭证而非身份凭证，任一有效 key 均可查询任意 SteamID 的公开数据。当前 `settings.Account.WebKeyCipher` 每账号存一份属于设计冗余。

要求：

- 新增全局 key（沿用 `credential.Protect` DPAPI 加密存储）
- 账号级 key 降级为可选覆盖：留空则用全局 key
- `AddAccount` 不再强制要求 webKey 参数非空（当前 `app.go:138` 直接返回 `ErrWebKeyRequired`）
- 已有账号的 key 需迁移：升级后不能出现「原本能用的账号突然报缺 key」
- 设置里提供一键打开 `steamcommunity.com/dev/apikey` 的入口

## Constraints

- 颜色走 CSS 变量，不写硬编码色
- 图标位传 `Icon.vue` PATHS 的图标键
- 不引入新的前端依赖
- VDF 解析不引第三方库，目标结构简单，手写解析即可
- 依赖 `09-09-design-tokens` 先完成（按钮与表单控件的统一样式是本任务的基础）

## Acceptance Criteria

- [ ] SteamPy token 的 label 与输入框竖排、间距正确、输入框宽度受控
- [ ] 各设置 tab 的设置项排版一致，不再有五套并行写法
- [ ] SteamPy tab 中操作控件先于长说明进入视线
- [ ] 点「添加账号」弹出居中模态框；点编辑弹出同一模态框且带回填数据
- [ ] 弹窗提交成功后关闭并刷新列表；校验失败保持打开并显示字段错误
- [ ] 账号列表为空时的引导文案与新交互一致
- [ ] 「从 Steam 导入」能列出 `loginusers.vdf` 中的全部账号并正确显示昵称
- [ ] 已添加过的账号在导入列表中被标记且不可重复添加
- [ ] Steam 未安装或文件缺失时给出明确提示，手动输入仍可用
- [ ] 填写全局 key 后，新增账号无需再填 key 即可正常查询
- [ ] 从旧版本升级后，原有账号的 key 仍然可用，无功能中断
- [ ] `go build ./...`、`go test ./...`、`npm run build`、`wails build -platform windows/amd64` 全部通过

## Notes

- R5 / R6 是用户在评审中提出的：「又是 web api key，又是 steamid，这个有别的办法吗」
- 无法完全免除 API Key：Valve 仅通过网页发放，Steam 客户端本地不存储（已搜索 config 目录确认）。改用社区页 XML 接口可免 key，但不稳定且易限流，不采纳。
- `ResolveSteamIDInput`（`internal/steam/vanity.go:52`）已支持把自定义 URL 名解析为 SteamID64，但其内部调用 `ResolveVanityURL` 仍需 key，无法作为免 key 方案。
