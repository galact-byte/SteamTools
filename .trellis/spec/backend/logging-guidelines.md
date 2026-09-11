# 日志规范

## 两条现有通道

本项目没有统一后端结构化日志框架，也没有后端集中日志数据库。不要为新增一条诊断引入新库。

1. Wails诊断：`extra.go` 的 `logProxy` 用 `runtime.LogInfo(a.ctx, ...)` 记录动作与出口标签；仅在App上下文可用时使用Wails日志。`main.go` 的启动失败仍使用 `println`，不应描述为已有统一等级体系。
2. UI运行日志：`frontend/src/utils/errorLog.js` 的 `logApp/withQueryLog/logApiError/logExport`。数据保存在WebView localStorage键 `steamtools-app-log`，最多300条；不是Go日志文件，也不会因设置APPDATA就必然隔离。

## 字段与等级

`logApp` 保存 `{at, level, page, action, summary}`，时间为ISO字符串，等级规范化为info/warn/error，summary截断为200字符。`withQueryLog` 记录开始/成功，失败调用 `logApiError` 后重新抛出。新前端查询优先复用它，不吞异常，也不自行堆叠重复日志。

现有后端短例（`extra.go`）：

```go
runtime.LogInfo(a.ctx, fmt.Sprintf("%s 使用网络出口 %s", action, label))
```

保留动作与出口类别这样的必要上下文，不扩大为包含认证信息的完整代理URL。前端日志迁移和容量处理都是尽力而为，失败不阻断查询，不能作为可靠审计账本。

## 隐私与排查

`sanitizeErrorText` 会遮盖特定SteamID、32位十六进制串及部分key字段；`maskSteamId`保留首尾片段。这不是任意Token/Cookie的完备清洗器。调用方不能记录明文Key、Cookie、密码、完整备份或账户列表；也不要为排查上传用户日志。

排查时记录页面、操作、HTTP状态与简短错误。区分真实外部失败与本地配置错误，不以大量重复日志替代重试边界。展示和导出入口见 `frontend/src/components/LogsView.vue`；涉及脱敏调整需使用假凭据样例验证输出，不使用用户秘密作测试夹具。
