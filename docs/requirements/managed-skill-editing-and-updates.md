# 受管 Skill 编辑与上游更新需求

> 版本：v1.0 ｜ 状态：有效（专题细则，关联 `REQ-008` / `REQ-009`） ｜ 最后核验：2026-12-17

## 文档定位

本文扩展 [`docs/01-prd.md`](../01-prd.md) 的 Skill 管理需求（`REQ-008`、`REQ-009`），定义 Skill 的编辑资格、上游跟踪、更新发现、三方合并、冲突处理和回滚规则。

本文只讨论已经成为独立 Skill 的资产。仍由 Plugin Installation 所有的 Plugin Component、Harness cache 和尚未接管的外部 Skill 不属于可编辑对象。

## 已确认原则

1. 只有 Skill King 已接管的独立 Skill 才能编辑。
2. 未接管的本地目录、Git 工作区、Harness Skill 和 Plugin Component 只读。
3. Skill King 从 Marketplace 安装的独立 Skill，安装完成后即为受管 Skill，可以编辑。
4. Plugin Component 需要先执行“复制为独立 Skill”，复制成功后才能编辑。
5. 可更新 Skill 被编辑后默认继续跟踪上游，不因首次编辑自动脱离。
6. 更新自动发现、手动应用；任何更新写入都必须经过 Plan。
7. 更新采用 `Base / Local / Incoming` 目录级三方合并。
8. 冲突期间不修改当前运行版本，现有 Harness Binding 继续工作。
9. 受跟踪 Skill 即使上游无新版本，也可显式丢弃本地修改并恢复上游最新内容。
10. 已脱离 Skill 重新接入上游时，使用上游最新内容覆盖 Local，不执行三方合并。

## 术语

### Base

接管、安装或上次成功更新时保存的纯上游快照。Base 不包含用户编辑和合并结果中的本地改动。

### Local

Skill King canonical store 中当前可编辑、可绑定到 Harness 的工作副本。

### Incoming

本次从上游获取并完成基础安全校验的新版本临时快照。

### 上游定位 Upstream Locator

重新定位同一上游 Skill 所需的稳定信息：

- Marketplace：来源、包选择器、版本或 revision。
- GitHub / Git：remote、revision 策略和仓库内相对路径。
- Plugin Component 独立副本：`pluginId + componentPath`，以及可比较的 Plugin 版本或 revision。
- 普通本地目录：默认只保存来源路径作为 provenance，不作为持续更新上游。

## 编辑资格

编辑操作必须满足：

```text
managementState == managed
assetKind == skill
ownership != plugin
```

各来源行为：

| 来源 | 接管前 | 接管后 | 默认上游关系 |
| --- | --- | --- | --- |
| Marketplace / GitHub Skill | 预览或待确认 | 允许编辑 | `tracked` |
| 有稳定 remote 的个人 Git 仓库 | 只读 | 允许编辑 | `tracked` |
| 普通本地文件夹 | 只读 | 允许编辑 | `detached`，来源路径只作 provenance |
| Skill King 内新建 | 不适用 | 允许编辑 | `native` |
| Plugin Component | 只读，由 Plugin 所有 | 复制为独立 Skill 后允许编辑 | `tracked`，按组件路径跟踪 |
| Harness / Plugin cache | 禁止原地编辑 | 必须从可信源接管或复制 | 由实际来源决定 |

接管不会删除或覆盖普通导入目录、个人仓库或外部管理器真实源。接管后 Harness 只使用 Skill King canonical 副本。

## 状态模型

现有 `managementState` 继续表达所有权边界：

```text
candidate | managed | plugin_component
```

受管 Skill 增加两个正交状态：

```text
upstreamState
  tracked | detached | native

customizationState
  clean | modified | conflicted
```

含义：

- `tracked + clean`：Local 与 Base 一致，可以直接采用新上游版本。
- `tracked + modified`：Local 存在用户修改，更新必须三方合并。
- `tracked + conflicted`：已有未解决更新冲突，Local 仍是当前运行版本。
- `detached`：保留来源证据，但不再检查或应用上游更新；来源定位仍完整时可显式重新接入。
- `native`：由 Skill King 创建，无外部上游。

`customizationState` 由 Local 内容 hash 与 Base hash 计算，不依赖编辑器是否曾被打开。

## 逻辑存储

每个受管且可更新 Skill 必须保存：

```text
Local     当前 canonical 工作副本
Base      上次同步的纯上游快照
Metadata  locator、revision、Base hash、Local hash、状态
```

Local 继续使用既有规范路径：

```text
<SK_DATA>/shared/skills/<name>/
```

Base 属于内部快照，不得放入 Local 目录或投放到 Harness。实现可以使用内容寻址存储去重，但必须保证：

- Base 在下一次成功更新前稳定可读。
- Base 能与 Local、Incoming 独立比较。
- 回滚和审计记录能够定位更新前后的快照。

Incoming 只存在于受控临时区或更新缓存，不得直接成为 Harness Binding 目标。

## 统一来源适配

不同来源只负责生成统一的上游快照：

```text
UpstreamSnapshot
  locator
  revision
  contentHash
  directory
```

合并器不得依赖 Marketplace、Git 或 Plugin 的具体协议。

Plugin Component 被复制为独立 Skill 后，原组件仍由 Plugin Installation 管理。独立副本保存 `pluginId + componentPath` 作为上游定位；Plugin 新版本中的对应组件只产生 Incoming，不能直接覆盖独立副本。

## 更新发现

更新采用“自动发现、手动应用”：

1. 启动或用户触发扫描时，适配器检查上游 revision 或内容 hash。
2. 发现变化后标记 `update_available`。
3. 检查更新不得修改 Local、Base、Harness Binding 或 ownership manifest。
4. 用户发起更新时才获取完整 Incoming，并生成更新 Plan。
5. 首版不提供“无冲突时自动应用”设置。

普通本地目录接管后默认不继续作为上游。若目录位于带稳定 remote 的 Git 工作区，可按 Git 来源处理；无稳定 remote 时只保留 provenance。

## 恢复上游与重新接入

`恢复上游最新版` 适用于 `tracked + modified`：

1. 拉取同一上游定位的最新 Incoming。
2. 展示 Local 相对 Incoming 将新增、修改和删除的文件。
3. 明确提示本地内容将被覆盖。
4. 经 Plan 审阅、备份和手动确认后，使用 Incoming 完整替换 Local。
5. 成功后 `Base = Local = Incoming`，状态为 `tracked + clean`。

`重新接入并恢复上游最新版` 适用于保留完整 Upstream Locator 的 `detached`：

1. 使用已保留的 provenance 拉取最新 Incoming。
2. 不执行 Base/Local/Incoming 三方合并，不生成合并冲突选择。
3. 界面仍必须展示将被覆盖的文件；该 diff 只是破坏性操作预览，不参与结果决策。
4. 确认后使用 Incoming 完整替换 Local，并恢复为 `tracked + clean`。
5. 若 Local 已与 Incoming 一致，仍应用 metadata 状态转换，不误判为无操作更新。

脱离上游只改变 `upstreamState`，不改变 Local 内容，也不得把原本 `clean` 的 Skill 误标为 `modified`。
若 provenance 已缺失稳定仓库定位，不显示“重新接入”；后续应走独立的“重新绑定上游来源”流程。

## 三方合并

更新以完整 Skill 目录为单位比较 Base、Local 和 Incoming。

| Base -> Local | Base -> Incoming | 结果 |
| --- | --- | --- |
| 未变化 | 变化 | 采用 Incoming |
| 变化 | 未变化 | 保留 Local |
| 双方新增不同路径 | 双方变化 | 同时保留 |
| 同一文本文件均变化、区块不重叠 | 双方变化 | 自动三方合并 |
| 同一文本文件同一区块变化 | 双方变化 | 冲突 |
| 一方删除、一方修改 | 双方变化 | 冲突 |
| 同一二进制文件双方变化 | 双方变化 | 冲突 |

首版不要求重命名检测；重命名按删除和新增处理。符号链接、不可识别文件类型和越界路径不能直接进入自动合并。

自动合并只生成可审阅结果，不能绕过 Plan。AI 可以后置为冲突解决建议，但不能自动替用户选择或直接写入 Local。

## Plan 与应用

更新必须执行：

```text
Discover -> Fetch Incoming -> Validate -> Three-way diff
-> Plan -> Review -> Backup -> Apply -> Verify -> Audit
```

更新 Plan 至少展示：

- 当前 revision 与目标 revision。
- 新增、修改、删除和冲突文件。
- 自动合并结果。
- 上游删除文件。
- `SKILL.md` 元数据变化。
- 应用后的 `upstreamState` 和 `customizationState`。
- 备份和回滚入口。

Plan 策略语义：

- `merge`：受跟踪 Skill 的正常三方合并更新。
- `accept_upstream`：冲突审阅中明确采用上游。
- `restore_upstream`：受跟踪 Skill 主动丢弃本地修改。
- `keep_local_detach`：保留 Local 并停止跟踪。
- `reconnect_upstream`：已脱离 Skill 重新跟踪，并由最新 Incoming 覆盖 Local。

Apply 前必须重新校验 Base、Local 和 Incoming hash。任何一方变化都使 Plan 过期。

应用成功后：

```text
Base  = 本次 Incoming 的纯上游快照
Local = Incoming 与用户改动的合并结果
```

Local 仍包含用户修改时保持 `modified`；Local 与新 Base 一致时变为 `clean`。

## 冲突处理

发现冲突时：

1. 不修改 Local。
2. 不修改 Base。
3. 不修改 Harness Binding。
4. 当前 Skill 继续按原版本运行。
5. 标记 `customizationState = conflicted`。
6. 保存冲突 Plan 和 Incoming 引用。

用户可以按文件或整体选择：

- 保留本地版本。
- 接受上游版本。
- 手动合并。
- 保留当前版本并脱离上游。

冲突标记不能直接写入正在运行的 `SKILL.md`。Incoming 缓存默认保留 30 天；过期后重新获取上游并重新生成 Plan。

## 编辑保存

编辑保存只允许写入 Local，并必须：

1. 校验编辑开始时的 Local hash，防止覆盖并发外部修改。
2. 对完整 Skill 目录执行结构和路径校验。
3. 生成编辑 Plan，或使用等价的可审阅安全写入流程。
4. 写入前备份，写入后复算 hash 并记录审计。
5. 不修改 Base；通过 Local 与 Base hash 更新 `customizationState`。

保存 Local 不等于更新 Harness Binding。现有软连接 Binding 会立即看到 canonical 内容变化，因此编辑 Plan 必须明确列出所有受影响 Harness。

## 删除已接管 Skill

删除入口只对 `managed` Skill 开放，并必须经过可审阅的 Delete Plan。Apply 时按顺序：

1. 校验 canonical hash、manifest ownership，以及全部受管 Binding 仍是指向 canonical 的软连接。
2. 备份 canonical、ownership manifest 和全部受管 Binding。
3. 删除全部受管 Binding、canonical 目录及对应 manifest 条目。
4. 复扫并校验删除后状态；任一步失败时完整回滚。

删除不影响接管前的普通本地目录、个人 Git 仓库、GitHub 上游、Plugin 源和审计记录。内容寻址的 Base/Snapshot 可能被其他 Skill 共用，首版不随单个 Skill 删除；后续由引用计数 GC 处理。

## 安全边界

- Incoming 按不可信输入处理，限制目录大小、文件数量、单文件大小和允许类型。
- 拒绝路径逃逸、绝对路径成员、越界符号链接、FIFO 和 device。
- 更新前重新执行 Skill 结构校验；安全扫描结果失效并提示重新扫描。
- 不直接修改 Harness cache、Plugin cache、Git 工作区或普通本地来源目录。
- 任一更新失败必须恢复 Local、Base、metadata 和 Binding 的一致状态。

## 非目标

- 未接管 Skill 原地编辑。
- 自动应用上游更新。
- 冲突时自动覆盖本地或上游。
- 首版文件重命名检测。
- 自动向个人 Git 仓库提交或推送修改。
- 把 Plugin Component cache 当作独立 Skill 工作目录。
- 提供通用代码 IDE；Diff 和合并能力只服务 Skill 编辑与更新流程。

## 验收标准

- AC-SU-01：未接管 Skill 和 Plugin Component 不出现可用编辑入口。
- AC-SU-02：Marketplace、Git 和 Plugin 独立副本都能产生统一 UpstreamSnapshot。
- AC-SU-03：普通本地目录接管后默认不继续跟踪原目录。
- AC-SU-04：本地未修改时，上游更新 Plan 能完整采用 Incoming。
- AC-SU-05：双方修改不同文本区块时，Plan 能生成可审阅的自动合并结果。
- AC-SU-06：双方修改同一区块、删除/修改冲突或二进制双改时，更新停止且 Local 不变。
- AC-SU-07：冲突期间现有 Harness 继续使用更新前版本。
- AC-SU-08：更新成功后 Base 保存纯 Incoming，Local 保存合并结果。
- AC-SU-09：更新发现不写入，更新应用必须手动确认 Plan。
- AC-SU-10：Apply 前任一快照变化会使 Plan 失效。
- AC-SU-11：更新失败能够回滚 Local、Base、metadata 和 Binding。
- AC-SU-12：用户可以将受管 Skill 脱离上游，之后不再收到该上游更新。
- AC-SU-13：`tracked + modified` 即使上游无新变更，也可预览并用最新 Incoming 完整恢复。
- AC-SU-14：保留完整来源的 `detached` Skill 可重新接入；成功后内容等于最新 Incoming，状态为 `tracked + clean`。
- AC-SU-15：恢复和重新接入只展示覆盖影响，不提供三方 Merge 或冲突解决选择；任何失败都不改变当前 Local 和 Binding。
- AC-SU-16：只有已接管 Skill 展示删除入口；候选 Skill 和 Plugin Component 不展示。
- AC-SU-17：删除成功后 canonical、全部受管 Binding 和 ownership manifest 条目均不存在，外部原始来源保持不变。
- AC-SU-18：Binding 漂移、canonical 变化或复扫失败时删除停止或回滚，不留下部分删除状态。
