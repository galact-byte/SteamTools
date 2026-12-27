# 本地持久化规范

## 没有SQL数据库

当前使用JSON文件、内存缓存和图片文件，没有ORM、SQL查询或迁移框架。此文件保留原名以兼容Trellis引用，不应据标题引入数据库。

## 用户配置

`internal/settings/accounts.go` 用 `os.UserConfigDir()` 定位SteamTools目录；失败回落用户主目录。Windows通常是 `%APPDATA%/SteamTools`。其他模块复用 `settings.ConfigDir()`，不硬编码用户路径。

账号存于 `accounts.json`，`Config` 包含 version、activeAccountId、accounts、globalWebKeyCipher。ID由UUID产生，时间使用UTC RFC3339；JSON字段大小写是兼容契约。`Load/Save` 经包级互斥锁进入 `loadLocked/saveLocked`。

现有保存示例（`saveLocked`）：

```go
data, err := json.MarshalIndent(c, "", "  ")
if err != nil {
    return err
}
return os.WriteFile(configPath, data, 0o600)
```

**事实边界**：这是直接写文件，不是临时文件原子替换，也不提供跨进程锁；一次Load后再Save不等于事务。不要把规范写成已有事务保障。配置写入错误必须沿现有调用链返回；不要复制缓存的忽略错误方式。

## 迁移与凭据

- `migrateLegacyLocked` 将旧 `settings.json` 的单账号迁入；旧JSON损坏目前回空配置，而现有accounts.json的解码错误返回调用方。保留差异，不在文档任务中悄改行为。
- `promoteGlobalKey` 优先活动账号，再查其他账号，将旧key提升为全局；不清除账号覆盖。自动迁移的保存目前为尽力写入，不应声称持久化必然成功。
- `ResolveWebKey` 优先账号密文，再全局密文，否则 `ErrNoWebKey`。通过 `credential.Protect/Unprotect`，不自行存明文或另设计加密。实现见 `internal/credential/credential.go`。
- 回归依据：`internal/settings/accounts_test.go`、`internal/credential/backup_test.go`。

## 缓存与图片

`internal/steam/price_cache.go` 把可重建价格缓存写到 `store_prices.json`；坏缓存/读取失败回空map，写失败不阻断查询。保留区服维度，不以单独AppID替代现有键规则；转换函数 `itemToRec` 保存CC和价格币种。清理缓存复用 `internal/steam/cache_clear.go`，不可误删账号与壁纸。

`internal/settings/wallpaper.go` 保存参数及 `wallpaper.<ext>` 原图：静态PNG/JPEG/WebP、最大16MB、按内容识别并拒绝动画。前端仅存设置/引用，不持久化base64原图；旧data URL仅用于迁移。`app.go` 的 `SaveWallpaperSettings` 强制保留后端File/Stamp，防止客户端重指定文件。

### 工具内页的数据契约

1. **适用范围**：修改 `internal/steam` 新闻、Humble 页面解析或桌面端的新闻（`DesktopToolsSpace.vue` → `NewsView.vue`）、捆绑（`DesktopDealsSpace.vue` → `HumbleBundlesView.vue`）阅读界面时，兼容旧缓存和上游缺字段的情况。
2. **签名**：`GetSteamNews() (models.NewsResult, error)`、`GetHumbleBundles() (models.HumbleBundleListResult, error)`、`GetHumbleBundleDetail(path string) (models.HumbleBundleDetailResult, error)`；同名 `Peek` 入口只读缓存，不主动刷新。
3. **字段**：`models.NewsItem.Image` 对应 JSON `image`。`partnerNewsImage(clanID, data string) string` 按 `localized_capsule_image` 的索引 6、0 取首个合法文件，用社群 ID 低 32 位构造 Steam CDN 地址。Humble 档位引用按源顺序解析，解析完再按价格排列，前端按档位标出新增游戏。
4. **校验与错误**：社群 ID 无效、媒体 JSON 解析失败或无合法文件名时返回空串，不丢弃新闻。Humble 页面无有效条目时不能覆盖缓存；读取失败有缓存则返回缓存与警告，无缓存则返回 `ErrHumbleUnavailable`。
5. **正常与边界**：简中封面可用时优先展示；旧缓存缺图、RSS 或加载失败时仍可用序号选中条目并查看完整标题。Humble 同时覆盖旧版页面与分段脚本数据。
6. **验证**：`go test ./internal/steam -run 'TestPartnerNewsImage|TestHumble'` 检查图片文件名、跨脚本解析、乱序价格、无效页和旧版回退；`node --test frontend/tests/journal-reader.test.mjs` 检查缺图与档位计算；另在上述两个实际入口核对标题、切档和新增标记。
7. **反例与正例**：不能直接把媒体字符串当外链。`../image.jpg` 应得到 `""`，只有 40 位十六进制文件名加 `jpg`、`jpeg`、`png` 或 `webp` 扩展名才可用于拼接地址；否则保留无图条目。

## 测试隔离

参考 `internal/settings/accounts_test.go` 的 `withTempConfig`：`t.TempDir()`、替换包级路径、`t.Cleanup`恢复。此类共享全局路径测试不要使用 `t.Parallel()`。桌面APPDATA与WebView存储的区别见[桌面验证契约](../guides/wallpaper-verification.md)。
