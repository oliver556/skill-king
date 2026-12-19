# Skill King · 变更日志（CHANGELOG）

本项目遵循 [语义化版本 2.0.0](https://semver.org/lang/zh-CN/) 与 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 规范。

## [Unreleased]

### 修复
- [BUG-002] 修复 MCP 统一管理 4 项实机缺陷：在 `MCPServerItem` 新增 `adopted` 显式标识彻底区分未纳管多端差异与已纳管漂移并解除采纳死锁；规范后端 `mcp_not_adopted` / `missing_secret` / `plan_expired` 等稳定错误码并在 Web 与 macOS 建立完整中英文错误映射及清除中英混杂文案；为 macOS 底部 Toast 引入 `success` / `error` / `info` 语义级别并消除顶部红条与底部 Toast 重复堆叠报错；点击未纳管或未纳管漂移 MCP 的 6 端胶囊自动弹出带中英文引导的「选主源并采纳」流程。

### 变更
- [CR-001][BUG-001] 补齐 Rules、Hooks、MCP、Commands 四个治理模块（14 条路径 / 17 个操作）的 `api/openapi.yaml` 契约定义，重新生成 `internal/httpserver/openapi/types.gen.go` 与 `frontend/src/api/generated.ts`，并新增 `TestOpenAPIDeclaresGovernanceModules` 契约守护测试。

---

## [0.1.0] - 2026-12-17

### 新增
- [REQ-001][REQ-002] Go 核心单二进制引擎与 CLI（`serve`/`start`/`stop`/`status`/`doctor`），支持 `127.0.0.1` 回环隔离、无头 Sidecar stdout JSON 握手、32 字节临时 Bearer Token 常量时间鉴权与 stdin EOF 自动退出。
- [REQ-003][REQ-017] 统一设置 API（`GET/PUT /api/settings`）、环境诊断（`GET/POST /api/doctor` + 脱敏报告）与 Web/macOS 全屏设置工作区（自动备份与确认策略强制锁定开启）。
- [REQ-004][REQ-020] 首页全资产真实聚合统计（`/api/overview`）、7 类待处理队列、单模块降级隔离与 AI 客户端产品存在性聚合清单（`/api/clients`）。
- [REQ-005][REQ-006][REQ-007][REQ-008][REQ-009][REQ-010] 6 大 Harness（Codex / Claude Code / Cursor / OpenCode / OpenClaw / Antigravity）Skill 只读扫描、多管理器来源归因、共享库存采纳与按工具独立软链绑定、受管编辑与目录级三方合并更新、安全删除及 Plan/Apply/Lock/Backup/自动回滚管线。
- [REQ-011][REQ-012][REQ-023][REQ-024][REQ-025] 跨五端治理能力：Slash Command 漂移检测与带备份同步、MCP Server 扫描/`maskedEnv` 脱敏与断链一键修复、Rules 全局规则未纳管块去重采纳与 `SKILL_KING_MANAGED_START/END` 托管区块 Diff 同步、Hooks 五类源扫描与只读插件保护清理。
- [REQ-013][REQ-014] `skills.sh` Skill 商城浏览搜索、公开 GitHub 仓库不可变 revision/结构安全校验及单次获取 `InstallIntent` 事务安装。
- [REQ-015][REQ-016] 统一日志中心（应用日志 SSE 实时流 + Skill/Plugin/AI Tool 三类操作聚合）与操作历史手动回滚 Plan/Apply 闭环（检测外部修改冲突阻止覆盖）。
- [REQ-018][REQ-019] 12 项 AI 工具注册表（6 受管 CLI + 6 只读桌面端）检测与生命周期管理、npm 镜像源配置与失败自动回退官方源。
- [REQ-021][REQ-022] Codex Plugin 发现、来源分组、注册链完全接管及启停/更新（含失败自动回滚）/非破坏卸载生命周期。
- [REQ-026] macOS 26 SwiftUI 原生独立窗口客户端（Liquid Glass 双层纪律、登录 Shell `PATH` 继承、内嵌 Go Sidecar 集成）。
- [ADR-001~ADR-007] 完成大厂规范研发体系对齐：定制版 `AGENTS.md` / `CLAUDE.md`、`00-discovery`~`08-retro` 全套文档、`traceability.md`、多端 `scripts/check.sh`（8 项校验 + 自测）与隔离沙盒一键冒烟脚本 `scripts/smoke-test.sh`。
