<h1 align="center">
  <img src="frontend/public/steam-icon.svg" alt="" width="42" align="absmiddle">
  SteamTools
</h1>

<p align="center">
  <strong>Steam 多账号比对、游戏统计与愿望单比价</strong><br>
  <sub>Windows 10 / 11 · 无需启动 Steam · 账号配置保存在本机</sub>
</p>

<p align="center">
  <a href="https://github.com/galact-byte/SteamTools/releases"><strong>版本发布</strong></a> ·
  <a href="#快速上手">快速上手</a> ·
  <a href="#主要功能">主要功能</a> ·
  <a href="https://github.com/galact-byte/SteamTools/issues">问题反馈</a>
</p>

![玩家手账首页，左页为玩家档案与累计游玩时长，右页为最近游玩的游戏](.github/assets/player-journal.png)

<p align="center"><sub>玩家手账 · 浅色主题 · 示例账号与模拟数据</sub></p>

## 快速上手

在 [Releases](https://github.com/galact-byte/SteamTools/releases) 查看 Windows 64 位版本。便携版（`*-windows-amd64.exe`）下载后直接运行，安装版（`*-setup.exe`）按向导安装。若暂无发布包，可[从源码构建](#从源码构建)。

1. **添加账号**　点击右上角的「添加账号」或当前账号名，进入账号管理。从本机 Steam 登录记录导入，或手动填写 SteamID64 和区服。
2. **配置 API Key**　点击右上角齿轮，在「设置 → API Key」保存自己的 [Steam Web API Key](https://steamcommunity.com/dev/apikey)。多个账号可共用一份，也可为单个账号单独设置。申请 Key 需要登录 Steam。
3. **查看游戏库**　回到手账，点击「查询游戏库」。用右侧书签切换到「展架」看封面、「清单」筛选游戏或「统计」看时长排行。点击「找游戏」或按 `/` 可以按名称或 AppID 搜索。

从旧版升级时，直接替换便携版程序或运行安装包即可。原有账号、缓存和壁纸仍保存在本机。

> [!TIP]
> 没有 API Key 也可以先看新闻、榜单、Humble 捆绑和饰品挂刀。直接添加 SteamID64 不需要 Key；解析自定义 URL 和部分资料查询需要 Key。

## 主要功能

<table>
  <thead>
    <tr><th width="108">功能</th><th align="left">可以做什么</th></tr>
  </thead>
  <tbody>
    <tr><th>账号总览</th><td>查看资料、徽章和好友列表，批量检查昵称、等级、游戏数、VAC 封禁与注册时间。</td></tr>
    <tr><th>游戏库</th><td>筛选游戏，查看最近游玩记录，补全价格、评测和标签，导出 JSON、CSV 或 Excel。</td></tr>
    <tr><th>游戏统计</th><td>查看时长排行、未玩过的游戏和类型分布，结合商店数据分析折扣与评测。</td></tr>
    <tr><th>账号比对</th><td>找出多个账号共同或独有的游戏，对比愿望单、成就、好友和游玩时长，从汇总结果进入明细。</td></tr>
    <tr><th>愿望单</th><td>补全商店价格后跨区比价，折扣达到设定阈值时接收 Windows 桌面通知。</td></tr>
  </tbody>
</table>

<details>
<summary><strong>游戏查询、价格工具与实验室</strong></summary>

- **游戏查询**：按 AppID 查询成就，浏览 Steam 公开新闻与官方榜单。等级工具支持计算升级所需经验、按等级查经验和按经验反查等级。
- **Humble 捆绑**：无需账号，价格随站点地区变化。
- **SteamPy 国区 CDK**：保存 token 后可浏览货架、按名称搜索和查看最低价，不提供下单与取码。货架实时请求，不在本地缓存。
- **饰品挂刀**：查看 smis.club 公开的 CS2 / Dota 2 倒余额列表，无需登录。挂刀比例和汇率换算仅供参考，实际结算以对应站点为准。
- **实验室**：浏览实验性商店以及 Hikari Field、SteamGalgame、DLsite 公开目录。封禁下架目录支持按状态、年份筛选和搜索、查看详情；成人向分区仅限年满 18 岁的用户。

</details>

<details>
<summary><strong>账号管理、后台任务与外观</strong></summary>

- **账号管理**：在弹窗中添加或编辑账号，用密码加密导出、导入账号备份。旧版账号 Key 配置可自动迁移。
- **任务中心**：在后台补全商店信息、评测和标签，可重试失败项。在「设置 → 本地缓存」可按类型清理价格、评测、标签等缓存。
- **外观**：切换浅色或深色主题，线性图标随主题变化。可使用本地静态 PNG、JPEG、WebP 图片（最大 16 MB），也可从 Wallhaven 搜索、预览并应用壁纸。
- **壁纸调节**：调整填充方式、随主题变化的遮罩、面板不透明度和图片模糊。壁纸保存在本机，下次启动时自动启用。

</details>

## 查询与数据

**为什么有些账号查不到？** 游戏库、愿望单、好友等资料可能需要设为公开。比对时会跳过私密账号并提示，不会中断整批请求。同组账号一小时内可查看上次结果，点击「刷新比对」才会重新请求。

**为什么价格或评测显示「无数据」？** 已下架或没有商店页的游戏可能缺少数据。Steam 接口以及 Humble、SteamPy、smis.club 等第三方页面发生变化时，相关查询也可能暂时失效。

**连接失败怎么办？** 在「设置 → 网络代理」中选择系统代理、自定义代理（`http://` 或 `socks5://`）或直连。点击「测试代理连接」分别检查 Steam API 和商店的连通性。

**数据保存在哪里？** 配置保存在 `%AppData%\SteamTools`。Web API Key 和 SteamPy token 使用 Windows DPAPI 加密。SteamPy token 不在页面回显，也不写入账号备份。查询与导出日志仅保存在本机。

<details>
<summary><strong>查看本地配置与缓存文件</strong></summary>

| 文件 | 内容 |
| :--- | :--- |
| `accounts.json` | 账号列表与加密后的 Web API Key |
| `network.json` | 代理设置 |
| `wallpaper.json` / `wallpaper.<ext>` | 壁纸参数与本地图片 |
| `steampy.json` | 加密后的 SteamPy token |
| `store_prices.json` | 商店与愿望单价格 |
| `store_reviews.json` | 评测 |
| `app_genres.json` | 类型与标签 |
| `fx.json` | 汇率 |
| 其他缓存 | Humble、新闻、榜单、封禁、游戏名、补全失败分类等 |

</details>

## 从源码构建

仅自行构建时需要 [Go](https://go.dev/dl/) 1.25+、[Node.js](https://nodejs.org/) 18+ 和 [Wails v2.12.0](https://github.com/wailsapp/wails/releases/tag/v2.12.0) CLI。以下命令在 Windows 的项目根目录执行。

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.12.0
cd frontend
npm install
cd ..
wails build
```

便携版输出到 `build/bin/SteamTools.exe`。开发时运行 `wails dev` 启用热重载；已安装 NSIS 时可运行 `wails build -nsis` 生成安装包。

<details>
<summary><strong>技术栈与目录结构</strong></summary>

后端使用 Go 和 Wails v2，前端使用 [Vue 3](https://vuejs.org/) 和 [Vite](https://vitejs.dev/)。数据来自 Steam Web API、商店 `appdetails` 与评测接口、部分未文档化服务（如愿望单）以及第三方公开页面。

```text
SteamTools/
├── app.go / extra*.go / main.go  # Wails 绑定与窗口入口
├── internal/
│   ├── steam/                    # Steam、商店与第三方请求
│   ├── settings/                 # 账号、SteamPy 与壁纸配置
│   ├── steamlocal/               # 本机 Steam 登录记录导入
│   ├── wallhaven/                # 壁纸市场与图片下载
│   ├── httpx/                    # HTTP 客户端与代理
│   ├── credential/               # Key 与 token 加密存储
│   ├── fx/                       # 汇率
│   └── models/                   # 共享数据结构
├── frontend/src/                 # Vue 页面与组件
└── build/                        # Wails 打包资源与输出
```

</details>

<details>
<summary><strong>构建与发布流程</strong></summary>

发布前更新 `wails.json` 的 `info.productVersion` 和 [RELEASE_NOTES.md](RELEASE_NOTES.md)。推送与版本号一致的 `v*` 标签后，[GitHub Actions 工作流](.github/workflows/release.yml) 会构建 Windows 便携版和 NSIS 安装包，核对版本并验证安装、卸载。两种产物均通过后，工作流以版本说明为正文直接发布正式版本。

推送 `master` 不会触发发布。手动运行工作流只上传构建产物，不创建 Release。

</details>
