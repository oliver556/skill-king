# Skill King · MCP 统一管理架构设计规范（一期 + 二期）

> 版本：v1.1 ｜ 状态：已批准（Stage 1 实施中） ｜ 关联需求：`REQ-012`（原 `F-08`）、`REQ-010`、`REQ-016` ｜ 关联变更单：[CR-002](../../changes/CR-002.md) ｜ 日期：2026-12-19

## 目录

1. [目标与核心拍板选型](#1-目标与核心拍板选型)
2. [现状诊断与真实代码边界](#2-现状诊断与真实代码边界)
3. [领域模型、Canonical Store 与状态机](#3-领域模型canonical-store-与状态机)
4. [宿主分级与防误同步保护（External Readonly Guard）](#4-宿主分级与防误同步保护external-readonly-guard)
5. [6 端分端配置编译器（Per-Harness Projector）](#5-6-端分端配置编译器per-harness-projector)
6. [全链路脱敏（一期）与 `0600` Secret 保险库（二期）](#6-全链路脱敏一期与-0600-secret-保险库二期)
7. [Plan → Diff → Backup → Apply → Verify → Audit → F-11 手动回滚](#7-plan--diff--backup--apply--verify--audit--f-11-手动回滚)
8. [二期 MCP 协议级真探测（`POST /api/mcp/servers/{id}/probe`）](#8-二期-mcp-协议级真探测post-apimcpserversidprobe)
9. [完整 OpenAPI 契约增量](#9-完整-openapi-契约增量)
10. [Web + macOS 双端交互设计](#10-web--macos-双端交互设计)
11. [安全红线与沙盒测试隔离设计](#11-安全红线与沙盒测试隔离设计)

---

## 1. 目标与核心拍板选型

本设计将 Skill King 的 MCP 管理从「5 端只读聚合 + 裸写 JSON 补丁」升级为与 Skill / Plugin 同等安全等级的 **跨 6 端统一控制面**，分两期演进：

- **一期（统一纳管、6 端投影、全链路脱敏、Plan/Apply 与 F-11 回滚）**：建立 Canonical 主库存、支持采纳与冲突显式解决、将 Web/macOS 客户端胶囊升级为可点击启停开关、补齐 Args/URL/Header 全链路脱敏、锁定动态外部宿主注入服务防止误同步、全部写入接入 `Plan → BackupStore → ApplyLock → Audit → F-11 Rollback`。
- **二期（深度治理：协议级真探测 + `0600` Secret 保险库）**：新增基于真实 JSON-RPC `initialize` + `tools/list` 的 `stdio`/`http` 连通性与工具清单探测（独立进程组超时强回收）；新增本机 `0600` 权限独立 Secret 保险库及 `${secret:KEY_NAME}` 占位注入体系。

### 已拍板核心选型（强制约束）

| 选型维度 | 拍板结论 | 核心理由 |
| --- | --- | --- |
| 分端投影覆盖范围 | **6 端**：Codex CLI、Antigravity、Claude Code、Cursor、OpenCode + 新增 **Gemini CLI**（`~/.gemini/settings.json`） | 覆盖当前全部主流本地 AI 编程工具，消除 Gemini CLI 配置孤岛 |
| 二期 Secret 本机保管 | **`0600` 权限本地独立保险库文件**（`<SK_DATA>/secrets/mcp_secrets.json`） | 跨 macOS / Linux 行为 100% 一致，自动化与沙盒测试零钥匙串弹窗阻塞，避免明文散落于多个宿主配置 |
| 写入安全模型 | 复用现有 `Plan` / `ApplyLock` / `BackupStore` / `AuditStore` / F-11 手动回滚体系，**强制备份不可关闭** | 与 `AGENTS.md §3`、`ADR-005` 及 `REQ-010`/`REQ-016` 100% 对齐，杜绝裸写与不可回滚变更 |
| 一核双壳边界 | 所有扫描、投影、脱敏、探测、保险库与回滚全部在 Go Core 完成；Web 与 macOS 仅作为薄壳消费 OpenAPI 契约 | 严格遵守 `AGENTS.md §2`，零业务逻辑下沉 |

---

## 2. 现状诊断与真实代码边界

通过对仓库当前实现逐文件审计（`internal/app/mcp/service.go`、`internal/httpserver/mcp.go`、`frontend/src/features/mcp/components/McpWorkspace.vue`、`macos/Sources/Features/MCP/MCPViews.swift`、`internal/domain/plan.go`、`internal/app/skills/rollback.go`），梳理出 **6 项结构性缺陷**：

| # | 现状问题 | 代码真实位置 | 实机痛点与风险 |
| --- | --- | --- | --- |
| 1 | **无 Canonical 主库存与漂移识别** | `internal/app/mcp/service.go:108-148` | `List()` 仅实时拼凑 5 端扫描结果，同名服务按扫描顺序静默取首个（`if !ok`），后续端的 `command`/`args`/`url` 差异完全被吞掉；`health="drift"` 虽在枚举中但从未产生。 |
| 2 | **无法点胶囊跨端投影；缺 Codex 写入与 Gemini CLI** | `service.go:284-328, 420-433`；`McpWorkspace.vue:232-241`；`MCPViews.swift:161-172` | 客户端胶囊仅是不可点击的静态标签（如独立工具 `rea` 在单端存在时，无法点胶囊一键同步到其余客户端）；`UpsertServer`/`FixIssue` 直接跳过 Codex TOML，OpenCode 写入字段（`command: string` + `env`）与官方 `mcp.<name>` Schema（`type` + `command: string[]` + `environment`）不兼容，且完全未覆盖 Gemini CLI。 |
| 3 | **`Args` / `URL` / `Headers` 明文泄露** | `service.go:141-143, 507-531`；`McpWorkspace.vue:228-230, 271-276`；`MCPViews.swift:150, 322-338` | 当前仅对 `env` keys 生成 `MaskedEnv`，**`args` 与 `url` 完全未脱敏**。实机截图已暴露 `Dimo-superagent-mcp` 的 `--server-token <明文Token>` 在列表命令预览与详情弹窗中原样明文回显。 |
| 4 | **无动态外部宿主只读保护** | `service.go:176-229, 330-388` | `inferMCPSource` 虽识别了 `external_app`（如 `Dimo.app`）和 `builtin`（如 ChatGPT/Codex `node_repl`），但未施加任何写入锁；用户仍可误点删除或未来误跨端同步带 `--parent-pid` 与一次性 Token 的进程绑定型 MCP。 |
| 5 | **绕开 Plan/Apply/BackupStore/Audit/F-11 回滚闭环** | `service.go:259-277, 298-325, 357-381`；`internal/httpserver/mcp.go:85`；`internal/app/skills/rollback.go:256-290` | MCP 写入直接 `os.WriteFile` 裸写，无跨进程 `apply.lock`、无 `AtomicWriteFile`、无并发修改哈希检查、未写入 SQLite `operations`、备份目录采用 `mcp-YYYYMMDD-HHMMSS` 而非 `BackupStore`（无 `metadata.json`/`postState`），因此 F-11 操作日志不可见且无法回滚；`DELETE` 甚至提供 `?backup=false`/`skipBackup=true` 绕过强制备份红线。 |
| 6 | **Codex TOML 解析不完整且缺协议真探测与 Secret 托管** | `service.go:544-593, 447-477` | `scanCodexTOMLServers` 仅靠 3 条正则提取 `command`/`url`，丢失 `args`、`env`、`http_headers`；健康检查仅做 `os.Stat`/`LookPath`，无法验证服务可实际启动并响应 `initialize`/`tools/list`；跨端共享密钥需手动在多份宿主配置重复维护明文。 |

---

## 3. 领域模型、Canonical Store 与状态机

### 3.1 Canonical Store 目录与数据结构

延续 `docs/reference/harness-official-configuration-paths.md` 与 `ADR-004` 的分层存储约定，在 `<SK_DATA>/shared/mcp/` 建立唯一主库存：

```text
<SK_DATA>/
├── shared/
│   └── mcp/
│       └── mcp_registry.json          # Canonical 主库存（Schema v1，0600 原子写）
├── secrets/
│   └── mcp_secrets.json               # 二期独立 Secret 保险库（0700 目录 / 0600 文件）
├── manifests/
│   └── plans/<planId>.json            # 复用统一 PlanStore（新增 mcp_* PlanKind）
├── backups/
│   └── <operationId>/metadata.json    # 复用统一 BackupStore（支持 F-11 手动回滚）
└── skill-king.db                      # 复用统一 AuditStore（operations 新增 mcp_server_id）
```

> 说明：选择单文件 `mcp_registry.json`（而非分散的多文件 `<name>.json`）可在一个 `AtomicWriteFile` 操作内原子更新整份注册表及其元信息，且与 `manifests/assets.json`、`settings.json` 保持完全一致的单文件 Manifest 范式，降低跨文件部分写风险与备份条目膨胀。

#### `mcp_registry.json` Schema（`schemaVersion: 1`）

```json
{
  "schemaVersion": 1,
  "updatedAt": "2026-12-19T08:00:00Z",
  "servers": [
    {
      "id": "rea",
      "name": "rea",
      "transport": "stdio",
      "command": "npx",
      "args": ["-y", "reverse-engineer-anything-mcp"],
      "url": "",
      "headers": {},
      "env": {
        "OPENAI_API_KEY": "${secret:OPENAI_API_KEY}"
      },
      "cwd": "",
      "timeoutMs": 30000,
      "originHarness": "antigravity",
      "bindings": {
        "codex": true,
        "antigravity": true,
        "claude": true,
        "cursor": false,
        "opencode": false,
        "gemini": true
      },
      "targetOverrides": {
        "codex": {
          "startupTimeoutSec": 30
        }
      },
      "contentHash": "sha256:...",
      "createdAt": "2026-12-19T08:00:00Z",
      "updatedAt": "2026-12-19T08:00:00Z"
    }
  ]
}
```

关键约束：
1. **ID 校验**：`id`（即 MCP Server 逻辑名）匹配 `^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`，拒绝空值、`.`/`..`、路径分隔符、控制字符及 NUL。
2. **规范指纹（`canonicalFingerprint`）**：对规范化后的 `{transport, command, args, url, sorted(headers), sorted(env)}` 计算 SHA-256，作为跨端一致性与漂移判定基准。
3. **非识别高版本拒绝**：若 `schemaVersion > 1`，快速报错拒绝写入以防静默降级损坏（符合 `03-tech-design §4.4`）。
4. **敏感值占位**：二期启用保险库后，`mcp_registry.json` 仅存 `${secret:KEY_NAME}` 占位符；一期若采纳现有含明文 Env/Args 的独立服务，主库存文件权限一律强制 `0600`（同 `settings.json`），且所有对外 API / Diff / 日志严格脱敏。

### 3.2 正交状态机设计

严格遵循正交建模原则，将**治理生命周期状态**、**健康状态**与**分端绑定状态**拆分为独立字段，避免单字段混用语义：

```mermaid
stateDiagram-v2
    [*] --> external_readonly : 命中外部动态宿主/内置运行时/插件所有权规则
    [*] --> observed : 仅在 1~N 个宿主配置中扫描发现
    [*] --> managed : 通过「新增 MCP」直接入库并绑定 >=1 端
    [*] --> disabled : 通过「新增 MCP」仅入库不绑定任何端

    observed --> managed : Adopt Plan Apply（采纳入主库存，绑定 >=1 端）
    managed --> drifted : 至少 1 个已绑定宿主配置被外部修改，指纹偏离 Canonical
    drifted --> managed : Sync Plan Apply（Push Canonical 覆盖宿主 或 Pull 宿主更新主库存）
    managed --> disabled : Unbind Plan Apply（全部宿主均解除绑定，保留主库存）
    disabled --> managed : Bind Plan Apply（重新绑定 >=1 端）
    managed --> [*] : Delete Plan Apply（scope=all 移除主库存与全部绑定）
    disabled --> [*] : Delete Plan Apply（移除主库存）
    observed --> [*] : Delete Plan Apply（从宿主配置移除未纳管项）
```

| 维度 | 字段名 | 枚举值与语义 |
| --- | --- | --- |
| 治理状态 | `managementState` | `observed`（宿主观察态、待采纳）、`managed`（已纳管且与绑定端一致）、`drifted`（已纳管存在跨端漂移，或 `observed` 多端定义不一致）、`disabled`（已纳管但 0 端启用）、`external_readonly`（外部动态/内置/插件只读锁） |
| 健康状态 | `health` | `healthy`（路径有效且无漂移）、`broken_path`（可执行文件缺失或未在 PATH 找到）、`drift`（存在跨端定义不一致）、`probe_failed`（二期最近一次协议探测失败，不覆盖 `broken_path`） |
| 单端绑定态 | `harnessStates[h]` | `synced`（已启用且与主库存一致）、`drifted`（已启用但定义偏离主库存）、`unmanaged`（未纳管服务在该端存在）、`disabled`（未在该端配置或显式 `enabled=false`/`disabled=true`）、`broken_path`（该端可执行路径失效）、`readonly_external`（外部只读锁托管项） |

### 3.3 采纳（Adopt）与多端漂移冲突解决策略

1. **单端 `observed` 采纳**：
   - 无多端差异，直接以该端配置作为 Canonical 主源生成 `mcp_adopt` Plan；
   - 支持快捷合并动作（点未启用胶囊触发）：`POST /api/mcp/servers/{id}/plans/adopt` 允许附加 `bindTargets: ["codex"]`，一次 Plan/Apply 完成「采纳入库 + 投影到目标端」，解决如 `rea` 仅在单端存在时用户想直接点胶囊同步到其他端的体验断点。
2. **多端 `observed` 且配置完全一致**：
   - 各端 `canonicalFingerprint` 相同，直接采纳入库并将已存在各端标记为 `synced`，零冲突。
3. **多端 `observed` 且存在定义差异（漂移冲突）**：
   - **严禁静默选择或覆盖**！`GET /api/mcp/servers` 与 `GET /api/mcp/servers/{id}` 暴露 `variants: Record<Harness, MCPVariantSnapshot>`（全量脱敏，含 `fingerprint`、`command`、`args`、`url`、`maskedEnv`、`maskedHeaders`、`configPath`、`diffSummary`）。
   - 调用 `plans/adopt` 时若未提供 `sourceHarness`，返回 `409 Conflict`（错误码 `mcp_adopt_conflict`）并列出冲突端；
   - 用户显式选定 `sourceHarness` 后，可选 `alignOtherHarnesses`（默认 `false`）：
     - `false`：仅将 `sourceHarness` 采纳入库，其余差异端在入库后标记为 `drifted`，不改写其宿主文件；
     - `true`：在同一个 `mcp_adopt` Plan 中同时生成其余差异端的配置对齐 Diff，经用户审阅确认后一并备份写入。
4. **已纳管 `drifted` 漂移解决（`POST /api/mcp/servers/{id}/plans/sync`）**：
   - `direction: "push_canonical"`（以主库存覆盖指定漂移端 `harnesses[]`）；
   - `direction: "pull_harness"`（以指定 `sourceHarness` 的当前宿主定义反向更新 `mcp_registry.json`，可选是否同步其余已绑定端）；
   - 两种方向均生成带脱敏统一 Diff 的 Plan，不静默覆盖任何外部编辑。

---

## 4. 宿主分级与防误同步保护（External Readonly Guard）

### 4.1 MCP 资产 4 级分类

| 级别 | 标识 (`ownershipClass`) | 典型实例 | 允许操作 | 禁止操作 |
| --- | --- | --- | --- | --- |
| L1 独立可跨端资产 | `portable` | `rea`、`codegraph`、`context7`、`github`、`filesystem`、`agy-fast` | 查看、采纳、编辑、6 端自由启停投影、漂移同步、断链修复、删除、协议探测 | 无 |
| L2 插件附带 MCP | `plugin_component` | Codex/Antigravity 插件包 `.mcp.json` 注册项（携带 `originPluginId`） | 查看脱敏详情、跳转所属插件 | 独立采纳、跨端绑定、修改、删除（由插件生命周期控制，对齐 `AGENTS.md §3`） |
| L3 客户端内置运行时 | `builtin_runtime` | `/Applications/ChatGPT.app/...` 或 `Codex.app` 内置 `node_repl`、内置 Claude/Cursor/Antigravity 组件 | 查看脱敏详情 | 采纳、跨端同步、修改、删除 |
| L4 外部动态宿主注入 | `external_ephemeral` | `Dimo.app` 注入的 `Dimo-superagent-mcp`（含 `--parent-pid`、本地动态端口与 `--server-token`） | 查看脱敏详情 | 采纳、跨端同步、修改、删除 |

### 4.2 确定性识别规则引擎（`internal/app/mcp/readonly_guard.go`）

命中以下任一规则即自动判定 `managementState = "external_readonly"`，并产出人类可读的 `readonlyReason` 与 `readonlyRuleId`：

| 规则 ID | 命中条件（精确可单测） | 归属级别 | 示例 `readonlyReason` |
| --- | --- | --- | --- |
| `plugin_owned` | 服务已关联 `originPluginId`（来自 Plugin 所有权扫描） | `plugin_component` | 由插件 `xxx` 托管，请在插件页面管理启停或卸载 |
| `ephemeral_process_flag` | `args` 中存在进程/会话动态绑定参数：`--parent-pid`、`--ppid`、`--pid`、`--session-id`、`--ipc-socket`、`--window-id`（支持 `--flag val` 与 `--flag=val`） | `external_ephemeral` | 包含动态父进程/会话参数（`--parent-pid`），生命周期由外部宿主进程接管，禁止跨端同步 |
| `app_bundle_ephemeral_token` | `command` 或任一 `arg` 路径命中 `/Applications/<App>.app/Contents/` 且同时存在临时认证/本地端口参数（`--server-token`、`--auth-token`、`--port` + `127.0.0.1`） | `external_ephemeral` | 由外部桌面应用 `<App>.app` 动态注入临时凭据，禁止跨端同步或修改 |
| `builtin_app_runtime` | `command` 或任一 `arg` 命中 `/Applications/(ChatGPT\|Codex\|Claude\|Cursor\|Antigravity\|OpenCode).app/Contents/`，或名称为 `node_repl` 且二进制位于 `.app/Contents/` | `builtin_runtime` | 属于客户端内置运行时组件，由宿主应用自行维护，仅支持只读查看 |

### 4.3 强制拦截策略

- **后端强硬拦截（不信任前端禁用态）**：对 `external_readonly` 项发起 `adopt` / `upsert` / `bind` / `unbind` / `sync` / `fix` / `delete` 任意写操作或 Plan 创建，一律返回 HTTP `409 Conflict`（`error.code = "mcp_external_readonly"`），并附 `readonlyReason`；
- **二期探测提示**：对 `external_ephemeral` 项默认禁用自动批量探测，手动单点探测返回提示或跳过（因为其 `--parent-pid` 绑定原宿主进程，独立拉起无意义且可能误触发宿主状态）。

---

## 5. 6 端分端配置编译器（Per-Harness Projector）

### 5.1 6 端官方路径与 Schema 双向映射总表

所有 6 端均严格遵守「**禁止整文件软链宿主主配置文件，仅做结构化局部投影，100% 保留同文件内其他无关配置**」安全红线。

| Harness ID | 显示名 | 配置文件路径（USER 作用域） | 格式 | 根节点路径 | `stdio` 投影 Schema | `http` 投影 Schema | 禁用语义 / 特殊注意事项 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `codex` | Codex CLI | `$HOME/.codex/config.toml` | TOML | `[mcp_servers.<name>]` | `command = "..."`, `args = [...]`, `[mcp_servers.<name>.env]` | `url = "..."`, `[mcp_servers.<name>.http_headers]`（可选 `bearer_token_env_var`） | 支持 `enabled = false` 识别；**段级无损补丁写**，保留其他配置与注释；若 `<CODEX_HOME>/ipc/ipc.sock` 活跃则向 Plan `risks` 追加重启生效/并发覆盖提示 |
| `antigravity` | Antigravity | `$HOME/.gemini/config/mcp_config.json` | JSON | `mcpServers.<name>` | `command`, `args`, `env` | `serverUrl`（读取同时兼容 `url`）, `headers` | 读取识别 `disabled: true` 为停用态；解绑时从 `mcpServers` 移除该 key |
| `claude` | Claude Code | `$HOME/.claude.json` | JSON | 顶层 `mcpServers.<name>` | `type: "stdio"`, `command`, `args`, `env` | `type: "http"`（读取兼容 `"sse"`）, `url`, `headers` | 仅操作顶层 `mcpServers`，严禁触碰 `projects`、`oauthAccount` 等同文件全局/项目级状态 |
| `cursor` | Cursor | `$HOME/.cursor/mcp.json` | JSON | `mcpServers.<name>` | `command`, `args`, `env` | `url`, `headers` | 仅操作 `mcpServers.<name>`，保留其他未知顶层字段 |
| `opencode` | OpenCode | `$HOME/.config/opencode/opencode.json`（只读兼容 `.jsonc`） | JSON / JSONC | `mcp.<name>` | `type: "local"`, `command: [cmd, ...args]`, `environment: {...}`, `enabled: true` | `type: "remote"`, `url: "..."`, `headers: {...}`, `enabled: true` | **关键修正**：`command` 为数组而非字符串，环境变量键名为 `environment` 而非 `env`；若仅有 `.jsonc` 则 Plan 提示并安全去注释后迁移或拒绝破坏注释（见 §5.3） |
| `gemini` | **Gemini CLI（新增）** | `$HOME/.gemini/settings.json` | JSON | `mcpServers.<name>` | `command`, `args`, `env`, 可选 `cwd`, `timeout` | `httpUrl`（Streamable HTTP；读取兼容 `url` SSE）, `headers` | 仅操作 `mcpServers.<name>`，100% 保留 `theme`、`selectedAuthType`、`hooks`、`tools` 等其他配置 |

### 5.2 Codex TOML 无损段写器（`internal/app/mcp/projector_toml.go`）

直接用 `toml.Unmarshal` → `map[string]any` → `toml.Marshal` 写回会**破坏整份 `config.toml` 的注释、节顺序与内联表排版**。因此 Codex Projector 采用「**双阶段无损段级补丁**」算法：

1. **精确解析（读）**：使用仓库已引入的 `github.com/pelletier/go-toml/v2` 反序列化 `mcp_servers` 子树，完整提取 `command`、`args`、`url`、`env`、`http_headers`、`bearer_token_env_var`、`enabled`、`startup_timeout_sec`（彻底修复现有 3 条正则丢失 `args`/`env` 的缺陷）。
2. **段边界定位（写）**：逐行扫描原 TOML 文本，识别所有标准表头 `[...]`（忽略注释行 `#` 与多行字符串内内容），定位目标服务对应的主表 `[mcp_servers.<key>]` / `[mcp_servers."<key>"]` 及其全部子表 `[mcp_servers.<key>.*]` 的精确行区间（支持不连续分布的多段）。
3. **局部替换 / 追加 / 删除**：
   - **Upsert**：若已存在主表区间，在首个主表位置原位替换新渲染的规范 TOML 片段，并移除其孤立旧子表；若不存在，在文件末尾以空行分隔追加新片段；键名含 `.` 或特殊字符时自动加引号 `[mcp_servers."my.srv"]`。
   - **Unbind / Delete**：仅删除目标主表及其子表行区间，折叠多余连续空行，文件其余所有内容（注释、模型配置、Plugin 状态、其他 MCP 段）**字节级零改动**。
4. **写前语法复核（Safety Gate）**：渲染出完整候选 TOML 后，**必须在内存中执行一次 `toml.Unmarshal(candidate, &verifyDoc)`** 并核验目标 `mcp_servers.<name>` 解析结果与预期结构体完全一致；若解析报错则中止写入，绝不落盘损坏的 TOML！

### 5.3 JSON 无损子树写器与 OpenCode JSONC 边界（`internal/app/mcp/projector_json.go`）

- **JSON 子树无损保留**：解析原 JSON 时使用 `map[string]json.RawMessage` 仅展开目标根节点（`mcpServers` 或 `mcp`）的直接子映射，文件内所有其他顶层键（例如 `~/.claude.json` 的数百行 `projects` 状态、`~/.gemini/settings.json` 的 `hooks`/`security`/`theme`）保持原样序列化，且按确定性排序输出 2 空格缩进 + 尾换行，确保生成的 Unified Diff 极度干净、只显示受影响服务的增删改行。
- **非法 JSON 保护**：若目标文件存在但 JSON 语法损坏，扫描阶段记录解析错误诊断，Plan 阶段标 `canApply=false`（错误码 `invalid_host_config`），拒绝覆盖用户损坏文件。
- **OpenCode `.jsonc` 保护策略（已拍板）**：当 `$HOME/.config/opencode/opencode.json` 不存在但存在 `opencode.jsonc` 时，扫描器通过剥离 `//` 与 `/* */` 注释及尾逗号只读解析 MCP 清单，并向该条目与健康诊断附加迁移提示（`opencode_jsonc_migration_required`）；任何针对 OpenCode 的写入 Plan（Bind/Unbind/Upsert/Sync/Fix/Delete）**严禁静默覆写或剥离 `.jsonc` 注释**，Plan 直接返回冲突 `opencode_jsonc_migration_required`（`canApply=false`），明确引导用户先将配置迁移为标准 `$HOME/.config/opencode/opencode.json` 后再执行同步。

### 5.4 冲突与外部修改检测

- 每个目标文件在 Plan 创建时计算 `expectedFileHash = sha256(fileBytes)`（不存在时记为 `"missing"`）以及 `expectedSectionHash`；
- Apply 获取 `apply.lock` 后第一时间重新计算每个目标文件的实时哈希，任一文件与 Plan 记录不符立即中止并返回 `409 Conflict`（`stale_content`），绝不静默覆盖用户在 Plan 生成后手工编辑的内容。

---

## 6. 全链路脱敏（一期）与 `0600` Secret 保险库（二期）

### 6.1 一期：全链路脱敏引擎（`internal/app/mcp/redact.go`）

脱敏是强制底层不变量，覆盖 **API 列表/详情、Plan Unified Diff、应用日志（`server.log`）、SQLite `operation_events`、Doctor 报告** 全链路：

| 敏感面 | 检测与脱敏规则 | 输入示例 | 脱敏输出示例 |
| --- | --- | --- | --- |
| `Env` | 全部环境变量值统一脱敏（若值为 `${secret:KEY}` 则保留占位符语法展示引用关系） | `{"API_TOKEN": "sk-abc123"}` | `{"API_TOKEN": "••••••••"}` |
| `Args`（双参数 Flag） | 当 `args[i]` 匹配 `(?i)^--?[a-z0-9._-]*(token\|key\|secret\|pass(word\|wd)?\|auth\|credential\|bearer\|cookie\|jwt\|pat\|private)[a-z0-9._-]*$` 时，将 `args[i+1]` 脱敏为 `••••••••` | `["--server-token", "eyJhbGci..."]` | `["--server-token", "••••••••"]` |
| `Args`（等号/冒号单参数） | 当 `args[i]` 匹配 `(?i)^(--?[a-z0-9._-]*(token\|key\|secret\|pass(word\|wd)?\|auth\|cookie)[a-z0-9._-]*[=:])(.+)$` 或 `(?i)^(bearer\s+)(.+)$`，保留前缀，值替换为 `••••••••` | `["--api-key=sk-12345", "Bearer abcdef"]` | `["--api-key=••••••••", "Bearer ••••••••"]` |
| `Args`（高熵前缀兜底） | 即使参数前无敏感 flag 名，若值匹配已知密钥前缀（`sk-`、`sk-ant-`、`ghp_`、`gho_`、`github_pat_`、`xoxb-`、`xoxp-`、`AIza`、`AKIA`、`eyJ[A-Za-z0-9_-]+\.eyJ`），自动脱敏 | `["sk-proj-xxxxxxxx"]` | `["••••••••"]` |
| `URL` | `net/url.Parse` 解析：① userinfo 密码脱敏；② query 参数名匹配敏感正则的值脱敏 | `https://u:p@mcp.dev/sse?api_key=xyz&v=1` | `https://u:••••••••@mcp.dev/sse?api_key=••••••••&v=1` |
| `Headers` | 键名匹配 `(?i)(authorization\|api[-_]?key\|token\|secret\|cookie\|auth)` 的值脱敏；若值以 `Bearer ` 开头则保留 `Bearer ••••••••` | `{"Authorization": "Bearer tok_123"}` | `{"Authorization": "Bearer ••••••••"}` |

补充约束：
- `MCPServerItem` 与 `MCPVariantSnapshot` 新增 `redactionSummary: { envCount, argCount, headerCount, urlRedacted }`，前端可明确显示 `已脱敏（参数 1 · Env 2）` 徽标；
- Unified Diff 渲染器在生成 `plan.mcp.fileDiffs[].unifiedDiff` 前，对 Diff 的 `+`/`-`/上下文行逐行应用同套 JSON/TOML 脱敏器，确保即便在 Diff 弹窗中也不会闪现明文 Token。

### 6.2 二期：`0600` 权限本地独立 Secret 保险库（`internal/app/mcp/secrets.go`）

严格落实小李总拍板：**跨 macOS / Linux 统一的 `0600` 本地独立文件，不依赖系统钥匙串弹窗**。

1. **存储路径与权限不变量**：
   - 目录：`<SK_DATA>/secrets/`，强制 `0700`；
   - 文件：`<SK_DATA>/secrets/mcp_secrets.json`，强制 `0600`；
   - 读写前强校验：`os.Lstat` 拒绝软链/FIFO/device；若文件已存在且权限 `mode.Perm() & 0o077 != 0`（组或其它用户可读/写），拒绝读取并上报 `secret_vault_insecure_permissions`，同时在 `skill-king doctor` 新增 `MCP Secret Vault` 检查项并给出 `chmod 600` 修复命令。
2. **文件结构**：
   ```json
   {
     "schemaVersion": 1,
     "updatedAt": "2026-12-19T08:30:00Z",
     "secrets": {
       "GITHUB_TOKEN": {
         "value": "ghp_...",
         "description": "GitHub MCP personal access token",
         "createdAt": "2026-12-19T08:00:00Z",
         "updatedAt": "2026-12-19T08:30:00Z"
       }
     }
   }
   ```
3. **占位语法与编译期渲染**：
   - 占位语法：`${secret:KEY_NAME}`，其中 `KEY_NAME` 必须满足 `^[A-Z][A-Z0-9_]{1,63}$`；
   - 允许出现的位置：Canonical 定义的 `env` 值、`args` 字符串、`headers` 值、`url`；
   - **渲染流**：
     - `mcp_registry.json` 持久化原始占位符 `${secret:GITHUB_TOKEN}`，永不把保险库明文写回主库存；
     - `Plan` 阶段检查所有引用的 `KEY_NAME` 是否存在于保险库中（缺失则 `canApply=false`，冲突码 `missing_secret_ref`），并在 `fileDiffs` 中用 `${secret:GITHUB_TOKEN}`（或 `••••••••`）渲染预览，**绝不在 Plan JSON (`manifests/plans/*.json`) 中落盘明文**！
     - `Apply` 阶段在内存中即时展开 `${secret:KEY_NAME}` 并原子写入各目标宿主配置；若目标文件由 Skill King 新建且注入了 Secret，权限默认 `0600`；
     - `Scan` 反向比对：扫描宿主配置计算指纹时，将 Canonical 中的 `${secret:KEY_NAME}` 在内存中展开后再与宿主文件值比对指纹，从而准确判定 `synced` 还是 `drifted`，而**不把展开值传出扫描器边界**！
4. **增删改与防误删**：
   - `GET /api/mcp/secrets` 仅返回 `{ key, description, referencedBy: string[], updatedAt }`，**无任何读取明文的 API**；
   - `PUT /api/mcp/secrets/{key}` 原子更新值，并返回受影响的 `referencedBy` 列表（引导用户一键触发 `mcp_sync` 刷新各端配置）；
   - `DELETE /api/mcp/secrets/{key}` 若 `len(referencedBy) > 0`，默认返回 `409 Conflict`（`secret_in_use`），防止删掉正在使用的密钥导致多端 MCP 瘫痪。
5. **沙盒测试隔离**：
   - 保险库路径完全派生自 `platform.Paths.DataDir`（受 `SKILL_KING_DATA_DIR` / `t.TempDir()` 控制），Go 单测与 `scripts/smoke-test.sh` 可 100% 离线验证 `0600` 权限校验、占位渲染、缺失阻断与回滚恢复，零本机污染、零弹窗。

---

## 7. Plan → Diff → Backup → Apply → Verify → Audit → F-11 手动回滚

### 7.1 统一接入现有基础设施（零平行造轮子）

```mermaid
sequenceDiagram
    participant UI as Web / macOS UI
    participant HTTP as httpserver (/api/mcp & /api/plans)
    participant MCP as app/mcp.Service
    participant PS as store.PlanStore
    participant Lock as store.ApplyLock
    participant BS as store.BackupStore
    participant AS as store.AuditStore

    UI->>HTTP: POST /api/mcp/servers/{id}/plans/bind {harnesses:["codex"]}
    HTTP->>MCP: CreateBindPlan(id, harnesses)
    MCP->>MCP: 只读校验（非 external_readonly + 渲染目标 Diff + 计算文件 SHA-256 + 全链路脱敏）
    MCP->>PS: Save(plan) [TTL 15min, kind=mcp_bind]
    MCP-->>UI: 201 SkillPlan (含 mcp.fileDiffs / risks / conflicts / canApply)

    UI->>HTTP: POST /api/plans/{planId}/apply
    HTTP->>MCP: ApplyPlan(ctx, planId) [按 plan.Kind.MCP() 分发]
    MCP->>Lock: Acquire(apply.lock) [冲突返回 423]
    MCP->>MCP: 复核 TTL + planHash + 所有目标文件实时 SHA-256 [变更返回 409]
    MCP->>AS: StartOperation(kind=mcp_bind, mcp_server_id=id)
    MCP->>BS: Backup(opId, [mcp_registry.json, ~/.codex/config.toml])
    MCP->>MCP: 原子写入 mcp_registry.json + 目标宿主配置文件
    MCP->>MCP: 复扫验证目标文件解析结果与期望状态一致
    alt 中途写入或复扫失败
        MCP->>BS: Restore(opId) [逆序还原全部文件]
        MCP->>AS: AppendEvent(rollback_succeeded) + CompleteOperation(failed, rolledBack=true)
        MCP-->>UI: 500 SkillPlanApplyErrorResponse (含 operationId)
    else 全部成功
        MCP->>BS: RecordPostState(opId) [记录写后快照供 F-11 冲突比对]
        MCP->>PS: Update(plan -> applied)
        MCP->>AS: CompleteOperation(succeeded)
        MCP-->>UI: 200 PlanApplyResponse (含 operationId + mcpSnapshot)
    end
    MCP->>Lock: Release()
```

### 7.2 `PlanKind` 扩展与分发

在 `internal/domain/plan.go` 新增 7 个 `PlanKind`（与现有 `Plugin()` 分发对称）：

| `PlanKind` 常量 | 值 | 含义 | 影响文件范围 |
| --- | --- | --- | --- |
| `PlanKindMCPAdopt` | `mcp_adopt` | 采纳宿主观察到的 MCP 至 Canonical 主库存（可选对齐他端/附带新绑定） | `mcp_registry.json` + 可选目标宿主配置文件 |
| `PlanKindMCPUpsert` | `mcp_upsert` | 新增或编辑受管 MCP 并投影至目标端 | `mcp_registry.json` + 目标宿主配置文件 |
| `PlanKindMCPBind` | `mcp_bind` | 在 1~N 个目标端启用/投影受管 MCP | `mcp_registry.json` + 目标宿主配置文件 |
| `PlanKindMCPUnbind` | `mcp_unbind` | 从 1~N 个目标端移除投影，保留主库存 | `mcp_registry.json` + 目标宿主配置文件 |
| `PlanKindMCPSync` | `mcp_sync` | 漂移对齐（`push_canonical` 或 `pull_harness`） | `mcp_registry.json` + 目标宿主配置文件 |
| `PlanKindMCPFix` | `mcp_fix` | 修复 `broken_path` 等健康问题并写回对应端/主库存 | 目标宿主配置文件 + 可选 `mcp_registry.json` |
| `PlanKindMCPDelete` | `mcp_delete` | 移除受管/未纳管 MCP（支持仅解绑或连同主库存删除），强制备份 | `mcp_registry.json` + 对应宿主配置文件 |

新增 `func (kind PlanKind) MCP() bool`，`internal/httpserver/skills.go` 中 `getPlanHandler` 与 `applyPlanHandler` 在 `plugins` 分支旁新增 `mcp` 分支，**完全复用 `/api/plans/{planId}` 与 `/api/plans/{planId}/apply`**。

### 7.3 `BackupStore` 精确单文件白名单与 F-11 手动回滚兼容

**关键安全架构发现**：通过审计 `internal/store/backup.go:390-437` 与 `internal/app/skills/rollback.go:256-290`，`BackupStore.validateTargetPath` 要求所有被备份/恢复的目标路径必须落在 `allowedRoots` 之内。而 `~/.claude.json` 直接位于 `$HOME` 下，**绝对不能把 `$HOME` 加入 `allowedRoots`**（否则将破坏路径白名单防逃逸边界）！

因此，Stage 1 对 `store.BackupStore` 做最小精准增强：
1. 新增 `allowedFiles []string` 字段（精确匹配规范解析后的单文件绝对路径，而非整个目录树），通过 `NewBackupStoreWithAllowedFiles(backupDir, allowedRoots, allowedFiles)` 注入 6 个精确宿主 MCP 配置文件路径：
   - `$HOME/.codex/config.toml`
   - `$HOME/.gemini/config/mcp_config.json`
   - `$HOME/.claude.json`
   - `$HOME/.cursor/mcp.json`
   - `$HOME/.config/opencode/opencode.json`（及 `.jsonc` 若存在）
   - `$HOME/.gemini/settings.json`
2. 将 `<SK_DATA>/shared/mcp` 加入 `allowedRoots`（允许备份/恢复 `mcp_registry.json`）。
3. **F-11 手动回滚无缝复用**：
   - 每次 MCP Apply 都会写入 SQLite `operations`（带 `mcp_server_id` 字段，通过幂等 `ensureMCPOperationColumn` 迁移添加）和 `BackupStore`（带 `beforeState` 与 `postState`）；
   - 用户在 P-10 日志页点击某条 MCP 操作的「回滚」→ `POST /api/operations/{operationId}/plans/rollback` → `CreateRollbackPlan` 自动检查所有受影响的宿主配置文件与 `mcp_registry.json` 的当前哈希是否等于 `postState`；
   - 若用户之后手工修改了 `~/.codex/config.toml` 等文件，自动检出 `external_modification` 冲突阻止静默覆盖（`canApply=false` / `409`）；
   - 无冲突时 Apply 回滚 Plan 即可在 10 秒内原子恢复 `mcp_registry.json` 及受影响的宿主配置文件，将原操作标为 `rolledBack=true` 并写入独立 `kind=rollback` 审计记录！

### 7.4 旧直写端点兼容与强制备份红线收敛

现有 `POST /api/mcp/servers`、`POST /api/mcp/servers/{id}/fix`、`DELETE /api/mcp/servers/{id}`：
- Stage 1 保留路由向后兼容（保障既有契约测试与脚本不突然断裂），内部实现统一收口为「检查 `external_readonly` → 走 `ApplyLock` + `BackupStore` + `AtomicWriteFile` + `AuditStore`」；
- **强制废弃 `skipBackup=true` / `backup=false` 绕过备份行为**：严格落实 `AGENTS.md §3`「写入前强制备份（不可关闭）」，若请求传入 `backup=false`/`skipBackup=true`，返回 `400 backup_required`（Web/macOS UI 同步移除「直接删除（不备份）」按钮）；
- Web 与 macOS 新交互统一迁移至 `plans/*` + `/api/plans/{planId}/apply` 两阶段预览确认流。

---

## 8. 二期 MCP 协议级真探测（`POST /api/mcp/servers/{id}/probe`）

### 8.1 探测执行链路与孤儿进程防护

```mermaid
flowchart TD
    Req["POST /api/mcp/servers/{id}/probe"] --> Guard{"是否 external_ephemeral 或缺少 Secret？"}
    Guard -- "缺少 Secret" --> ErrSec["返回 status=config_error（不暴露明文）"]
    Guard -- "可执行文件不存在" --> ErrSpawn["返回 status=spawn_error"]
    Guard -- "通过" --> SingleFlight["按 serverId+harness 防并发重入锁"]
    SingleFlight --> Type{"transport 类型？"}

    Type -- "stdio" --> Spawn["exec.CommandContext + Setpgid=true（独立进程组，零 shell）"]
    Spawn --> Init1["stdin 写 JSON-RPC initialize（protocolVersion: 2025-03-26 / 兼容 2024-11-05）"]
    Init1 --> Read1["stdout 读取 initialize 响应（超时默认 8s，上限 15s）"]
    Read1 --> Notify["写 notifications/initialized + tools/list 请求"]
    Notify --> Read2["读取 tools/list 响应，汇总 toolCount 与 tools[0..49]"]
    Read2 --> Cleanup["关闭 stdin -> 等待 300ms -> syscall.Kill(-pgid, SIGKILL) 强杀进程组"]
    Cleanup --> Redact["stderr 截断 <=4KB + 全链路脱敏 -> 返回 MCPProbeResult"]

    Type -- "http" --> HTTPInit["HTTP POST initialize（Accept: application/json, text/event-stream）"]
    HTTPInit --> Session["提取 Mcp-Session-Id（若为旧 SSE 端点则降级 GET SSE 握手检测）"]
    Session --> HTTPTools["HTTP POST tools/list -> 汇总工具清单与延迟 ms"]
    HTTPTools --> Redact
```

### 8.2 关键工程细节

1. **零孤儿进程保证（Unix Process Group）**：
   - 复用 `internal/runtime/process_group_unix.go` 的 `SysProcAttr{Setpgid: true}`；
   - 无论探测成功、JSON-RPC 报错、超时还是请求取消（`ctx.Done()`），`defer` 中一律执行 `syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)` + `cmd.Wait()`，确保 `npx` → `node` → 孙子进程整棵进程树 100% 清理，零僵尸/孤儿进程残留。
2. **协议健壮性**：
   - `stdio` 响应读取器支持按行 JSON-RPC（MCP 标准 NDJSON）并容错跳过非 JSON 启动 banner 日志行（将其归入脱敏后的诊断片段而非误判崩坏）；
   - `http` 探测支持 Streamable HTTP（`application/json` 与 `text/event-stream` 双响应解析），遇到 HTTP `401`/`403` 明确返回 `status="auth_error"`，遇到 `405` 尝试旧版 SSE 端点可达性判定。
3. **返回结构与缓存**：
   - 返回 `MCPProbeResult`（`reachable`, `status`, `latencyMs`, `protocolVersion`, `serverInfo`, `toolCount`, `tools`, `toolsTruncated`, `errorMessage`, `stderrSnippet`, `probedAt`）；
   - 仅在内存保存最近一次探测结果摘要（`lastProbe`，重启清空，不持久化敏感 stderr），附带在后续 `GET /api/mcp/servers` 响应中便于列表直接展示连通态。

---

## 9. 完整 OpenAPI 契约增量

> **Stage 0 契约保护说明**：当前 `api/contract_test.go` 的 `TestOpenAPIEnumsMatchDomain` 强校验 `api/openapi.yaml` 中的 `SkillPlanKind` 与 `internal/domain/plan.go` 逐项一致。因 Stage 0 严格禁止修改 Go 生产代码，本阶段不提前改动 `api/openapi.yaml` 及生成物，确保现有 `go test ./api/...` 与 `bash scripts/check.sh` 保持 100% 绿灯；下方提供可直接合入 Stage 1 / Stage 3 的完整 OpenAPI 3.1 增量契约，经小李总评审拍板后由 Stage 1 同步执行 `npm run api:generate`。

### 9.1 端点总表（一期 + 二期）

| 阶段 | Method + Path | `operationId` | 核心职责 | 状态码与关键错误码 |
| --- | --- | --- | --- | --- |
| 一期（增强） | `GET /api/mcp/servers` | `listMCPServers` | 扫描 6 端并融合 Canonical 主库存，返回全链路脱敏列表、状态机、漂移明细与统计 | `200`, `500`, `503` |
| 一期（新增） | `POST /api/mcp/servers/scan` | `scanMCPServers` | 显式触发 6 端全量重扫并刷新内存缓存 | `200`, `500`, `503` |
| 一期（新增） | `GET /api/mcp/servers/{id}` | `getMCPServer` | 获取单个 MCP 完整脱敏详情、6 端 `variants` 对比与最近探测摘要 | `200`, `404`, `500`, `503` |
| 一期（新增） | `POST /api/mcp/servers/{id}/plans/adopt` | `createMCPAdoptPlan` | 采纳 `observed` 服务至 Canonical 主库存（支持 `sourceHarness`、`alignOtherHarnesses`、`bindTargets`） | `201`, `400`, `404`, `409` (`mcp_external_readonly` / `mcp_adopt_conflict`), `503` |
| 一期（新增） | `POST /api/mcp/plans/upsert` | `createMCPUpsertPlan` | 新增或编辑受管 MCP 并生成目标端投影 Diff Plan | `201`, `400`, `409` (`mcp_external_readonly`), `422`, `503` |
| 一期（新增） | `POST /api/mcp/servers/{id}/plans/bind` | `createMCPBindPlan` | 在指定 1~N 个目标端启用/投影（点胶囊开） | `201`, `400`, `404`, `409` (`mcp_external_readonly` / `mcp_not_managed`), `503` |
| 一期（新增） | `POST /api/mcp/servers/{id}/plans/unbind` | `createMCPUnbindPlan` | 从指定 1~N 个目标端移除投影（点胶囊关，保留主库存） | `201`, `400`, `404`, `409` (`mcp_external_readonly`), `503` |
| 一期（新增） | `POST /api/mcp/servers/{id}/plans/sync` | `createMCPSyncPlan` | 解决跨端漂移（`push_canonical` 或 `pull_harness`） | `201`, `400`, `404`, `409`, `503` |
| 一期（新增） | `POST /api/mcp/servers/{id}/plans/fix` | `createMCPFixPlan` | 为 `broken_path` 生成带 Diff 预览的修复 Plan | `201`, `400`, `404`, `409`, `503` |
| 一期（新增） | `POST /api/mcp/servers/{id}/plans/delete` | `createMCPDeletePlan` | 生成删除 Plan（`scope: "bindings_only" \| "all"`，强制备份） | `201`, `400`, `404`, `409` (`mcp_external_readonly`), `503` |
| 一期（复用） | `GET /api/plans/{planId}` | `getSkillPlan` | 查询 Plan 详情（含 `mcp.fileDiffs`） | `200`, `404`, `500` |
| 一期（复用） | `POST /api/plans/{planId}/apply` | `applySkillPlan` | 执行 `mcp_*` Plan（含并发锁、哈希复核、强制备份、审计、失败自动回滚） | `200`, `404`, `409`, `422`, `423`, `500` |
| 一期（复用） | `POST /api/operations/{operationId}/plans/rollback` | `createRollbackPlan` | 为已完成 MCP Operation 生成 F-11 手动回滚 Plan | `201`, `400`, `404`, `409`, `500` |
| 一期（兼容） | `POST /api/mcp/servers`, `POST /api/mcp/servers/{id}/fix`, `DELETE /api/mcp/servers/{id}` | 既有 ID | 标记 `deprecated: true` 保留兼容；内部强制走锁+备份+审计，拒绝 `skipBackup=true` 返回 `400 backup_required` | `200`, `400`, `409`, `503` |
| 二期（新增） | `POST /api/mcp/servers/{id}/probe` | `probeMCPServer` | 执行真实 MCP 协议 `initialize` + `tools/list` 探测 | `200`, `400`, `404`, `409`, `503` |
| 二期（新增） | `GET /api/mcp/secrets` | `listMCPSecrets` | 列出 `0600` 保险库中所有 Secret 键名、描述与引用服务（无明文） | `200`, `500`, `503` |
| 二期（新增） | `PUT /api/mcp/secrets/{key}` | `putMCPSecret` | 创建或更新保险库 Secret 值（原子 `0600` 写） | `200`, `400`, `500`, `503` |
| 二期（新增） | `DELETE /api/mcp/secrets/{key}` | `deleteMCPSecret` | 删除未被引用的保险库 Secret | `200`, `404`, `409` (`secret_in_use`), `500`, `503` |

### 9.2 核心 Schema 增量片段（OpenAPI 3.1 YAML）

```yaml
components:
  schemas:
    MCPHarnessKind:
      type: string
      enum: [codex, antigravity, claude, cursor, opencode, gemini]

    MCPManagementState:
      type: string
      enum: [observed, managed, drifted, disabled, external_readonly]

    MCPOwnershipClass:
      type: string
      enum: [portable, plugin_component, builtin_runtime, external_ephemeral]

    MCPHarnessBindingState:
      type: string
      enum: [synced, drifted, unmanaged, disabled, broken_path, readonly_external]

    MCPHealthStatus:
      type: string
      enum: [healthy, broken_path, drift, probe_failed]

    MCPRedactionSummary:
      type: object
      required: [envCount, argCount, headerCount, urlRedacted]
      properties:
        envCount: { type: integer, minimum: 0 }
        argCount: { type: integer, minimum: 0 }
        headerCount: { type: integer, minimum: 0 }
        urlRedacted: { type: boolean }

    MCPVariantSnapshot:
      type: object
      required: [harness, configPath, transport, bindingState, fingerprint]
      properties:
        harness: { $ref: "#/components/schemas/MCPHarnessKind" }
        configPath: { type: string }
        transport: { $ref: "#/components/schemas/MCPTransport" }
        command: { type: string }
        args:
          type: array
          items: { type: string }
        url: { type: string }
        maskedEnv:
          type: object
          additionalProperties: { type: string }
        maskedHeaders:
          type: object
          additionalProperties: { type: string }
        bindingState: { $ref: "#/components/schemas/MCPHarnessBindingState" }
        fingerprint: { type: string }
        diffSummary: { type: string }

    MCPServerItem:
      type: object
      required:
        - id
        - name
        - transport
        - sourceType
        - sourceLabel
        - managementState
        - ownershipClass
        - bindings
        - harnessStates
        - health
        - healthNote
        - issues
      properties:
        id: { type: string }
        name: { type: string }
        transport: { $ref: "#/components/schemas/MCPTransport" }
        command: { type: string }
        args:
          type: array
          items: { type: string }
        url: { type: string }
        cwd: { type: string }
        timeoutMs: { type: integer }
        sourceType: { type: string }
        sourceLabel: { type: string }
        sourceDetail: { type: string }
        managementState: { $ref: "#/components/schemas/MCPManagementState" }
        ownershipClass: { $ref: "#/components/schemas/MCPOwnershipClass" }
        readonlyReason: { type: string }
        originPluginId: { type: string }
        originHarness: { type: string }
        contentHash: { type: string }
        configPaths:
          type: object
          additionalProperties: { type: string }
        maskedEnv:
          type: object
          additionalProperties: { type: string }
        maskedHeaders:
          type: object
          additionalProperties: { type: string }
        secretRefs:
          type: array
          items: { type: string }
        redactionSummary: { $ref: "#/components/schemas/MCPRedactionSummary" }
        bindings:
          type: object
          additionalProperties: { type: boolean }
        harnessStates:
          type: object
          additionalProperties:
            $ref: "#/components/schemas/MCPHarnessBindingState"
        variants:
          type: object
          additionalProperties:
            $ref: "#/components/schemas/MCPVariantSnapshot"
        health: { $ref: "#/components/schemas/MCPHealthStatus" }
        healthNote: { type: string }
        issues:
          type: array
          items: { $ref: "#/components/schemas/MCPIssue" }
        lastProbe: { $ref: "#/components/schemas/MCPProbeResult" }

    MCPSummary:
      type: object
      required: [total, healthy, issues, managed, observed, drifted, readonly]
      properties:
        total: { type: integer }
        healthy: { type: integer }
        issues: { type: integer }
        managed: { type: integer }
        observed: { type: integer }
        drifted: { type: integer }
        readonly: { type: integer }

    MCPFileDiff:
      type: object
      required: [path, kind, unifiedDiff]
      properties:
        harness: { type: string }
        path: { type: string }
        kind:
          type: string
          enum: [created, modified, deleted, unchanged]
        unifiedDiff: { type: string }

    MCPPlanContext:
      type: object
      required: [serverId, affectedHarnesses, fileDiffs]
      properties:
        serverId: { type: string }
        sourceHarness: { type: string }
        affectedHarnesses:
          type: array
          items: { $ref: "#/components/schemas/MCPHarnessKind" }
        fileDiffs:
          type: array
          items: { $ref: "#/components/schemas/MCPFileDiff" }

    # Plan 创建请求体
    MCPAdoptPlanRequest:
      type: object
      properties:
        sourceHarness: { $ref: "#/components/schemas/MCPHarnessKind" }
        alignOtherHarnesses: { type: boolean, default: false }
        bindTargets:
          type: array
          items: { $ref: "#/components/schemas/MCPHarnessKind" }

    MCPUpsertPlanRequest:
      type: object
      required: [name, transport]
      properties:
        name: { type: string }
        transport: { $ref: "#/components/schemas/MCPTransport" }
        command: { type: string }
        args:
          type: array
          items: { type: string }
        url: { type: string }
        cwd: { type: string }
        timeoutMs: { type: integer, minimum: 1000, maximum: 600000 }
        env:
          type: object
          additionalProperties: { type: string }
        headers:
          type: object
          additionalProperties: { type: string }
        targets:
          type: object
          additionalProperties: { type: boolean }

    MCPBindPlanRequest:
      type: object
      required: [harnesses]
      properties:
        harnesses:
          type: array
          minItems: 1
          items: { $ref: "#/components/schemas/MCPHarnessKind" }

    MCPUnbindPlanRequest:
      type: object
      required: [harnesses]
      properties:
        harnesses:
          type: array
          minItems: 1
          items: { $ref: "#/components/schemas/MCPHarnessKind" }

    MCPSyncPlanRequest:
      type: object
      required: [direction]
      properties:
        direction:
          type: string
          enum: [push_canonical, pull_harness]
        sourceHarness: { $ref: "#/components/schemas/MCPHarnessKind" }
        targetHarnesses:
          type: array
          items: { $ref: "#/components/schemas/MCPHarnessKind" }

    MCPDeletePlanRequest:
      type: object
      properties:
        scope:
          type: string
          enum: [bindings_only, all]
          default: all
        harnesses:
          type: array
          items: { $ref: "#/components/schemas/MCPHarnessKind" }

    # 二期：协议级真探测
    MCPProbeRequest:
      type: object
      properties:
        harness: { $ref: "#/components/schemas/MCPHarnessKind" }
        timeoutMs: { type: integer, minimum: 1000, maximum: 15000, default: 8000 }

    MCPToolSummary:
      type: object
      required: [name]
      properties:
        name: { type: string }
        description: { type: string }

    MCPProbeResult:
      type: object
      required: [serverId, reachable, status, latencyMs, toolCount, tools, probedAt]
      properties:
        serverId: { type: string }
        harness: { type: string }
        reachable: { type: boolean }
        status:
          type: string
          enum: [ok, timeout, auth_error, spawn_error, protocol_error, config_error, unsupported]
        latencyMs: { type: integer }
        protocolVersion: { type: string }
        serverInfo:
          type: object
          properties:
            name: { type: string }
            version: { type: string }
        toolCount: { type: integer }
        tools:
          type: array
          items: { $ref: "#/components/schemas/MCPToolSummary" }
        toolsTruncated: { type: boolean }
        errorMessage: { type: string }
        stderrSnippet: { type: string }
        probedAt: { type: string, format: date-time }

    # 二期：0600 Secret 保险库
    MCPSecretMeta:
      type: object
      required: [key, referencedBy, updatedAt]
      properties:
        key: { type: string }
        description: { type: string }
        referencedBy:
          type: array
          items: { type: string }
        updatedAt: { type: string, format: date-time }

    MCPSecretListResponse:
      type: object
      required: [vaultPath, permissionsOk, secrets]
      properties:
        vaultPath: { type: string }
        permissionsOk: { type: boolean }
        secrets:
          type: array
          items: { $ref: "#/components/schemas/MCPSecretMeta" }

    PutMCPSecretRequest:
      type: object
      required: [value]
      properties:
        value: { type: string, minLength: 1 }
        description: { type: string }
```

同时扩展现有 `SkillPlanKind`、`SkillPlan`、`Operation` 与 `SkillPlanApplyResponse`：
- `SkillPlanKind` 追加：`mcp_adopt`、`mcp_upsert`、`mcp_bind`、`mcp_unbind`、`mcp_sync`、`mcp_fix`、`mcp_delete`；
- `SkillPlan` 追加可选属性：`mcpServerId: string`、`mcp: $ref MCPPlanContext`；
- `Operation` 追加可选属性：`mcpServerId: string`；
- `SkillPlanApplyResponse` 追加可选属性：`mcpSnapshot: $ref MCPListResponse`。

---

## 10. Web + macOS 双端交互设计

### 10.1 列表工作区升级（`McpWorkspace.vue` & `MCPViews.swift`）

1. **顶部统计与筛选条**：
   - 状态计数徽标：`已纳管` / `待采纳` / `漂移·需修复` / `只读外部`；
   - 分段筛选器：`全部` / `已纳管` / `待采纳` / `异常与漂移` / `只读外部`；
   - 主操作按钮：「扫描 6 端」（`POST /api/mcp/servers/scan`）、「Secret 保险库」（二期入口）、「+ 新增 MCP」。
2. **6 端胶囊升级为可点击启停开关**：
   - 胶囊顺序统一为 6 端：`codex`、`antigravity`、`claude`、`cursor`、`opencode`、`gemini`；
   - 6 种视觉态：

| 绑定状态 | 视觉样式 | 点击行为 |
| --- | --- | --- |
| `synced` | 主题色实心/高亮边框 + ✓ | 触发 `plans/unbind`，打开 Plan Diff 预览确认关闭 |
| `drifted` | 琥珀色边框 + 漂移圆点 | 打开漂移对比弹窗，选择推送主库存或反向拉取 |
| `unmanaged` | 虚线描边 + 观察态图标 | 打开采纳预览弹窗（先采纳入库再统一管控） |
| `disabled` | 低饱和灰底 | 若服务已纳管 → `plans/bind` 打开 Diff 确认；若服务为单端 `observed`（如 `rea`）→ `plans/adopt` + `bindTargets:[h]` 一步采纳并投影 |
| `broken_path` | 警告红/橙边框 + ⚠ | 打开 `plans/fix` Diff 修复确认弹窗 |
| `readonly_external` | 锁定灰态 + 🔒 图标，禁用点击 | Hover 显示 `readonlyReason` Tooltip，阻止一切写操作 |

3. **命令行预览全链路脱敏**：
   - 列表行与详情弹窗直接渲染后端已脱敏的 `command + args` / `url`，如 `Dimo-superagent-mcp` 显示 `--server-token ••••••••`，并在标签栏展示 `参数已脱敏` / `ENV 已脱敏` 徽标（提示含脱敏项数量）。
4. **MCP Plan Diff 预览与确认弹窗（复用 `AppDialog` / macOS `.sheet`）**：
   - 强制覆盖 `AGENTS.md §2` 双端设计门禁：
     - **风险与影响路径预览态**：列出每一条受影响绝对路径（含 `mcp_registry.json` 与宿主配置文件）、渲染语法高亮的脱敏 Unified Diff、明确标注「执行前自动备份至 `<SK_DATA>/backups/<opId>`，可在操作日志页一键回滚」；
     - **冲突 / Plan 过期阻止态**：若 `canApply=false`（如外部修改、缺失 Secret 引用、非法宿主 JSON）或 15 分钟 TTL 到期，红色警告区列明冲突原因并锁定禁用「确认执行」按钮，提供「重新扫描并生成 Plan」快捷入口。
5. **待采纳与多端漂移对比弹窗**：
   - 当同名服务在多个端存在差异时，以 Tab/卡片并列展示各端脱敏 `command`/`args`/`url`/`env`/`headers` 与差异高亮，提供单选「设为主源（Canonical）」，可勾选「同时将其他差异端对齐到主源」。
6. **二期探测与 Secret 保险库交互**：
   - 行内「探测」按钮触发 `POST /api/mcp/servers/{id}/probe`，展示 `✓ 142ms · 12 tools` 或红色错误徽标；点击徽标弹出工具清单抽屉（工具名 + 描述 + 协议版本 + 脱敏 stderr 诊断）；
   - 「Secret 保险库」管理弹窗/Sheet：列出键名、描述、被哪些 MCP 引用，支持新增/轮换值/删除（引用中禁删），在新增/编辑 MCP 表单的 Env/Header/Args 输入框旁提供一键插入 `${secret:KEY}` 选择器。
7. **macOS Liquid Glass 双层纪律**：
   - 顶部工具栏分段筛选与主按钮允许使用 `.glassEffect(.regular, in: .capsule)`；
   - MCP 列表卡片、Unified Diff 代码预览区、漂移对比区、表单输入区与工具清单**严禁使用玻璃材质**，遵循高对比度内容层规范，完整响应 Reduce Transparency / Increase Contrast / Reduce Motion 及 `ESC` / `Cmd+R`。

---

## 11. 安全红线与沙盒测试隔离设计

| 安全红线 | 落地方案 | 验证方式 |
| --- | --- | --- |
| 严禁整文件软链宿主主配置 | 6 端 Projector 全部基于原文件做局部段/子树原子写入（`AtomicWriteFile`） | 单元测试断言无关配置、Codex 注释、Claude `projects`、Gemini `hooks`/`theme` 100% 字节/语义保留 |
| 强制备份不可关闭 | 全部 MCP 写操作强制经 `BackupStore.Backup` 并记录 `postState`；旧 `DELETE ?backup=false` 返回 `400` | Go 单测验证备份目录存在、权限 `0700`/`0600`、回滚后哈希还原 |
| 路径逃逸与白名单保护 | `BackupStore` 使用精确单文件白名单放行 6 端配置文件，绝不放行整个 `$HOME`；拒绝 `..`/越界软链/FIFO | `internal/store/backup_test.go` 边界测试 |
| Secret 零明文泄露 | `Args`/`Env`/`URL`/`Headers` 全链路脱敏；`mcp_secrets.json` 严格 `0600`；无明文回显 GET 接口 | 单测与冒烟脚本全局正则断言响应/Diff/日志零出现测试密钥明文 |
| 探测零孤儿进程 | Unix `Setpgid: true` + `defer syscall.Kill(-pid, SIGKILL)` | 探测超时单测验证子进程与孙子进程 PID 在返回后全部退出 |
| 沙盒测试隔离 | 全套 Go / Vue / Swift 单测与 `scripts/smoke-test.sh` 仅使用 `t.TempDir()` / 临时 `HOME` + `SKILL_KING_DATA_DIR`，零触碰真实 `$HOME` | CI 与本地 `scripts/smoke-test.sh` 校验 |
