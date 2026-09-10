# 验证记录

- 2026-09-10：`go test ./...` 通过。
- 2026-09-10：`node --test frontend/tests/*.test.mjs`，3/3 通过。
- 2026-09-10：`cd frontend && npm run build` 通过；存在 Vite 单 chunk 超过 500 KiB 的既有类型警告。
- 2026-09-10：`wails build -platform windows/amd64` 通过，产物 `build/bin/SteamTools.exe`。
- Wallhaven 客户端覆盖搜索参数、SFW、合法域名、User-Agent、响应大小、图片类型、重定向校验；后端应用通过既有 `SaveWallpaperImage`。
- 外观页只独立主题/工作区背景/Wallhaven；API Key、折扣监控、网络代理、SteamPy、汇率、本地缓存仍在账号管理。
- CSS 回归覆盖 `.card` 与 `.panel`，浮层继续实色。
- 尚未完成真实桌面截图复验和真实 Wallhaven 联网验证；当前浏览器没有 Wails 绑定，不能将 mock 视为端到端证据。
