# 目录与职责

## 项目边界

- `main.go`：嵌入 `frontend/dist`、配置Wails窗口、绑定App及壁纸资源中间件。新增业务不堆在启动函数。
- `app.go`：App生命周期、账号操作、外观/壁纸、本机账号导入等前端绑定入口。
- `extra.go`、`extra_smis.go`、`extra_steampy.go`：同一 `package main` 的扩展绑定；不是独立服务。
- `extra_update.go`：检查 GitHub 最新发布、比较版本并校验发布链接；由 `DesktopAccountDrawer.vue` 调用，边界见[桌面绑定回归](./quality-guidelines.md#桌面绑定回归)。
- `frontend/src/App.vue`：持有 `space`、账号和游戏抽屉状态。`frontend/src/components/DesktopShell.vue` 提供微轨导航与搜索，`DesktopLibraryView.vue` 和各 `Desktop*Space.vue` 组织业务视图。排查入口先沿实际挂载链查找，不凭测试文件名推断当前界面。
- `internal/models/types.go`：跨绑定的数据对象，保持既有JSON字段名。
- `frontend/wailsjs/go/`、`frontend/wailsjs/runtime/`：Wails生成绑定；Go修改后生成、检查差异，不在这里实现业务。

## 内部包地图

| 路径 | 职责与示例 |
|---|---|
| `internal/settings/` | 本地账号/外观等配置；`accounts.go`、`wallpaper.go` |
| `internal/credential/` | 凭据保护与备份加密；`credential.go`、`backup.go` |
| `internal/steam/` | 查询、解析、缓存、比对及第三方目录；`wishlist_compare.go`、`price_cache.go` |
| `internal/httpx/` | 共享HTTP客户端、代理与网络错误分类；`client.go`、`settings.go` |
| `internal/steamlocal/` | 本机Steam路径及loginusers.vdf解析；`loginusers.go` |
| `internal/wallhaven/` | 壁纸来源、URL校验与受限下载；`client.go` |
| `internal/fx/` | 汇率与币种；`fx.go`、`currency.go` |

## 命名和扩展方式

Go沿用包内主题文件（如 `wishlist.go` / `wishlist_compare.go` / `wishlist_test.go`），而非新建通用 routes/services/controllers 层。平台专属实现采用现有 `_windows.go` 与 stub 文件及其构建约束：参考 `internal/steamlocal/steampath_windows.go`、`internal/steamlocal/steampath_stub.go`。

短例：`app.go` 的 `GetWallpaper` 委托 `settings.LoadWallpaper()`；`ApplyWallhavenWallpaper` 使用来源客户端及后端存图管线。前端不应决定磁盘文件归属，网络客户端不应依赖Vue状态。

测试通常与被测包同目录；根目录 `wallhaven_test.go` 覆盖资源中间件，`wallhaven_live_test.go` 为显式开启的联网测试。新增测试选职责所在层，不为了测试复制一套生产实现。
