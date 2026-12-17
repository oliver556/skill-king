# Skill 来源证据与仓库分组设计

## 目标

Skill King 扫描本地 Skill 时，分别回答两个问题：

1. 哪些 Harness 当前能够发现该 Skill。
2. 该 Skill 原始来自哪个仓库、分支和仓库子目录。

软链接只作为 Harness 可发现性证据，不作为仓库来源证据。来源能够确认时，同一仓库发布的多个 Skill 按仓库分组，并提供仓库主页和 Skill 仓库目录链接；来源不能确认时明确显示“本地来源未知”，不得按名称猜测。

## 当前问题

- 外部候选项按真实本地目录创建 `SkillSource`，导致同一仓库的多个 Skill 被拆成多个来源组。
- `SkillSource.path` 同时承担本地定位和用户可见来源，页面重复展示绝对路径。
- 扫描到 Harness 软链接后，候选项也被展示为 Skill King 已启用，混淆外部可发现与 Skill King 受管绑定。
- 详情页缺少仓库 URL 和仓库内 Skill URL，现有来源按钮仅显示 Toast，没有真实导航。

## 参考实现结论

Skill Manager 不会从任意软链接自动推导 GitHub 仓库。它使用两类来源证据：

- `SKILL.md` 中的 `source_kind` 与 `source_locator`。
- 安装或接管时写入自身 manifest 的 `sourceLocator`、`sourceRef` 与 `sourcePath`。

CC Switch 也会在自己的 SQLite 或备份元数据中保存 `repo_owner`、`repo_name`、`repo_branch`、`readme_url` 和 `content_hash`。这些信息属于来源证据，不属于软链接自身。

Skill King 采用同样的原则，但把不同格式统一到自己的领域模型中。

## 产品语义

### 外部可发现

候选 Skill 尚未被 Skill King 接管，但某个 Harness 能通过真实目录或软链接发现它。

- Harness 标记使用黄色。
- 不计入 Skill King 启用覆盖数。
- 列表覆盖数显示 `0/5`，而不是 `1/5`。
- 详情页可以说明“外部可发现”，但不能提供 Skill King 的启用或停用操作。

### Skill King 已启用

只有 Skill King ownership manifest 能证明该 Binding 属于当前受管 Skill 时，Harness 才使用绿色并计入覆盖数。

### 来源未知

没有可信来源证据时：

- 来源名称显示“本地来源未知”。
- 不生成仓库链接。
- 不把名称相似或内容相似当成仓库归属事实。
- 仍可进入接管 Plan；接管后在 Skill King manifest 中记录来源未知状态。

## 来源证据模型

新增标准化来源描述：

```text
SourceProvenance
  kind: github | git | plugin | local_unknown
  repositoryId: github:owner/repo
  repositoryLabel: owner/repo
  repositoryUrl: https://github.com/owner/repo
  revision: main | tag | commit | unknown
  sourcePath: skills/engineering/grill-with-docs
  sourceUrl: https://github.com/owner/repo/tree/main/...
  evidenceKind: skill_metadata | git_remote | plugin_manifest | manager_metadata | skill_king_manifest
  evidencePath: 本地证据文件路径，仅后端诊断使用
  confidence: authoritative | derived
```

`repositoryId` 是仓库分组键。`sourcePath` 属于具体 Skill，不能放在仓库级来源组上。

## 来源适配器链

扫描每个去重后的物理 Skill 时，按以下顺序解析来源：

1. **Skill King manifest**：已接管资产的最高优先级来源。
2. **Skill 内嵌元数据**：解析 `source_kind`、`source_locator`，并兼容明确的 `repository`、`github` 字段。
3. **Git 工作树**：若真实目录位于 Git worktree 内，读取 remote、revision 和相对路径。
4. **Plugin manifest**：读取能证明该 Skill 属于当前 Plugin 的 manifest，并使用 Plugin 仓库信息。
5. **外部管理器适配器**：仅当真实路径位于该管理器声明的受管根内时，读取其 manifest、lock 或数据库。
6. **未知来源**：所有适配器均无可信证据时返回 `local_unknown`。

适配器必须返回证据和解析结果，不直接修改扫描资产。扫描器按优先级选择第一个 authoritative 结果；多个 authoritative 结果冲突时返回诊断，不静默覆盖。

### 外部管理器适配器边界

- 不遍历所有应用数据目录。
- 先通过真实路径确认归属，再调用对应适配器。
- 适配器只读。
- 单个适配器失败不能中断其他 Skill 扫描。
- P0 支持 Skill Manager 与 CC Switch；后续新增管理器只增加适配器，不修改归并核心。

## 仓库分组

有 `repositoryId` 的 Skill：

```text
github:mattpocock/skills
  - grill-me
  - grill-with-docs
```

没有 `repositoryId` 的 Skill 保持独立本地来源组。不能把所有未知来源合并为一个组。

仓库组展示：

- 名称：`owner/repo`。
- 主动作：打开仓库主页。
- Skill 数量。
- 不展示本地绝对路径。

## 详情来源链接

来源已确认时展示两个真实链接：

1. 仓库主页，例如 `https://github.com/mattpocock/skills`。
2. Skill 仓库目录，例如 `https://github.com/mattpocock/skills/tree/main/skills/productivity/grill-me`。

第二个链接必须来自 `revision + sourcePath`。缺少精确子目录时只显示仓库主页，不能拼接猜测路径。

两个链接使用浏览器标准外部导航。不得继续用 Toast 模拟成功。

## 页面精简

待确认和使用中列表删除以下绝对路径：

- 来源组标题下的路径。
- Skill 行描述下的重复来源路径。

详情页来源区域只展示仓库链接。物理位置和 Harness 目标路径仍保留在专门的“位置”面板中，供诊断和 Plan review 使用，不在主列表重复展示。

## 接管流程中的来源持久化

创建 Adopt Plan 时，把扫描快照中的 `SourceProvenance` 和证据摘要写入 Plan。Apply 时：

1. 重新校验内容 hash。
2. 重新解析来源证据。
3. 若 authoritative 来源发生变化，Plan 过期并要求重新确认。
4. 复制 Skill 到 Skill King `shared/skills`。
5. 将标准化 provenance 写入 Skill King ownership manifest。
6. 后续扫描优先使用 Skill King manifest，不再依赖原管理器数据。

外部管理器的 manifest、数据库和共享源码仍不删除。

## API 调整

仓库级 `SkillSource` 增加：

- `repositoryId`
- `repositoryLabel`
- `repositoryUrl`
- `provenanceKind`

Skill 摘要和详情增加：

- `sourceRevision`
- `sourcePath`
- `sourceUrl`
- `sourceEvidenceKind`
- `externallyAvailableHarnesses`

现有 `PhysicalLocation.path`、`Binding.targetPath` 继续承载本地路径，不再复用为用户可见仓库来源。

## Harness 状态计算

后端保留两个独立事实：

- `AvailabilityState`：Harness 是否能发现 Skill。
- `BindingState`：该位置是否由 Skill King 管理。

前端状态：

```text
candidate + availability != none
  -> external_available，黄色，不计覆盖数

managed + bindingState == direct_enabled
  -> enabled，绿色，计入覆盖数

managed + availability != none + 非受管 Binding
  -> conflict 或 available，按后端状态展示，不计覆盖数
```

候选项不能通过前端映射被转换成绿色 `enabled`。

## 本地威胁模型

- 外部来源证据按“不可信格式、可信本机账户”处理。适配器必须限制文件类型、大小、路径边界、查询时间和结果数量，并拒绝扫描开始时已存在的 symlink、FIFO、device 与越界路径。
- 不防御拥有当前用户文件系统写权限的并发恶意进程在校验与 SQLite 打开之间反复替换并恢复同一路径 inode。该攻击者已经能修改 Skill King、外部管理器和 Harness 配置；为此引入平台专属 `openat/O_NOFOLLOW` 或自定义 SQLite VFS 不属于本阶段范围。
- CC Switch 数据库通过 SQLite online backup 生成事务一致、包含 WAL 的私有快照；后续只读查询不再依赖外部数据库继续保持稳定。

## 错误与诊断

- 来源证据文件不可读：`source_evidence_unreadable`。
- 多个权威来源冲突：`source_evidence_conflict`。
- Git remote 不受支持：`source_git_remote_unsupported`。
- 已记录仓库但缺少精确子路径：保留仓库链接，不报扫描错误。
- 外部管理器格式升级或字段缺失：适配器降级为未知来源，并返回 recoverable warning。

诊断不得包含数据库内容或敏感配置，只能包含证据类型和必要路径。

## 测试策略

### Go

- 同一 GitHub 仓库的两个 Skill 合并为一个来源组。
- 不同仓库的同名 Skill 不合并。
- Git worktree 解析 remote、revision 和子路径。
- Skill 内嵌来源优先于派生 Git 信息。
- Skill Manager manifest 与 CC Switch SQLite fixture 能被各自适配器解析。
- 适配器只在真实路径属于对应管理根时运行。
- 来源冲突返回诊断。
- Adopt Plan 固化 provenance；外部证据删除后仍能恢复仓库信息。
- 候选软链接生成 `external_available` 事实，不生成受管 Binding ownership。

### Vue

- 同仓库来源组展示两个 Skill。
- 列表不出现本地绝对路径。
- 仓库和 Skill 目录链接使用真实 `href`。
- 候选外部 Harness 显示黄色，覆盖数为 `0/5`。
- 接管后的受管 Harness 显示绿色并计入覆盖数。
- 来源未知时不渲染仓库链接。

### E2E

- 使用隔离 HOME 创建 CC Switch 和 Skill Manager 来源 fixture。
- 扫描后验证仓库分组、真实链接和外部黄色状态。
- 接管其中一个 Skill，删除外部来源证据后复扫。
- 验证 Skill King manifest 仍能提供仓库和 Skill 子目录链接。

## 非目标

- 不联网按 Skill 名称猜仓库。
- 不建立全局内容 hash 搜索服务。
- 不自动删除外部管理器记录或源码。
- 不把外部管理器的“已启用”状态当成 Skill King ownership。
- 不在本阶段支持任意未知管理器格式。

## 验收标准

- `grill-me` 与 `grill-with-docs` 在待确认页面归入 `mattpocock/skills` 同一组。
- 仓库主页和两个 Skill 的精确 GitHub 目录均可打开。
- 主列表不再展示圈出的本地绝对路径。
- 未接管候选项的 Codex 状态为黄色，覆盖数为 `0/5`。
- 接管后 Codex 状态变为绿色并计入覆盖数。
- 外部来源证据消失后，已接管 Skill 的来源信息仍由 Skill King 自己恢复。
