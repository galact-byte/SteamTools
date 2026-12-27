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

## 生成物与发布

Wails会重生成 `frontend/wailsjs/go/models.ts` 及运行时文件；检查有效DTO差异，收敛纯空白噪声，不能覆盖用户已有改动。新增静态图标检查 `frontend/src/components/Icon.vue` 的PATHS；动态键另查定义来源，不能把静态扫描数字当全部运行时覆盖。

Windows 发布以 `wails.json` 的 `info.productVersion` 为准。界面、便携版、安装包和卸载记录应显示同一版本。更新发布者署名时，保留 `build/windows/installer/project.nsi` 中原有的安装目录和卸载键；分别验证新旧版本读取同一份隔离配置，以及安装、卸载流程。

`.github/workflows/release.yml` 的 `workflow_dispatch` 只构建并上传产物。发布前在候选提交上试构建，核对两个文件的版本资源、安装后主程序与便携版的哈希、卸载记录和卸载结果。试构建通过后再推送 `v<productVersion>` 标签，工作流以 `RELEASE_NOTES.md` 为正文直接发布。推送和发布需用户授权，发布后回读正文、标签及实际资产；纯规范更新不需要新版本。

## 证据与已知边界

手账改动逐页核对真实画面与入口，不能只测书签可达。双页迁移要从真实入口断言左右页的标题、内容和返回目标，同时断言旧浮窗未出现。例如从工具页连点落款进入实验室，应同时看到书内的「隐藏实验室」和「实验目录」，而不是把 `.egg-card` 出现当作通过。离线原型、模拟绑定的产品前端与 Windows 客户端分别记录证据，不能相互替代。浏览器模拟 Wails 返回值时，按 Go 结构体的 JSON 标签填写实际用到的字段，覆盖零值；例如 `GetCacheStats` 返回 `models.CacheKindStats`，空对象不能代表空缓存。桌面验证应独立核对真实绑定。

切换同章内页时验证切换前后，而不只检查目标页。开启六项实验工具后，在「等级经验」与「商店浏览」间往返，断言 `.guide` 是同一节点、滚动位置与 `[data-tool]` 顺序不变、仅当前项的 `aria-pressed` 为 `true`。在有游戏库时，打开商店浏览、运行日志或查询好友，检查 `#player` 横坐标不变、`/` 打开「找游戏」、`Ctrl+F` 聚焦页内筛选。清单自行处理搜索；其他内页仅 `.leaf-wide` 中的搜索框可代替顶栏入口，CSS 与快捷键必须使用相同范围。

构建成功不等于真实桌面交互成功，空态不等于账号数据态已覆盖。真实壁纸/文件对话框/迁移验证按[桌面契约](../guides/wallpaper-verification.md)执行。前端大包警告等既有非阻断项应如实报告，不为清警告扩范围。保存测试证据前去除隐私；未运行的检查明确写未运行。
