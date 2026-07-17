# Skill 商城需求

## 文档定位

本文扩展 [`PRD.md`](../../PRD.md) 的 F-09 商城需求，定义 Skill 商城的搜索目录、GitHub 来源准入、预览、下载、安装、信任、安全和状态规则。

本文只讨论独立 Skill。MCP、Plugin、CLI 和 Prompt / Command 商城不在本文范围内。

## 已确认原则

1. 首批 Skill 商城只使用 `skills.sh` 作为搜索目录。
2. `skills.sh` 只提供索引和发现信息，不作为 Skill 内容的最终来源。
3. 首批只接受可解析为公开 GitHub Repository 的 Skill。
4. 预览、扫描和安装必须绑定同一 GitHub revision、仓库内精确路径和内容 hash。
5. “被 `skills.sh` 收录”“来自 GitHub”“官方发布者”和“安全扫描通过”是不同事实，必须分开显示。
6. 商城内容按不可信输入处理。进入 Skill King 统一库存前必须完成结构、路径、文件类型和内容校验。
7. 安装必须复用 Skill King 的 Plan、Apply、Backup、Audit 和验证链，不能直接复制到 Harness。
8. 来源层保留 Adapter 边界；首批只实现 `SkillsShAdapter`，不同时建设多来源聚合。

## 版本范围

### MVP：发现和预览

- 浏览 `skills.sh` 热门 Skill。
- 按名称或主题搜索 `skills.sh`。
- 查看 Skill、GitHub 仓库、发布者、热度和来源状态。
- 从 GitHub 获取并预览精确 `SKILL.md`。
- 解析并显示不可变 revision、仓库内路径和内容 hash。
- 缓存成功结果；上游不可用时显示缓存时间。
- 不执行商城安装、更新或卸载。

### V1：安装

- 下载已解析的 GitHub revision 到受控暂存区。
- 执行基础静态检查和可选 LLM Scan。
- 选择目标 Harness，生成安装 Plan。
- Apply 后直接进入 Skill King 已管理 canonical store，不自动建立 Harness Binding。
- 保存可复现的上游定位和 Base 快照。

### P2：商城更新

- 按 [`受管 Skill 编辑与上游更新需求`](managed-skill-editing-and-updates.md) 检查和应用更新。
- 提供 Skill 商城缓存和来源状态管理。

## 术语

### 搜索目录 Catalog Source

负责搜索、热门排行和目录元数据。首批固定为：

```text
skills.sh
```

搜索目录不拥有安装内容，也不直接决定可信度。

### 内容来源 Artifact Source

提供实际 Skill 文件的上游。首批固定为：

```text
public GitHub repository
```

### 不可变来源定位 Resolved Source

预览、扫描、安装和更新共同使用的稳定定位：

```text
catalogSource = skills.sh
repository    = owner/repo
revision      = immutable Git object ID
sourcePath    = repository-relative Skill directory
contentHash   = validated Skill directory hash
```

只有完成 Resolved Source 解析的条目才能进入安装流程。

## 来源模型

首批数据流：

```text
skills.sh 搜索或热门目录
        ↓
owner/repo + skillId
        ↓
GitHub 仓库存在性和公开性校验
        ↓
解析 revision + 精确 Skill 路径
        ↓
获取并校验 Skill 目录
        ↓
预览 / 扫描 / 安装
```

领域数据至少保存：

| 字段 | 含义 |
| --- | --- |
| `catalogSource` | 搜索目录标识，首批为 `skills.sh` |
| `catalogItemId` | 搜索目录中的稳定条目标识 |
| `repository` | 规范化后的 GitHub `owner/repo` |
| `repositoryUrl` | `https://github.com/<owner>/<repo>` |
| `revision` | 已解析的不可变 Git object ID |
| `sourcePath` | Skill 目录相对仓库根的路径 |
| `contentHash` | 校验后 Skill 目录内容 hash |
| `fetchedAt` | 本次解析或缓存时间 |
| `trustLevel` | 独立计算的信任等级 |
| `scanStatus` | 独立计算的扫描状态 |

搜索目录返回的安装量、简介、作者名、标签和仓库地址均视为上游声明。影响安装的字段必须由 GitHub 内容重新解析或验证。

## GitHub 来源准入

商城条目必须同时满足：

1. 来源能规范化为单一 GitHub `owner/repo`。
2. owner 和 repository name 符合 GitHub 命名规则。
3. GitHub API 或等价只读请求确认仓库存在且公开可读。
4. 仓库通过 HTTPS 获取，不接受本地路径、SSH URL 或其他协议。
5. 能解析不可变 revision。
6. 能在仓库内解析唯一 Skill 目录。
7. Skill 目录内存在有效 `SKILL.md`。
8. Skill 目录和全部成员通过路径、类型、大小和结构校验。

以下情况不得安装：

- GitLab、Bitbucket 或其他代码托管地址。
- 任意 HTTP/HTTPS 压缩包 URL。
- 私有 GitHub 仓库或需要用户凭据的仓库。
- 仓库不存在、被删除、被封禁或不可公开读取。
- 只能解析分支名或 tag，无法锁定不可变 revision。
- 同一 `skillId` 匹配多个目录，无法确定唯一来源路径。
- `SKILL.md` 缺失、无效或解析后位于 Skill 根目录之外。

开发和测试环境可以替换 `skills.sh` endpoint，但替代端点必须满足同一响应契约。该能力不是面向用户的多来源商城。

## 搜索与排序

### 搜索

- 用户输入至少 2 个字符后发起远程搜索。
- 搜索由 `SkillsShAdapter` 调用 `skills.sh` 搜索接口。
- 不使用 GitHub Code Search 代替 `skills.sh` 搜索。
- 不在客户端拼接多个来源结果。
- 搜索失败时不回退到前端 Mock 数据。

### 热门目录

- 默认页使用 `skills.sh` 热门或排行榜数据。
- 热度和安装量只表示目录统计，不表示安全、官方或兼容。
- 上游缺失热度时允许为空，不伪造数值。

### 排序

首批支持：

- 搜索相关度。
- 安装量或热度。
- 名称。

“最近更新”只有在能从 GitHub 得到可比较更新时间时才能启用。

## 列表要求

列表项至少展示：

- GitHub owner 头像作为 Logo；加载失败时显示稳定本地占位，不长期显示伪造 Logo。
- Skill 名称。
- 简介。
- GitHub `owner/repo`。
- `skills.sh` 安装量或热度。
- 来源状态。
- 信任标签。
- 本地安装状态。
- 支持的 Harness；无法可靠判断时显示“待验证”。

列表和卡片使用同一信息顺序：左上 Logo，右侧名称和 `owner/repo`，下方简介，底部左侧安装量、右侧明确操作。未安装显示“安装”，已安装显示“在 Skill 中打开”。点击内容区进入详情；操作按钮不得依赖点击整张卡片。

列表不得把以下信息混成一个标签：

- `skills.sh` 已收录。
- GitHub 来源已验证。
- 官方发布者。
- 静态检查通过。
- LLM Scan 通过。

## 详情与预览

点击列表项必须先进入详情，不直接安装。

详情至少展示：

- 完整名称和说明。
- `skills.sh` 条目链接。
- GitHub 仓库链接。
- 精确 Skill 目录链接。
- repository、revision、sourcePath 和 contentHash。
- `SKILL.md` 原文预览。
- 文件清单和目录总大小。
- License；无法确认时明确显示未知。
- 来源验证结果。
- 基础静态检查结果。
- LLM Scan 状态。
- Harness 兼容性及其证据。
- 本地是否已安装、当前 revision 和本地修改状态。

首次打开详情时允许分阶段加载目录元数据和 GitHub 内容。正文尚未解析完成时不得提前显示可用安装按钮。

## 信任模型

信任状态与扫描状态正交保存。

```text
trustLevel
  indexed
  source_verified
  official_publisher

scanStatus
  not_scanned
  checking
  passed
  warning
  high_risk
  unavailable
```

含义：

- `indexed`：只证明条目被 `skills.sh` 收录。
- `source_verified`：GitHub 仓库、revision、精确路径和 contentHash 已验证。
- `official_publisher`：仓库 owner 命中 Skill King 维护的明确官方发布者映射。
- `passed`：指定 revision 和 contentHash 的扫描通过。

禁止根据安装量、GitHub Star、仓库年龄、组织名称相似或 `skills.sh` 排名自动判定 `official_publisher`。

任一 revision 或 contentHash 变化后，旧扫描结果失效。

## 内容安全边界

从 GitHub 获取的 Skill 目录按不可信输入处理。基础校验必须：

- 限制仓库获取超时和下载大小。
- 限制 Skill 文件数量、目录总大小和单文件大小。
- 拒绝绝对路径、父目录逃逸和路径规范化后越界。
- 拒绝越界符号链接、断裂符号链接、FIFO、socket、device 和其他特殊文件。
- 只读取唯一解析出的 Skill 目录，不把整个仓库复制到 canonical store。
- 要求 `SKILL.md` 使用有效 YAML frontmatter，并包含有效名称。
- 计算稳定 contentHash，并在预览、Plan 和 Apply 前重复校验。
- 不执行仓库中的脚本、Git hook、安装命令或二进制文件。
- 不信任 `SKILL.md` 自报的 `source_kind`、`source_locator` 覆盖已解析商城来源。

LLM Scan 是辅助判断，不能替代上述确定性校验。高风险结果默认阻止安装；用户强制继续时必须填写原因并记录审计。

## 安装意图安全

前端不得提交任意 `sourceKind`、repository、revision 或 sourcePath 请求后端直接安装。

后端在详情解析完成后创建短期安装意图：

```text
InstallIntent
  id
  catalogSource
  catalogItemId
  repository
  revision
  sourcePath
  contentHash
  expiresAt
```

`id` 必须为不可伪造的随机标识，或使用带认证的完整载荷。禁止使用可由客户端自行构造的未签名 Base64 JSON 作为安装授权。

安装开始时必须重新验证：

- 安装意图未过期。
- catalog item 仍映射到同一 repository。
- 获取内容仍对应同一 revision、sourcePath 和 contentHash。
- 来源、结构和安全策略仍然通过。

验证失败时安装意图失效，用户必须刷新详情和 Plan。

## 安装流程

V1 后端安装流程固定为：

```text
Search
  -> Detail
  -> Resolve immutable source
  -> Fetch to staging
  -> Validate structure and content
  -> Static scan
  -> Optional LLM Scan
  -> Plan
  -> Backup
  -> Apply to managed canonical inventory
  -> Rescan and verify
  -> Audit
```

前端安装只呈现一次“安装”命令及进行中/失败结果。Intent、Plan、Backup、Apply、复扫和 Audit 是后端内部安全链，不在安装界面逐步展示。

安装要求：

1. 暂存目录位于 Skill King 受控数据区或安全临时目录。
2. 详情页负责展示来源、revision、contentHash 和文件证据；安装界面不选择 Harness。
3. canonical store 只保存校验后的 Skill 目录；安装成功后直接登记为 `managed` / `in_use`。
4. 商城安装不得创建任何 Harness Binding；初始 `bindings=0`，所有客户端均未启用，用户后续在本地 Skill 详情自主启用。
5. 安装失败时清理暂存内容，不留下半完成 manifest 或 Binding。
6. Apply 后复扫 canonical 内容、来源 metadata 和全部目标 Harness。
7. 成功后保存 Base 快照，为后续更新和本地编辑提供三方合并基线。

## 状态模型

商城状态分为三组，不用单个字段混合表达。

```text
resolutionStatus
  unresolved | resolving | resolved | unavailable | invalid

installationStatus
  installable | installed | update_available | locally_modified

operationStatus
  idle | downloading | validating | awaiting_review | applying | failed
```

规则：

- `unresolved` 和 `resolving` 不允许安装。
- `unavailable` 表示上游暂时不可用；有缓存时仍可查看缓存详情，但不得使用未验证缓存直接安装。
- `invalid` 表示来源或内容不符合准入规则。
- `installed` 必须由 canonical inventory 和来源 metadata 共同确认，不能只按名称判断。
- 同名但 repository、sourcePath 或来源所有权不同的 Skill 不自动合并。
- `locally_modified` 的更新必须进入三方合并流程。

## 缓存与上游失败

- 热门目录缓存默认有效 1 小时。
- 搜索缓存默认有效 15 分钟。
- 详情和 `SKILL.md` 预览按 repository、revision、sourcePath 和 contentHash 缓存。
- 缓存页面必须显示最后成功同步时间。
- `skills.sh` 失败不影响已安装 Skill 的本地管理。
- GitHub metadata 获取失败时可以展示目录缓存，但来源未解析完成前不能安装。
- 404、仓库转私有、删除或下架应标记来源不可用，不删除已安装副本。
- 缓存损坏或 hash 不匹配时立即丢弃并重新获取。

## 来源 Adapter 边界

商城服务依赖统一 Adapter，不直接依赖 `skills.sh` 页面结构：

```text
SkillCatalogAdapter
  Popular
  Search
  FindItem
  ResolveSource
```

首批注册：

```text
SkillsShAdapter
```

Adapter 负责目录查询和来源声明转换，不负责写入 canonical store、创建 Binding 或执行 Apply。

未来增加其他搜索目录时，必须单独评审来源信任、身份去重、排序、缓存和故障隔离。不得因为保留 Adapter 接口而在首批实现多来源聚合。

## API 能力要求

后端至少提供以下能力，具体路径以 OpenAPI 设计为准：

- 查询热门 Skill。
- 搜索 Skill。
- 查询目录条目详情。
- 解析并读取 GitHub Skill 文档。
- 创建短期安装意图。
- 生成安装 Plan。
- Apply 安装 Plan。
- 查询安装操作结果。

API 返回必须区分：

- 目录声明。
- GitHub 验证事实。
- Skill 内容解析结果。
- 信任状态。
- 扫描状态。
- 本地安装状态。

API 失败时前端展示错误或缓存状态，不回退到 Mock 数据。

## 与现有 Skill 管理的关系

- 商城安装成功后直接产生普通受管独立 Skill；安装本身不启用任何客户端。
- canonical store、Binding、详情、编辑、更新、停用和删除继续由 Skill 管理模块负责。
- 商城只负责发现、来源解析、暂存获取和安装入口。
- 上游更新遵循 [`受管 Skill 编辑与上游更新需求`](managed-skill-editing-and-updates.md)。
- 来源证据和仓库分组遵循 [`Skill 来源证据与仓库分组设计`](../superpowers/specs/2026-07-15-skill-source-provenance-design.md)。

## 非目标

- GitHub 全站代码搜索。
- GitLab、Bitbucket 或其他代码托管平台。
- 私有 GitHub 仓库和 OAuth / PAT 管理。
- 用户添加任意 Registry 或下载 URL。
- 多目录聚合、跨目录去重和目录竞价排序。
- 根据 Star、安装量或组织名称自动授予官方认证。
- 直接执行 Skill 仓库中的脚本或安装命令。
- 绕过 Plan 的一键安装。
- 商城内更新或卸载；安装后的管理继续进入本地 Skill 管理。

## 验收标准

- AC-SM-01：热门和搜索结果只来自 `SkillsShAdapter`，前端不存在商城 Mock 回退。
- AC-SM-02：不符合公开 GitHub `owner/repo` 准入规则的目录结果被过滤或标记不可安装。
- AC-SM-03：进入安装前已解析 repository、不可变 revision、唯一 sourcePath 和 contentHash。
- AC-SM-04：详情同时提供 `skills.sh` 条目、GitHub 仓库和精确 Skill 目录链接。
- AC-SM-05：预览、静态检查、LLM Scan、Plan 和 Apply 使用同一 revision 与 contentHash。
- AC-SM-06：目录收录、GitHub 来源验证、官方发布者和扫描结果分别展示。
- AC-SM-07：安装意图不可由客户端伪造，过期或来源变化后不能继续安装。
- AC-SM-08：越界路径、越界符号链接、特殊文件和超限目录不能进入预览安装闭环。
- AC-SM-09：安装内容只进入 canonical store，Harness Binding 不指向 Git clone、缓存或暂存目录。
- AC-SM-10：安装必须经过 Plan、Backup、Apply、复扫和 Audit；失败不留下半完成状态。
- AC-SM-11：`skills.sh` 或 GitHub 暂时失败时可显示带时间的缓存；缓存不能绕过来源与 hash 校验安装。
- AC-SM-12：已安装 Skill 在目录下架、仓库删除或网络离线后仍可本地管理。
- AC-SM-13：同名但来源不同的 Skill 不自动合并。
- AC-SM-14：安装后的 Skill 能保存 Base 快照，并接入既有受管 Skill 编辑和更新流程。
- AC-SM-15：V1 提供安装入口；安装必须创建短期服务端 Intent，并经过 Plan 审查后才可 Apply，禁止浏览器请求直接写入 Harness。
- AC-SM-16：商城默认按安装量降序，可切换 `skills.sh` 原始相关度顺序和名称排序；安装量统一使用 `K` / `M`。
- AC-SM-17：精确匹配已安装来源时显示“在 Skill 中打开”，并跳转本地 Skill 详情；禁止仅按名称判断已安装。
- AC-SM-18：列表和卡片均展示 GitHub owner Logo、名称、`owner/repo`、非空简介、安装量和明确安装/打开操作，且不得保留大块无信息留白。
- AC-SM-19：商城安装不得选择或创建 Harness Binding；Apply 后 Skill 直接进入 `managed` / `in_use`，`bindings=0`，所有客户端默认未启用。
