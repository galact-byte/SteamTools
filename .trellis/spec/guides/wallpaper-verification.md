# 壁纸样式与桌面验证契约

- 参考Codeg：`frontend/src/style.css` 的常驻表面使用主题色OKLCH混色与8px磨砂。用户面板不透明度不得私自加下限；任意图0%遮罩不保证对比度。浮层保持实色。
- 可点击 `button.chip/a.chip` 使用控件圆角；静态标签仍可全圆角。回归：`node --test frontend/tests/*.test.mjs`。
- APPDATA仅隔离Go配置，不保证隔离WebView localStorage；旧数据迁移测试必须额外设置独立WebviewUserDataPath。发行Wails loader可能覆盖环境变量，不能仅凭环境变量宣称隔离成功。
- 使用带CDP仪器的真实Wails构建需如实注明与发行构建的区别；不得通过键鼠输入绕过用户活动保护。
- DOM越界需检查祖先滚动容器，新闻表格内部横向滚动不是页面越界。空态遍历不能当作有数据业务验收。
- 截图纳入版本控制前检查账号/密钥信息；本机账号导入截图不得公开，改为无敏感数据的手动输入页证据。
