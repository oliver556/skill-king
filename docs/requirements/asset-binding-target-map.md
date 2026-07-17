# Skill King 资产绑定目标地图

> Skill 目录、管理作用域、扫描和默认写入目标统一以 [`skill-path-policy.md`](../reference/skill-path-policy.md) 为准。本文不再作为 Skill 路径策略来源。

## 文档定位

本文定义 Skill King 共享资产如何投放到各 Harness 官方位置，以及页面开关应执行什么动作。

Skill 路径事实与产品策略以 [`skill-path-policy.md`](../reference/skill-path-policy.md) 为准。其他资产的官方路径事实以 [`harness-official-configuration-paths.md`](../reference/harness-official-configuration-paths.md) 为准。本文保留跨资产绑定与实现决策。

## 范围与优先级

| 优先级 | Harness | 当前要求 |
|---|---|---|
| P0 | Codex | Skills、MCP、官方路径扫描与绑定 |
| P0 | Claude Code | Skills、MCP、官方路径扫描与绑定 |
| P0 | Cursor | Skills、MCP、官方路径扫描与绑定 |
| 后置 | OpenCode | 先固定目标地图；第五步不启用 adapter，后续批次先只读扫描再开放写入 |
| 后置 | OpenClaw | 先固定目标地图；第五步不启用 adapter，后续批次先只读扫描再开放写入 |

MVP 对已识别 Plugin 格式只做只读发现：扫描 manifest、安装根目录、版本、作用域和组件所有权。Plugin 写入能力统一后置到 P2，并按 Harness adapter 分别实现。

## 核心模型

Skill King 保存唯一规范源，Harness 位置只保存绑定或投影：

```text
Skill King canonical asset
        |
        +-- file asset ------> symlink or managed rendered file
        |
        +-- config asset ----> named entry inside harness-owned config

Plugin package
        |
        +-- plugin installation ----> harness + scope
                |
                +-- owned components ----> Skill / MCP / Command / Hook / Agent / App
```

“绑定”是统一产品概念，不代表底层全部使用软连接。

Plugin 是 Package，不是普通 Asset。Plugin Component 可以形成 Binding，但其安装、更新、回滚和卸载默认由 Plugin Installation 统一控制。

| 资产形态 | 默认绑定方式 | 例子 |
|---|---|---|
| 目录型资产 | 目录软连接 | Skill |
| 单文件且格式相同 | 文件软连接 | 少量兼容 Command 或 Instructions 场景 |
| 单文件但格式不同 | 受管渲染文件 | 不同 Harness 的 Command/Prompt |
| 配置树中的命名项 | 配置项投影 | MCP server |
| Plugin 安装包 | Harness adapter 定义的受管安装 | Plugin Package 及其组件 |
| 用户主配置文件 | 禁止整文件软连接 | `config.toml`、`mcp.json`、`openclaw.json` |

## Skill King 共享源

平台数据根目录：

| 平台 | `<SK_DATA>` |
|---|---|
| macOS | `$HOME/Library/Application Support/skill-king` |
| Linux | `${XDG_DATA_HOME:-$HOME/.local/share}/skill-king` |
| Windows | 后置，走平台数据目录，不在 MVP 固化写入实现 |

规范资产路径：

| 资产 | 规范源 |
|---|---|
| Skill | `<SK_DATA>/shared/skills/<name>/` |
| MCP | `<SK_DATA>/shared/mcp/servers/<name>.json` |
| Prompt / Command | `<SK_DATA>/shared/prompts/<name>/source.md` |
| Instruction / Rule | `<SK_DATA>/shared/instructions/<name>/source.md` |
| Plugin Package | `<SK_DATA>/plugins/packages/<plugin-id>/<version>/` |
| Plugin Installation ownership | `<SK_DATA>/plugins/installations/<installation-id>.json` |

规范源不可因单个 Harness 关闭而删除。删除规范源属于单独的“删除资产”操作。

## 页面状态必须区分

| 状态 | 含义 |
|---|---|
| 直接启用 | Skill King 已在该 Harness 主目标创建受管绑定或配置投影 |
| 间接可用 | 没有该 Harness 直接绑定，但 Harness 从其他兼容目录发现了资产 |
| 已关闭 | 直接绑定不存在，且扫描不到任何兼容来源 |
| 配置漂移 | Harness 中同名资产与 Skill King 规范源不同 |
| 冲突 | 目标位置已有真实文件、其他软连接或不同来源配置 |
| Plugin 提供 | 组件由 Plugin Installation 所有，生命周期操作必须回到所属 Plugin |
| 不支持 | 官方没有稳定写入面，或当前优先级不允许写入 |

UI 不能把“无直接绑定”简单显示成“关闭”。必须以扫描后的有效可用状态为准。

## Plugin 发现、归属与绑定规则

### 扫描顺序

1. 先扫描已安装 Plugin 的 manifest、安装根目录、版本和作用域。
2. 根据 manifest 和安装根目录登记 Plugin Component 及所有权路径。
3. 再扫描独立 Skill、MCP、Prompt / Command。
4. 位于 Plugin 所有目录内，或被 manifest 声明的组件，标记为 `managed_by=plugin` 和 `origin_plugin_id=<plugin-id>`。
5. Plugin Component 不创建独立安装记录。

### 接管模式

Plugin 的接管模式与安装、启用和健康状态分开保存。`纳管安装`、`迁入包源` 是两种管理模式，不是启停状态：

| 管理模式 | 建议值 | 适用来源 | Package 归属 | Skill King 行为 |
|---|---|---|---|---|
| 未接管 | `observed` | 扫描发现但用户尚未确认接管 | 保持原来源 | 只读展示来源、安装证据、组件和风险，不执行写入 |
| 纳管安装 | `installation_managed` | 远程 Marketplace 安装的普通 Plugin | 原 Marketplace 继续提供 Package | Skill King 管理安装记录、Plan、启停、更新、卸载、漂移检测和审计，不复制 Package 到自己的规范源 |
| 迁入包源 | `package_managed` | 本地、自研、Fork、需要离线保留或脱离原 Marketplace 的 Plugin | Skill King 成为 Package 规范源 | 将完整 Plugin Package 复制到 `<SK_DATA>/plugins/packages/<plugin-id>/<version>/`，再通过对应 Harness 的官方 Marketplace / 安装流程投放 |

默认选择：

- 远程 Marketplace Plugin 默认只允许“纳管安装”，保留原 Marketplace 的版本、更新和可信来源链。
- 本地、自研或 Fork Plugin 推荐“迁入包源”。
- 远程 Plugin 只有在用户明确选择版本冻结、离线保存、Fork 或脱离上游时，才转换为“迁入包源”；转换后不得继续伪装成原 Marketplace 的自动更新来源。
- Codex、Claude Code 等 Harness 的安装 cache 是 Harness 生成物，不是 Skill King Package 规范源，不得直接改成软连接，也不得把 cache 目录作为长期接管源。

状态必须正交保存，禁止用一个 `status` 混合表达：

```text
management_mode:   observed | installation_managed | package_managed
installation_state: installed | uninstalled
enabled_state:      enabled | disabled
health_state:       healthy | drifted | broken
```

“纳管安装”至少记录原 Marketplace、Plugin selector、版本、安装路径或 cache 路径、manifest、内容 hash、启用状态和接管时基线。后续安装、更新和卸载必须调用 Harness 官方 adapter，不直接删除 Harness cache。

“迁入包源”必须执行：扫描并锁定源 hash、备份、复制到临时目录、校验完整 Plugin manifest 和组件、原子进入 Package Store、通过 Skill King 受管 Marketplace 重新安装、复扫 Harness cache 和启用状态、写入 ownership manifest。只有重新安装和复扫成功后，才能由用户选择删除旧源码；失败时保留旧源码并回滚注册与安装变更。

### 同名组件

独立 Skill `a` 与 Plugin `b` 内的 Skill `a` 是两个来源：

```text
standalone skill a
plugin b
  └── component skill a
```

- Skill 页面可以显示两项，或聚合为同一能力的两个来源，但必须明确标记管理归属。
- Plugin `b` 详情只显示 `b` 自己拥有的组件。
- 名称相同或内容 hash 相同都不能自动合并所有权记录。
- 两个来源同时进入同一 Harness 和 scope 时，adapter 必须计算实际生效来源、覆盖顺序或冲突状态。
- Plugin Component 的更新、卸载和永久删除操作必须跳转到所属 Plugin。
- Plugin Component 不能原地编辑。用户执行“复制为独立 Skill”后，新副本进入 Skill King canonical store，并与原 Plugin Component 分属不同所有权记录。
- 独立副本可以保存 `pluginId + componentPath` 作为上游定位；Plugin 新版本只产生更新候选，不能直接覆盖独立副本。编辑和更新冲突规则见 [`受管 Skill 编辑与上游更新需求`](managed-skill-editing-and-updates.md)。
- “复制为独立 Skill”必须生成 Plan，将组件复制到统一库存并创建新的独立所有权记录。

### 写入边界

- MVP 只读扫描 Plugin，不创建、修改或删除 Plugin 安装。
- P2 才允许 Plugin 安装、配置、启停、更新、回滚、卸载和修复。
- Plugin 写入目标由各 Harness adapter 定义，不建立跨 Harness 通用 Plugin 目录假设。
- `installation_managed` 保留原 Package 来源；`package_managed` 才写入 Skill King Plugin Package Store。
- Plugin 安装和卸载优先调用 Harness 官方命令或稳定 API，不直接写入、删除或软连接 Harness cache。
- Plugin 启停只有在 Harness 提供稳定命令、API 或已公开配置节点时才允许自动写入；不能根据本机内部实现猜测配置 key。
- 每次写入保存 ownership manifest，至少记录 Plugin、版本、组件、目标路径、配置投影和内容 hash。
- 卸载只能删除 ownership manifest 确认属于当前 Plugin Installation 的内容。
- 同名独立资产、其他 Plugin 组件和外部修改内容不得随 Plugin 卸载删除。

## Skills 目标地图

### 候选发现与完整接管

- 扫描只读。首次发现的独立 Skill 必须进入“待确认”，不得因位于官方 Skill 目录就自动复制、删除或创建软连接。
- 用户确认接管后，位于 USER 作用域、Harness 直接 Skill 目录中的真实目录或现有软连接执行完整接管。
- 普通导入目录只复制到规范源，不替换导入目录。
- REPO Skill 默认保持项目管理，不自动搬入用户级 Skill King 数据目录；ADMIN、SYSTEM 与 Plugin Component 只读或回到所属生命周期处理。

USER Harness Skill 的完整接管必须作为一个可回滚 Plan 执行：

1. 锁定候选 Skill 的扫描 hash，并在 Apply 前重新校验。
2. 备份原 Harness Skill 目录、canonical 目标和资产 manifest。
3. 将完整 Skill 复制到 `<SK_DATA>/shared/skills/<name>/` 同级临时目录。
4. 校验复制结果后，原子改名为唯一 canonical 真实目录。
5. 将原 Harness Skill 目录或旧软连接移入同目录临时暂存区。
6. 在原 Harness 路径创建指向 canonical 目录的软连接。
7. 写入 Skill 与 Binding ownership，复扫并验证 canonical hash、软连接目标和 manifest 一致。
8. 任一步失败都恢复原 Harness 真实目录、移除未完成 canonical 和 Binding，并记录回滚审计。

若原 Harness 路径已经是指向 `skill-manager`、`.skilldock` 或其他外部源的软连接，接管只替换该 Harness 软连接，不静默删除外部管理器的真实源、manifest 或其他绑定。清理旧管理器源属于单独、显式且需确认无剩余引用的迁移操作。

成功后的文件不变量：

```text
<SK_DATA>/shared/skills/<name>/   # 唯一受管真实源
<harness-skill-root>/<name>       # 指向规范源的受管目录软连接
```

### 用户级默认目标

用户级默认目标、兼容读取和写入边界统一见
[`skill-path-policy.md`](../reference/skill-path-policy.md#用户级路径总表)。本文不复制路径表。

### 项目级默认目标

项目级 Skill 属于项目源码，由 Git 和项目维护流程管理。Skill King 不扫描、不接管、不写入项目或 Workspace Skill。Harness 官方项目级读取能力仅记录在
[`skill-path-policy.md`](../reference/skill-path-policy.md#每个-harness-的读取边界)，不形成 Skill King 项目绑定能力。

### 跨 Harness 间接发现

跨 Harness 原生、共享和兼容读取矩阵统一见
[`skill-path-policy.md`](../reference/skill-path-policy.md#用户级路径总表)。兼容发现不形成直接绑定；解绑只能删除当前 Harness 的受管目标。

P0 验收不能只检查软连接是否存在，还要调用或模拟该 Harness 的实际发现逻辑确认最终状态。

## MCP 目标地图

### 统一行为

MCP 不软连接整个配置文件。Skill King 保存规范化 MCP 定义，再由各 Harness adapter 写入自己的命名配置项。

开启：

1. 读取 Harness 原配置。
2. 保留所有无关字段和其他 MCP。
3. 将规范源转换为该 Harness 格式。
4. 写入该 MCP 名称对应的单个配置项。
5. 原子保存并重新扫描验证。

关闭：

1. 读取 Harness 原配置。
2. 只移除该名称的受管 MCP 配置项。
3. 保留其他 MCP 和所有无关配置。
4. 原子保存并重新扫描验证。

若 Harness 中同名配置已被外部修改，关闭前进入“配置漂移”处理，不得静默删除用户修改。

### 用户级目标

| Harness | 优先级 | 目标文件 | 配置项 | 开启 | 关闭 |
|---|---|---|---|---|---|
| Codex | P0 | `$HOME/.codex/config.toml` | `mcp_servers.<name>` | Upsert TOML table | 删除该 table |
| Claude Code | P0 | `$HOME/.claude.json` | `mcpServers.<name>` | Upsert JSON object | 删除该 object |
| Cursor | P0 | `$HOME/.cursor/mcp.json` | `mcpServers.<name>` | Upsert JSON object | 删除该 object |
| OpenCode | 后置 | `$HOME/.config/opencode/opencode.json` | `mcp.<name>` | Upsert JSON/JSONC object | 删除该 object |
| OpenClaw | 后置 | `$HOME/.openclaw/openclaw.json` | `mcp.servers.<name>` | Upsert JSON5 object | 删除该 object |

### 项目级目标

| Harness | 目标文件 | 配置项 | 说明 |
|---|---|---|---|
| Codex | `$REPO_ROOT/.codex/config.toml` 到 `$CWD/.codex/config.toml` | `mcp_servers.<name>` | 项目需受信任 |
| Claude Code | `$REPO_ROOT/.mcp.json` | `mcpServers.<name>` | 团队共享；首次连接需确认 |
| Cursor | `$REPO_ROOT/.cursor/mcp.json` | `mcpServers.<name>` | 项目专用 MCP |
| OpenCode | `$REPO_ROOT/opencode.json` | `mcp.<name>` | 后置 |
| OpenClaw | 无 | 无 | 官方没有独立项目级 MCP 文件 |

### Native enabled 字段

Codex、OpenCode、OpenClaw 官方配置支持保留定义并设置 `enabled = false` 或 `enabled: false`。Skill King MVP 不把它当作“解除绑定”：

- “关闭绑定”默认删除该 Harness 投影，规范源仍保留在 Skill King。
- 未来若需要“暂时暂停但保留 Harness 配置”，应增加独立动作，不能与“关闭绑定”混为一个开关状态。
- Cursor 和 Claude Code 没有统一、等价、稳定的单字段文件契约，统一删除投影更容易保持跨 Harness 语义一致。

## Prompt 与 Command 目标地图

官方现状已经向 Skills 收敛：

| Harness | 新资产默认投放 | 旧 Command 路径 | Skill King 决策 |
|---|---|---|---|
| Codex | Skill | `$HOME/.codex/prompts/*.md` 已弃用 | 新建 Prompt 默认包装为 Skill；只扫描和迁移旧 Prompt |
| Claude Code | Skill | `$HOME/.claude/commands/*.md`、项目 `.claude/commands/*.md` 兼容支持 | 新建 Command 默认包装为 Skill；保留旧文件导入能力 |
| Cursor | Skill | 当前官方未公开稳定自定义 Command 目录 | 不向 `.cursor/commands` 新写；使用 `disable-model-invocation: true` 的 Skill |
| OpenCode | Command 文件 | `$HOME/.config/opencode/commands/*.md`、项目 `.opencode/commands/*.md` | 后置；按 OpenCode 格式渲染受管文件 |
| OpenClaw | Skill | 无独立 Markdown Command 目录 | 使用 Skill 提供 Slash Command |

Prompt/Command 格式存在差异，不默认把同一个源 Markdown 直接软连接到所有工具。需要渲染时，目标文件必须带 Skill King ownership 元数据或单独 sync-state，确保关闭时只删除受管输出。

## Instructions 与 Rules 目标地图

MVP 只扫描和说明路径，不提供统一开关写入：

| 原因 | 约束 |
|---|---|
| 文件通常由用户和团队共同维护 | 不得直接替换现有 `AGENTS.md`、`CLAUDE.md`、`.mdc` |
| 各 Harness 合并与优先级不同 | 不得把同一文件盲目软连接到所有目标 |
| Rule 格式语义不同 | Codex `.rules`、Claude Markdown Rules、Cursor `.mdc` 不能互相复制 |
| 主指令可能包含工具专属内容 | 必须先有明确转换规则和冲突 UI |

允许的例外必须由用户显式选择，例如 Claude Code 官方支持 `CLAUDE.md` 软连接到 `AGENTS.md`。该操作属于单项目显式计划，不属于默认批量绑定。

## 禁止整文件软连接的配置

以下 Harness 主配置均由 Harness 自己维护，Skill King 只能做结构化局部写入：

- `$HOME/.codex/config.toml`
- `$REPO_ROOT/.codex/config.toml` 到 `$CWD/.codex/config.toml`
- `$HOME/.claude.json`
- `$REPO_ROOT/.mcp.json`
- `$HOME/.cursor/mcp.json`
- `$REPO_ROOT/.cursor/mcp.json`
- `$HOME/.config/opencode/opencode.json`
- `$REPO_ROOT/opencode.json`
- `$HOME/.openclaw/openclaw.json`

OpenClaw 官方特别说明：其原子写入会替换 `openclaw.json` 路径本身，软连接可能被替换，因此必须使用真实普通文件。

## 软连接安全规则

创建前：

1. 解析并规范化源路径、目标路径和真实路径。
2. 确认源位于 Skill King 共享资产目录。
3. 若目标不存在，才允许直接创建。
4. 若目标是同源的受管软连接，操作幂等。
5. 若目标是真实文件、真实目录、其他软连接或断链，进入冲突处理，禁止覆盖。
6. 记录源、目标、资产 ID、Harness、作用域和创建时间。

删除前：

1. 确认目标仍是软连接。
2. 确认目标仍指向记录中的规范源。
3. 只删除软连接本身，不跟随删除源目录。
4. 用户或外部工具改动目标后，禁止自动删除。

## 配置项写入安全规则

MCP 写入必须执行：

```text
scan -> diff -> plan -> review -> lock -> backup -> atomic write -> rescan -> audit
```

- 使用 TOML、JSON、JSONC、JSON5 对应的结构化解析器。
- 不使用字符串拼接修改配置。
- 保留无关字段和其他 MCP。
- Secret 不进入日志、diff 展示、操作历史或错误详情。
- 写入前保存原文件备份和内容 hash。
- 文件 hash 已变化时停止应用，重新生成计划。
- 关闭只删除 Skill King 管理的命名项。
- 失败后恢复备份，并保留可审计错误记录。

## 与 skill-manager 的关系

参考项目 `mode-io/skill-manager` 的核心思路保留：

- Skill 采用后存入 canonical store，再用本地链接投放到 Harness。
- MCP 存成规范化记录，再翻译为各 Harness 配置格式。
- MCP 开关是单个命名配置项的写入或删除，不是配置文件软连接。
- 同名 MCP 配置不一致时先解决来源，再应用绑定。

不能机械复制其 `v0.3.1` 路径表：官方能力会变化。例如当前 OpenClaw 官方已经支持 `mcp.servers`，而 `skill-manager v0.3.1` 文档仍标记 OpenClaw MCP 写入未支持。

参考：

- [skill-manager README](https://github.com/mode-io/skill-manager/blob/v0.3.1/README.md)
- [skill-manager harness catalog](https://github.com/mode-io/skill-manager/blob/v0.3.1/skill_manager/harness/catalog.py)
- [skill-manager MCP adapter](https://github.com/mode-io/skill-manager/blob/v0.3.1/skill_manager/application/mcp/adapters.py)

## MVP 验收标准

- 每个 P0 Harness 的用户级和项目级官方路径都有扫描结果。
- Skill 开启只创建目标软连接，不复制规范源。
- USER Harness Skill 确认接管后，原真实目录被替换为指向规范源的受管软连接。
- Skill 关闭只删除受管软连接，不删除规范源。
- 页面能区分直接启用、间接可用、已关闭、漂移和冲突。
- Codex 或 Claude Code 的兼容目录导致 Cursor 间接发现时，Cursor 不得错误显示“已关闭”。
- MCP 开启只写入目标命名项，并保留原配置其他内容。
- MCP 关闭只删除受管命名项。
- MCP 同名配置漂移时禁止静默覆盖或删除。
- Plugin manifest、安装根目录和内含组件能被只读扫描。
- Plugin Component 不会被误记成独立安装资产。
- 同名独立 Skill 与 Plugin Skill 能分别显示来源、管理归属和实际生效状态。
- 所有写入都有计划、备份、原子落盘、复扫和审计记录。
- 第五步对后置 Harness 返回 `deferred`，不启用扫描或写入；后续批次首先只读扫描。
