# Skill 纵向闭环设计

## 目标

第五步建立第一个真实业务闭环：发现本机 Skill，区分 Skill King 已管理资产与待确认候选项，展示真实详情和 Harness 位置，并通过可审阅 Plan 安全完成采纳、绑定、解绑、备份和审计。

## 范围

### P0 Harness

- Codex
- Claude Code
- Cursor

OpenCode 与 OpenClaw 保留在 UI 能力矩阵中，但第五步不扫描、不写入，只返回 `deferred`。

### P0 作用域

- USER：默认扫描。
- REPO：仅扫描用户显式提交的 `$REPO_ROOT` 与 `$CWD`。
- ADMIN / SYSTEM：Codex 只读展示能力，不采纳、不绑定。

CLI 启动目录不得自动成为项目扫描目标。

## 产品语义

### 使用中

已经进入 `<SK_DATA>/shared/skills/<name>/` 的 Skill King 受管 Skill。无论当前是全部启用、部分启用或全部关闭，都属于“使用中”资产页；绑定状态由页面筛选和 Harness 面板表达。

### 待确认

在 Harness、项目或导入目录中发现，但尚未采纳、忽略或识别为 Plugin Component 的 Skill 候选项。

漂移、冲突和间接发现不会把已管理 Skill 移到“待确认”；它们继续留在“使用中”，由绑定状态和页面筛选表达。

### Plugin Component

先识别 Plugin Package 与其 Skill 所有权，再扫描独立 Skill。Plugin Component 可以展示在 Skill 页面，但不能创建独立采纳记录；更新、删除和生命周期操作返回所属 Plugin。

Plugin cache 或 Marketplace checkout 不等于已安装。ownership snapshot 使用 `catalog | cached | installed` 三种证据状态；只有 `installed` 可以影响 active availability。

- Codex：只解析 `.codex-plugin/plugin.json` 中显式 `skills` 相对路径；不猜测省略字段后的默认目录。
- Claude Code：strict Plugin 可识别默认 `skills/*/SKILL.md`；Marketplace 的 `strict:false + skills[]` 只作为 catalog 证据。
- Cursor：Plugin 安装索引和 manifest 契约未公开，第五步不建立 Plugin ownership claim，只返回 `plugin_contract_unpublished` 诊断。
- 所有组件路径必须位于 package root 内；拒绝绝对路径、父目录逃逸和解析后逃出根目录的软连接。

## 路径契约

路径事实以 [`harness-official-configuration-paths.md`](../../reference/harness-official-configuration-paths.md) 为准。

| Harness | USER 直接目标 | USER 兼容发现 | REPO 直接目标 |
|---|---|---|---|
| Codex | `$HOME/.agents/skills` | 无 | `$REPO_ROOT/.agents/skills` 到 `$CWD/.agents/skills` |
| Claude Code | `$HOME/.claude/skills` | 无 | 用户选定层级的 `.claude/skills` |
| Cursor | `$HOME/.cursor/skills` | `$HOME/.agents/skills`、`$HOME/.claude/skills`、`$HOME/.codex/skills` | `.cursor/skills`；兼容 `.agents/skills`、`.claude/skills`、`.codex/skills` |

Skill King 规范源固定为 `<SK_DATA>/shared/skills/<name>/`。扫描结果必须返回后端解析后的真实绝对路径，同时保留逻辑作用域和路径模板，前端不得硬编码操作系统用户名。

## 领域模型

### SkillAsset

- `id`：稳定 ID。
- `name`、`description`、`version`：来自 `SKILL.md` frontmatter。
- `workflowState`：`in_use | needs_review | ignored`。
- `managementState`：`managed | candidate | plugin_component`。
- `source`：规范源、外部目录或所属 Plugin。
- `document`：`SKILL.md` 原文和解析状态。
- `locations`：所有物理位置与 Harness 发现关系。
- `bindings`：每个 Harness 和作用域的有效状态。

### PhysicalLocation

- `path`、`realPath`。
- `entryType`：`directory | symlink | broken_symlink`。
- `contentHash`。

### DiscoveryObservation

- `physicalLocationId`：关联唯一物理位置。
- `scope`：`user | repo | admin | system`。
- `harness`：canonical 与 Plugin ownership observation 可为空。
- `relation`：`direct | compatible | canonical | plugin_owned`。

### AvailabilityState

- `direct`：从该 Harness 专属目标发现。
- `indirect`：仅从该 Harness 的兼容目录发现。
- `none`：该 Harness 当前无法发现。

Availability 只回答 Harness 是否能发现资产，不表达冲突、所有权或当前版本能力。

### BindingState

- `direct_enabled`：存在受管直接绑定。
- `disabled`：不存在受管直接绑定；仍可能通过兼容目录间接可用。
- `drifted`：受管目标与规范源内容或链接目标不同。
- `conflict`：目标被真实目录、其他软连接或同名来源占用。
- `plugin_provided`：生命周期归 Plugin。
- `deferred`：当前版本不写入。

`AvailabilityState` 与 `BindingState` 必须同时保留。例如 Plugin Component 可以同时是 `availability=direct` 与 `bindingState=plugin_provided`。同一物理目录只能形成一个资产来源，但可以产生多个 Harness 发现关系。

## 后端边界

```text
HTTP handler
    -> app/skills Service
        -> harness Registry / Scanner
        -> store Manifest / Backup / Audit
        -> domain models
```

- `domain`：纯类型和状态归并规则，不依赖文件系统或 HTTP。
- `harness`：定义各 Harness 扫描根、直接/兼容关系和目标路径。
- `app/skills`：编排 Plugin ownership、物理扫描、归并、采纳和 Plan。
- `store`：规范库存、manifest、backup、SQLite audit、原子写。
- `httpserver`：参数校验和 DTO 转换，不放扫描逻辑。

## 扫描流程

```text
resolve explicit context
  -> scan Skill King Plugin ownership
  -> scan canonical Skill inventory
  -> build unique physical roots
  -> inspect SKILL.md and symlink metadata
  -> attach direct/compatible Harness observations
  -> deduplicate by real path and content identity
  -> calculate managed/candidate/plugin ownership
  -> calculate effective binding states
  -> return snapshot
```

扫描只读。目录不存在、权限不足、无效 frontmatter、断链分别返回可展示诊断；单个目录失败不能丢弃其他扫描结果。

## API

### 查询

- `GET /api/skills?view=managed|review`
  返回来源分组、Skill 摘要、绑定状态和扫描诊断。
- `GET /api/skills/{id}`
  返回文档、全部 Harness 状态、规范源位置和实际位置。
- `POST /api/skills/scan`
  请求体可带显式项目上下文；重新扫描并返回新快照。

### 计划与执行

- `POST /api/skills/{id}/plans/adopt`
- `POST /api/skills/{id}/plans/bind`
- `POST /api/skills/{id}/plans/unbind`
- `GET /api/plans/{id}`
- `POST /api/plans/{id}/apply`

Plan 返回动作、源、目标、风险、冲突、预期 hash 和是否允许执行。API 不提供绕过 Plan 的直接写入端点。

## 写入安全链

```text
scan -> plan -> review -> lock -> backup -> apply -> rescan -> audit
```

### Adopt

1. 验证候选项仍与扫描 hash 一致。
2. 备份原 USER Harness Skill 目录、canonical 目标和资产 manifest。
3. 将完整 Skill 目录复制到 `<SK_DATA>/shared/skills/<name>/` 的同级临时目录。
4. 校验复制结果后原子改名为规范源。
5. 若候选项来自 USER 直接 Harness 目录，将原真实目录或旧软连接移入同目录临时暂存区。
6. 在原 Harness 路径创建指向规范源的受管目录软连接。
7. 写入 Skill 与 Binding ownership，复扫并验证 canonical hash、软连接和 manifest。
8. 任一步失败都恢复原 Harness 目录、canonical 目标和 manifest，并记录回滚审计。

普通导入目录只复制，不替换导入目录。REPO、ADMIN、SYSTEM 和 Plugin Component 不执行 USER 自动接管。

若 USER Harness 路径原本指向其他管理器的共享源，只替换 Harness 软连接；外部管理器真实源和 manifest 不自动删除，后续通过单独的旧管理器清理 Plan 处理。

### Bind

1. 目标不存在才创建目录软连接。
2. 同源受管链接视为幂等。
3. 真实目录、断链、异源链接返回冲突。
4. Cursor 软连接能力在自动化测试和发布平台实测通过前不得标成官方承诺。

### Unbind

只删除 ownership manifest 能证明属于当前资产的软连接。不能跟随删除规范源，不能删除兼容目录中由其他 Harness 拥有的来源。

### Backup 与 Audit

- 写入前把受影响目标和 manifest 保存到 `<SK_DATA>/backups/<operation-id>/`。
- SQLite 保存 operation、event、结果和时间；不保存 Secret。
- apply 失败时恢复备份，再次扫描并记录失败状态。

## 前端接入

- `SkillWorkspace.vue` 保留页面组合职责。
- 新增 `features/assets/skills/api.ts` 与查询 composable。
- 列表、详情、骨架屏和弹窗视觉保持不变。
- `SkillLocationsPanel` 只消费 API 路径，不生成路径。
- `SkillHarnessPanel` 同时消费 `AvailabilityState` 与 `BindingState`，不再用 `harnesses.includes()` 推断。
- 重新扫描、采纳、绑定和解绑使用 mutation；成功后失效 Skill 与 overview query。
- API 失败显示现有错误/Toast 组件，不回退到 mock 数据。

### 组件职责

- `SkillWorkspace`：列表 query、筛选、选择项和 mutation 编排；不渲染详情内部区块。
- `SkillSourceGroup`：纯展示来源和 Skill 摘要，通过 emit 上报选择与动作。
- `SkillDetailDialog`：组合 loading、document、Harness、locations 和 footer；打开时消费独立 detail query。
- `SkillHarnessPanel`：展示 availability/binding 双轴状态，通过 emit 请求生成 bind/unbind Plan。
- `SkillLocationsPanel`：展示 API 返回的 canonical/physical/target 路径，不自行拼接路径。
- `ImportSkillDialog`、`SkillRemoveDialog`：只收集用户意图并展示 Plan 结果，不直接修改资产数组。
- `skills/queries.ts`：集中 TanStack Vue Query keys、queries 和 mutations；成功后失效 Skill 与 overview query。

## 测试策略

### Go

- 所有文件系统测试使用临时 `$HOME`、`<SK_DATA>`、`$REPO_ROOT`、`$CWD`。
- 覆盖真实目录、正确软连接、异源软连接、断链、重复兼容发现、无效 `SKILL.md`、权限诊断。
- 验证 Plugin ownership 在独立扫描前生效。
- 验证未显式提交项目上下文时不扫描进程 CWD。
- 验证 Plan hash 变化后拒绝 apply。
- 验证 backup、原子写、失败恢复和 audit。
- HTTP 使用 `httptest`，校验 DTO、状态码和错误 envelope。

### Vue

- API adapter 映射测试。
- managed/review、availability direct/indirect/none 与 binding conflict/drifted/plugin/deferred 组合状态渲染测试。
- 列表加载、详情骨架、错误、空状态测试。
- Plan review 与 apply mutation 测试。

### E2E

- 使用隔离数据目录启动真实 Go Server。
- 扫描 fixture HOME，打开 Skill 详情。
- 采纳候选 Skill，确认规范源创建。
- 创建绑定，再解绑，确认源未删除且审计可查。

## 并行边界

可以并行：

- 现有 Go 基线测试。
- 领域模型与只读扫描核心。
- OpenAPI schema 与前端 DTO adapter。
- 独立的 manifest、backup、audit store。

必须串行：

- API handler 依赖应用服务接口定稿。
- 前端真实接入依赖 OpenAPI DTO 定稿。
- Plan/apply 依赖扫描快照、ownership 和 hash 规则。
- E2E 依赖读写闭环完成。

## 非目标

- 不管理 OpenCode、OpenClaw。
- 不写 Instruction、Rule、MCP 或 Slash Command。
- 不实现 Plugin 安装、更新或卸载。
- 不因启动目录自动扫描或写入项目。
- 不提供绕过 Plan 的快速写入。
