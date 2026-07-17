# AI 工具管理技术设计

## 目标

实现 F-16 AI 工具安装管理的完整能力，并分阶段交付：

- 用真实检测结果替换 AI 工具页静态数据。
- 首批支持 Codex CLI、Claude Code CLI 的检测、版本查询、安装、更新、修复和卸载。
- Cursor 只检测应用、版本和资产目录，不安装或卸载应用本体。
- 安装和更新采用一键执行；点击按钮即生成内部 Plan 并自动执行，不增加二次确认弹窗。
- 卸载必须经过前端确认弹窗；确认后由后端执行，不要求用户自行打开终端。
- 需要管理员权限时直接触发系统密码或 Touch ID 认证，不增加应用内二次确认。
- 所有写操作可追踪、可复检、可审计，不向前端开放任意命令执行能力。

## 已确认决策

1. 采用独立 AI Tool 领域，不泛化或迁移现有 Skill `Plan`、`Operation` 和 SQLite 表。
2. AI Tool 复用现有锁、SQLite、OpenAPI、HTTP 错误 envelope 和 Vue Query 模式，但使用独立 `ToolPlan`、`ToolOperation`。
3. 安装默认稳定版；更新沿已识别的原安装渠道和安装范围执行。
4. 安装、更新不显示确认弹窗。用户点击主按钮即视为授权当前操作。
5. 卸载使用前端 `AlertDialog` 确认，默认保留配置、Skill、MCP、Slash Command、Plugin 和用户数据。
6. 管理员权限由平台认证机制处理；用户取消认证时操作失败，但工具状态必须重新检测。
7. 前端不得提交命令、可执行文件路径或任意参数，只能提交工具 ID、动作、可选版本和受限安装渠道。
8. 当前页面布局和视觉方向保留。本设计补齐数据、组件边界、交互状态和真实 API 接入，不重做视觉稿。

## 范围

### 首批完整管理

- Codex CLI。
- Claude Code CLI。

支持：

- 本机检测。
- 当前版本、安装路径、安装渠道和安装范围识别。
- 最新稳定版本查询。
- 默认稳定版安装。
- 指定版本安装。
- 沿原渠道更新。
- 重新安装或修复。
- 卸载程序。
- 操作进度、结果和历史记录。

### 首批只读检测

- Cursor。

支持：

- 应用是否存在。
- 可执行文件或 App 路径。
- 当前版本。
- 资产目录接入状态。

不提供：

- 安装。
- 更新。
- 修复。
- 卸载。

### 后置

- Gemini CLI。
- Qwen Code。
- Kimi Code。
- OpenCode。
- Windows 安装和提权执行。
- 后台定时自动更新。
- 多工具批量安装或批量更新。
- 应用启动时自动修改工具版本。

“一键更新”只表示用户点击一次后自动完成，不表示未经用户点击的后台自动更新。

### 目标平台

- macOS ARM64、x64。
- Linux ARM64、x64。
- Windows 只在数据模型中保留扩展能力，本阶段不承诺检测或写操作。

macOS 和 Linux 使用同一 Tool/Plan/Operation 领域模型。平台差异只允许存在于路径解析、渠道可用性、进程终止和 Elevation Broker 内。

## 方案选择

### 采用：独立 AI Tool 领域，复用底层能力

```text
Vue AI 工具页
  -> /api/tools
  -> app/tools Service
      -> Tool Registry
          -> Codex Adapter
          -> Claude Code Adapter
          -> Cursor Detector
      -> Version Resolver
      -> ToolPlan Builder
      -> Command Executor
      -> Elevation Broker
      -> ToolOperation Store
```

原因：

- 现有 Skill `Plan` 强绑定 `SkillID`、`SkillPlanKind`、Harness、Scope 和文件 hash，不适合直接承载包管理器命令。
- 泛化现有模型需要迁移已工作的 Skill API、Store 和测试，风险大于收益。
- Tool 领域仍复用锁、SQLite 连接、HTTP 错误格式和操作审计模式，避免重复基础设施。
- 后续 Plugin 安装模型是否与 Tool 合并，等 Plugin 真实后端落地后再决定，不在本次提前抽象。

### 不采用：把现有 Plan/Operation 泛化

长期模型表面统一，但会迫使 Skill 文件操作和 AI CLI 包管理操作共享大量无意义字段，并引入数据库迁移和回归风险。

### 不采用：HTTP Handler 直接执行命令

该方案无法建立稳定领域边界，也难以测试并发、幂等、审计、提权、超时和复检，不允许进入实现。

## 领域模型

### ToolDefinition

Adapter 提供的静态定义：

- `id`：`codex | claude_code | cursor`。
- `name`：页面显示名称。
- `kind`：`cli | desktop_app`。
- `managementMode`：`full | detect_only`。
- `binaryNames`：允许检测的可执行文件名。
- `supportedChannels`：Adapter 已验证的安装渠道。
- `officialDocsURL`：官方文档入口。
- `assetCapabilities`：Skill、MCP、Slash Command、Plugin 支持矩阵。

### ToolSnapshot

一次检测产生的事实快照：

- `toolId`。
- `detectedAt`。
- `installState`：`not_detected | not_installed | installed`。
- `healthState`：`healthy | path_invalid | version_unreadable | channel_unknown | detection_failed`。
- `updateState`：`unknown | checking | up_to_date | available | check_failed`。
- `currentVersion`。
- `latestVersion`。
- `executablePath`。
- `resolvedExecutablePath`：跟随软连接后的真实路径。
- `installChannel`：`npm | homebrew | official_installer | unknown`。
- `installScope`：`user | system | unknown`。
- `assetCounts`：各类资产绑定数量。
- `assetAccessState`：`ready | partial | unavailable | not_supported`。
- `diagnostics`：不阻断其他工具检测的结构化问题列表。
- `activeOperation`：当前操作摘要，可为空。

安装状态、健康状态、更新状态分轴保存。前端通过 mapper 生成“已安装”“可更新”“路径异常”等展示状态，后端不维护互相冲突的单一大枚举。

### ToolPlan

写操作执行前由后端生成并持久化：

- `id`。
- `toolId`。
- `action`：`install | update | repair | uninstall`。
- `requestedVersion`。
- `resolvedVersion`。
- `channel`。
- `scope`。
- `beforeSnapshot`。
- `commandSpecs`。
- `requiresElevation`。
- `risks`。
- `canApply`。
- `createdAt`、`expiresAt`。
- `status`：`draft | applying | applied | failed | expired`。

Plan 不由前端拼装。前端动作请求只提供受限意图，后端根据 Adapter、当前快照和渠道生成完整 Plan。

### CommandSpec

- `executable`：Adapter 白名单中的绝对路径。
- `args`：分离后的参数数组。
- `environmentPolicy`：继承、删除和固定覆盖的环境变量集合。
- `workingDirectory`：固定安全目录，不使用浏览器传入路径。
- `timeout`。
- `requiresElevation`。
- `redactionRules`。

`CommandSpec` 禁止包含 shell 源码。执行使用 Go `exec.CommandContext` 等价能力，不调用 `sh -c`、`bash -c` 或由前端提交的命令字符串。

### ToolOperation

- `id`、`planId`、`toolId`、`action`。
- `status`：`queued | running | awaiting_authorization | verifying | succeeded | failed | cancelled`。
- `startedAt`、`completedAt`。
- `beforeSnapshot`、`afterSnapshot`。
- `events`。
- `failure`。
- `compensationAttempted`、`compensationSucceeded`。

前端展示经过脱敏的事件和错误。原始 stdout/stderr 不直接返回，也不持久化 Secret、认证信息或完整环境变量。

## Adapter 边界

```go
type ToolAdapter interface {
    Definition() ToolDefinition
    Detect(ctx context.Context) (ToolSnapshot, error)
    ResolveLatest(ctx context.Context, snapshot ToolSnapshot) (VersionResult, error)
    BuildPlan(ctx context.Context, action ToolAction, request ToolActionRequest, snapshot ToolSnapshot) (ToolPlan, error)
    Verify(ctx context.Context, plan ToolPlan) (ToolSnapshot, error)
}
```

Adapter 负责工具事实和渠道命令，不负责 HTTP、SQLite 或 Vue 文案。

每个启用的渠道定义必须同时包含 `sourceURL`、`verifiedAt`、包标识、版本参数规则，以及安装、更新、修复、卸载命令构建器。缺少任一项时，该渠道不得出现在 `supportedChannels`。这些事实进入 Adapter 契约测试，不能只写在注释或页面文案中。

### Codex Adapter

- 通过受控 PATH 查找、已保存安装收据和真实路径识别 Codex。
- 运行版本命令并解析规范化版本。
- 支持实现时已由官方文档验证的 npm、Homebrew 或官方渠道。
- 更新优先使用检测到的原渠道；渠道未知时不自动更新或卸载。

### Claude Code Adapter

- 通过受控 PATH、已保存安装收据和真实路径识别 Claude Code。
- 运行版本命令并解析规范化版本。
- 支持实现时已由官方文档验证的 npm、Homebrew 或官方安装渠道。
- 不根据路径字符串猜测安装渠道；无法证明时返回 `channel_unknown`。

### Cursor Detector

- 检测平台标准应用目录和可执行文件。
- 读取应用版本和资产目录状态。
- `managementMode=detect_only`，`BuildPlan` 永远拒绝写操作。

## 安装渠道识别

按以下证据优先级判定：

1. Skill King 成功安装后保存的安装收据。
2. 包管理器提供的包所有权查询结果。
3. 可执行文件软连接最终指向包管理器管理目录，且包管理器查询能确认对应包。
4. 仅有路径特征但无所有权证据时，渠道保持 `unknown`。

安装收据保存：工具、渠道、安装范围、请求版本、实际版本、可执行路径、操作 ID 和时间。收据不是安装事实的唯一来源；每次展示前仍执行真实检测。

不得仅凭 `/opt/homebrew/bin`、`/usr/local/bin` 或 npm 常见目录推断渠道。

## 版本查询

- 当前版本来自工具自身版本命令或桌面应用元数据。
- 最新版本来自已确认渠道的官方包元数据。
- 最新版本结果缓存 15 分钟，手动“重新检测”可以绕过缓存。
- 网络不可用时保留当前版本，`updateState=check_failed`；不得把缓存版本冒充刚查询结果。
- 有未过期缓存时可显示“上次检查结果”和时间，但必须标注不是实时结果。
- 版本比较使用语义化版本解析；无法规范化时只展示原字符串，不判断可更新。

## 操作流程

### 重新检测

```text
request scan
  -> parallel detect each tool
  -> identify channel and scope
  -> resolve current version
  -> optionally resolve latest version
  -> read asset counts
  -> persist snapshot
  -> return partial-success result
```

单个工具失败不得丢弃其他工具结果。页面显示对应诊断和“重新检测”。

### 一键安装

```text
click Install
  -> POST install action
  -> detect fresh snapshot
  -> choose verified recommended channel
  -> resolve latest stable version
  -> build and persist ToolPlan
  -> create ToolOperation
  -> acquire tool/channel lock
  -> execute command, elevate when required
  -> verify executable and exact version
  -> rescan asset directories
  -> persist receipt and final snapshot
  -> complete operation
```

- 主按钮安装默认稳定版，无确认弹窗。
- 指定版本位于“管理”界面的高级操作中；用户选择版本后点击安装即执行。
- 没有任何可用且已验证渠道时，返回 `install_channel_unavailable`，不得退化为展示未经验证命令。

### 一键更新

```text
click Update
  -> POST update action
  -> fresh detect and latest-version check
  -> select original verified channel and scope
  -> build/persist plan and operation
  -> execute immediately
  -> verify target version
  -> rescan tool and assets
```

- 无确认弹窗。
- 已是最新版本时返回成功的幂等结果，不执行包管理器写命令。
- 渠道未知时拒绝自动更新，提示用户进入修复流程识别或重新选择渠道。
- 更新前记录精确旧版本。更新失败后，若 Adapter 和渠道支持精确版本安装，自动尝试恢复旧版本；否则只复检并报告真实状态，不宣称已回滚。

### 修复

- 适用于路径失效、版本命令失败、安装收据与实际状态不一致。
- 默认使用已确认的原渠道重新安装当前版本；当前版本无法识别时使用最新稳定版。
- 修复属于写操作，点击后立即执行，不增加确认弹窗。
- 渠道未知时，管理界面要求用户选择一个已验证渠道；选择并点击修复即执行。

### 卸载

```text
click Uninstall
  -> open frontend AlertDialog
  -> explain program removal and retained data
  -> user confirms
  -> POST uninstall action
  -> build/persist plan and operation
  -> execute through original channel
  -> verify executable is absent
  -> retain assets and user configuration
  -> complete operation
```

- 确认发生在前端界面，不转交终端。
- 确认文案必须明确默认保留配置和资产。
- 渠道未知时禁止自动卸载，避免删除错误程序或路径。
- 卸载不删除 Skill King 的历史操作和安装收据；收据标记为 inactive。

## 管理员权限

### 行为

- Plan 在执行前判断是否需要管理员权限。
- 普通权限不足时，Operation 进入 `awaiting_authorization`。
- macOS 通过受控 Elevation Broker 触发系统密码或 Touch ID；Linux 使用可用的系统 PolicyKit 机制。
- 用户通过认证后继续同一 Operation。
- 用户取消时返回 `authorization_cancelled`，随后重新检测工具状态。
- 系统不支持图形认证时返回 `authorization_unavailable`，不静默转为终端命令。

### 安全边界

- Elevation Broker 只接收后端生成并持久化的 Plan ID，不接收前端命令字符串。
- 提权前重新读取 Plan，校验所有者、有效期、工具、动作、渠道和命令白名单。
- 提权执行环境删除代理 Secret、API key、认证 token 和非必要 PATH 条目。
- 提权程序不得执行任意脚本路径或任意包名。
- 系统认证弹窗是唯一不可省略的系统交互；应用自身不再增加确认弹窗。

## 并发、幂等与恢复

- 同一工具同一时间只允许一个写 Operation。
- 同一包管理渠道的写操作串行，避免 npm/Homebrew 全局状态竞争。
- 前端每次动作生成 `Idempotency-Key`；相同 key 重试返回原 Operation。
- 页面在 Operation 运行时禁用该工具其他写按钮。
- 后端进程重启后，把无存活执行进程的 `running` Operation 标记为 `failed/interrupted`，重新检测实际状态。
- 包管理器写操作不具备文件系统级原子性。系统只在渠道支持精确版本恢复时执行补偿，不伪造“已回滚”。
- Operation 无论成功、失败、取消或中断，最后都必须执行一次真实检测。

## 执行调度

- 动作 API 持久化 Plan 和 Operation 后，把 Operation 放入进程内有界队列，并立即返回 `202 Accepted`。
- 队列默认最多并行执行两个不同渠道的操作；同一工具或同一渠道仍由锁强制串行。
- 队列满时返回 `tool_operation_queue_full`，不创建无法调度的悬空 Operation。
- Server 正常关闭时停止接收新动作，取消正在执行的 context，等待有限时间后把未完成操作标为 interrupted。
- 本阶段不引入 Redis、外部任务队列或独立守护进程。后端重启后不自动重放写命令，只复检并要求用户重试。

## 命令执行安全

- 只执行 Adapter 编译期或受签名元数据约束的白名单命令。
- 前端不能覆盖 executable、args、环境变量、工作目录和超时。
- 禁止 shell 拼接、管道、重定向、命令替换和用户输入脚本。
- 工具 ID、渠道、版本必须通过枚举和严格版本格式校验。
- stdout/stderr 设置长度上限，超出部分截断。
- 日志应用全局脱敏规则，不记录完整环境变量。
- 每个命令有超时；超时后终止进程组并进入复检。
- 官方安装脚本只有在 Adapter 固定 URL、固定校验策略和明确版本约束时才可启用；首批优先包管理器或官方二进制渠道。

## 数据持久化

新增独立 SQLite 表：

- `tool_snapshots`：每个工具的最新真实快照。
- `tool_install_receipts`：Skill King 成功执行产生的安装收据。
- `tool_plans`：内部执行计划和状态。
- `tool_operations`：操作主记录。
- `tool_operation_events`：脱敏进度与结果事件。
- `tool_idempotency_keys`：动作幂等映射。

不修改现有 Skill `plans`、`operations`、`operation_events` 表语义。公共数据库连接和迁移入口可以复用。

## API 契约

所有路径继续由服务器挂载在 `/api` 下；OpenAPI 文档使用无 `/api` 前缀的路径。

### 查询

- `GET /tools`
  - 返回工具列表、摘要计数和 active operation。
- `GET /tools/{toolId}`
  - 返回完整快照、支持动作、渠道、安装收据摘要和最近 Operation。
- `POST /tools/scan`
  - 立即执行只读检测；支持 `refreshVersions=true`。
- `GET /tool-operations?toolId=&status=&limit=&cursor=`
  - 返回操作历史。
- `GET /tool-operations/{operationId}`
  - 返回单次操作、脱敏事件和最终快照。

### 动作

- `POST /tools/{toolId}/actions/install`
- `POST /tools/{toolId}/actions/update`
- `POST /tools/{toolId}/actions/repair`
- `POST /tools/{toolId}/actions/uninstall`

动作请求示例：

```json
{
  "version": "stable",
  "channel": "auto"
}
```

`version` 允许 `stable` 或严格版本号；`channel` 允许 `auto` 或该 Adapter 声明的渠道。更新和卸载默认忽略前端渠道选择，优先使用已确认原渠道。

成功创建操作返回 `202 Accepted`：

```json
{
  "operationId": "tool-op-...",
  "toolId": "codex",
  "action": "update",
  "status": "queued"
}
```

请求必须携带 `Idempotency-Key`。服务端不在动作 HTTP 请求中等待包管理器执行完成。

### 错误码

- `tool_not_found`。
- `action_not_supported`。
- `tool_operation_conflict`。
- `tool_operation_queue_full`。
- `install_channel_unavailable`。
- `install_channel_unknown`。
- `version_unavailable`。
- `invalid_version`。
- `authorization_cancelled`。
- `authorization_unavailable`。
- `command_timeout`。
- `command_failed`。
- `verification_failed`。
- `operation_interrupted`。

错误继续使用现有 `{ "error": { "code", "message", "detail" } }` envelope。

## 前端组件设计

```text
ToolsPage
├── ToolPageHeader
├── ToolSearchField
├── ToolEntityList
│   └── ToolEntityRow
│       ├── ToolStatusSummary
│       └── ToolPrimaryAction
├── ToolManageDialog
├── ToolUninstallDialog
└── ToolOperationStatus
```

### 组件职责

- `ToolsPage`：组合页面、查询、搜索、选中工具和动作 mutation；不保存工具 mock。
- `ToolPageHeader`：显示真实摘要数量和重新检测按钮。
- `ToolSearchField`：只管理搜索输入。
- `ToolEntityList`：纯展示列表和空状态，通过 typed emits 上报操作。
- `ToolEntityRow`：展示版本、路径、渠道、资产数和当前进度；不直接请求 API。
- `ToolPrimaryAction`：根据服务端 `supportedActions` 显示安装、更新或管理。
- `ToolManageDialog`：展示详情、指定版本安装、检查更新、修复、官方文档和卸载入口。
- `ToolUninstallDialog`：使用 `AlertDialog`，只负责确认卸载意图。
- `ToolOperationStatus`：展示运行状态、系统认证等待、结果和可重试错误。
- `tools/api.ts`：封装生成类型的请求。
- `tools/queries.ts`：TanStack Vue Query 列表、详情、扫描和 Operation 轮询。
- `tools/mutations.ts`：安装、更新、修复、卸载 mutation 与 query invalidation。
- `tools/mappers.ts`：把三轴后端状态映射为页面 badge、主操作和提示，不在模板堆积状态判断。

### 数据流

```text
GET /tools
  -> useToolsQuery
  -> mapper derives visible status/actions
  -> rows render

click action
  -> mutation with Idempotency-Key
  -> receive operationId
  -> poll operation every 1 second while active
  -> update row progress
  -> on terminal state invalidate tools/detail/overview/operations
```

MVP 使用轮询，不增加 WebSocket 或 SSE。页面隐藏后降低轮询频率；Operation 终态后停止轮询。

## 页面交互

### 页面加载

- 首次加载显示与工具行结构匹配的 Skeleton。
- 请求失败显示页面级错误和重试，不回退静态 mock。
- 没有工具定义属于服务异常，不显示“0 个工具”的误导空状态。

### 重新检测

- 页面提供“重新检测”。
- 执行期间按钮显示 loading，现有列表保持可见。
- 单个工具失败只在该行显示诊断。

### 安装

- 未安装且支持管理：主按钮显示“安装”。
- 点击后立即执行；按钮变为 spinner + “安装中”。
- 需要权限时显示“等待系统授权”，同时系统弹出认证。
- 成功后行内状态变为“已安装”，刷新版本、路径和资产数。

### 更新

- 有新版本：主按钮显示“更新”。
- 点击后立即执行；按钮变为 spinner + “更新中”。
- 成功显示短 Toast，并刷新当前版本。
- 失败保留真实复检状态，显示“重试”和“查看详情”。

### 管理

- 已安装且无更新：主按钮显示“管理”。
- 管理弹窗展示当前版本、最新版本、渠道、路径、范围、最后检测时间、资产统计和最近操作。
- 高级区域提供指定版本安装和修复。
- Cursor 管理弹窗只展示检测信息、资产入口和官方文档。

### 卸载

- 管理弹窗中的卸载按钮打开 `AlertDialog`。
- 弹窗明确说明：卸载程序；默认保留 Skill、MCP、Slash Command、Plugin、用户配置和 Skill King 数据。
- 用户确认后关闭确认弹窗并进入行内卸载进度。
- 卸载成功后状态变为“未安装”。

### 权限和异常

- `awaiting_authorization`：显示“等待系统授权”。
- 用户取消系统认证：显示“已取消授权”，允许重试。
- 渠道未知：隐藏更新和卸载主操作，管理弹窗显示渠道修复入口。
- 路径异常：主操作显示“修复”。
- 版本查询失败：仍展示已安装状态和当前版本，不误显示“已是最新”。
- 正在执行时刷新页面：根据 `activeOperation` 恢复进度，不重复提交动作。

## 查询失效规则

操作终态后失效：

- `queryKeys.tools.lists()`。
- `queryKeys.tools.detail(toolId)`。
- `queryKeys.toolOperations.*`。
- `queryKeys.overview.all`。
- 受影响工具对应的 Skill/MCP/Slash Command/Plugin 统计查询。

重新检测成功后只失效工具列表、详情和 overview；不无条件刷新所有资产详情。

## 测试策略

### Go 领域测试

- 三轴状态组合和页面状态映射所需事实。
- 支持动作计算。
- 渠道证据优先级。
- 版本格式和比较。
- ToolPlan 只能由 Adapter 白名单构建。
- Cursor 拒绝所有写 Plan。

### Adapter 测试

- 使用临时 PATH 和伪造可执行文件，不依赖开发机真实安装。
- 覆盖未安装、健康安装、软连接、断链、版本解析失败和渠道未知。
- 使用 fake package-manager 输出测试包所有权和最新版本解析。
- 每个官方渠道的 package ID、参数顺序和版本约束必须有契约测试。

### Executor 测试

- 参数数组原样执行，不经过 shell。
- 环境变量清理和日志脱敏。
- 超时、取消、进程组终止。
- stdout/stderr 截断。
- 同工具锁、同渠道锁和幂等 key。
- 提权 Broker 拒绝过期、被修改或非白名单 Plan。

### Store 与恢复测试

- ToolPlan、ToolOperation、事件和收据 round-trip。
- 后端重启恢复 interrupted Operation。
- 成功、失败、认证取消和补偿结果持久化。
- Skill 现有表和 API 无迁移回归。

### HTTP 测试

- 列表、详情、扫描、动作创建和 Operation 查询。
- `202 Accepted`、幂等重试和并发冲突。
- 不支持动作、渠道未知、非法版本和权限错误。
- 验证前端无法提交 executable 或 args。

### Vue 测试

- loading、error、partial failure 和真实空状态。
- install/update/manage/repair 主操作映射。
- 安装、更新点击后无确认弹窗并立即发起 mutation。
- 卸载必须经过 `AlertDialog`，取消不调用 API。
- `awaiting_authorization`、失败重试和刷新恢复。
- Operation 终态后的 query invalidation。

### E2E

- 使用隔离 HOME、数据目录和 fake npm/Homebrew 二进制启动真实 Go Server。
- 验证检测 -> 安装 -> 更新 -> 修复 -> 卸载完整流程。
- 验证卸载保留配置和资产 fixture。
- 验证重复点击和请求重试只产生一个 Operation。
- CI 不修改机器真实全局包。
- macOS 系统认证做发布前人工验收和受控集成测试；CI 使用 fake Elevation Broker 验证状态机。

## 分阶段交付

### 阶段 1：真实检测和页面接入

- Tool 领域模型、Registry 和三个 Adapter 的只读检测。
- `GET /tools`、`GET /tools/{id}`、`POST /tools/scan`。
- 当前版本、路径、渠道、资产数和诊断。
- Vue Query 接入，删除 `ToolsPage.vue` 静态工具数据。
- 页面 loading、错误、重新检测和只读管理详情。

完成标准：页面所有工具状态来自后端；断网仍能展示本机事实；无 mock 回退。

### 阶段 2：版本查询和一键安装/更新

- 最新版本 Resolver 和缓存。
- ToolPlan、Executor、Operation Store、幂等和锁。
- Codex、Claude Code 已验证渠道的安装和更新。
- 前端一键操作、行内进度和 Operation 轮询。

完成标准：隔离 E2E 中一次点击完成安装或更新；重复请求不重复执行。

### 阶段 3：修复、卸载和管理员权限

- 修复 Plan。
- 前端卸载确认弹窗和后端卸载。
- Elevation Broker 和系统认证状态。
- 补偿、重启恢复和完整审计。

完成标准：卸载默认保留配置与资产；权限取消、命令失败和中断后均能展示真实复检状态。

### 阶段 4：收口

- Overview 使用真实工具统计。
- 全量单元、集成、E2E、Axe、Light/Dark 和响应式验证。
- 删除遗留静态工具状态和无行为按钮。
- 更新 OpenAPI、DOCS 导航和用户文档。

## 验收标准

- AC-F16-01：能真实检测 Codex CLI、Claude Code CLI 和 Cursor。
- AC-F16-02：显示当前版本、路径、渠道、范围、健康状态和最后检测时间。
- AC-F16-03：Codex CLI、Claude Code CLI 未安装时，一次点击开始安装默认稳定版。
- AC-F16-04：有更新时，一次点击沿原渠道开始更新，无应用内二次确认。
- AC-F16-05：安装或更新需要管理员权限时，直接触发系统认证并正确恢复 Operation 状态。
- AC-F16-06：卸载必须先显示前端确认弹窗；确认后自动执行，不要求用户打开终端。
- AC-F16-07：卸载默认保留全部资产、用户配置和 Skill King 数据。
- AC-F16-08：Cursor 只提供检测和资产入口，不显示安装、更新、修复或卸载操作。
- AC-F16-09：渠道未知时不自动更新或卸载，页面提供明确修复入口。
- AC-F16-10：操作失败、取消或中断后执行真实复检，不显示伪成功或伪回滚。
- AC-F16-11：前端不能提交或执行任意命令。
- AC-F16-12：所有操作有脱敏 Operation 记录；刷新页面后可恢复进行中状态。
- AC-F16-13：首页和 AI 工具页统计来自同一后端事实，不再使用固定数字。
- AC-F16-14：隔离 E2E 不修改开发机或 CI 机器真实全局包。

## 非目标

- 不在本次重构现有 Skill Plan/Operation。
- 不把 AI CLI 放入扩展商城。
- 不自动安装或卸载 Cursor 等桌面应用。
- 不执行未经 Adapter 验证的包管理器命令。
- 不提供通用终端、任意脚本或自定义命令输入框。
- 不默认清理工具配置、缓存或扩展资产。
- 不在用户未点击操作时后台自动更新工具。
- 不在本阶段支持 Windows 提权和安装。
