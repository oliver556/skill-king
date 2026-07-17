# Plugin Frontend Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 将高保真 V11 中的 AI 工具、Plugin 管理、Plugin 商城和组件所有权界面落地到 Vue 前端。

**Architecture:** 新增 `tools` 和 `plugins` feature，路由页只编排业务组件。Plugin 数据使用类型化 mock，操作弹窗统一经过 `AppDialog` 或 `AlertDialog`；商城通过 `features/plugins/index.ts` 公开边界复用安装流程。

**Tech Stack:** Vue 3 Composition API、TypeScript、Vue Router、TailwindCSS、shadcn-vue/Reka UI、Vitest、Playwright。

---

### Task 1: 路由、导航与面包屑

**Files:** `frontend/src/router/index.ts`, `frontend/src/shell/Sidebar.vue`, `frontend/src/shell/TopBar.vue`, `frontend/src/shell/i18n.ts`, `frontend/src/i18n/glossary.ts`

- [ ] 先在 E2E 中断言 `/tools`、`/plugins`、`/plugins/sites` 可达，Plugin 面包屑可返回列表。
- [ ] 运行 `npm run test:e2e -- plugin-workflows.spec.ts`，确认因路由不存在失败。
- [ ] 新增路由、侧栏入口和可点击面包屑。
- [ ] 重跑 E2E 验证路由和导航。

### Task 2: Plugin 领域模型与列表

**Files:** `frontend/src/features/plugins/types.ts`, `pluginMocks.ts`, `i18n.ts`, `components/PluginEntityList.vue`, `pages/PluginsPage.vue`, `components/__tests__/PluginEntityList.spec.ts`

- [ ] 先写组件测试：已安装列表、待处理列表、组件数和操作事件。
- [ ] 运行单测，确认组件缺失而失败。
- [ ] 实现类型、双语 copy、mock 和高密度响应式列表。
- [ ] 重跑单测。

### Task 3: Plugin 详情与操作流程

**Files:** `frontend/src/features/plugins/components/PluginDetailContent.vue`, `PluginOperationDialog.vue`, `PluginUninstallDialog.vue`, `pages/PluginDetailPage.vue`, `components/__tests__/PluginOperationDialog.spec.ts`

- [ ] 先写弹窗测试：安装、权限、更新、分离、修复均使用 `AppDialog`，卸载使用 `AlertDialog`。
- [ ] 运行单测，确认缺少实现而失败。
- [ ] 实现详情统计、组件、目标工具、Package、权限及 6 类操作。
- [ ] 重跑单测和 Plugin E2E。

### Task 4: Plugin 商城与 Skill 组件所有权

**Files:** `frontend/src/features/marketplace/*`, `frontend/src/features/assets/types.ts`, `skillMocks.ts`, `SkillSourceGroup.vue`, `SkillWorkspace.vue`

- [ ] 先更新单测：商城类型为 Skill/MCP/Plugin；Skill 页显示“来自 Plugin”并可进入所属 Plugin。
- [ ] 运行单测，确认 CLI 占位和所有权字段导致失败。
- [ ] 新增 Plugin 商城列表和安装审查，替换 CLI 类型。
- [ ] 扩展 Skill mock 的 Plugin 来源，保留同名独立 Skill 可共存。

### Task 5: AI 工具、设置与总览收口

**Files:** `frontend/src/features/tools/**`, `frontend/src/features/settings/pages/SettingsPage.vue`, `frontend/src/features/overview/pages/OverviewPage.vue`

- [ ] 新增 AI 工具状态列表和安装/更新入口。
- [ ] 设置页增加 Plugin Package/Installation 路径。
- [ ] 总览补齐 AI 工具与 Plugin 统计。

### Task 6: 完整验证

**Files:** `frontend/e2e/plugin-workflows.spec.ts`, `frontend/e2e/visual-regression.spec.ts`, 视觉快照

- [ ] 运行 `npm run typecheck`。
- [ ] 运行 `npm run lint`。
- [ ] 运行 `npm run test:unit`。
- [ ] 运行 `npm run test:e2e`。
- [ ] 运行 `npm run build`。
- [ ] 在 1440x900、1024x768、390x844 检查 Light/Dark、Console、Axe 与水平溢出。
