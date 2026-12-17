# Skill King · 需求追溯矩阵（traceability）

> 版本：v1.1 ｜ 状态：基线对齐（待小李总签核） ｜ 负责人：小李总

| 版本 | 日期 | 变更内容 | 关联 CR |
|---|---|---|---|
| v1.0 | 2026-12-17 | 建立 V1 基线完整追溯矩阵，映射 `REQ-001`~`REQ-026` 至设计页面、Go/Vue/Swift 三端代码路径与符号及 `TC-001`~`TC-036` | - |
| v1.1 | 2026-12-18 | 为 `REQ-011`、`REQ-012`、`REQ-023`、`REQ-024`、`REQ-025` 关联 `api/openapi.yaml` 契约与 `CR-001` 记录 | CR-001 |

---

## 追溯总表

> 校验说明：本表由 `bash scripts/check.sh` 强制校验——① 每个有效 REQ 必关联 `docs/05-test-plan.md` 中有效 TC；②「接口 / 代码模块」列引用的多端路径与符号在仓库中真实存在。

| REQ | PRD 章节 | 设计页面 | 接口 / 代码模块 | TC | 状态 | 最近 CR |
|---|---|---|---|---|---|---|
| REQ-001 | 01-prd §3 | P-01 | `internal/cli/root.go:Execute`, `internal/runtime/state.go:WriteState`, `internal/runtime/port.go:ChoosePort` | TC-001 | 已完成 | - |
| REQ-002 | 01-prd §3 | P-01, P-11 | `internal/cli/root.go:serveCommand`, `internal/httpserver/server.go:requireBearerToken` | TC-002, TC-003 | 已完成 | - |
| REQ-003 | 01-prd §3 | P-11 | `internal/app/doctor/service.go:Service.Run`, `internal/httpserver/doctor.go:registerDoctorRoutes` | TC-004 | 已完成 | - |
| REQ-004 | 01-prd §3 | P-01 | `internal/httpserver/server.go:overviewHandler`, `frontend/src/features/overview/pages/OverviewPage.vue` | TC-005, TC-006 | 已完成 | - |
| REQ-005 | 01-prd §3 | P-03 | `internal/app/skills/scanner.go:ScanOptions`, `internal/app/skills/plugin_ownership.go` | TC-007 | 已完成 | - |
| REQ-006 | 01-prd §3 | P-03, M-01 | `internal/app/skills/provenance.go:SkillProvenanceResolver`, `internal/app/skills/source_update.go` | TC-008 | 已完成 | - |
| REQ-007 | 01-prd §3 | P-03, M-02 | `internal/app/skills/planner.go`, `internal/app/skills/apply.go`, `frontend/src/features/assets/components/SkillWorkspace.vue` | TC-009, TC-010 | 已完成 | - |
| REQ-008 | 01-prd §3 | P-03, M-01 | `internal/app/skills/merge_directory.go:SkillFileChangeKind`, `internal/app/skills/merge.go`, `frontend/src/features/assets/components/SkillUpdateDialog.vue` | TC-011, TC-012 | 已完成 | - |
| REQ-009 | 01-prd §3 | P-03, M-02 | `internal/app/skills/apply.go`, `frontend/src/features/assets/components/SkillDeleteDialog.vue` | TC-013 | 已完成 | - |
| REQ-010 | 01-prd §3 | M-02 | `internal/store/lock.go:ApplyLock.Acquire`, `internal/store/backup.go:BackupStore.Backup`, `internal/store/atomic.go`, `internal/store/plan_store.go:PlanStore.Save` | TC-010, TC-014, TC-015 | 已完成 | - |
| REQ-011 | 01-prd §3 | P-04 | `api/openapi.yaml`, `internal/app/commands/service.go:CommandItem`, `internal/httpserver/commands.go:registerCommandRoutes` | TC-016, TC-017 | 已完成 | CR-001 |
| REQ-012 | 01-prd §3 | P-05 | `api/openapi.yaml`, `internal/app/mcp/service.go:MCPIssue`, `internal/httpserver/mcp.go:registerMCPRoutes` | TC-018, TC-019 | 已完成 | CR-001 |
| REQ-013 | 01-prd §3 | P-09 | `internal/app/marketplace/service.go`, `internal/app/marketplace/skills_sh.go`, `internal/app/marketplace/github.go`, `frontend/src/features/marketplace/pages/MarketplacePage.vue` | TC-020 | 已完成 | - |
| REQ-014 | 01-prd §3 | P-09, M-02 | `internal/app/marketplace/install.go`, `internal/app/marketplace/intents.go`, `internal/app/skills/marketplace_install.go` | TC-021 | 已完成 | - |
| REQ-015 | 01-prd §3 | P-10, M-05 | `internal/applog/store.go:Entry`, `internal/httpserver/logs.go`, `internal/store/audit.go:AuditStore.ListOperations`, `frontend/src/features/logs/pages/LogsPage.vue` | TC-022 | 已完成 | - |
| REQ-016 | 01-prd §3 | P-10, M-03 | `internal/app/skills/rollback.go:CreateRollbackPlan`, `internal/httpserver/rollback.go:registerRollbackRoutes`, `internal/store/backup.go:BackupStore.Restore` | TC-023, TC-024 | 已完成 | - |
| REQ-017 | 01-prd §3 | P-11 | `internal/app/settings/service.go:Service.Update`, `internal/httpserver/settings.go`, `frontend/src/features/settings/pages/SettingsPage.vue`, `macos/Sources/Features/Settings/SettingsView.swift` | TC-025, TC-026 | 已完成 | - |
| REQ-018 | 01-prd §3 | P-02, M-05 | `internal/aitool/registry.go`, `internal/app/tools/service.go`, `internal/httpserver/tools.go`, `frontend/src/features/tools/pages/ToolsPage.vue` | TC-027 | 已完成 | - |
| REQ-019 | 01-prd §3 | P-02, P-11 | `internal/store/tool_store.go:ToolStore.SaveSettings`, `internal/app/tools/service.go` | TC-028 | 已完成 | - |
| REQ-020 | 01-prd §3 | P-01, P-02 | `internal/clientinventory/service.go:Dependencies`, `internal/httpserver/clients.go` | TC-029 | 已完成 | - |
| REQ-021 | 01-prd §3 | P-06 | `internal/app/plugins/service.go`, `internal/app/plugins/discovery.go`, `frontend/src/features/plugins/pages/PluginsPage.vue` | TC-030 | 已完成 | - |
| REQ-022 | 01-prd §3 | P-06, M-02 | `internal/app/plugins/planner.go`, `internal/app/plugins/apply.go:ApplyResult`, `internal/httpserver/plugins.go`, `frontend/src/features/plugins/pages/PluginDetailPage.vue` | TC-031 | 已完成 | - |
| REQ-023 | 01-prd §3 | P-07, M-04 | `api/openapi.yaml`, `internal/app/rules/service.go:ManagedStartMarker`, `internal/httpserver/rules.go:registerRuleRoutes`, `frontend/src/features/rules/pages/RulesPage.vue` | TC-032 | 已完成 | CR-001 |
| REQ-024 | 01-prd §3 | P-07, M-04 | `api/openapi.yaml`, `internal/app/rules/service.go:ManagedEndMarker`, `internal/httpserver/rules.go:registerRuleRoutes` | TC-033 | 已完成 | CR-001 |
| REQ-025 | 01-prd §3 | P-08 | `api/openapi.yaml`, `internal/app/hooks/service.go:HookItem`, `internal/httpserver/hooks.go:registerHookRoutes`, `frontend/src/features/hooks/pages/HooksPage.vue` | TC-034 | 已完成 | CR-001 |
| REQ-026 | 01-prd §3 | P-01~P-11 | `macos/Sources/Core/Sidecar/SidecarSupervisor.swift:SidecarSupervisor`, `macos/Sources/Core/API/SkillKingAPIClient.swift`, `macos/Sources/Features/Shell/MainWindowView.swift:SidebarColumnView` | TC-035, TC-036 | 已完成 | - |
