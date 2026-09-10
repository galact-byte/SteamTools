# 壁纸市场交互纠偏

用户确认：参考 Codeg 的交互而非照搬视觉；市场入口属于工作区背景，点击后打开弹窗并自动展示壁纸。

参考：https://github.com/xintaofei/codeg
- src/components/settings/workspace-background-section.tsx：背景区市场按钮。
- src/components/settings/workspace-background-market-dialog.tsx：打开自动加载、过期请求保护。
- src/hooks/use-proxied-background-thumb.ts：后端代理缩略图，不依赖 WebView 直连。

本轮实现：AppearanceView 使用 Teleport + modal-backdrop 弹窗；打开加载第一页；关闭/卸载使旧请求失效；缩略图失败显示重试，保留原后端路由；补标签、Escape、焦点返回和 Tab 循环。

验证：Node 源码回归检查 5/5；go test ./... 通过；Windows Wails 构建成功，产物 build/bin/SteamTools.exe；显式真实联网测试搜索→中间件→图片返回 200 image/jpeg 18388 字节；git diff --check 通过。

追加修复：在线应用原来仅 Object.assign reactive 状态，没有执行 useWallpaper 的 assign/apply，根节点 CSS 和 has-wallpaper 未更新。新增 applyOnlineWallpaper 统一入口，后端保存后等待浏览器加载图片，再更新 CSS 并提示成功；失败返回明确错误。图片本身作为按钮，应用中覆盖转圈反馈、禁止重复应用，不再单列应用按钮。

追加验证：Node 6/6（包含真实 composable DOM 状态及图片加载失败单测）；Playwright 模拟绑定+模拟图片实测点击图片→转圈→根节点 --wp-image 更新为 v=99；模拟下载失败后错误可见、按钮恢复、旧 CSS 保持；Go 全量与 Windows 构建再次通过。浏览器图片 fixture 为 SVG，仅作为渲染测试，不经过后端格式校验，不代表产品新增 SVG 支持。

边界：最初的 Node 结构检查不等于浏览器行为测试；新增 Playwright 是模拟绑定集成检查，不是真实 WebView 后端端到端。尚未完成弹窗截图、WebView 真实解码和点击应用验证，不能宣称用户原先图片不显示的问题完全解决。未修改真实账号/壁纸配置，未提交、推送或发布。
