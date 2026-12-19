# Skill King · MCP 统一管理分阶段实施计划（Stage 1 ~ Stage 3）

> 版本：v1.0 ｜ 状态：待评审（Stage 0 计划落盘） ｜ 关联设计：[2026-12-19-mcp-unified-management-design.md](../specs/2026-12-19-mcp-unified-management-design.md) ｜ 关联变更单：[CR-002](../../changes/CR-002.md) ｜ 日期：2026-12-19

## 1. 阶段总览与并行拓扑

本计划将 MCP 统一管理（一期 + 二期）拆分为 **3 个顺序阶段、4 个互不冲突的 Worker 边界**，遵循「OpenAPI 契约先行、后端底座先绿、Web/macOS 双壳并行、二期深度治理与全链路沙盒冒烟收口」的交付节奏。

```mermaid
flowchart LR
    S0["Stage 0 · 设计与计划评审（已完成，待小李总确认 CR-002）"] --> S1["Stage 1 · 一期 Go 核心底座 + OpenAPI 生成（单 Worker）"]
    S1 --> S2A["Stage 2A · 一期 Web UI 交互（并行 Worker）"]
    S1 --> S2B["Stage 2B · 一期 macOS SwiftUI 交互（并行 Worker）"]
    S2A --> S3A["Stage 3A · 二期 Go 协议真探测 + 0600 Secret 保险库"]
    S2B --> S3A
    S3A --> S3B1["Stage 3B-Web · 探测与保险库 Web UI（并行）"]
    S3A --> S3B2["Stage 3B-macOS · 探测与保险库 macOS UI（并行）"]
    S3B1 --> S3C["Stage 3C · 全链路沙盒冒烟 + 文档/追溯收口 + CR-002 结单"]
    S3B2 --> S3C
```

### 文件所有权矩阵（零冲突并行保证）

| 阶段 / Worker | 独占修改目录与文件 | 只读依赖 | 禁止触碰 |
| --- | --- | --- | --- |
| **Stage 1（Go Core + OpenAPI）** | `internal/domain/{plan,operation}.go`, `internal/platform/paths.go`, `internal/store/{backup,audit}.go`, `internal/app/mcp/**`, `internal/app/skills/rollback.go`, `internal/httpserver/{mcp,skills,server}.go`, `internal/cli/root.go`, `api/{openapi.yaml,contract_test.go}`, `internal/httpserver/openapi/types.gen.go`, `frontend/src/api/generated.ts`, `docs/reference/harness-official-configuration-paths.md` | 现有 `store/*`, `runtime/*` | `frontend/src/features/**`, `macos/Sources/**`（仅生成 `frontend/src/api/generated.ts`） |
| **Stage 2A（Web Worker）** | `frontend/src/features/mcp/**`, `frontend/src/features/logs/components/OperationLogsPanel.vue`（MCP 操作类型标签）, `frontend/e2e/**` | `frontend/src/api/generated.ts` | `internal/**`, `api/**`, `macos/**` |
| **Stage 2B（macOS Worker）** | `macos/Sources/Core/API/SkillKingAPIClient.swift`, `macos/Sources/Core/State/AppStore.swift`, `macos/Sources/Features/MCP/MCPViews.swift`, `macos/Tests/**` | `api/openapi.yaml` | `internal/**`, `api/**`, `frontend/**` |
| **Stage 3A（二期 Go 后端）** | `internal/app/mcp/{probe,probe_test,secrets,secrets_test}.go`, `internal/app/doctor/service.go`（增加 Secret Vault `0600` 权限检查）, `internal/httpserver/mcp.go`, `api/{openapi.yaml,contract_test.go}` + `npm run api:generate` | Stage 1 底座 | `frontend/src/features/**`, `macos/Sources/**` |
| **Stage 3B-Web / 3B-macOS（并行）** | Web 独占 `frontend/src/features/mcp/**`；macOS 独占 `macos/Sources/{Core/API,Core/State,Features/MCP}/**` 与 `macos/Tests/**` | Stage 3A 生成契约 | 彼此目录与 Go 后端 |
| **Stage 3C（冒烟与收口）** | `scripts/smoke-test.sh`, `docs/{02-design,03-tech-design,04-plan,05-test-plan,traceability,08-retro}.md`, `docs/changes/CR-002.md`, `CHANGELOG.md` | 全仓 | 无业务重构 |

---

## 2. Stage 1：一期 Go 核心底座与 OpenAPI 同步（单 Worker，估时 2–3d）

### 目标
交付完整的 6 端扫描/投影引擎、Canonical Store、全链路脱敏、外部动态宿主只读保护、统一 Plan/Apply/BackupStore/AuditStore/F-11 回滚闭环，并完成 OpenAPI 契约与 Go/TS 类型同步。

### 任务拆解

| Task | 改动文件清单 | 具体实现内容 | 单元测试要点 |
| --- | --- | --- | --- |
| **S1-1 领域与基础设施扩展** | `internal/domain/plan.go`, `internal/domain/operation.go`, `internal/platform/paths.go`, `internal/store/backup.go`, `internal/store/audit.go`, `internal/app/skills/rollback.go` | 1. 新增 7 个 `PlanKind`（`mcp_adopt/upsert/bind/unbind/sync/fix/delete`）及 `PlanKind.MCP()`；<br>2. `Plan` / `Operation` 新增 `MCPServerID` 与 `MCPPlanContext`；<br>3. `platform.Paths` 新增 `SharedMCPDir`、`MCPRegistryFile`、`MCPSecretsFile`；<br>4. `BackupStore` 新增精确单文件白名单 `allowedFiles`（放行 6 端配置文件，绝不放行整个 `$HOME`）；<br>5. `AuditStore` 幂等迁移增加 `operations.mcp_server_id` 列；<br>6. `rollback.go` 的 `backupAllowedRoots` + `allowedFiles` 接入 MCP 路径，支持 MCP Operation 一键生成并执行 F-11 Rollback Plan。 | `internal/store/backup_test.go`（精确单文件白名单与路径逃逸拦截）；`internal/store/audit_test.go`（旧库幂等加列）；`internal/app/skills/rollback_test.go`（MCP 操作手动回滚与 `external_modification` 阻断）。 |
| **S1-2 全链路脱敏与外部只读守卫** | `internal/app/mcp/redact.go`, `internal/app/mcp/readonly_guard.go` | 1. 实现 `Args`（双参数 flag、等号/冒号、`Bearer`、高熵前缀）、`URL`（userinfo + 敏感 query）、`Headers`、`Env` 与 Unified Diff 脱敏引擎；<br>2. 实现 4 级所有权与 4 条确定性 `external_readonly` 识别规则（`plugin_owned`、`ephemeral_process_flag`、`app_bundle_ephemeral_token`、`builtin_app_runtime`），精准锁定 `Dimo-superagent-mcp` 与 `node_repl`。 | `redact_test.go`（覆盖 `--server-token <明文>`、`--api-key=xxx`、JWT、URL userinfo/query、Header Bearer、Diff 脱敏零明文泄露）；`readonly_guard_test.go`（覆盖 Dimo/ChatGPT/Plugin 锁定及 `rea`/`codegraph` 放行）。 |
| **S1-3 6 端 Projector（含 Codex TOML 无损段写 & Gemini CLI）** | `internal/app/mcp/projector.go`, `internal/app/mcp/projector_toml.go`, `internal/app/mcp/projector_json.go`, `docs/reference/harness-official-configuration-paths.md` | 1. Codex TOML：用 `go-toml/v2` 完整解析 `args`/`env`/`http_headers`/`enabled`，实现段级无损补丁写 + 写前 `toml.Unmarshal` 复核；<br>2. JSON 子树无损写（`map[string]json.RawMessage`）覆盖 Antigravity、Claude Code（保 `projects`）、Cursor、OpenCode（正确映射 `type`/`command[]`/`environment`/`enabled` + `.jsonc` 兼容）与新增 **Gemini CLI**（`~/.gemini/settings.json` 保留 `hooks`/`theme` 等无关字段）；<br>3. 同步更新 `harness-official-configuration-paths.md` 补充 Gemini CLI MCP 官方路径。 | `projector_toml_test.go`（验证注释/空行/模型配置/Plugin 段字节级保留，带点号服务名引号处理，写前校验）；`projector_json_test.go`（验证 5 个 JSON 端双向映射、OpenCode Schema、Claude/Gemini 无关字段完整保留、非法 JSON 拒绝覆写）。 |
| **S1-4 Canonical Store、状态机与 Plan/Apply 执行器** | `internal/app/mcp/registry.go`, `internal/app/mcp/planner.go`, `internal/app/mcp/apply.go`, `internal/app/mcp/service.go` | 1. 实现 `<SK_DATA>/shared/mcp/mcp_registry.json`（Schema v1、`0600` 原子写、ID 校验、规范指纹计算）；<br>2. 融合 6 端扫描与主库存计算正交状态（`managementState`、`health`、`harnessStates`、`variants` 漂移明细）；<br>3. 实现 7 类 `Create*Plan`（含 `adopt` 漂移冲突返回 `409`、单端快捷 `adopt+bindTargets`、脱敏 Unified Diff、TTL 15min）；<br>4. 实现 `ApplyPlan`（`apply.lock` → TTL/哈希复核 → `BackupStore.Backup` → 原子写 → 复扫验证 → `RecordPostState` → `AuditStore` → 失败自动 `Restore`）。 | `service_test.go` & `apply_test.go`（沙盒全流程：6 端扫描、`observed→managed→drifted→disabled` 流转、多端冲突不静默覆盖、并发锁 `423`、外部修改 `409`、写入中途注入失败触发自动回滚、强制备份拒绝 `skipBackup=true`）。 |
| **S1-5 HTTP 路由装配与 OpenAPI 生成** | `internal/httpserver/mcp.go`, `internal/httpserver/skills.go`, `internal/httpserver/server.go`, `internal/cli/root.go`, `api/openapi.yaml`, `api/contract_test.go`, `internal/httpserver/openapi/types.gen.go`, `frontend/src/api/generated.ts` | 1. 注册一期新增端点（`POST /api/mcp/servers/scan`、`GET /api/mcp/servers/{id}`、`POST /api/mcp/servers/{id}/plans/{adopt,bind,unbind,sync,fix,delete}`、`POST /api/mcp/plans/upsert`）；<br>2. `applyPlanHandler` / `getPlanHandler` 增加 `plan.Kind.MCP()` 分发；<br>3. 旧直写端点内部收口至强制备份 + 审计并拒绝 `skipBackup=true`；<br>4. 同步更新 `api/openapi.yaml` 一期增量，运行 `npm run api:generate`，更新 `api/contract_test.go` 校验新枚举与端点。 | `internal/httpserver/mcp_test.go`、`internal/httpserver/rollback_test.go`、`api/contract_test.go` 全量更新与通过。 |

### Stage 1 验收命令与门禁
```bash
npm run api:generate
go test -race -count=1 ./...
go test ./api/...
cd frontend && pnpm run typecheck
bash scripts/check.sh --verify-openapi-gen
```
全部命令退出码必须为 `0` 且无竞态报警，方可解锁 Stage 2 双端并行。

---

## 3. Stage 2：一期 Web + macOS 双端交互（2 Worker 并行，估时 1.5–2d）

### Stage 2A：Web 端 Worker（Vue 3 + shadcn-vue）

**独占文件清单**：
- `frontend/src/features/mcp/api.ts`（接入一期新端点与 Plan/Apply API，移除 `skipBackup` 参数）
- `frontend/src/features/mcp/components/McpWorkspace.vue`（6 端可点击胶囊开关、状态筛选、全链路脱敏命令行与徽标、外部只读锁禁态与 Tooltip）
- `frontend/src/features/mcp/components/McpPlanPreviewDialog.vue`（新增：基于 `AppDialog` 的影响路径 + 脱敏 Unified Diff 预览态 + 冲突/过期阻止态 + 执行确认）
- `frontend/src/features/mcp/components/McpDriftAdoptDialog.vue`（新增：待采纳多端对比选主源 / 漂移推送或反向拉取弹窗）
- `frontend/src/features/mcp/components/McpUpsertDialog.vue`（新增/拆分：支持 `stdio`/`http`、Args、Env、Headers、6 端目标勾选并走 Plan 预览）
- `frontend/src/features/logs/components/OperationLogsPanel.vue`（补齐 `mcp_*` 操作中文标签与回滚入口适配）
- `frontend/src/features/mcp/__tests__/api.spec.ts`、`frontend/src/features/mcp/components/__tests__/McpWorkspace.spec.ts`

**Stage 2A 验收命令**：
```bash
cd frontend && pnpm run typecheck && pnpm run test:unit && pnpm run build
```
额外门禁：校验 390px 窄屏与 1440px 桌面端无横向溢出；单元测试覆盖点胶囊开/关触发 Plan Diff 弹窗、单端 `observed` 点未启用胶囊触发「采纳并同步」、`external_readonly` 禁用点击与删除隐藏、冲突态按钮禁用。

---

### Stage 2B：macOS 原生端 Worker（SwiftUI Liquid Glass）

**独占文件清单**：
- `macos/Sources/Core/API/SkillKingAPIClient.swift`（扩展 `MCPServerItemDTO`、`MCPSummaryDTO`、`MCPVariantSnapshotDTO`、`MCPPlanContextDTO`、`MCPFileDiffDTO` 及一期全部 `createMCP*Plan` / `scanMCPServers` / `getMCPServer` 方法）
- `macos/Sources/Core/State/AppStore.swift`（新增 MCP 6 端扫描、Plan 预览态管理、Apply 刷新与错误透出；移除旧 `skipBackup` 传参）
- `macos/Sources/Features/MCP/MCPViews.swift`（6 端胶囊升级为可点击开关按钮；新增 `MCPPlanPreviewSheet` 展示影响路径与脱敏 Diff + 冲突阻断态；新增 `MCPDriftAdoptSheet` 漂移/主源选择；`external_readonly` 锁标与禁用态；严守内容层不使用玻璃材质与无障碍降级）
- `macos/Tests/`（补齐 DTO 解码、只读锁状态与 Plan 请求序列化单测）

**Stage 2B 验收命令**：
```bash
cd macos && swift test
```

---

## 4. Stage 3：二期深度治理与全链路收口（估时 2–2.5d）

### Stage 3A：二期 Go 后端 + OpenAPI（单 Worker）

**改动文件清单**：
- `internal/app/mcp/probe.go`、`internal/app/mcp/probe_test.go`：`stdio`（`Setpgid=true` + JSON-RPC `initialize` → `notifications/initialized` → `tools/list` + 超时强杀进程组防孤儿进程）与 `http`（Streamable HTTP + SSE 降级）真实探测、单 Server 并发防抖、内存缓存 `lastProbe`、stderr 截断与脱敏。
- `internal/app/mcp/secrets.go`、`internal/app/mcp/secrets_test.go`：`<SK_DATA>/secrets/mcp_secrets.json`（`0700` 目录 / `0600` 文件、非软链与权限过宽拦截）、`${secret:KEY_NAME}` 解析/渲染/指纹反向比对、缺失引用 Plan 阻断（`missing_secret_ref`）、在用禁删（`409 secret_in_use`）。
- `internal/app/doctor/service.go` & `service_test.go`：新增 `MCP Secret Vault` 权限检查项（检测非 `0600` 并给出 `chmod 600` 修复命令）。
- `internal/httpserver/mcp.go` & `mcp_test.go`：注册 `POST /api/mcp/servers/{id}/probe`、`GET /api/mcp/secrets`、`PUT /api/mcp/secrets/{key}`、`DELETE /api/mcp/secrets/{key}`。
- `api/openapi.yaml`、`api/contract_test.go` + `npm run api:generate`。

**Stage 3A 验收命令**：
```bash
npm run api:generate
go test -race -count=1 ./...
go test ./api/...
cd frontend && pnpm run typecheck
```
专项单测必须验证：① 超时探测结束后子进程与孙子进程 PID 均已彻底终止（0 孤儿）；② `mcp_secrets.json` 权限被篡改为 `0644` 时拒绝读写且 Doctor 报错；③ 任何 API 响应、Plan Diff、日志文件均不含保险库测试密钥明文。

---

### Stage 3B：二期 Web + macOS 双端 UI（2 Worker 并行）

- **Stage 3B-Web**（独占 `frontend/src/features/mcp/**`）：行内「探测」按钮、延迟/工具数状态胶囊、工具清单抽屉、Secret 保险库管理弹窗（增/改/删 + 引用关系展示）及表单快捷插入 `${secret:KEY}`；验收 `pnpm run typecheck && pnpm run test:unit && pnpm run build`。
- **Stage 3B-macOS**（独占 `macos/Sources/{Core/API,Core/State,Features/MCP}/**` 与 `macos/Tests/**`）：接入 `probeMCPServer` 与 `list/put/deleteMCPSecret`、行内探测反馈与工具清单 Sheet、Secret 保险库管理 Sheet；验收 `cd macos && swift test`。

---

### Stage 3C：全链路沙盒冒烟、文档同步与 CR-002 结单

**改动文件清单**：
- `scripts/smoke-test.sh`：在完全隔离的临时 `HOME` + `SKILL_KING_DATA_DIR` 沙盒中新增 MCP 全链路端到端冒烟步骤：
  1. 预置 6 端 fixture（含带 `--server-token secret_smoke_val` + `--parent-pid 99999` 的模拟外部动态服务、单端独立服务 `rea`、带注释的 Codex `config.toml`、含无关字段的 `~/.claude.json` 与 `~/.gemini/settings.json`）；
  2. 断言 `GET /api/mcp/servers` 返回 6 端映射、零出现 `secret_smoke_val` 明文、外部动态服务标为 `external_readonly`；
  3. 断言对外部动态服务调用 `plans/bind` / `plans/delete` 返回 `409`；
  4. 执行 `rea` 采纳并投影到 Codex + Gemini CLI（`plans/adopt` → `plans/apply`），断言 Codex 原注释完整保留、Gemini `settings.json` 无关字段完整保留；
  5. 执行 F-11 手动回滚（`POST /api/operations/{opId}/plans/rollback` → `apply`），断言 Codex 与 Gemini 配置文件内容精准还原；
  6. 执行二期 `0600` Secret 保险库 `PUT`/`GET`（校验文件权限 `0600` 且响应无明文）+ 本地假 stdio MCP 协议探测（校验返回 `reachable=true` 与 `toolCount>=1`）。
- 规范文档与追溯同步（严格遵循 `AGENTS.md §5` 第 4 步固定顺序）：
  - `docs/02-design.md`（更新 P-05 页面与新增弹窗 M-06）
  - `docs/03-tech-design.md`（更新 §4 `mcp_registry.json`/`mcp_secrets.json`/`operations.mcp_server_id`、§5 MCP 接口总表与 §9 回滚）
  - `docs/05-test-plan.md`（新增 MCP 统一管理相关 `TC-xxx` 用例并在多端测试中打标）
  - `docs/traceability.md`（更新 `REQ-012` 关联代码符号、TC 与 `CR-002`）
  - `docs/04-plan.md`、`docs/08-retro.md`、`CHANGELOG.md`
  - 将 `docs/changes/CR-002.md` 状态更新为 `已完成` 并填齐同步结果与提交哈希。

**最终全量回归门禁**：
```bash
bash scripts/check.sh --verify-openapi-gen
bash scripts/tests/run-check-selftest.sh
bash scripts/smoke-test.sh
```
全部通过后方可合并主干。
