# 项目文档导航中心

本页集中导航项目内的 Markdown 文档。点击文档名可直达原文；原文内容不在此复制。

> 维护约定：新增、移动或删除 `.md` 文档时，同步更新本页。

## 分类目录

- [项目入口](#项目入口)
- [产品与需求](#产品与需求)
- [架构](#架构)
- [开发规范](#开发规范)
- [参考资料](#参考资料)
- [API](#api)
- [设计方案](#设计方案)
- [实施计划](#实施计划)
- [测试产物](#测试产物)

## 项目入口

| 文档 | 路径 | 用途 |
| --- | --- | --- |
| [README (English)](README.md) | `README.md` | 英文项目介绍、能力概览与入门说明。 |
| [README（简体中文）](README.zh-CN.md) | `README.zh-CN.md` | 中文项目介绍、能力概览与入门说明。 |

## 产品与需求

| 文档 | 路径 | 用途 |
| --- | --- | --- |
| [Skill King 产品需求文档（PRD）](PRD.md) | `PRD.md` | 产品定义、版本范围、功能模块、状态模型与验收标准。 |
| [Skill King 资产绑定目标地图](docs/requirements/asset-binding-target-map.md) | `docs/requirements/asset-binding-target-map.md` | Skill、MCP、Prompt 等资产的发现、接管、绑定与写入规则。 |
| [Skill 商城需求](docs/requirements/skill-marketplace.md) | `docs/requirements/skill-marketplace.md` | Skill 商城的 skills.sh 搜索目录、GitHub 来源准入、预览、安装、安全与验收规则。 |
| [受管 Skill 编辑与上游更新需求](docs/requirements/managed-skill-editing-and-updates.md) | `docs/requirements/managed-skill-editing-and-updates.md` | 受管 Skill 的编辑资格、上游跟踪、三方合并、冲突处理与回滚规则。 |
| [skill-manager vs skill-king 技术方向对比](docs/requirements/skill-king-tech-direction.md) | `docs/requirements/skill-king-tech-direction.md` | 技术选型对比、MVP 建议与已确认方向。 |

## 架构

| 文档 | 路径 | 用途 |
| --- | --- | --- |
| [skill-king 项目目录结构](docs/architecture/project-structure.md) | `docs/architecture/project-structure.md` | Go 后端、OpenAPI、Vue 前端、本地数据与构建顺序的目录边界。 |
| [前端组件基础设施迁移方案](docs/architecture/frontend-component-infrastructure-migration.md) | `docs/architecture/frontend-component-infrastructure-migration.md` | 前端基础组件、设计 Token、Dialog 与样式迁移方案及结果。 |

## 开发规范

| 文档 | 路径 | 用途 |
| --- | --- | --- |
| [前端组合式组件开发规范](docs/standards/frontend-component-development-standard.md) | `docs/standards/frontend-component-development-standard.md` | 组件分层、目录、TailwindCSS、Dialog、表单、测试与 Code Review 规范。 |

## 参考资料

| 文档 | 路径 | 用途 |
| --- | --- | --- |
| [Skill 路径与管理策略](docs/reference/skill-path-policy.md) | `docs/reference/skill-path-policy.md` | Skill 目录、官方读取状态、Skill King 管理边界、扫描与唯一写入目标。 |
| [AI Harness 官方路径与 Skill King 目标对照](docs/reference/harness-official-configuration-paths.md) | `docs/reference/harness-official-configuration-paths.md` | Codex、Claude Code、Cursor 等 Harness 的配置、Skill、MCP 和 Plugin 路径对照。 |
| [AI 工具官方安装渠道](docs/reference/ai-tool-official-install-channels.md) | `docs/reference/ai-tool-official-install-channels.md` | Codex CLI、Claude Code CLI 的官方安装、更新、修复和卸载渠道。 |
| [AI 工具管理验收记录](docs/reference/ai-tool-management-acceptance.md) | `docs/reference/ai-tool-management-acceptance.md` | 真实检测结果、自动验收、安全扫描、人工验收与限制。 |

## API

| 文档 | 路径 | 用途 |
| --- | --- | --- |
| [OpenAPI type generation](api/README.md) | `api/README.md` | 基于 OpenAPI 生成前端 TypeScript 类型的命令和约定。 |

## 设计方案

| 文档 | 路径 | 用途 |
| --- | --- | --- |
| [Tailwind Utility-First Migration Design](docs/superpowers/specs/2026-07-14-tailwind-utility-first-migration-design.md) | `docs/superpowers/specs/2026-07-14-tailwind-utility-first-migration-design.md` | Tailwind utility-first 迁移的目标、规则、验证与结果。 |
| [Skill 纵向闭环设计](docs/superpowers/specs/2026-07-15-skill-vertical-slice-design.md) | `docs/superpowers/specs/2026-07-15-skill-vertical-slice-design.md` | Skill 发现、领域模型、API、安全写入链、前端接入与测试策略。 |
| [项目文档导航中心设计](docs/superpowers/specs/2026-07-15-documentation-navigation-center-design.md) | `docs/superpowers/specs/2026-07-15-documentation-navigation-center-design.md` | 本导航中心的范围、结构、维护方式与验收标准。 |
| [Codex Plugin 管理设计](docs/superpowers/specs/2026-07-19-codex-plugin-management-design.md) | `docs/superpowers/specs/2026-07-19-codex-plugin-management-design.md` | Codex Plugin 真实扫描、完全接管、官方投放、更新、卸载与页面接入设计。 |
| [macOS SwiftUI 原生客户端设计规范](docs/superpowers/specs/2026-12-14-macos-swiftui-app-design.md) | `docs/superpowers/specs/2026-12-14-macos-swiftui-app-design.md` | 一核双壳架构、Go Sidecar 生命周期、OpenAPI 三端生成与 macOS 26 Liquid Glass 设计规范。 |

## 实施计划

| 文档 | 路径 | 用途 |
| --- | --- | --- |
| [Frontend Component Infrastructure Migration Implementation Plan](docs/superpowers/plans/2026-07-14-frontend-component-infrastructure-migration.md) | `docs/superpowers/plans/2026-07-14-frontend-component-infrastructure-migration.md` | 前端组件基础设施迁移的分任务实施与验证计划。 |
| [Plugin Frontend Implementation Plan](docs/superpowers/plans/2026-07-14-plugin-frontend-implementation.md) | `docs/superpowers/plans/2026-07-14-plugin-frontend-implementation.md` | Plugin 路由、领域模型、详情、商城与设置的前端实施计划。 |
| [Skill King Plugin UI V11 Implementation Plan](docs/superpowers/plans/2026-07-14-plugin-ui-v11.md) | `docs/superpowers/plans/2026-07-14-plugin-ui-v11.md` | Plugin UI V11 的基线、导航、管理页、商城与视觉验证计划。 |
| [Codex Plugin Management Implementation Plan](docs/superpowers/plans/2026-07-19-codex-plugin-management.md) | `docs/superpowers/plans/2026-07-19-codex-plugin-management.md` | Codex Plugin 真实扫描、接管、更新、卸载、回滚和前端接入实施计划。 |
| [Tailwind Utility-First Migration Implementation Plan](docs/superpowers/plans/2026-07-14-tailwind-utility-first-migration.md) | `docs/superpowers/plans/2026-07-14-tailwind-utility-first-migration.md` | Tailwind utility-first 样式迁移的分阶段执行计划。 |
| [Skill Vertical Slice Implementation Plan](docs/superpowers/plans/2026-07-15-skill-vertical-slice.md) | `docs/superpowers/plans/2026-07-15-skill-vertical-slice.md` | Skill 从后端扫描到前端 Plan UI 的纵向闭环实施计划。 |
| [Documentation Navigation Center Implementation Plan](docs/superpowers/plans/2026-07-15-documentation-navigation-center.md) | `docs/superpowers/plans/2026-07-15-documentation-navigation-center.md` | 本导航中心的创建、完整性检查与链接验证计划。 |

## 测试产物

> 以下文档由测试工具生成，路径可随测试结果变化。

| 文档 | 路径 | 用途 |
| --- | --- | --- |
| [Playwright error context](frontend/test-results/skill-vertical-slice-adopt-983d8-audits-one-discovered-Skill/error-context.md) | `frontend/test-results/skill-vertical-slice-adopt-983d8-audits-one-discovered-Skill/error-context.md` | Skill 纵向闭环 E2E 测试失败时的页面上下文与调试线索。 |
