# 技术设计

## 边界与复用
- 一个实施任务承接设置迁移及市场接入：两者都修改 AccountsView/App，不并行拆分以免冲突。挂在既有 ui-system 父任务下。
- 新建 AppearanceView.vue：参考 Codeg 使用清晰的外观功能分区（主题外观、工作区背景、在线壁纸），只迁移外观状态与方法。App 增加 appearance 页面与独立入口，不创建七类设置中心。
- AccountsView 保留账号 CRUD、备份、导入、对比及其余六类设置。全局 API Key 与账号级覆盖能力完全不迁移。
- 保持 AccountsView 原有 changed、monitor-changed、caches-cleared 事件链不变；外观页只接 toast 等必要事件。
- 复用项目 CSS token、Icon.vue、全局 .btn 和既有表单规范，保持 32px 默认控件、26px 小按钮。无新字体/依赖，无装饰性布局；窄屏分类改可换行或紧凑导航。

## Wallhaven 数据流
AppearanceView → 壁纸市场组件 → Wails SearchWallpapers → internal/wallhaven → Wallhaven API；列表返回元数据和本地缩略图路由，不持久化图片到前端。

应用操作 → Wails ApplyWallhavenWallpaper → 后端受控下载 → settings.SaveWallpaperImage → 返回 WallpaperSettings → useWallpaper 更新缓存戳与背景。

- 延续现有测试中的 Client/New/SearchOptions、Search 与 FetchImage 契约。默认无关键词月热门，有关键词相关度；仅 purity=100。
- 复用 httpx.Client 的代理 transport 和 timeout。不要修改共享客户端 CheckRedirect：复制客户端后在壁纸请求侧逐跳校验，杜绝重定向绕过允许域名。
- 允许域限 HTTPS 的 wallhaven.cc、w.wallhaven.cc、th.wallhaven.cc，拒凭据、非默认端口和伪装域名。用户选择只接收合法 ID/受控 URL，不做任意代理。
- 缩略图通过新的专用 assetserver 路径按 ID 获取（与现有 /__wallpaper 分开），限制下载大小和并发；不在页面加载时批量下载原图。
- 搜索 JSON 有界读取，图片依据 Content-Length 和实际读取双重限额，再交给既有魔数/静态图校验。错误中文化，不泄漏凭据。
- 搜索明确提交触发；使用请求序号丢弃旧结果，切分类重置页码；应用单飞、操作中禁重复提交。429 明确提示冷却，不自动无限重试。
- 来源显示 Wallhaven 及作品页面链接。正式实现前核验官方 API 字段与来源要求；不需要访问 Codeg 私有接口或依赖 Codeg 运行。

## 兼容与回滚
- 不改变 accounts.json、API Key 加密/解析优先级和网络配置格式。
- 沿用现有壁纸格式与保存入口；验证在线失败时旧图片与设置不变。若发现现有保存不具备失败保护，先记录并做最小修复及针对性测试。
- 不改用户真实配置用于自动化测试，使用临时目录；真实应用验证前备份壁纸与配置，记录还原方式并取得覆盖批准。
- 回滚仅针对本任务代码差异，不 reset 工作区或删除前序 client_test.go；独立页面和市场按顺序实现，最终共同验收。

## 已知风险
- Wallhaven 可能限流或无法直连：真实网络验证需单独记录，不将 fixture 结果当真实联通。
- 浏览器缺少 Wails 绑定，mock 只用于交互与布局；真实下载及应用必须由 Go 集成测试和桌面验证补齐。
- 现有后端 spec 多为模板，不当作已确立的具体规范；以实际代码、全局规则和本设计约束补充。
