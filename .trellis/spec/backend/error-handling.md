# 错误处理规范

## 绑定错误不是REST响应

Go业务函数通常返回 `(结果, error)`，Wails把非nil错误交给前端Promise拒绝路径。不要新增统一HTTP响应包裹来改变已有绑定。只有 `main.go` 的资源中间件使用 `http.Error` / `http.NotFound`；业务绑定和资源请求需分别处理。

可复用领域错误定义在所属包：`internal/settings/accounts.go` 的 `ErrNoWebKey/ErrNoAccounts/ErrAccountNotFound`，`internal/wallhaven/client.go` 的查询/图片错误。测试用 `errors.Is` 判断领域错误，参考 `internal/settings/accounts_test.go`。

文件错误添加操作语境并保留原因，取自 `app.go` 的 `ChooseWallpaperImage`：

```go
if err != nil {
    return settings.WallpaperSettings{}, fmt.Errorf("读取图片失败: %w", err)
}
```

不要panic处理用户取消、缺少账号或网络失败，也不要把有错误的用户保存包装成成功。

## 明确区分取消、可选探测和实际失败

- `ChooseWallpaperImage`：文件对话框取消（空路径）返回当前设置和nil，不能清除旧图。
- `ListLocalSteamAccounts`：未装Steam、解析失败、无账号返回 `Available:false + Message`，允许前端转手动输入；不是全局错误弹窗。
- `ImportWallpaperDataURL`：迁移失败允许前端不阻断启动，不能据此称迁移完成。
- `internal/steam/price_cache.go` 的坏缓存可回空数据；账号存储错误不能笼统采用同样策略。

## 外部HTTP边界

复用 `internal/httpx/client.go` 的代理与超时客户端，避免某个来源单独使用默认客户端绕开用户配置。遵循原方法的context传递；勿把所有错误都无限重试。

`internal/wallhaven/client.go` 提供可复用的局部范例：
- 初始URL与重定向都经过 `DefaultAllowURL`，仅HTTPS及明确主机，拒绝userinfo/自定义端口。
- `request` 仅自动重试502/503/504，最多两次重试；存在Retry-After时不采用该重试，等待支持context取消。
- 图片下载限制体积并校验响应；落盘再按魔数与动画标志校验。不用扩展名或Content-Type代替全部验证。

回归依据：`internal/wallhaven/security_test.go`、`internal/wallhaven/retry_test.go`、`internal/settings/wallpaper_test.go`。安全失败不得为了“修好联网”而放开白名单或隐去错误。

## 展示与隐私

错误描述尽量说明操作与可理解原因，避免把API Key、Cookie、完整请求URL或账户配置拼进错误。前端的 `sanitizeErrorText` 只是补充脱敏，不保证所有秘密均被覆盖；日志规则见[日志规范](./logging-guidelines.md)。
