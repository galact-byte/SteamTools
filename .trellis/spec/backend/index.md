# Go / Wails 后端开发规范

本项目是单仓库 Windows 桌面工具：Go 模块 `SteamTools`，Wails 绑定连接 Vue 前端；不是 REST 服务，也没有 SQL 数据库。以下规范来自现有源码，不引入新架构。文中代码路径均相对仓库根目录。

## 规范索引

| 文档 | 内容 |
|---|---|
| [目录结构](./directory-structure.md) | App 绑定、内部包与生成代码边界 |
| [本地持久化](./database-guidelines.md) | JSON 配置、迁移、缓存和凭据；保留文件名兼容已有引用 |
| [错误处理](./error-handling.md) | Go error、Wails拒绝、可选能力降级、网络校验 |
| [日志](./logging-guidelines.md) | Wails诊断与前端本地业务日志的区别 |
| [质量要求](./quality-guidelines.md) | 隔离测试、构建和发布检查 |
| [壁纸桌面验收](../guides/wallpaper-verification.md) | 已验证的隔离方式与截图边界 |

## 开发前检查（Pre-Development Checklist）

1. 先定位现有 App 方法及 `internal/` 所属包，复用已有 DTO、配置目录、网络客户端。
2. 改持久化前读取存储与迁移测试；区分用户不可替代配置和可重建缓存。
3. 改绑定时同时查看前端调用与 `frontend/wailsjs/`，不得手改生成文件来替代Go接口。
4. 网络改动核对代理、超时、取消、重定向和响应体上限；外部输入不视为可信。
5. 测试使用临时目录，不以真实账号配置作为夹具。

## 质量检查（Quality Check）

- 根据[质量要求](./quality-guidelines.md)运行受影响包测试；跨层改动执行完整构建链。
- 检查新增错误的用户展示路径，避免可选探测失败阻断主流程。
- 检查缓存区服键、配置兼容和密钥保护；不扩散日志中的隐私信息。
- 说明真实桌面、模拟绑定与单元测试各覆盖什么，不混称端到端通过。
