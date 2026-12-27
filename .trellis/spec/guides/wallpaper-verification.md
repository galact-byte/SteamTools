# 壁纸样式与桌面验证契约

- `html.has-wallpaper` 下分别核对两组样式：`frontend/src/style.css` 的通用面板使用 OKLCH 混色与 8px 磨砂；`frontend/src/desktop.css` 的 `--d-pane-bg`、`--d-surface`、`--d-surface-soft` 使用 sRGB 混色，后两者在 `--wp-panel` 上分别加 0.18、0.10，封顶 0.92、0.86。微轨按钮 `.d-rail-btn` 和版本按钮 `.d-ver-egg` 使用 12px 磨砂。不要用一个面板的计算样式代表整窗。
- 分别在浅色、深色下开关壁纸并调节面板不透明度，检查导航、游戏库、账号抽屉与设置页。浮层保持实色。区分原图模糊与控件磨砂；不得擅自提高用户面板不透明度下限，0% 遮罩不保证任意图片上的文字对比度。
- 可点击 `button.chip/a.chip` 使用控件圆角；静态标签仍可全圆角。回归：`node --test frontend/tests/*.test.mjs`。
- APPDATA仅隔离Go配置，不保证隔离WebView localStorage；旧数据迁移测试必须额外设置独立WebviewUserDataPath。发行Wails loader可能覆盖环境变量，不能仅凭环境变量宣称隔离成功。
- 使用带CDP仪器的真实Wails构建需如实注明与发行构建的区别；不得通过键鼠输入绕过用户活动保护。
- DOM越界需检查祖先滚动容器，新闻表格内部横向滚动不是页面越界。空态遍历不能当作有数据业务验收。
- 截图纳入版本控制前检查账号/密钥信息；本机账号导入截图不得公开，改为无敏感数据的手动输入页证据。
