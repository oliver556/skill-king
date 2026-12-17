# Skill King · 技术方案（03-tech-design）

> 版本：v1.1 ｜ 状态：基线对齐（待小李总签核） ｜ 负责人：小李总

| 版本 | 日期 | 变更内容 | 关联 CR |
|---|---|---|---|
| v1.0 | 2026-12-17 | 基于仓库真实代码反推并固化一核双壳架构、真实 SQLite DDL、JSON Manifest Schema、API 契约总表、安全不变量、容量评估与可执行故障回滚方案 | - |
| v1.1 | 2026-12-18 | 补齐 Rules/Hooks/MCP/Commands 四个治理模块（14 条路径 / 17 个操作）的 OpenAPI 3.1 契约并同步生成物 | CR-001 |

---

## 1. 目标与技术约束

- **技术目标**：
  1. 支撑「一核双壳（Go Core + Vue 3 Web UI + macOS SwiftUI 客户端）」共享唯一业务逻辑与安全写入管线。
  2. 满足 `01-prd.md §4` 性能指标：冷启动 ≤ 2.0s、Overview/扫描（≤ 200 Skills）P95 ≤ 1.0s、Plan ≤ 300ms、Apply ≤ 1.5s。
  3. 保证宿主配置零损坏率 100%（跨进程锁、强制备份、哈希复核、失败自动回滚）。
- **硬性约束**：
  1. 默认零遥测、纯本地运行，HTTP 服务默认仅绑定 `127.0.0.1`。
  2. 前端（Vue / SwiftUI）零业务下沉，禁止直接读写宿主配置、`<SK_DATA>` 或 SQLite。
  3. OpenAPI (`api/openapi.yaml`) 作为 HTTP API 唯一契约源（全部模块含 Rules/Hooks/MCP/Commands 均已通过 `CR-001` 纳入契约）。
  4. 所有自动化测试与冒烟脚本必须严格在临时沙盒中执行，严禁访问开发者真实 `$HOME`。
- **技术非目标（本版不做）**：不做云端同步、不做多节点分布式锁、不做 Windows 符号链接/Junction 写入、不做内嵌自动更新器。

---

## 2. 系统架构与模块划分

```mermaid
flowchart TB
  subgraph Shells["表现层（薄壳，严禁直写宿主配置）"]
    CLI["CLI 入口 (cmd/skill-king + internal/cli)"]
    Web["Vue 3 Web UI (frontend/src)"]
    Mac["macOS SwiftUI App (macos/Sources)"]
  end

  subgraph Core["Go 核心引擎 (internal/)"]
    HTTP["HTTP 路由与鉴权 (internal/httpserver)"]
    App["业务编排层 (internal/app/*)"]
    Domain["领域模型 (internal/domain)"]
    Adapters["宿主适配器 (harness / aitool / pluginadapter / clientinventory)"]
    Store["持久化与安全写入 (internal/store + applog + runtime + platform)"]
  end

  subgraph LocalFS["本机文件系统与宿主环境"]
    SKData["<SK_DATA> (SQLite / manifests / shared / backups / runtime)"]
    Hosts["6 大 Harness 目录 (~/.codex, ~/.claude, ~/.cursor, ~/.config/opencode, ~/.openclaw, ~/.gemini)"]
  end

  CLI --> App
  CLI --> HTTP
  Web -- "HTTP /api/* (127.0.0.1)" --> HTTP
  Mac -- "Sidecar stdin Token + HTTP /api/*" --> HTTP
  HTTP --> App
  App --> Domain
  App --> Adapters
  App --> Store
  Adapters --> Hosts
  Store --> SKData
  Store --> Hosts
```

### 真实多端模块与代码边界

| 模块名称 | 代码路径 | 核心职责 | 允许依赖 |
|---|---|---|---|
| 二进制入口与 CLI | `cmd/skill-king/main.go`, `internal/cli/root.go` | Cobra 命令树（`serve`/`start`/`stop`/`status`/`doctor`）、Sidecar `--headless --auth-token-stdin` 装配与 EOF 监听 | `internal/app/*`, `httpserver`, `runtime`, `store`, `platform` |
| HTTP 路由与鉴权 | `internal/httpserver/*.go`, `internal/httpserver/openapi/types.gen.go` | `net/http` 路由分发、32B Bearer Token 常量时间校验、panic JSON 恢复、静态前端托管 | `internal/app/*`, `domain`, `applog` |
| Skill 核心业务 | `internal/app/skills/*.go` | 只读扫描、Plugin 所有权优先排除、多管理器归因、Plan/Apply 执行器、三方目录合并、手动回滚 | `domain`, `harness`, `store`, `platform` |
| 治理模块服务 | `internal/app/rules/`, `internal/app/hooks/`, `internal/app/mcp/`, `internal/app/commands/` | 五端 Rules 托管区块合并与 Diff、Hooks 僵尸诊断与插件保护清理、MCP 脱敏与断链修复、Slash Command 跨端同步 | `domain`, `store`, `platform` |
| Plugin / AI Tools / Marketplace | `internal/app/plugins/`, `internal/app/tools/`, `internal/app/marketplace/` | Codex Plugin 生命周期与回滚、12 项 AI 工具注册表与 npm 镜像源回退、`skills.sh` + GitHub 不可变安装 | `domain`, `aitool`, `pluginadapter`, `runtime`, `store` |
| 系统诊断与设置 | `internal/app/settings/`, `internal/app/doctor/`, `internal/clientinventory/` | 统一 `settings.json` 校验持久化、Doctor 环境/权限探针与脱敏报告、客户端 App/CLI 聚合 | `domain`, `harness`, `store`, `platform` |
| 领域与适配层 | `internal/domain/`, `internal/harness/`, `internal/aitool/`, `internal/pluginadapter/`, `internal/platform/`, `internal/runtime/`, `internal/applog/` | 稳定领域枚举/结构、6 大 Harness 路径策略、命令执行与提权封装、脱敏工具、滚动应用日志 | 标准库与 `domain`（无反向依赖） |
| 持久化与安全写入 | `internal/store/*.go` | SQLite 审计与工具存储、`assets.json` Manifest、`plans/*.json`、`BackupStore`、`ApplyLock`、`AtomicWriteFile` | `modernc.org/sqlite`, `domain` |
| Vue Web 壳层 | `frontend/src/{router,shell,features,components,api}` | 10 大工作区页面、shadcn-vue 弹窗组件、TanStack Vue Query、OpenAPI TS 客户端 | `frontend/src/api/generated.ts` |
| macOS 原生壳层 | `macos/Sources/{App,Core,DesignSystem,Features}` | `SidecarSupervisor`（登录 Shell PATH 继承 + Token 握手）、`SkillKingAPIClient`、`AppStore`、SwiftUI Liquid Glass 视图 | `SkillKingCore` & 本地 HTTP API |

---

## 3. 技术选型与 ADR 索引

| 领域 | 选型与版本 | 核心理由 | 关联 ADR |
|---|---|---|---|
| 核心引擎与 Web 前端 | Go (`net/http` + Cobra) + Vue 3.5 + TypeScript 5.9 + Vite 7 + shadcn-vue + TailwindCSS 4 | Go 单二进制零运行时依赖、启动 ≤ 2s；Vue 3 + shadcn-vue 兼顾类型安全与组件一致性 | [ADR-001](decisions/ADR-001-go-core-and-vue-web.md) |
| macOS 桌面形态 | SwiftUI 原生独立窗口（macOS 26+）+ 内嵌 Go Sidecar | 获得纯原生 Liquid Glass 质感与低内存占用，同时零重写 Go 核心逻辑 | [ADR-002](decisions/ADR-002-dual-shell-swiftui-sidecar.md) |
| 三端 API 契约 | OpenAPI 3.1.0 + `oapi-codegen v2.7.2` + `openapi-typescript 7.13.0` + Swift 契约配置 | 三端共享单一契约真源，防止 DTO 与枚举漂移 | [ADR-003](decisions/ADR-003-openapi-contract-first.md) |
| 本地持久化 | 混合存储：Pure-Go SQLite (`modernc.org/sqlite`) + JSON Manifest (`assets.json`/`settings.json`/`plans/*.json`) | 审计与工具操作需 SQL 索引查询与事务；资产库存与 Plan 需人类可读、易备份校验的 JSON | [ADR-004](decisions/ADR-004-sqlite-and-json-manifest.md) |
| 安全写入模型 | Plan → Cross-Process Lock → Backup → Atomic Swap → Rescan → Auto-Rollback + 受管软链 | 杜绝半写、并发覆盖与宿主主配置损坏，提供 100% 可回滚保障 | [ADR-005](decisions/ADR-005-plan-apply-and-symlink-safety.md) |
| 全局 Rules 合并 | 宿主规则文件内嵌 `SKILL_KING_MANAGED_START/END` 托管区块 | 保留用户在宿主规则文件中的手写内容，避免整文件覆盖冲突 | [ADR-006](decisions/ADR-006-rules-managed-block-merge.md) |
| Skill 上游更新 | 基线快照 + 目录级三方合并（无重叠自动合入，重叠/二进制双改阻断） | 允许用户定制受管 Skill 同时安全跟进上游更新，零静默覆盖 | [ADR-007](decisions/ADR-007-skill-three-way-merge.md) |

---

## 4. 数据模型与迁移策略

### 4.1 SQLite 真实建表 DDL（`<SK_DATA>/skill-king.db`）

连接参数（`internal/store/sqlite.go`）：`SetMaxOpenConns(1)`、`PRAGMA foreign_keys = ON`、`PRAGMA busy_timeout = 5000`。

```sql
-- 1. 操作审计主表（internal/store/audit.go）
CREATE TABLE IF NOT EXISTS operations (
    id TEXT PRIMARY KEY,
    plan_id TEXT NOT NULL,
    skill_id TEXT NOT NULL,
    plugin_id TEXT NOT NULL DEFAULT '',
    kind TEXT NOT NULL,           -- adopt/bind/unbind/copy/edit/update/delete/marketplace_install/plugin_*/rollback
    status TEXT NOT NULL,         -- running/succeeded/failed
    rolled_back INTEGER NOT NULL, -- 0/1
    started_at TEXT NOT NULL,     -- RFC3339Nano UTC
    completed_at TEXT,
    failure_code TEXT,
    failure_message TEXT,
    failure_detail TEXT
);

-- 2. 操作细粒度事件流水表（internal/store/audit.go）
CREATE TABLE IF NOT EXISTS operation_events (
    sequence INTEGER PRIMARY KEY AUTOINCREMENT,
    id TEXT NOT NULL UNIQUE,
    operation_id TEXT NOT NULL REFERENCES operations(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    message TEXT NOT NULL,
    succeeded INTEGER NOT NULL,
    occurred_at TEXT NOT NULL,    -- RFC3339Nano UTC
    path TEXT NOT NULL
);

-- 3. AI 工具检测快照表（internal/store/tool_store.go）
CREATE TABLE IF NOT EXISTS tool_snapshots (
    tool_id TEXT PRIMARY KEY,
    payload TEXT NOT NULL,        -- JSON: domain.ToolSnapshot
    detected_at TEXT NOT NULL
);

-- 4. AI 工具生命周期操作表（internal/store/tool_store.go）
CREATE TABLE IF NOT EXISTS tool_operations (
    id TEXT PRIMARY KEY,
    tool_id TEXT NOT NULL,
    action TEXT NOT NULL,         -- install/update/repair/uninstall
    status TEXT NOT NULL,
    payload TEXT NOT NULL,        -- JSON: domain.ToolOperation
    started_at TEXT NOT NULL
);

-- 5. AI 工具操作幂等键表（internal/store/tool_store.go）
CREATE TABLE IF NOT EXISTS tool_idempotency_keys (
    key TEXT PRIMARY KEY,
    tool_id TEXT NOT NULL,
    action TEXT NOT NULL,
    operation_id TEXT NOT NULL REFERENCES tool_operations(id)
);

-- 6. AI 工具镜像源设置表（internal/store/tool_store.go）
CREATE TABLE IF NOT EXISTS tool_settings (
    id TEXT PRIMARY KEY,          -- 固定主键 'default'
    payload TEXT NOT NULL,        -- JSON: domain.ToolSettings
    updated_at TEXT NOT NULL
);
```

### 4.2 索引设计

| 索引名称 | 所属表 | 索引列与排序 | 服务的高频查询 / 场景 |
|---|---|---|---|
| `operation_events_operation_sequence` | `operation_events` | `(operation_id, sequence)` | 按单次 Operation 顺序回放备份、写入、校验与回滚事件链 |
| `operations_started_at` | `operations` | `(started_at DESC, id DESC)` | 统一日志页按时间倒序分页拉取 Skill/Plugin/Rollback 操作历史 |
| `tool_operations_started` | `tool_operations` | `(started_at DESC, id DESC)` | 统一日志页与重启中断恢复（`InterruptActive`）按倒序扫描工具操作 |

### 4.3 JSON Manifest 与关键文件 Schema（`<SK_DATA>/`）

| 文件路径 | 持久化格式与核心字段 | 原子写与校验策略 |
|---|---|---|
| `manifests/assets.json` | `{ schemaVersion: 1, skills: ManagedSkill[], bindings: ManagedBinding[], pendingMarketplaceSkills?: [] }` | `LoadAssetManifestWithPolicy` 校验绝对路径、禁止重复 ID/canonicalPath、强制 canonicalPath 位于 `shared/skills/` 内且绑定路径位于白名单根目录内；`AtomicWriteFile` 原子落盘 |
| `manifests/plans/<planId>.json` | `domain.Plan`（含 `planHash`, `expectedContentHash`, `resultContentHash`, `rollbackOperationId`, `actions[]`, `conflicts[]`, `expiresAt`） | `O_CREATE|O_EXCL` 创建防覆盖；状态流转采用 `planUpdateMu` + `expectedStatus` CAS 原子更新 |
| `backups/<opId>/metadata.json` | `{ version: 1, operationId, entries: [{ targetPath, snapshotPath, existed, beforeState, postState }] }` | 权限 `0o700`/`0o600`；`BackupStore` 校验目标路径在白名单根目录内且不在备份目录自身；Apply 完成后写入 `postState` 供手动回滚漂移比对 |
| `settings.json` | `{ schemaVersion: 1, general, harnesses[], backup, updatedAt }` | 权限 `0o600` 原子写；强校验 `autoBackup=true`、`confirmBeforeApply=true`、`retentionDays∈[1,365]`、`maxBackups∈[1,500]` |
| `runtime/runtime.json` & `runtime/apply.lock` | `runtime.json` 存 `{pid, host, port, baseUrl, version, startedAt}`；`apply.lock` 存 `{operationId, pid, time, token(32B)}` | `apply.lock` 使用 `O_CREATE|O_EXCL` 抢占，释放时校验 `os.SameFile` 与随机 32B `token` 防误删他人锁 |

### 4.4 时间精度与 Schema 迁移策略

- **时间精度**：所有 SQLite 与 JSON 时间戳统一采用 UTC `RFC3339Nano` 字符串，避免本地时区漂移。
- **SQLite 迁移策略**：`AuditStore.initialize` 在单事务内通过 `CREATE TABLE IF NOT EXISTS` 与列存在性检查（`pragma_table_info('operations')` → `ensurePluginOperationColumn` 增量 `ALTER TABLE operations ADD COLUMN plugin_id TEXT NOT NULL DEFAULT ''`）实现幂等向前兼容迁移；后续破坏性表变更必须在迁移前自动拷贝 `skill-king.db` 为 `skill-king.db.bak.<ts>`。
- **JSON Schema 版本**：`assets.json`、`settings.json`、`backup/metadata.json` 均内置 `schemaVersion`/`version` 字段（当前为 `1`），不识别高版本时快速报错拒绝写入以防静默降级损坏。

---

## 5. 接口与服务契约

HTTP 接口以 `api/openapi.yaml` 为唯一契约源（基础路径 `/api`），错误响应统一使用 `ErrorResponse`（`{ "error": { "code", "message", "detail?" } }`），Apply 失败使用 `SkillPlanApplyErrorResponse`（附加 `operationId`）。

| 模块 | 代表端点（Method + Path） | 核心入参 / 出参要点 | 典型错误码 | 关联 REQ | 契约现状 |
|---|---|---|---|---|---|
| 健康与总览 | `GET /api/health`, `GET /api/overview` | 无入参；返回版本/`apiRevision: 3` 或全资产去重汇总 + 7 类待处理队列 + `degradedModules` | `401`（Sidecar 鉴权失败） | REQ-001, REQ-002, REQ-004 | 已纳入 OpenAPI |
| 诊断与设置 | `GET /api/doctor`, `POST /api/doctor/run`, `GET/PUT /api/settings` | `PUT /api/settings` 传 `general`/`harnesses`/`backup`/`tools` 补丁；返回完整快照或脱敏诊断报告 | `400 invalid_settings`（如尝试关闭自动备份） | REQ-003, REQ-017 | 已纳入 OpenAPI |
| Skills 扫描与管理 | `GET /api/skills`, `POST /api/skills/scan`, `GET /api/skills/{id}`, `GET /api/skills/{id}/files`, `PATCH /api/skills/{id}/source` | 查询参数 `view=managed\|review`、`repoRoot`/`cwd`；返回来源分组快照、文档文件树或更新后的来源归属 | `400`, `404`, `409`（Plugin/未纳管禁改） | REQ-005, REQ-006, REQ-007, REQ-008 | 已纳入 OpenAPI |
| Plan / Apply / 回滚 | `POST /api/skills/{id}/plans/{adopt\|bind\|unbind\|edit\|update\|delete}`, `POST /api/operations/{id}/plans/rollback`, `GET /api/plans/{id}`, `POST /api/plans/{id}/apply` | 创建返回 `201 SkillPlan`（含 `canApply`/`conflicts`/`actions`）；Apply 返回 `Operation` + 复扫快照 | `404`, `409`（冲突/过期/已回滚）, `422`, `423`（并发锁）, `500` | REQ-007~REQ-010, REQ-016 | 已纳入 OpenAPI |
| Marketplace | `GET /api/marketplace/skills`, `GET /api/marketplace/skills/{id}`, `POST /api/marketplace/skills/{id}/install-plan`, `POST /api/marketplace/skills/{id}/plans/install` | 支持 `q`、`page`/`limit`；解析锁定不可变 GitHub `revision` + `contentHash` 与短期 `InstallIntent` | `400`, `404`, `409`, `422`（安全准入拒绝）, `502` | REQ-013, REQ-014 | 已纳入 OpenAPI |
| AI Tools & Clients | `GET /api/tools`, `POST /api/tools/scan`, `POST /api/tools/{id}/{install\|update\|repair\|uninstall}`, `GET/PUT /api/tools/settings`, `GET /api/clients`, `POST /api/clients/scan` | 支持 `Idempotency-Key` 幂等头；工具操作支持 SSE 实时流 `GET /api/tool-operations/{id}/stream` | `400`, `404`, `409`（桌面端只读/运行中冲突） | REQ-018, REQ-019, REQ-020 | 已纳入 OpenAPI |
| Plugins | `GET /api/plugins`, `POST /api/plugins/scan`, `GET /api/plugins/{id}`, `POST /api/plugins/{id}/plans/{enable\|disable\|update\|uninstall}` | 返回来源分组 Codex Plugin 清单及组件列表；生命周期操作全部返回 `SkillPlan` | `400`, `404`, `409` | REQ-021, REQ-022 | 已纳入 OpenAPI |
| 日志与审计 | `GET /api/logs/application`, `GET /api/logs/application/stream`, `GET /api/operations`, `GET /api/operations/{id}`, `GET /api/tool-operations` | 支持 SSE 实时追加应用日志与查询历史操作详情（含 `canRollback`/`backupPath`） | `404` | REQ-015, REQ-016 | 已纳入 OpenAPI |
| Rules 治理 | `GET/POST /api/rules`, `DELETE /api/rules/{id}`, `POST /api/rules/reorder`, `POST /api/rules/targets/{targetId}/{order\|adopt}`, `GET /api/rules/targets/{targetId}/diff`, `POST /api/rules/sync` | 返回 `RulesSnapshot`、`TargetDiffPreview`、`RuleSyncResult` | `400 invalid_json`, `500`, `503` | REQ-023, REQ-024 | 已纳入 OpenAPI（CR-001） |
| Hooks 治理 | `GET /api/hooks`, `POST /api/hooks/clean` | 返回 5 类 Hook 源清单与健康统计；`clean` 接收 `ids[]` 与 `backup` 开关 | `400 invalid_json`, `500`, `503` | REQ-025 | 已纳入 OpenAPI（CR-001） |
| MCP 治理 | `GET/POST /api/mcp/servers`, `POST /api/mcp/servers/{id}/fix`, `DELETE /api/mcp/servers/{id}` | 返回脱敏 `maskedEnv` 与 `broken_path` 建议修复命令；`DELETE` 支持 `?backup=false`（默认备份） | `400 invalid_json / mcp_*_failed`, `500`, `503` | REQ-012 | 已纳入 OpenAPI（CR-001） |
| Commands 治理 | `GET/POST /api/commands`, `DELETE /api/commands/{name}` | 返回五端 `.md` 命令清单与 `inSync` 状态；校验合法命令名防路径穿越 | `400 invalid_json / command_*_failed`, `500`, `503` | REQ-011 | 已纳入 OpenAPI（CR-001） |

---

## 6. 安全与权限设计（4 大领域安全不变量）

- **身份认证与网络隔离**：
  - 默认监听 `127.0.0.1`（拒绝暴露局域网/公网）。
  - Sidecar 模式经 stdin 接收 32 字节临时 Token，由 `requireBearerToken`（`internal/httpserver/server.go`）使用 `subtle.ConstantTimeCompare` 校验 `/api/*` 请求；父进程关闭 stdin 时通过后台 goroutine 立即触发 `cancel()` 优雅退出。
- **文件安全写入不变量**：
  - 全部核心配置与状态文件采用 `store.AtomicWriteFile`（同目录临时文件 + `Sync` + `Rename`）。
  - `BackupStore.validateTargetPath` 与 `validateAssetManifestPolicy` 通过 `filepath.EvalSymlinks` 递归解析祖先目录，拒绝文件系统根目录、备份目录自身、白名单之外的路径及 `..`/NUL 路径逃逸。
  - `ApplyLock` 通过 `O_CREATE|O_EXCL` + 32B 随机 Token 保障单机跨进程互斥（冲突返 `423`）。
- **宿主配置非破坏边界**：
  - 严禁整文件软链宿主主配置文件（`config.toml`、`mcp.json`、`.claude.json`、`openclaw.json`）。
  - Rules 同步仅替换 `SKILL_KING_MANAGED_START/END` 区块；Plugin Component 携带 `origin_plugin_id` 永不与同名独立 Skill 合并；Antigravity 插件 Hook 标为 `removable=false` 拒绝删除。
- **敏感信息脱敏与零遥测**：
  - `internal/runtime/redact.go` 与 MCP `maskedEnv` 拦截所有敏感环境变量明文；Doctor `sanitizedReport` 自动将真实 `$HOME` 替换为 `~`。
  - 所有 SQLite 查询均使用参数化 `?` 占位符，禁止字符串拼接。

---

## 7. 性能与容量评估

| 评估维度 | 估算公式与基线 | 5 年 / 峰值预估 | 对应优化手段 |
|---|---|---|---|
| SQLite 存储容量 | 日均 10 次操作 × 5 事件/次 × 365 天 × 5 年 ≈ 18,250 条 Operation + 91,250 条 Event；单条约 400B | 5 年约 **44 MB**（含索引 < 60 MB） | `operations_started_at` 与 `operation_events_operation_sequence` 复合索引；单连接 WAL/busy_timeout 控制 |
| 备份目录容量 | 单次备份平均 50 KB–2 MB（受管 Skill 或配置文件）；按设置默认上限 `maxBackups = 50` / `retentionDays = 30` | 稳态占用 **≤ 100 MB** | 强制受控保留策略（范围 `1–365` 天、`1–500` 份）与单文件去重聚合备份 |
| 读操作延迟（Overview / Scan） | 6 个 Harness × 200 个 Skill（单 Skill 平均 5 个文件，SHA-256 约 0.5ms） | 全量扫描 **≤ 600ms**；Overview 聚合 **≤ 300ms**（远低于 PRD 1.0s 上限） | 单模块错误隔离降级、文件哈希按目录树顺序流式计算、内存缓存最新扫描快照 |
| 写操作延迟（Plan / Apply） | 备份拷贝 + 原子写 + 复扫验证 + SQLite 事务提交 | Plan **≤ 150ms**；Apply **≤ 800ms**（低于 PRD 1.5s 上限） | 同文件系统原子 Rename 替代跨盘复制；`apply.lock` 避免并发重试抖动 |

---

## 8. 可观测性（本地日志、审计与诊断）

- **应用日志规范**：`internal/applog/store.go` 写入 `<SK_DATA>/runtime/server.log`，格式含时间、级别（`info`/`warn`/`error`）、模块标签（`startup`/`http`/`skills` 等），同时提供 `/api/logs/application/stream` SSE 实时订阅；严禁记录 Bearer Token 或 MCP 明文环境变量。
- **结构化操作审计**：所有 Skill / Plugin / Rollback 写操作写入 SQLite `operations` 与 `operation_events`；所有 AI Tool 操作写入 `tool_operations`；CLI 单次写操作实时 stdout/stderr 仅经内存流推送，窗口关闭即销毁。
- **本地指标契约（零遥测，支撑 `08-retro` 核算）**：

| 本地指标 / 审计表 | 触发时机 | 关键字段 | 对应成功指标（`00-discovery §5`） |
|---|---|---|---|
| `operations`（`status`, `rolled_back`, `failure_code`） | 每次 Plan Apply 开始/完成/失败 | `id`, `kind`, `status`, `rolled_back`, `started_at`, `completed_at` | 宿主配置零损坏率、跨端同步耗时、手动回滚成功率 |
| `operation_events`（`kind = rollback_*`） | Apply 中途失败自动回滚或手动回滚 | `operation_id`, `kind`, `succeeded`, `path`, `occurred_at` | 自动/手动回滚恢复可靠性 |
| `scripts/smoke-test.sh` 报告 | 每次提交前 / 迭代收口 | 沙盒启动耗时、HTTP 鉴权与 CRUD 断言结果 | 冷启动 ≤ 2s、沙盒通过率 100%、零僵尸进程 |
| `skill-king doctor` 脱敏报告 | 首次启动或环境故障排查 | `overallStatus`, `harnesses[]`, `storage[]`, `sanitizedReport` | 权限/路径故障快速自助定位 |

---

## 9. 风险与回滚方案

| 风险场景 | 触发条件 | 影响范围 | 具体回滚 / 降级步骤（可执行） | 回滚验证方法 |
|---|---|---|---|---|
| Apply 中途写入失败（权限/磁盘满/中断） | 文件替换或后置校验返回错误 | 单次操作涉及的 Skill/Plugin 路径 | 1. 引擎自动调用 `BackupStore.Restore(operationID)` 逆序恢复所有条目；2. 写入 `rollback_succeeded` 事件并标记 Operation `rolled_back=1`；3. 释放 `runtime/apply.lock` | 复核目标路径内容哈希与 `backups/<opId>/metadata.json` 中 `beforeState` 一致 |
| 历史操作误改需人工回退 | 用户发现某次成功操作不符合预期 | 已完成的 Skill/Plugin Operation | 1. Web/macOS 日志页点击对应记录“回滚”（或调用 `POST /api/operations/{id}/plans/rollback`）；2. 审阅 Rollback Plan 确认无 `external_modification` 冲突；3. 调用 `POST /api/plans/{planId}/apply` 执行恢复 | 新生成 `kind=rollback` Operation 状态为 `succeeded`，原操作 `rolledBack=true`，目录哈希还原为 `resultContentHash` |
| Rules/Commands/MCP/Hooks 治理写入异常 | 目标配置格式异常或不符合预期 | 单个宿主配置文件（如 `AGENTS.md`、`mcp.json`） | 1. 定位 `<SK_DATA>/backups/` 下对应时间戳目录（`commands-*` / `mcp-*` / `rules-*` / `hooks-*`）；2. 执行 `cp "<SK_DATA>/backups/<dir>/<file>" "<target_path>"` 原子覆盖恢复 | 重新执行 `GET /api/rules` / `GET /api/mcp/servers` / `GET /api/hooks` 校验解析无报错且内容恢复 |
| `apply.lock` 因进程强杀残留 | `kill -9` 导致锁文件未释放，后续 Apply 报 `423` | 阻塞后续 Skill/Plugin Apply | 1. `cat "<SK_DATA>/runtime/apply.lock"` 检查 `pid`；2. `ps -p <pid>` 确认进程已退出；3. 执行 `rm "<SK_DATA>/runtime/apply.lock"` | 重新触发一次只读扫描与 Apply，确认不再返回 `423` |
| SQLite Schema 异常或损坏 | 磁盘异常断电或异常升级 | 操作日志与工具设置查询 | 1. 执行 `skill-king stop` 停服；2. 备份当前库 `cp skill-king.db skill-king.db.corrupt`；3. 若存在升级备份 `skill-king.db.bak.*` 则覆盖还原，否则移走损坏库重启自动重建空表（`shared/skills` 与 `assets.json` 不受影响） | 执行 `skill-king doctor` 确认 `SQLite Database` 状态为 `healthy` |

- **第 3 阶段出口门禁**：
  - [x] 架构图、真实多端模块边界、可执行 SQLite DDL（含索引与迁移）与 JSON Schema 齐全
  - [x] 核心 HTTP 接口契约覆盖全部模块并明确标注 `CR-001` 补齐项
  - [x] 7 项重大架构选型均落盘独立 `docs/decisions/ADR-001~007.md`
  - [x] 4 大安全不变量、容量评估公式、本地可观测性与可执行回滚命令齐全
  - [x] 待随基线评审写入 `docs/reviews.md` 供小李总签核
