# 执行计划 · 界面美化

> 说明：`.trellis/spec/` 只有 backend 层，无前端 spec。本前端任务以 `frontend-design` + `ui-ux-pro-max`（功能型 UI 基线）为准：禁 emoji 图标、统一 SVG、可读性红线、最小局部修改。

## 已完成（本轮先前）

- [x] 新建 `frontend/src/components/Icon.vue`（统一线性 SVG 图标库）
- [x] App.vue 导航 + 主题切换图标改用 Icon
- [x] 各视图/壳组件 emoji 清扫（EmptyState/ToolShell/CompareShell/AccountsView/BadgesView/AccountSelect/警告条等）
- [x] 自设壁纸：`composables/useWallpaper.js` + App.vue 背景层 + 账号管理"外观"控件 + style.css 玻璃化/暗度/模糊
- [x] 克制视觉强化：页头页面图标、侧栏选中青色、分组分隔线、区块标题强调条、表头强调线
- [x] 撤销越界的侧栏账号卡/切换器 + 删除其残留图标（YAGNI）

## 待办

- [ ] **账号管理布局重排（只搬不加）**：`AccountsView.vue`
  - 顶部保留两列：账号列表（含行内操作、备份工具行）｜ 添加账号表单（含 Key 引导）
  - 其余设置卡（外观壁纸 / 愿望单监控 / 手动汇率 / 网络代理 / 本地缓存）移到顶部下方，做成等宽自适应网格 `repeat(auto-fill, minmax(320px, 1fr))`，铺满整行、消除左下空白
  - 不改任何脚本逻辑、事件、文案；仅移动模板块 + 调整布局 CSS
- [ ] 视觉自检 + 验收（见 prd 验收标准）

## 验证

- `cd frontend && npm run build`（必须通过，无新增依赖）
- 预览截图核验：用户资料页、账号管理页（重排后无左下空白）、深/浅主题、壁纸开/关时表格可读性

## 回滚点

- 布局改动集中在 `AccountsView.vue` 模板与其 `<style scoped>` + `style.css` 的 `.am-*` 规则；如失衡可仅还原这部分，不影响图标/壁纸成果。
