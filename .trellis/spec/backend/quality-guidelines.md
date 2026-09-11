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

## 生成物与发布

Wails会重生成 `frontend/wailsjs/go/models.ts` 及运行时文件；检查有效DTO差异，收敛纯空白噪声，不能覆盖用户已有改动。新增静态图标检查 `frontend/src/components/Icon.vue` 的PATHS；动态键另查定义来源，不能把静态扫描数字当全部运行时覆盖。

`.github/workflows/release.yml` 由v前缀标签触发Windows构建并正式发布，正文来自 `RELEASE_NOTES.md`；手动workflow_dispatch不建Release。推送/发布需用户授权，发布后回读正文、标签及资产；纯规范更新不需要新版本。

## 证据与已知边界

构建成功不等于真实桌面交互成功，空态不等于账号数据态已覆盖。真实壁纸/文件对话框/迁移验证按[桌面契约](../guides/wallpaper-verification.md)执行。前端大包警告等既有非阻断项应如实报告，不为清警告扩范围。保存测试证据前去除隐私；未运行的检查明确写未运行。
