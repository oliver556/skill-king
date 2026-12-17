# Skill King · 里程碑与开发计划（04-plan）

> 版本：v1.1 ｜ 状态：基线对齐（待小李总签核） ｜ 负责人：小李总

| 版本 | 日期 | 变更内容 | 关联 CR |
|---|---|---|---|
| v1.0 | 2026-12-17 | 汇总 V1 历史交付里程碑（M1~M5）与本次大厂规范补齐及 `v0.1.0` 发布收口计划（M6~M7） | - |
| v1.1 | 2026-12-18 | 更新 M6 任务进度（T-02~T-05 及 CR-001 已完成） | CR-001 |

---

## 1. 里程碑规划

| 里程碑 | 目标日期 | 覆盖 REQ / 交付物 | 里程碑验收标准 | 状态 |
|---|---|---|---|---|
| M1 核心闭环与 Skill 纵向链路 | 2026-07-16 | REQ-001, REQ-005, REQ-006, REQ-007, REQ-010（CLI 启停、6 Harness 扫描、Plan/Apply/Lock/Backup/Audit、Vue 组件底座） | Go 核心与 Vue Web UI 完成 Skill 发现→采纳→绑定→审计端到端闭环，Playwright 纵向 E2E 通过 | 已完成 |
| M2 扩展生态（AI 工具、商城与编辑更新） | 2026-07-18 | REQ-008, REQ-009, REQ-013, REQ-014, REQ-018, REQ-019, REQ-020（受管编辑/三方合并/删除、`skills.sh` 单次获取安装、12 项 AI 工具与 npm 镜像源） | 商城安全准入与三方合并冲突单测 100% 通过；AI 工具生命周期与镜像源回退通过真机验收 | 已完成 |
| M3 Codex Plugin 与全治理面 | 2026-12-14 | REQ-011, REQ-012, REQ-021, REQ-022, REQ-023, REQ-024, REQ-025（Codex Plugin 接管、Rules 托管区块、Hooks 僵尸清理、MCP 脱敏修复、Slash Commands 同步） | 5 大治理模块后端单测与前端单测全绿，Plugin 与独立 Skill 所有权完全隔离 | 已完成 |
| M4 macOS 原生客户端与沙盒冒烟 | 2026-12-15 | REQ-002, REQ-026（SwiftUI Liquid Glass 独立窗口、Go Sidecar Token 握手、登录 Shell PATH 继承、`scripts/smoke-test.sh`） | `swift test` 全绿；`scripts/smoke-test.sh` 在零污染临时沙盒中通过全套校验 | 已完成 |
| M5 V1 收口能力（首页聚合、手动回滚、设置与 Doctor） | 2026-12-17 | REQ-003, REQ-004, REQ-015, REQ-016, REQ-017（`37a2315`、`f0012b3`、`22e0e29` 及 E2E/冒烟补全 `951d41a`） | Overview 聚合、手动回滚 Plan/Apply、全屏设置与 Doctor 在 Web/macOS 及冒烟脚本中全部通过 | 已完成 |
| M6 大厂规范对齐与 CR-001 契约补齐 | 2026-12-18 | 17 项大厂规范交付物（AGENTS、定制 `check.sh`、00~08 文档、ADR-001~007、追溯矩阵、TC 标注）+ `CR-001`（Rules/Hooks/MCP/Commands 纳入 OpenAPI） | `bash scripts/check.sh` 全 8 项 0 失败、自测全绿、Go/Vue/契约/冒烟测试全绿，小李总完成基线签核 | 进行中 |
| M7 `v0.1.0` 首个正式版发布与观察 | 2026-12-20 | 打 `v0.1.0` Git Tag、产出 GitHub Release（macOS/Linux Go 二进制）与本地 macOS `.app` 构建演练、启动 30 天自用稳定性观察 | `06-release.md` 清单全部勾选、本地升级与回滚演练通过 | 未开始 |

---

## 2. 任务拆解（WBS · 当前收口阶段 M6 & M7）

> 说明：M1~M5 历史单特性实施明细已归档至 `docs/archive/superpowers/plans/`；下表为 M6/M7 收口阶段的 ≤ 1 天粒度可执行拆解。

| 任务 ID | 任务描述（含对应单测/文档） | 关联 REQ / CR | 前置依赖 | 估时（≤ 1d） | 所属里程碑 | 状态 |
|---|---|---|---|---|---|---|
| T-01 | 落地定制版 `AGENTS.md`、`CLAUDE.md` 软链、CR/ADR/PR 模板、`reviews.md`、多端 `scripts/check.sh` 及自测与 CI 工作流 | 工程治理 | - | 0.5d | M6 | 已完成 |
| T-02 | 迁移重构 `PRD.md` → `docs/01-prd.md`（REQ-001~026），编写 `00-discovery`、`02-design`、`03-tech-design`、`04-plan` 及 `ADR-001~007`，同步 `README`/`DOCS.md` 并完成历史归档 | REQ-001~REQ-026 | T-01 | 1.0d | M6 | 已完成 |
| T-03 | 编写 `docs/05-test-plan.md`（5 层策略 + 36 条 TC + 基线报告），在多端测试中追加轻量 `TC-xxx` 标识、在核心源码追加 `REQ-xxx` 注释并生成 `docs/traceability.md` | REQ-001~REQ-026 | T-02 | 0.5d | M6 | 已完成 |
| T-04 | 编写 `docs/06-release.md`（v0.1.0 GitHub Release + 本地构建）、`docs/07-ops.md`（本地 SLO + 4 份 Runbook）、`docs/08-retro.md`、基线 `CHANGELOG.md` 并在 `reviews.md` 登记待签核基线评审 | REQ-001~REQ-026 | T-03 | 0.5d | M6 | 已完成 |
| T-05 | 按 CR 协议建 `CR-001.md`，将 Rules/Hooks/MCP/Commands 14 条路径 / 17 个操作与 Schema 补入 `api/openapi.yaml`，重生成 Go/TS 类型、补齐契约测试并同步文档与追溯矩阵 | CR-001, REQ-011, REQ-012, REQ-023~REQ-025 | T-04 | 0.5d | M6 | 已完成 |
| T-06 | 执行全量验证（`check.sh` + 自测 + Go 单测/契约测试 + 前端单测/类型检查 + 沙盒冒烟），合并入 `main` 并由小李总签核基线 | 全部 | T-05 | 0.5d | M6 | 待办 |
| T-07 | 执行 `v0.1.0` 发布清单：本地打包 Go 二进制与 macOS dev `.app`、旧备份样本升级/回滚演练、创建 GitHub Release | 全部 | T-06 | 0.5d | M7 | 待办 |

---

## 3. 排期风险与缓冲清单

| 风险描述 | 概率 | 影响（延期估算） | 触发信号与应对预案 |
|---|---|---|---|
| `CR-001` 补齐 4 个模块 OpenAPI 后，`oapi-codegen` / `openapi-typescript` 生成类型与现有 Go/TS 手写字段存在细微命名或可选性差异 | 中 | 0.5d | 逐一对照 `internal/app/{rules,hooks,mcp,commands}/service.go` 真实 JSON tag 定义 Schema；生成后立即运行 `go test ./...` 与 `pnpm run typecheck` 验证零编译回归 |
| 历史 E2E 视觉快照或真机 macOS 26 升级后 UI 微调导致手工验收项耗时增加 | 低 | 0.5d | 区分自动化回归与手工真机核验，将真机 Liquid Glass 与 Finder 提权项在 `05-test-plan.md` 显式标为 `手工`，发版前预留 0.5d 缓冲 |
| 上游 AI Harness（Codex/Claude/Antigravity）配置路径变动 | 中 | 0.5–1d | 每次发版前复核 `docs/reference/` 核验日期，变动按 CR 走适配器局部更新，不阻塞其余 Harness |

- **第 4 阶段出口门禁**：
  - [x] M6/M7 全部任务估时 ≤ 1 天，均关联 REQ / CR 或工程治理里程碑
  - [x] 每个里程碑具备独立可验证交付物与验收标准
  - [x] 已识别关键技术与发布风险并预留缓冲预案
  - [x] 待随基线评审写入 `docs/reviews.md` 供小李总签核
