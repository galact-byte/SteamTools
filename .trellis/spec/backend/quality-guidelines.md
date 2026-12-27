# 质量与验证

## 编写与审查

- 遵循现有Go包、DTO和错误契约；修改Go文件用gofmt，不格式化无关文件来扩大差异。
- 新功能/修复优先先加失败测试，再做最小实现。纯文档改动用引用、占位和内容一致性检查，不编造RED/GREEN。
- 保留平台构建约束，Windows实现与stub职责见 `internal/steamlocal/steampath_windows.go` / `internal/steamlocal/steampath_stub.go`。
- 复用配置路径、HTTP客户端和凭据封装；检查取消、空结果、坏文件与外部服务失败。
- 不顺手改认证、安全策略、安装依赖或覆盖用户数据。发现旧实现缺陷先记录，不借规范初始化改变行为。

## 本地测试方式

- 普通Go测试位于同包 `_test.go`；示例：`internal/settings/accounts_test.go`、`internal/steamlocal/loginusers_test.go`。
- `withTempConfig` 等改包级变量的测试使用临时目录与Cleanup，不并行运行这些测试体。
- HTTP测试优先参考 `internal/wallhaven/client_test.go` 的可注入Client，安全/重试分别有独立测试；不要依赖公网让每次单测随机成败。
- `wallhaven_live_test.go` 只有显式设置 `STEAMTOOLS_LIVE_WALLHAVEN=1` 才执行真实联网，不将默认跳过说成联网成功。

仓库根目录运行：

```bash
go build ./...
go test ./...
node --test frontend/tests/*.test.mjs
(cd frontend && npm run build)
wails build -platform windows/amd64
```

局部Go改动可先 `go test ./internal/settings` 等聚焦验证；跨层、合并、发行前执行上述全链。构建需要已安装Go/Node/Wails及现有依赖；`main.go`嵌入前端dist，缺少产物时先构建前端。前端package.json没有test脚本，测试使用上面的Node命令。

## 桌面绑定回归

- 新增 Wails 返回类型时，在隔离副本执行 `wails generate module`，同时核对 `App.js`、`App.d.ts` 和 `models.ts`。Vite 构建成功不能证明返回类型已生成。
- 比对入口的 `navigate-compare` 事件携带页面和换行分隔的 SteamID 字符串。中间组件须透传两个参数；直接打开时 `prefillIds` 为空字符串。运行 `node --test frontend/tests/journal-compare.test.mjs` 覆盖直接进入、比对与巡检。

### 游戏详情跨区价格

`DesktopGameDrawer.vue` 监听 `game?.appId`，每轮先清空价格；无 ID 不请求。各区并行调用 `GetAppDetails(String(appId), r.cc)`，读取 `items[0]`：免费显示「免费」，否则取 `price`，缺价或该区请求失败显示「暂无」。缺失条目保持未赋值，加载结束显示「—」。

用 Vue `watch` 的 `onCleanup` 让旧轮次失效。成功、异常和 `finally` 都要检查该轮是否仍有效；只比较 appId 无法区分同款游戏关闭后重开的两轮请求。用可控 Promise 在真实组件中验证：

- A 切 B 后让 B 先完成，A 的迟到结果不得覆盖 B；反过来让 A 先结束，B 的加载提示不得提前消失。
- 关闭后重开同款游戏，旧请求失败不能写回新抽屉；当前轮单区失败不影响其他区。

### 检查更新

`DesktopAccountDrawer.vue` 调用 `CheckForUpdates(APP_VERSION)`，对应 `extra_update.go` 的 `CheckForUpdates(currentVersion string) (models.UpdateCheckResult, error)`。核对 JSON 字段 `currentVersion`、`latestVersion`、`hasUpdate`、`releaseUrl`、`notes`、`publishedAt`。

- 去除首尾空白及可选的 `v` / `V` 前缀后，要求完整三段 SemVer。用 `golang.org/x/mod/semver` 比较，只有远端严格更高才提示更新。`0.4.0-rc1` 低于 `0.4.0`，仅构建元数据不同则等价；不能删除预发布后缀或把非法字段当作零。
- 无效当前版本、无效远端版本、非 2xx 或解析失败返回错误，不作为「已是最新」。发布链接不以 `https://github.com/galact-byte/SteamTools/` 开头时，回退到该仓库的 `/releases/latest`。
- 运行 `go test -count=1 . -run 'TestCompareSemver|TestCheckForUpdates'`，检查比较结果、错误分支及链接回退。本地 HTTP 测试不代表 GitHub 实网可达。

## 生成物与发布

Wails会重生成 `frontend/wailsjs/go/models.ts` 及运行时文件；检查有效DTO差异，收敛纯空白噪声，不能覆盖用户已有改动。新增静态图标检查 `frontend/src/components/Icon.vue` 的PATHS；动态键另查定义来源，不能把静态扫描数字当全部运行时覆盖。

Windows 发布以 `wails.json` 的 `info.productVersion` 为准。界面、便携版、安装包和卸载记录应显示同一版本。更新发布者署名时，保留 `build/windows/installer/project.nsi` 中原有的安装目录和卸载键；分别验证新旧版本读取同一份隔离配置，以及安装、卸载流程。

`.github/workflows/release.yml` 的 `workflow_dispatch` 只构建并上传产物。发布前在候选提交上试构建，核对两个文件的版本资源、安装后主程序与便携版的哈希、卸载记录和卸载结果。核对候选包实际包含目标界面与业务入口，确认试构建通过后，在同一提交上推送 `v<productVersion>` 标签，工作流以 `RELEASE_NOTES.md` 为正文直接发布。推送和发布需用户授权，发布后回读正文、标签及实际资产；纯规范更新不需要新版本。

## 证据与已知边界

先运行 `node --test frontend/tests/desktop-client.test.mjs`，再从产品实际入口操作，逐页核对画面与数据。改业务逻辑时保留既有桌面模板、控件和样式；新增入口前先查现有视图与数据流，避免重复功能。

- 默认进入游戏库（`library`），核对海报、宽图、表格和右键菜单。通过微轨切换折扣（`deals`）、比对（`compare`）、统计（`stats`）、工具（`tools`）及设置（`settings`），核对选中项和实际内容，不只断言导航按钮存在。
- 从非库页面按 `/`（焦点不在 input、textarea、select 时）或 Ctrl/Meta + K、Ctrl/Meta + F，应返回游戏库并聚焦搜索。Esc 先处理确认框，再依次处理游戏、账号抽屉，每次只关闭一层。
- 实验室未固定时微轨不展示入口。连续点击版本按钮 10 次（相邻间隔不超过 1200ms），核对 `lab` 内容与同级工具标签；固定后再从微轨进入。

离线原型、模拟绑定的产品前端与 Windows 客户端分别记录证据，不能相互替代。浏览器模拟 Wails 返回值时，按 Go 结构体的 JSON 标签填写实际用到的字段，覆盖零值；例如 `GetCacheStats` 返回 `models.CacheKindStats`，空对象不能代表空缓存。桌面验证应独立核对真实绑定。

构建成功不等于真实桌面交互成功，空态不等于账号数据态已覆盖。真实壁纸/文件对话框/迁移验证按[桌面契约](../guides/wallpaper-verification.md)执行。前端大包警告等既有非阻断项应如实报告，不为清警告扩范围。保存测试证据前去除隐私；未运行的检查明确写未运行。
