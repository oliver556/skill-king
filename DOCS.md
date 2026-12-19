# Skill King · 项目文档导航中心

本页集中导航项目内所有现行 Markdown 文档。点击文档名可直达原文；原文内容不在此复制。

> 维护约定：新增、移动或删除 `.md` 文档时，必须同步更新本页，并运行 `bash scripts/check.sh` 确认零死链、零漏登。

## 分类目录

- [项目入口与治理护栏](#项目入口与治理护栏)
- [核心研发文档（00 ~ 08）](#核心研发文档00--08)
- [架构决策记录（ADR）](#架构决策记录adr)
- [变更单与评审记录](#变更单与评审记录)
- [专题细则与开发规范](#专题细则与开发规范)
- [领域权威事实库](#领域权威事实库)
- [API 契约](#api-契约)
- [历史只读归档](#历史只读归档)

## 项目入口与治理护栏

| 文档 | 路径 | 用途 |
| --- | --- | --- |
| [README (English)](README.md) | `README.md` | 英文项目介绍、能力概览、本地开发与验证入口。 |
| [README（简体中文）](README.zh-CN.md) | `README.zh-CN.md` | 中文项目介绍、能力概览、本地开发与验证入口。 |
| [AI 研发与协作规范（AGENTS.md）](AGENTS.md) | `AGENTS.md` | Skill King 定制版研发流程、一核双壳铁律、11 项 CR 协议、安全红线与 DoD（`CLAUDE.md` 软链指向此文件）。 |
| [变更日志（CHANGELOG.md）](CHANGELOG.md) | `CHANGELOG.md` | 按 Keep a Changelog + SemVer 记录 `v0.1.0` 基线与后续版本可见变化。 |

## 核心研发文档（00 ~ 08）

| 文档 | 路径 | 用途 |
| --- | --- | --- |
| [00 · 立项调研](docs/00-discovery.md) | `docs/00-discovery.md` | 自用定位、量化痛点、竞品对比、本地可验证成功指标与风险假设。 |
| [01 · 产品需求文档（PRD）](docs/01-prd.md) | `docs/01-prd.md` | V1 基线 `REQ-001`~`REQ-026` 需求总表、Given/When/Then 验收标准、非功能约束与 Out of Scope。 |
| [02 · 交互与 UI 设计说明](docs/02-design.md) | `docs/02-design.md` | Web + macOS 双端信息架构、核心流程图、页面与 REQ 映射、全状态与边界值及 Liquid Glass 规范。 |
| [03 · 技术方案](docs/03-tech-design.md) | `docs/03-tech-design.md` | 一核双壳架构、真实 SQLite DDL、JSON Manifest Schema、API 契约总表、安全不变量、容量评估与回滚方案。 |
| [04 · 里程碑与开发计划](docs/04-plan.md) | `docs/04-plan.md` | 历史里程碑（M1~M5）汇总与规范对齐/`v0.1.0` 发布收口 WBS（M6~M7）。 |
| [05 · 测试计划与用例](docs/05-test-plan.md) | `docs/05-test-plan.md` | 5 层沙盒测试策略、精简主干 36 条 TC 清单、准出标准与基线测试报告。 |
| [06 · 发布上线清单](docs/06-release.md) | `docs/06-release.md` | `v0.1.0` GitHub Release + 本地构建发布清单、升级演练与撤回/回滚预案。 |
| [07 · 本地运维与故障手册](docs/07-ops.md) | `docs/07-ops.md` | 本地优先零遥测 SLO、诊断入口、4 份核心故障 Runbook（RB-01~RB-04）与恢复策略。 |
| [08 · 复盘与迭代规划](docs/08-retro.md) | `docs/08-retro.md` | 对照立项指标的基线复盘、Keep/Problem & Try、行动项、技术债与 V2 需求池。 |
| [需求追溯矩阵（traceability）](docs/traceability.md) | `docs/traceability.md` | `REQ-001`~`REQ-026` 与设计页面、三端代码路径/符号及 TC 的唯一对照表。 |

## 架构决策记录（ADR）

| 文档 | 路径 | 用途 |
| --- | --- | --- |
| [ADR 模板](docs/decisions/_template.md) | `docs/decisions/_template.md` | 四段式技术决策标准模板。 |
| [ADR-001 · Go 核心 + Vue 3 前端选型](docs/decisions/ADR-001-go-core-and-vue-web.md) | `docs/decisions/ADR-001-go-core-and-vue-web.md` | 选择 Go (`net/http` + Cobra) 与 Vue 3 (shadcn-vue) 的依据与代价。 |
| [ADR-002 · 一核双壳（SwiftUI + Sidecar）](docs/decisions/ADR-002-dual-shell-swiftui-sidecar.md) | `docs/decisions/ADR-002-dual-shell-swiftui-sidecar.md` | 选择原生 SwiftUI + 内嵌 Go Sidecar 而非 Wails/Electron 的决策。 |
| [ADR-003 · OpenAPI 3.1 契约先行](docs/decisions/ADR-003-openapi-contract-first.md) | `docs/decisions/ADR-003-openapi-contract-first.md` | `api/openapi.yaml` 驱动 Go/TS 生成与契约单测的防漂移决策。 |
| [ADR-004 · SQLite + JSON Manifest 混合存储](docs/decisions/ADR-004-sqlite-and-json-manifest.md) | `docs/decisions/ADR-004-sqlite-and-json-manifest.md` | Pure-Go SQLite 与原子 JSON 分层存储的架构取舍。 |
| [ADR-005 · Plan/Apply 与受管软链安全模型](docs/decisions/ADR-005-plan-apply-and-symlink-safety.md) | `docs/decisions/ADR-005-plan-apply-and-symlink-safety.md` | 跨进程锁、强制备份、受管软链与宿主主配置非破坏边界决策。 |
| [ADR-006 · Rules 托管区块安全合并](docs/decisions/ADR-006-rules-managed-block-merge.md) | `docs/decisions/ADR-006-rules-managed-block-merge.md` | 采用 `SKILL_KING_MANAGED_START/END` 局部合并以保护用户手写规则的决策。 |
| [ADR-007 · Skill 目录级三方合并策略](docs/decisions/ADR-007-skill-three-way-merge.md) | `docs/decisions/ADR-007-skill-three-way-merge.md` | 基线快照 + 纯 Go 三方合并及冲突阻断策略的决策。 |

## 变更单与评审记录

| 文档 | 路径 | 用途 |
| --- | --- | --- |
| [变更单模板（11 项影响面）](docs/changes/_template.md) | `docs/changes/_template.md` | 需求与接口变更单标准模板（含 OpenAPI 与双壳同步检查）。 |
| [CR-001 · 补齐 Rules/Hooks/MCP/Commands OpenAPI 契约](docs/changes/CR-001.md) | `docs/changes/CR-001.md` | 将四个治理模块（14 条路径 / 17 个操作）补入 `api/openapi.yaml` 并同步生成物与契约单测。 |
| [CR-002 · MCP 统一管理架构升级（待确认）](docs/changes/CR-002.md) | `docs/changes/CR-002.md` | MCP 6 端投影、Canonical 主库存、全链路脱敏、Plan/Apply/回滚、协议真探测与 `0600` 保险库 11 项影响分析。 |
| [门禁评审记录（reviews）](docs/reviews.md) | `docs/reviews.md` | 各阶段出口门禁、基线评审与大变更再评审流水表。 |

## 专题细则与开发规范

| 文档 | 路径 | 用途 |
| --- | --- | --- |
| [Skill 商城需求细则](docs/requirements/skill-marketplace.md) | `docs/requirements/skill-marketplace.md` | 扩展 `REQ-013`/`REQ-014`：skills.sh 目录、GitHub 不可变来源准入与安装安全规则。 |
| [受管 Skill 编辑与上游更新细则](docs/requirements/managed-skill-editing-and-updates.md) | `docs/requirements/managed-skill-editing-and-updates.md` | 扩展 `REQ-008`/`REQ-009`：编辑资格、上游跟踪、三方合并与冲突保护规则。 |
| [MCP 统一管理架构设计规范（一期 + 二期）](docs/superpowers/specs/2026-12-19-mcp-unified-management-design.md) | `docs/superpowers/specs/2026-12-19-mcp-unified-management-design.md` | 扩展 `REQ-012`（CR-002）：6 端无损投影、Canonical Store、外部只读保护、Args/URL/Header 脱敏、Plan/Apply/回滚、协议真探测、0600 保险库与 OpenAPI 增量契约。 |
| [MCP 统一管理分阶段实施计划（Stage 1 ~ Stage 3）](docs/superpowers/plans/2026-12-19-mcp-unified-management.md) | `docs/superpowers/plans/2026-12-19-mcp-unified-management.md` | 拆解 Stage 1（Go 底座+OpenAPI）、Stage 2（Web/macOS 并行）与 Stage 3（二期探测/保险库/沙盒冒烟）的文件边界与回归门禁。 |
| [前端组合式组件开发规范](docs/standards/frontend-component-development-standard.md) | `docs/standards/frontend-component-development-standard.md` | Web 端组件分层、TailwindCSS、Dialog、表单、测试与 Code Review 规范。 |

## 领域权威事实库

| 文档 | 路径 | 用途 |
| --- | --- | --- |
| [Skill 路径与管理策略](docs/reference/skill-path-policy.md) | `docs/reference/skill-path-policy.md` | 6 大 Harness Skill 目录、作用域、扫描与唯一写入目标权威来源。 |
| [AI Harness 官方路径对照](docs/reference/harness-official-configuration-paths.md) | `docs/reference/harness-official-configuration-paths.md` | Codex、Claude Code、Cursor 等官方配置、Skill、MCP、Rules 和 Command 路径对照。 |
| [AI 工具官方安装渠道](docs/reference/ai-tool-official-install-channels.md) | `docs/reference/ai-tool-official-install-channels.md` | AI CLI 官方安装、更新、修复与卸载渠道权威清单。 |
| [AI 工具管理真机验收记录](docs/reference/ai-tool-management-acceptance.md) | `docs/reference/ai-tool-management-acceptance.md` | 2026-07-17 macOS 真机检测、自动/手工验收历史记录。 |

## API 契约

| 文档 | 路径 | 用途 |
| --- | --- | --- |
| [OpenAPI 契约与类型生成说明](api/README.md) | `api/README.md` | `api/openapi.yaml` 契约源、Go/TS 生成命令、Swift 同步要求与防漂移校验命令。 |

## 历史只读归档

| 文档 | 路径 | 用途 |
| --- | --- | --- |
| [历史文档与旧版设计稿归档说明](docs/archive/README.md) | `docs/archive/README.md` | 只读归档总览，收录原 `docs/superpowers/{specs,plans}`（37 份）、早期选型/架构文档（4 份）及旧版 HTML 原型（13 份）。 |
