# Skill King 产品需求文档（PRD）

## 1. 文档信息

- 产品名称：Skill King
- 产品定位：本地优先的 AI 扩展资产管理平台
- 产品形态：一核双壳（CLI 驱动本地 Web 管理 + macOS SwiftUI 原生独立窗口 App）
- 文档范围：产品功能、页面模块、业务规则、状态、异常处理、验收标准
- 不包含：视觉风格、设计系统、原型布局细节
- 当前目标平台：macOS、Linux
- Harness 注册表（6 个）：Codex、Claude Code、Cursor、Antigravity（当前可用）；OpenCode、OpenClaw（已注册，按资产类型分阶段开放，其中 OpenCode 已纳入 Rules、MCP 与 Slash Command 扫描/同步）
- AI 工具管理注册表（12 个）：
  - 完整生命周期管理（AI CLI，6 个）：Codex CLI、Claude Code CLI、OpenCode、OpenClaw、Gemini CLI、Qwen Code
  - 仅检测与资产接入（桌面应用，6 个）：Cursor、Antigravity、Windsurf、VS Code、Trae、Kiro
- 后续计划继续扩展更多 CLI（如 Kimi Code）与桌面端工具
- 商城阶段策略：当前版本（MVP/V1）覆盖 Skill 商城完整闭环；MCP / CLI / Plugin 商城归入 V2 后续迭代（可安装不等于已适配深度管理）

## 2. 项目背景

AI 编程工具的扩展能力分散在不同目录、配置文件、仓库和商城中。用户需要分别管理：

- Agent Skill
- 全局规则（Rules，如各工具的 `AGENTS.md`、`CLAUDE.md`、`GEMINI.md`、`global.mdc`）
- MCP Server
- Slash Command / Prompt
- 生命周期钩子（Hooks，如各工具与插件注册的脚本钩子与失效残留）
- Plugin，以及 Plugin 内包含的 Skill、MCP、Command、Hook、Agent、App 等组件
- AI 工具（AI CLI 与 AI 桌面应用，例如 Codex CLI、Claude Code CLI、Cursor、Antigravity 等）
- 各 AI 工具自己的配置文件
- 不同来源、版本和安装方式

当前管理方式依赖手工复制目录、编辑 JSON、维护环境变量和重复安装。同一资产可能在多个 AI 工具中存在多份副本，容易产生：

- 版本不一致
- 内容冲突
- 重复配置
- Secret 泄露
- 资产来源不明
- 卸载不完整
- 修改后无法恢复
- 用户不知道某项能力在哪些工具中生效

Skill King 需要提供统一控制面，将本机 AI 扩展资产纳入同一套发现、安装、配置、同步、审查、备份和回滚流程。

## 3. 产品定义

用户通过 CLI 启动本地服务：

```bash
skill-king start
```

这里有两个不同概念：

- Skill King CLI：`skill-king` 命令本身，负责启动、停止、状态查询和诊断。
- AI CLI：Skill King 负责安装和管理的 AI 编程工具，例如 Codex CLI、Claude Code CLI。

Skill King CLI 启动本地 HTTP 服务并打开 Web UI，适用于 Linux、远程开发机及轻量命令行场景；在 macOS 上同时提供 SwiftUI 原生独立窗口客户端（内嵌 Go Core Sidecar），与 Web UI 共用同一套本地核心引擎与 OpenAPI 契约。

产品核心模型：

```text
外部来源 / 本机目录
        ↓
发现或下载
        ↓
独立资产库存 + Plugin Package / Installation
        ↓
选择目标 AI 工具
        ↓
生成变更计划
        ↓
备份、应用、验证、审计
```

产品不是云端 SaaS，不要求账号登录。资产、配置、Secret、扫描报告和操作历史默认仅保存在本机。

## 4. 产品目标

### 4.1 核心目标

1. 统一发现本机 AI 扩展资产。
2. 统一管理 Skill、全局规则（Rules）、MCP、Slash Command、Hooks 治理与 Codex Plugin 完整生命周期，并识别 Plugin 及其组件归属。
3. 对已适配的 AI CLI 提供检测、安装、更新、修复、卸载及 npm 镜像源与失败回退管理，对已适配桌面端 AI 应用提供检测、版本展示与资产接入。
4. 统一管理资产在不同 AI 工具中的启用与同步状态。
5. 提供 Skill 商城浏览、预览与安装闭环，并为 V2 全类型商城（MCP / CLI / Plugin）预留架构。
6. 所有高风险写入均可预览、备份、审计，核心资产（Skill / Codex Plugin）支持 Plan/Apply 与失败自动回滚。
7. 识别重复、冲突、漂移、断链、僵尸 Hook、缺失配置和本地修改。
8. 保护 API key、token、env value 等敏感信息，并在 macOS 原生客户端与本地 Sidecar 间强制启用临时 Bearer Token 鉴权。
9. 以「一核双壳」架构同时服务 Web 通用端（Linux/远程/轻量 CLI）与 macOS SwiftUI 原生桌面端，并为多工具 Plugin、Agent 等后续演进预留统一模型。

### 4.2 成功标准

- 用户首次启动后，无需手动寻找目录即可看到本机资产清单。
- 用户可在一个页面确认某项资产在哪些 AI 工具中启用。
- 用户可将一份受管资产同步到多个 AI 工具。
- 用户执行安装、更新、停用、卸载前能看到影响范围。
- 任意写入操作均有备份和操作记录。
- 冲突资产不会被自动覆盖。
- Secret 不出现在日志、错误、配置摘要或复制内容中。

### 4.3 非目标

- 不做云端账号和团队权限系统。
- 不做跨设备实时同步。
- 不做 AI 对话客户端。
- 不替代 Codex、Claude Code、Cursor 本身。
- 不做 Linux / Windows 原生桌面 App（Linux 与远程场景通过 CLI + Web UI 覆盖；桌面原生客户端聚焦 macOS SwiftUI）。
- 首版不支持 Windows 写入。
- 不自动升级 Skill King 自身。
- 当前版本（MVP/V1）仅完成 Codex Plugin 完整生命周期管理，多工具 Plugin 适配（Claude Code / Cursor）与 Plugin 商城归入后续阶段；Hooks 当前版本聚焦跨工具扫描、脚本断链健康诊断与带备份一键清理，Hook 创建/编辑及 Agent 独立资产管理留待后续版本。
- 不对商城中所有通用 CLI 承诺深度管理；管理能力按 Adapter 逐个增加。
- 不提供通用代码 IDE 或任意资产的结构化 Diff；Skill 编辑与更新提供目录级、文件级和文本三方 Diff，Rules 全局规则同步提供 Unified Diff 预览。

## 5. 目标用户

### 5.1 重度 AI 编程工具用户

特征：

- 同时使用两个或以上 AI 编程工具。
- 已安装大量 Skill、MCP 或 Slash Command。
- 经常手动复制文件、修改配置。

需求：

- 统一查看全部资产。
- 快速同步到多个工具。
- 减少重复安装和配置漂移。
- 安全更新和卸载。

### 5.2 AI 环境维护者

特征：

- 维护个人或团队的标准开发环境。
- 关注版本、来源、权限、审计和恢复。

需求：

- 建立统一资产库存。
- 批量处理配置。
- 查看操作历史。
- 快速回滚错误变更。

### 5.3 AI 扩展新用户

特征：

- 不熟悉不同工具的资产目录和配置格式。
- 更依赖商城和引导。

需求：

- 看懂资产用途、来源和风险。
- 减少手工配置。
- 明确安装位置和生效工具。

## 6. 核心术语

### 6.1 资产 Asset

Skill King 管理的最小独立能力对象。资产类型包括：

- `skill`
- `rules`（全局规则块与多端规则目标文件）
- `slash_command`
- `mcp`
- `hook`（生命周期钩子，当前版本覆盖扫描、健康诊断与清理；创建/编辑见后续版本）
- 后续：`agent`

Plugin 不属于普通 Asset。Plugin 是可包含多个 Asset 或其他组件的版本化安装包，使用独立的 Plugin Package 模型管理。

AI 工具（AI CLI 与桌面应用）不属于扩展资产。AI 工具是承载 Skill、Rules、MCP、Slash Command、Hooks 和 Plugin 的宿主工具，使用独立的 AI Tool 模型管理。

### 6.2 Plugin Package

可下载、安装、更新和卸载的版本化发行单元。一个 Plugin 可以包含 Skill、MCP、Slash Command / Prompt、Hook、Agent、App 或 Connector 等组件。

Plugin 是组件的生命周期所有者。Plugin 内组件默认随 Plugin 安装、更新、回滚和卸载，不能被当作独立资产单独更新或删除。

### 6.3 Plugin Component

Plugin Package 内声明的组件。组件需要保存 `origin_plugin_id`、组件类型、相对路径、内容 hash 和管理归属。

Plugin 内 Skill 会出现在 Skill 能力库存中，但必须标记“来自 Plugin”。它不是独立安装的 Skill。若本机同时存在同名独立 Skill，两者保留为不同来源，不能按名称或内容 hash 自动合并。

### 6.4 Plugin Installation

某个 Plugin 在指定 Harness 和作用域下的安装实例。记录安装版本、目标路径、启用状态、组件所有权、配置投影和健康状态。

### 6.5 AI Tool

用户实际使用的 AI 编程工具，分为两类：

- AI CLI（支持完整安装/更新/修复/卸载生命周期）：Codex CLI、Claude Code CLI、OpenCode、OpenClaw、Gemini CLI、Qwen Code（后续持续扩展 Kimi Code 等）。
- AI 桌面应用（只支持检测、版本/路径展示与资产接入）：Cursor、Antigravity、Windsurf、VS Code、Trae、Kiro。

AI 工具页展示已进入管理注册表的工具。上述 12 个工具已纳入当前管理注册表；后续可继续通过 Adapter 扩展更多 CLI 与桌面端。

### 6.6 Harness

被 Skill King 资产引擎管理的 AI 工具抽象。当前 Harness 注册表已扩展至 6 个：`Codex`、`Claude Code`、`Cursor`、`Antigravity`（可用），以及 `OpenCode`、`OpenClaw`（已注册，其中 OpenCode 已在 Rules、MCP 与 Slash Command 中支持扫描与同步，Skill 写入能力按阶段开放）。

### 6.7 统一库存 Canonical Store

Skill King 管理的独立资产主副本、Plugin Package、Plugin Installation 和组件所有权记录。独立资产进入统一库存后，再投影到不同 Harness；Plugin 组件由所属 Plugin 控制生命周期。

### 6.8 Binding

统一库存资产或 Plugin 组件与某个 Harness 之间的生效关系。表示该能力是否在该 Harness 中启用，以及实际生效来源。

### 6.9 Observed Asset

扫描本机后发现，但尚未被 Skill King 纳管的资产。

### 6.10 Adopt

将 Observed Asset 采纳到统一库存。USER Harness Skill 确认接管后，原真实目录替换为指向 canonical store 的受管软连接；扫描发现阶段只进入待确认，不执行写入。

### 6.11 Plan

执行写入前生成的变更计划。包含文件新增、修改、删除、目标工具、风险和备份信息。

### 6.12 Apply

用户确认 Plan 后，执行备份、写入、验证和审计。

### 6.13 Operation

一次扫描、安装、配置、同步、更新、卸载或回滚任务。

## 7. 产品原则

### 7.1 Local-first

- 数据默认保存在本机。
- Web UI 默认仅连接本地服务。
- 不要求登录。
- 远程商城只提供资产元数据和下载源。

### 7.2 一份资产，多工具启用

- 统一库存与 Harness 绑定必须分离。
- “已下载”“已纳管”“已启用”必须是不同状态。
- 用户可只在部分 Harness 中启用资产。
- Plugin Package 与 Plugin Installation 分开管理；Plugin Component 始终保留所属 Plugin 的所有权。

### 7.3 先预览，再写入

所有会修改文件或配置的操作必须经过：

```text
Scan -> Validate -> Plan -> Review -> Backup -> Apply -> Verify -> Audit
```

### 7.4 冲突不自动覆盖

- 同名不同内容不能批量采纳。
- 文件在 Plan 生成后被外部修改，原 Plan 自动失效。
- 本地修改存在时不得直接覆盖；受管 Skill 使用 Base、Local、Incoming 三方比较生成更新 Plan。
- 无重叠修改可以生成可审阅的自动合并结果；重叠修改、删除/修改冲突和二进制双改必须停止应用。
- 冲突期间保持当前受管副本和 Harness Binding 不变，由用户选择保留本地、接受上游、手动合并或脱离上游。

### 7.5 删除语义明确

- 停用：解除 Harness 绑定，统一库存保留。
- 移除纳管：Skill King 不再管理，默认保留 Harness 文件。
- 卸载：删除受管绑定和受管副本。
- 永久删除：删除统一库存和受管副本。
- Plugin 卸载：只删除 ownership manifest 确认属于该 Plugin Installation 的组件、文件和配置投影，不删除同名独立资产。

## 8. 版本范围

### 8.1 当前版本（MVP / V1）：本机资产管理与一核双壳核心闭环

当前版本聚焦已落地核心闭环、设置中心升级、历史手动回滚补齐与 AI 工具扩展：

- **一核双壳架构与本地服务（F-01、F-20）**：
  - CLI 启停、状态检查、Doctor，以及 Sidecar 模式（`--headless`、`--auth-token-stdin`、stdout JSON 就绪握手与 `/api/*` Bearer Token 鉴权）。
  - Web 通用管理端（Vue 3 + TypeScript）+ **macOS SwiftUI 原生客户端**（内嵌 Go Sidecar、原生侧边栏与工具栏、Inspector、应用内设置工作区）。
- **Harness 与 AI 工具管理（F-02、F-16）**：
  - Harness 注册表扩展至 6 个（Codex、Claude Code、Cursor、Antigravity 可用；OpenCode、OpenClaw 已注册并按资产类型逐步开放）。
  - AI 工具注册表已覆盖 12 个工具（Codex CLI、Claude Code CLI、OpenCode、OpenClaw、Gemini CLI、Qwen Code 完整安装/更新/修复/卸载生命周期；Cursor、Antigravity、Windsurf、VS Code、Trae、Kiro 检测与版本展示），并持续扩展更多 CLI/桌面端。
  - AI 工具设置新增 npm 镜像源与失败自动回退配置（`GET/PUT /api/tools/settings`，支持 `official` / `system` / `custom` 与 `npmmirror` 快捷配置）。
- **Skill 全生命周期闭环（F-04、F-05、F-06、F-10）**：
  - 本机扫描与多管理器来源识别（Git / ccswitch / skill-manager / Plugin / skills.sh）、手动来源归因与自定义分组修改（`PATCH /api/skills/{id}/source`）、canonical 路径直接纳管。
  - 使用中 / 待确认 / 冲突展示、采纳到统一库存、按 Harness 启停、受管编辑、三方合并更新、移除/删除，全程走 Plan / Apply / Backup / Audit 与 Apply 失败自动回滚。
- **Rules 全局规则管理（F-18）**：
  - 扫描 Codex、Antigravity、Claude Code、Cursor、OpenCode 五端全局规则文件；解析未纳管规则块并去重采纳为「通用基线」或「工具专属」；支持全局与单目标自定义排序、Unified Diff 预览及带备份一键同步。
- **Hooks 钩子治理（F-19，提前从 V2 落地）**：
  - 扫描 Claude Code、Gemini CLI、Cursor、Antigravity 及 Antigravity 插件注册的 Hooks；自动识别脚本路径断链与失效僵尸 Hook；支持带备份一键清理（创建/编辑留待后续版本）。
- **MCP 与 Slash Command 现行治理（F-07、F-08）**：
  - 跨 5 端扫描（Codex / Claude Code / Cursor / OpenCode / Antigravity）、MCP 断链自动诊断与一键修复 / Slash Command 跨端漂移检测、配置直写与删除默认自动备份。
- **Codex Plugin 完整本地生命周期（F-17）**：
  - Codex Plugin 扫描、来源分组、组件清单展示、注册链完全接管、通过 Plan/Apply 执行启用/停用/更新/卸载，以及更新失败自动回滚。
- **Skill 商城闭环（F-09 Skill 部分）**：
  - 基于 skills.sh 与 GitHub 来源准入的 Skill 商城浏览、搜索、详情预览与安装。
- **统一日志中心与设置中心升级（F-11、F-15）**：
  - 统一日志页提供持久化应用日志流 + Skill / Plugin / AI Tool 三类聚合操作历史筛选；Apply 失败自动回滚已落地，**用户从操作历史发起手动 Rollback** 为当前版本待补齐项。
  - 设置中心转向应用内全屏设置工作区方向（对标 Orca 风格，含分组导航、实时检索与工具更新源配置）。

### 8.2 后续版本（V2）：安全审查、效率工具、导入导出与全类型商城

以下 4 项原 PRD 中尚未开工的能力及深度治理增强明确调整至 V2 / 后续迭代：

- **F-12 LLM 安全扫描**：Provider 配置管理、AI 辅助安全审查任务、高风险拦截与强制继续审计。
- **F-13 本地目录导入与清单导出**：本地目录/压缩包/Git 仓库/Manifest 批量导入预览，以及脱敏资产清单跨机导出。
- **F-14 全局搜索与命令面板（Cmd+K）**：跨全量资产、Plugin、操作历史与设置的全局检索与快捷命令闭环（注：macOS 原生端已在菜单与工具栏预留命令面板入口骨架）。
- **F-09 MCP 商城、CLI 商城与 Plugin 商城**：补齐非 Skill 商城分类、多商城来源管理、批量安装与批量更新。
- **MCP 与 Slash Command 深度治理增强**：接入统一 Canonical Store 与 Plan/Apply 管线、MCP 实时连接测试、独立 Secret 加密存储与管理、Slash Command 跨端命名映射。
- **多工具 Plugin 适配**：扩展 Claude Code、Cursor 等 Harness 的 Plugin 生命周期管理。

### 8.3 远期规划（V3）：组件类型与平台扩展

- Hook 创建、编辑与受管同步。
- Agent 独立资产管理。
- 通用 Prompt 与配置片段。
- 更多 Harness 深度写入适配（含 OpenCode / OpenClaw Skill 写入及新工具）。
- Windows 平台写入支持。

## 9. 信息架构

Web 端主导航（对齐现行侧边栏实现）：

```text
首页（/overview）
资产
  Skill（/assets?kind=skills）
  Plugin（/plugins）
  Rules（/rules）
  MCP（/assets?kind=mcp）
  Slash Command（/assets?kind=slash-commands）
  Hooks（/hooks）
  AI 工具（/tools）
商城
  Skill（/marketplace?kind=skills）
  MCP（/marketplace?kind=mcp，V2）
  CLI（/marketplace?kind=cli，V2）
操作记录 / 日志（/logs，页内含应用日志与操作日志）
设置（/settings，应用内全屏设置工作区）
```

macOS SwiftUI 原生客户端主导航（F-20）：

- **工作区**：总览、Skills、Plugin、全局规则、MCP 服务器、Slash command、Hooks、AI 工具。
- **系统与生态**：发现商城、日志与审计。
- **设置工作区**：通过底部入口或 `Cmd+,` 切入应用内全屏设置工作区（左侧分组检索导航 + 右侧内容画布，`ESC` 返回应用）。

辅助入口：

- 首次启动 / Doctor
- 待处理队列
- 资产详情 / 右侧 Inspector（macOS 端）
- 安装和配置流程
- Plan 审查 / Rules Unified Diff 预览
- Operation 执行进度与临时实时输出窗口
- 操作历史与回滚（历史手动 Rollback 为当前待补齐项）
- LLM Scan（V2）
- 本地目录导入与清单导出（V2）
- 全局搜索与命令面板 Cmd+K（V2；macOS 端已预留菜单/工具栏入口骨架）

## 10. 页面清单

| 页面 | 主要用途 | 当前版本（MVP/V1） | 后续版本（V2） |
|---|---|---:|---:|
| 首次启动 / Doctor | 检测环境、路径和权限 | 是 | 是 |
| 首页 | 查看 AI 工具、扩展资产和待处理事项 | 是 | 是 |
| Skill 使用中 / 待确认 | 管理受管 Skill、来源归因、采纳、编辑与三方更新 | 是 | 是 |
| Plugins | Codex Plugin 扫描、来源分组、完全接管与完整生命周期 | Codex 完整管理 | 多工具适配 + 商城 |
| Rules 全局规则 | 多端规则扫描、未纳管块去重采纳、排序、Diff 预览与同步 | 是 | 是 |
| MCP | 5 端扫描、断链自动诊断与一键修复、带备份直写 | 扫描/修复/直写 | Canonical Store + Plan/Apply + 连接测试 + 独立 Secret |
| Slash Command | 5 端扫描、跨端漂移检测、带备份编辑与同步直写 | 扫描/漂移/直写 | Canonical Store + Plan/Apply + 跨端映射 |
| Hooks | 跨工具 Hook 扫描、僵尸 Hook 诊断与带备份一键清理 | 扫描/诊断/清理 | 创建/编辑 |
| AI 工具 | 管理 6 个 AI CLI 生命周期与 6 个桌面端检测，配置 npm 镜像源 | 是 | 持续扩展工具矩阵 |
| 商城 | 浏览、搜索、预览与安装扩展资产 | Skill 商城 | MCP / CLI / Plugin 商城 |
| 资产详情 / Inspector | 查看内容、来源归因、路径、绑定与编辑 | 是 | 叠加 LLM 扫描报告 |
| Plan / Diff 预览 | 审查 Skill/Plugin 写入 Plan 或 Rules Unified Diff | 是 | 覆盖 MCP/Command |
| Operation / 日志中心 | 应用日志流 + Skill/Plugin/AI Tool 聚合操作历史与临时实时输出 | 自动回滚已落地；手动回滚待补齐 | 完整历史回滚 |
| 设置 | 应用内全屏设置工作区（通用、快捷键、工具更新源、存储、引擎、关于） | 是（演进中） | LLM Provider 与商城来源高级设置 |
| macOS 原生客户端（F-20） | SwiftUI 独立窗口双壳旗舰端 + 内嵌 Go Sidecar | 是 | FSEvents 实时监听与公证分发 |

## 11. 核心用户流程

### 11.1 首次启动

1. 用户执行 `skill-king start`。
2. CLI 启动本地服务并打开 Web UI。
3. 系统检测 Codex CLI、Claude Code CLI 和 Cursor。
4. 未安装的 AI CLI 提供安装入口。
5. 用户确认需要接入的 AI 工具。
6. 系统扫描资产。
7. 系统展示 AI 工具状态、资产数量和待处理事项。
8. 用户进入首页。

### 11.2 采纳本机资产

1. 扫描发现 Observed Asset。
2. 用户进入待确认页面。
3. 用户查看内容、来源路径和 Harness 分布。
4. 内容一致时选择采纳。
5. 内容不一致时选择来源或分别保留。
6. 系统生成 Plan。
7. 用户确认后 Apply。
8. USER Harness Skill 进入统一库存，原 Harness 目录经备份后替换为受管软连接。
9. 普通导入目录只复制；REPO、ADMIN、SYSTEM 和 Plugin Component 不自动替换原路径。
10. Apply 后复扫 canonical hash、软连接与 ownership；失败时恢复原目录并回滚 manifest。
11. 原 Harness 路径若是其他管理器的软连接，只迁移该链接；旧管理器真实源和 manifest 必须通过独立清理操作删除。

### 11.3 从商城安装

1. 用户搜索资产。
2. 查看发布者、版本、来源、权限和兼容性。
3. 下载到暂存区。
4. 校验 checksum 和包结构。
5. 运行安全扫描。
6. 用户选择目标 Harness。
7. MCP 需要补充配置或 Secret；Plugin 需要审查组件、权限和配置要求。
8. 系统生成 Plan。
9. 用户确认后 Apply。
10. 系统验证安装结果并记录 Operation。

### 11.4 更新资产

1. 系统发现新版本。
2. 用户查看版本变化和本地修改。
3. 无本地修改时，使用 Incoming 生成更新 Plan。
4. 有本地修改时，使用 Base、Local、Incoming 生成三方合并 Plan。
5. 无重叠修改可以生成自动合并结果；存在冲突时停止应用，由用户保留本地、接受上游、手动合并或脱离上游。
6. 用户确认后 Apply；Apply 前重新校验三份快照的内容 hash。
7. Apply 后验证 canonical 内容、Base 快照、metadata 和各 Harness Binding。

### 11.5 卸载资产

1. 用户选择停用、移除纳管、卸载或永久删除。
2. 系统展示受影响 Harness 和路径。
3. 生成删除 Plan。
4. Apply 前创建备份。
5. 执行并检查残留。
6. 失败时允许重试或回滚。

### 11.6 回滚操作

1. 用户从操作历史打开 Operation。
2. 查看原始 Plan、备份和执行结果。
3. 点击回滚。
4. 系统检查文件是否又被外部修改。
5. 生成 Rollback Plan。
6. 用户确认后恢复。

## 12. 功能模块总览

| 编号 | 模块 | 版本归属 | 说明 |
|---|---|---|---|
| F-01 | CLI 与本地服务 | 当前版本（MVP/V1） | 启动、停止、状态、Doctor、Sidecar 模式（`--headless` / `--auth-token-stdin`） |
| F-02 | 首次启动与诊断 | 当前版本（MVP/V1） | 检测环境、6 个 Harness、路径、权限 |
| F-03 | 首页 | 当前版本（MVP/V1） | 聚合 AI 工具、扩展资产和待处理状态 |
| F-04 | 扫描与发现 | 当前版本（MVP/V1） | 扫描本机资产、多管理器来源与配置差异 |
| F-05 | 统一资产库存 | 当前版本（MVP/V1） | 管理资产主副本、Canonical Path 和 Binding |
| F-06 | Skill 管理 | 当前版本（MVP/V1） | 采纳、canonical 直接纳管、多管理器来源识别与手动归因修改、编辑、三方更新、删除 |
| F-07 | Slash Command 管理 | 当前版本（扫描/漂移/直写）；V2（Canonical + Plan/Apply） | 5 端扫描、跨端漂移检测、带备份编辑与同步写入 |
| F-08 | MCP 管理 | 当前版本（扫描/修复/直写）；V2（Canonical + 连接测试 + Secret） | 5 端扫描、来源推断、断链自动诊断与一键修复、带备份直写 |
| F-09 | 商城 | 当前版本（Skill 商城）；V2（MCP / CLI / Plugin 商城） | Skill 商城搜索、预览与安装；MCP / CLI / Plugin 商城与来源管理归入 V2 |
| F-10 | Plan 与 Apply | 当前版本（MVP/V1） | 预览、备份、写入、验证与失败自动回滚 |
| F-11 | 操作历史与回滚 | 当前版本（聚合历史 + 自动回滚；手动回滚待补齐） | 应用日志 + Skill/Plugin/AI Tool 聚合操作日志、审计详情与恢复 |
| F-12 | LLM 安全扫描 | V2 / 后续迭代 | Provider、AI 辅助扫描任务、风险报告（当前版本尚未开工） |
| F-13 | 导入与导出 | V2 / 后续迭代 | 本地目录/压缩包导入、脱敏清单跨机导出（当前版本尚未开工） |
| F-14 | 全局搜索与命令 | V2 / 后续迭代 | 跨全量资产与设置的全局检索及 Cmd+K 命令面板闭环（当前版本尚未开工） |
| F-15 | 设置 | 当前版本（全屏工作区演进中）；V2（LLM / 商城高级项） | Orca 风格应用内全屏设置工作区：通用、快捷键、工具更新源、存储、引擎、关于 |
| F-16 | AI 工具安装管理 | 当前版本（MVP/V1） | 6 个 AI CLI 全生命周期 + 6 个桌面端检测（含 Antigravity）、npm 镜像源与回退设置 |
| F-17 | Plugin 管理 | 当前版本（Codex 完整管理）；V2（多工具适配 + 商城） | Codex Plugin 扫描、来源分组、注册链完全接管、启停/更新/卸载与失败自动回滚 |
| F-18 | Rules 全局规则管理 | 当前版本（MVP/V1） | 多端规则扫描、未纳管规则块解析与去重采纳、全局/单目标排序、Unified Diff 预览与一键同步 |
| F-19 | Hooks 钩子治理 | 当前版本（扫描/诊断/清理）；V2（创建/编辑） | 跨工具 Hook 扫描、脚本路径断链与僵尸 Hook 诊断、带备份一键清理 |
| F-20 | macOS SwiftUI 原生客户端 | 当前版本（MVP/V1） | 一核双壳原生桌面端、Go Sidecar 生命周期、Bearer Token 鉴权、原生导航与设置工作区 |

## 13. F-01 CLI 与本地服务

### 13.1 功能要求

- `skill-king start`：后台启动服务并打开浏览器。
- `skill-king serve`：前台启动服务，并支持桌面 Sidecar 运行参数：
  - `--host 127.0.0.1 --port 0`：绑定本机回环随机空闲端口，避免与终端运行的 `skill-king start` 端口冲突。
  - `--headless`：以嵌入式 Sidecar 模式运行，不写全局 `runtime.json`、不自动打开浏览器，并在服务就绪时向 `stdout` 输出单行 JSON 握手（`{"host","port","pid","version"}`）。
  - `--auth-token-stdin`：从 `stdin` 读取临时 Bearer Token，对全部 `/api/*` 请求强制执行常量时间比对校验（未通过返回 `401 unauthorized`），并在 `stdin` 出现 EOF 时自动优雅退出，防止父进程崩溃后残留僵尸进程。
- `skill-king stop`：停止受管服务。
- `skill-king status`：输出 PID、端口、URL、版本和健康状态。
- `skill-king doctor`：检查环境、目录、权限和配置。
- 无参数时显示帮助，不自动启动。
- 已运行时再次执行 `start`，复用当前服务并打开现有 URL。
- 默认只监听本机回环地址。

### 13.2 Web 状态要求

- Web UI 显示服务连接状态。
- 本地 API 断开后，写入操作禁用。
- 允许查看最后一次成功加载的只读数据。
- 恢复连接后自动刷新受影响查询。

### 13.3 应用日志

- 记录 Skill King 启动、关闭、API、数据库、Adapter 和后台任务错误。
- 应用日志在本机滚动持久化，支持按时间、级别和模块筛选。
- Web 界面先读取最近日志，再以流式方式追加新内容。
- 应用日志与单次 CLI 实时执行输出分开，不写入 Secret 或完整命令环境。

### 13.4 验收标准

- AC-F01-01：重复执行 `start` 不产生多个受管进程。
- AC-F01-02：`status` 能返回可访问 URL。
- AC-F01-03：服务断开时，用户能看到明确提示和重试入口。
- AC-F01-04：服务默认不暴露到局域网。
- AC-F01-05：日志页能读取最近应用日志并流式追加新内容。
- AC-F01-06：`skill-king serve --headless --auth-token-stdin` 能输出 JSON 就绪握手、拦截未携带正确 Bearer Token 的 `/api/*` 请求，并在 `stdin` 关闭时自动退出。

## 14. F-02 首次启动与诊断

### 14.1 页面模块

1. Skill King 版本和运行状态。
2. 当前平台信息。
3. Harness 检测列表。
4. 每个 Harness 的资产目录和配置路径。
5. 读写权限状态。
6. 统一库存初始化状态。
7. SQLite、Manifest、Backup 目录状态。
8. LLM Scan Provider 状态。
9. 开始扫描。
10. 诊断结果和修复建议。

### 14.2 业务规则

- Harness 未安装时允许跳过。
- 自动检测失败时允许手动指定路径。
- 手动路径必须验证存在性、类型和权限。
- 路径不可写时，MVP 禁止对该 Harness 执行 Apply。
- 未配置 LLM Provider 不阻塞基础资产管理。
- 首次诊断完成标记保存在本机设置中。

### 14.3 状态

- 未检测。
- 检测中。
- 已检测且可用。
- 已检测但不可写。
- 未安装。
- 路径无效。
- 需要用户确认。

### 14.4 验收标准

- AC-F02-01：首次进入能逐项显示检测进度。
- AC-F02-02：单个 Harness 检测失败不阻塞其他 Harness。
- AC-F02-03：权限失败提供具体路径和修复建议。
- AC-F02-04：未检测到 Harness 时可手动添加路径。

## 15. F-03 首页

本节是首页设计的唯一内容依据。交给 Stitch 设计首页时，必须引用完整的第 15 节，不允许只提供“做一个 AI 管理后台”之类的概括描述。

### 15.1 首页定位

首页不是营销页，也不是 AI 基础设施监控页。首页是用户打开 Skill King 后的管理入口。

首页必须回答：

1. 本机安装了哪些 AI 工具？
2. 哪些 AI CLI 尚未安装或存在更新？
3. 当前管理了多少 Skill、MCP、Slash Command 和 Plugin？
4. 当前有哪些事项需要用户处理？
5. 最近执行了哪些安装、更新或资产操作？

### 15.2 首页固定模块及顺序

首页模块顺序固定：

1. 页面标题与全局操作。
2. AI 工具状态。
3. 待处理中心。
4. 扩展资产概览。
5. AI 工具资产分布。
6. 快捷操作。
7. 最近操作。
8. 本地服务状态。

首屏优先展示：

- AI 工具状态。
- 待处理中心。
- 扩展资产概览。

最近操作和本地服务状态允许位于首屏以下。

### 15.3 页面标题与全局操作

固定展示内容：

- 页面标题：`首页`
- 页面说明：`统一管理 AI 工具、Skill、MCP、Slash Command 和 Plugin。`
- 最近扫描时间：`最近扫描：今天 14:32`
- 主操作：`扫描本机`
- 次操作：`安装 AI 工具`

`扫描本机` 扫描 AI 工具安装状态和扩展资产，不扫描网络、模型节点或系统硬件。

### 15.4 AI 工具状态

#### 15.4.1 模块目的

展示 Codex CLI、Claude Code CLI、Cursor 等 AI 工具是否安装、当前版本和资产接入状态。

#### 15.4.2 每个工具必须展示的字段

- 工具名称。
- 工具类型：AI CLI 或桌面应用。
- 安装状态。
- 当前版本。
- 更新状态。
- 安装路径或应用路径。
- 已接入 Skill 数量。
- 已接入 MCP 数量。
- 已接入 Slash Command 数量。
- 已检测 Plugin 数量。
- 主要操作。

#### 15.4.3 首页演示数据

以下为 Stitch 原型固定演示数据。版本号是界面演示值，不代表真实最新版本。

| AI 工具 | 类型 | 安装状态 | 当前版本 | 更新状态 | 路径 | Skill | MCP | Slash Command | Plugin | 主要操作 |
|---|---|---|---|---|---|---:|---:|---:|---:|---|
| Codex CLI | AI CLI | 已安装 | `0.42.0` | 已是最新 | `/opt/homebrew/bin/codex` | 8 | 2 | 2 | 2 | 管理 |
| Claude Code CLI | AI CLI | 已安装 | `1.0.33` | 可更新至 `1.0.35` | `/opt/homebrew/bin/claude` | 5 | 2 | 1 | 1 | 更新 |
| Cursor | 桌面应用 | 已检测 | `1.7.17` | 不由 Skill King 更新 | `/Applications/Cursor.app` | 3 | 1 | 0 | 0 | 查看资产 |

AI 工具模块底部入口：`查看全部 AI 工具`。

#### 15.4.4 状态文案

只允许使用：

- 未安装。
- 已安装。
- 可更新。
- 安装中。
- 更新中。
- 安装失败。
- 路径异常。
- 已检测。
- 未检测到。

不得使用：

- Deployed。
- Online node。
- Inference running。
- Uptime。
- Ping latency。

### 15.5 待处理中心

#### 15.5.1 模块目的

集中展示需要用户做决定或修复的事项。首页只展示最高优先级的 5 项，并提供 `查看全部`。

#### 15.5.2 待处理类型

- AI CLI 安装失败。
- AI CLI 存在更新。
- AI 工具路径失效。
- 待采纳 Skill。
- MCP 缺少 Secret。
- MCP 连接失败。
- 同名资产存在多个来源，需要选择纳管来源。
- Slash Command 待采纳。
- Apply 或 Rollback 失败。
- 高风险安全扫描结果。
- Plugin 权限待确认、组件冲突或安装损坏。

#### 15.5.3 首页演示数据

| 优先级 | 类型 | 标题 | 说明 | 操作 |
|---:|---|---|---|---|
| 1 | AI CLI 更新 | Claude Code CLI 可更新 | `1.0.33` → `1.0.35` | 更新 |
| 2 | MCP 缺少配置 | github 缺少 `GITHUB_TOKEN` | 完成 Secret 配置后才能启用 | 配置 |
| 3 | MCP 待采纳 | codegraph 发现 3 个来源 | 在 Codex、Claude Code、Cursor 中发现，需要选择纳管来源 | 处理 |
| 4 | Skill 待采纳 | brainstorming 尚未纳管 | 在 3 个 AI 工具中发现相同内容 | 采纳 |
| 5 | Slash Command 待采纳 | `/review` 尚未纳管 | 在 Codex CLI 中发现 | 采纳 |

待处理总数演示值：`7`。

列表底部入口：`查看全部 7 项`。

### 15.6 扩展资产概览

#### 15.6.1 模块目的

展示 Skill、MCP、Slash Command 三类能力资产，以及 Plugin 安装包的数量和当前管理状态。

#### 15.6.2 首页演示数据

| 资产类型 | 唯一资产总数 | 使用中 / 已配置 / 已检测 | 待处理 | 示例名称 | 入口 |
|---|---:|---:|---:|---|---|
| Skill | 12 | 8 | 4 | `openai-docs`、`brainstorming`、`finesse-ui`、`git-auto-commit` | 查看 Skill |
| MCP | 4 | 2 | 2 | `codegraph`、`github`、`playwright`、`filesystem` | 查看 MCP |
| Slash Command | 3 | 2 | 1 | `/commit`、`/review`、`/plan` | 查看 Slash Command |
| Plugin | 3 | 3 | 0 | `sites`、`browser`、`superpowers` | 查看 Plugin |

资产总数按唯一资产计算，不能把同一 Skill 在多个 AI 工具中的副本重复计数。

独立 Skill 与同名 Plugin Skill 是两个管理来源，分别计数。Plugin Package 只在 Plugin 行计数；其组件同时出现在能力行时，不表示组件是独立安装资产。

### 15.7 AI 工具资产分布

#### 15.7.1 模块目的

展示每个 AI 工具当前接入了多少扩展资产。该模块对应旧版首页中的“活跃 Harness”，但产品页面统一使用“AI 工具”称呼。

#### 15.7.2 首页演示数据

| AI 工具 | Skill | MCP | Slash Command | Plugin | 待处理 | 工具状态 |
|---|---:|---:|---:|---:|---:|---|
| Codex CLI | 8 | 2 | 2 | 2 | 3 | 已安装 |
| Claude Code CLI | 5 | 2 | 1 | 1 | 4 | 可更新 |
| Cursor | 3 | 1 | 0 | 0 | 3 | 已检测 |

该表中的数量是 AI 工具绑定数量，不等于扩展资产概览中的唯一资产数量。

点击某个 AI 工具后，进入该工具详情，并显示该工具下的 Skill、MCP、Slash Command 和 Plugin。

### 15.8 快捷操作

首页固定提供以下操作，不允许 Stitch 自行增加其他业务入口：

- `安装 AI 工具`
- `扫描本机`
- `导入 Skill`
- `添加 MCP`
- `新建 Slash Command`
- `浏览扩展商城`

不提供：

- Scan Network。
- Deploy Model。
- Add Vector DB。
- Connect OpenAI API。
- Start Inference。

### 15.9 最近操作

#### 15.9.1 模块字段

- 时间。
- 操作对象。
- 操作类型。
- 目标 AI 工具。
- 结果。
- 详情入口。

#### 15.9.2 首页演示数据

| 时间 | 操作对象 | 操作类型 | 目标 | 结果 |
|---|---|---|---|---|
| 今天 14:32 | Codex CLI | 检查更新 | 本机 | 已是最新 |
| 今天 14:26 | openai-docs | 启用 Skill | Claude Code CLI | 成功 |
| 今天 14:18 | github | 验证 MCP 配置 | Codex CLI | 缺少 `GITHUB_TOKEN` |
| 昨天 21:06 | `/commit` | 采纳 Slash Command | 统一库存 | 成功 |
| 昨天 20:41 | finesse-ui | 启用 Skill | Cursor | 成功 |

模块底部入口：`查看全部操作记录`。

### 15.10 本地服务状态

该模块仅展示 Skill King 自身运行状态，不展示 CPU、GPU、VRAM 或网络吞吐。

固定字段和演示值：

| 字段 | 演示值 |
|---|---|
| Skill King 服务 | 运行中 |
| 服务地址 | `http://127.0.0.1:16888` |
| 最近扫描 | 今天 14:32 |
| 统一库存 | 正常 |
| 最近备份 | 今天 14:26 |
| Doctor | 1 个提醒 |

### 15.11 首页加载、空状态和错误状态

#### 加载状态

- AI 工具状态、待处理中心、资产概览分别加载。
- 扫描过程中保留上次数据。
- 页面显示 `正在扫描本机 AI 工具与扩展资产`。

#### 首次使用空状态

- 标题：`尚未检测到 AI 工具`
- 说明：`安装 Codex CLI、Claude Code CLI，或重新检测已有 AI 工具。`
- 主操作：`安装 AI 工具`
- 次操作：`重新检测`

#### 无资产空状态

- 标题：`尚未发现扩展资产`
- 说明：`扫描 AI 工具目录、导入本地 Skill，或浏览扩展商城。`
- 操作：`扫描本机`、`导入 Skill`、`浏览扩展商城`

#### 错误状态

- AI 工具检测失败：保留其他工具数据，提供 `重新检测`。
- 单类资产加载失败：只影响对应模块，提供 `重试`。
- 本地服务断开：禁用安装和写入操作，提供 `重新连接`。

### 15.12 首页禁止展示的内容

Stitch 不得在首页增加以下内容：

- GPT、Claude、Llama 等模型运行状态。
- OpenAI API、Anthropic API 连接状态。
- Chroma DB、Vector DB、数据库节点。
- Local LLM、Inference Node、Operational Node。
- CPU、GPU、VRAM、磁盘、Network I/O。
- Ping、Latency、Uptime。
- Deploy、Deployed、Syncing、Idle 等基础设施状态。
- 通用 CLI 工具。
- 文件或配置 Diff。
- 与本 PRD 演示数据无关的虚构资产名称。

### 15.13 Stitch 原型输入约束

提交给 Stitch 时必须附带以下要求：

1. 页面名称固定为 `首页`，不要使用 `Local Asset Overview` 或 `Dashboard Core`。
2. 产品名称固定为 `Skill King`。
3. 使用第 15.4 至 15.10 节的演示名称和数字。
4. AI 工具只使用 `Codex CLI`、`Claude Code CLI`、`Cursor`。
5. Skill 只使用 `openai-docs`、`brainstorming`、`finesse-ui`、`git-auto-commit`。
6. MCP 只使用 `codegraph`、`github`、`playwright`、`filesystem`。
7. Slash Command 只使用 `/commit`、`/review`、`/plan`。
8. 不得增加模型、向量数据库、系统算力或网络监控内容。
9. 不得改变模块业务含义。
10. 视觉布局可自由设计，模块内容和名称不可自行改写。

### 15.14 首页验收标准

- AC-F03-01：首页第一屏能看到 AI 工具状态。
- AC-F03-02：首页第一屏能看到待处理事项。
- AC-F03-03：首页能区分 AI 工具和扩展资产。
- AC-F03-04：首页数量与 AI 工具页、资产页一致。
- AC-F03-05：扩展资产总数按唯一资产统计。
- AC-F03-06：AI 工具资产分布按绑定数量统计。
- AC-F03-07：未安装 Claude Code CLI 时可直接进入安装流程。
- AC-F03-08：单个模块加载失败不影响其他模块。
- AC-F03-09：首页不出现模型、数据库和硬件监控内容。
- AC-F03-10：Stitch 原型使用本节指定的演示名称和数据。

## 16. F-04 扫描与发现

### 16.1 扫描范围

- Harness 默认资产目录。
- 用户配置的额外目录。
- Skill King 统一库存。
- Harness 配置文件中的 MCP 定义。
- Slash Command / Prompt 目录。
- Plugin 安装目录和 manifest。
- Plugin 声明或目录中包含的组件。
- 已配置商城缓存和暂存区。

### 16.2 扫描结果

每个发现项至少包含：

- 资产类型。
- 名称。
- 描述。
- 来源路径。
- 所属 Harness。
- 管理归属：独立资产或所属 Plugin。
- `origin_plugin_id` 和 Plugin 组件相对路径，适用时填写。
- 内容 hash。
- 版本。
- 解析状态。
- 与统一库存的关系。
- 是否冲突。
- 是否需要 Secret。
- 最后修改时间。

### 16.3 识别规则

- 同名同 hash：视为内容一致。
- 同名不同 hash：视为内容冲突。
- 不同名称同 hash：提示可能重复，不自动合并。
- 扫描顺序必须先识别 Plugin 安装和所有目录，再扫描独立资产。
- Plugin 所有目录内的 Skill、MCP 或其他组件标记为 Plugin Component，不创建独立安装记录。
- 同名独立资产与 Plugin Component 保留为两个来源；即使 hash 相同，也不自动合并所有权记录。
- 同名来源同时进入同一 Harness 和作用域时，必须计算实际生效来源并标记覆盖或冲突。
- 统一库存存在、Harness 文件缺失：视为未启用。
- Harness 存在、统一库存不存在：视为待采纳。
- 受管文件被外部修改：标记本地已修改。

### 16.4 交互

- 支持全量扫描和单 Harness 扫描。
- 支持单资产刷新。
- 扫描可取消。
- 扫描结果必须保存时间和来源。
- 扫描完成后只更新观察状态，不自动写入文件。

### 16.5 验收标准

- AC-F04-01：扫描不会修改用户配置。
- AC-F04-02：同名不同内容必须标记冲突。
- AC-F04-03：扫描取消后保留上次完整结果。
- AC-F04-04：解析失败项仍显示路径和错误原因。

## 17. F-05 统一资产库存

### 17.1 功能要求

- 保存受管资产主副本。
- 保存资产元数据和来源信息。
- 保存资产与 Harness 的 Binding。
- 保存当前版本和已知上游版本。
- 保存本地修改状态。
- 保存扫描报告关联。
- 保存 Plugin Package、Plugin Installation、Plugin Component 和组件所有权。
- 支持打开资产目录。

### 17.2 资产列表通用字段

- 名称。
- 类型。
- 描述。
- 当前版本。
- 来源。
- 受管状态。
- Harness 覆盖数量。
- 风险状态。
- 更新状态。
- 最后修改时间。

### 17.3 通用筛选

- 资产类型。
- 使用状态。
- Harness。
- 来源。
- 风险等级。
- 是否存在更新。
- 是否本地修改。

### 17.4 通用操作

- 查看详情。
- 打开目录。
- 启用或停用 Binding。
- 更新。
- 扫描。
- 移除纳管。
- 卸载。
- 永久删除。

### 17.5 验收标准

- AC-F05-01：资产主副本和 Harness Binding 分开展示。
- AC-F05-02：资产可仅在部分 Harness 中启用。
- AC-F05-03：移除纳管默认不删除 Harness 文件。
- AC-F05-04：永久删除前展示全部受影响路径。
- AC-F05-05：Plugin Component 不会被误记为独立安装资产。
- AC-F05-06：同名独立资产与 Plugin Component 分别保留来源和管理归属。

## 18. F-06 Skill 管理

### 18.1 Skill 使用中页面

模块：

1. 使用中 / 待确认切换。
2. 搜索。
3. 状态、Harness、来源、风险筛选。
4. 排序。
5. 列表、看板、矩阵视图。
6. 批量选择。
7. Skill 列表。
8. 详情入口。

### 18.2 Skill 详情

至少展示：

- 名称、描述、版本。
- 来源仓库或本地来源，支持多管理器来源自动识别：
  - **Git 仓库**：解析工作区 remote、revision 与子路径。
  - **ccswitch**：读取本机 ccswitch 管理记录还原来源仓库与路径证据。
  - **skill-manager**：读取 `~/Library/Application Support/skill-manager` 或 `~/.local/share/skill-manager` 还原上游来源证据。
  - **Plugin**：识别 Plugin 安装目录及组件归属（`origin_plugin_id` 与组件相对路径）。
  - **skills.sh**：结合商城目录匹配与 `SKILL.md` 内置来源元数据识别 GitHub / 商城来源。
- 自定义分组（`customGroup`）与手动来源归因入口。
- 信任标签。
- Harness Binding。
- `SKILL.md` 渲染内容。
- 原始文件内容。
- 文件清单。
- 统一库存路径。
- Harness 路径。
- LLM Scan 最新结果和历史（V2）。
- 本地修改状态。
- 上游更新状态。
- 管理归属：独立 Skill 或来源 Plugin。
- 同名 Skill 的其他来源和实际生效来源。

### 18.3 Skill 操作

- 采纳（含 canonical 路径直接纳管：`register_canonical_candidate`）。
- 手动修改来源归因与自定义分组（`PATCH /api/skills/{skillId}/source`）。
- 编辑受管 Skill。
- 启用缺失 Harness。
- 停用指定 Harness。
- 批量启用。
- 运行安全扫描（V2）。
- 比较上游版本。
- 更新。
- 移除纳管。
- 卸载。
- 永久删除。

手动来源归因修改规则（仅限已纳管 Skill，未纳管候选返回 `409 skill_not_managed`）：

- `github` 模式：手动绑定 GitHub 仓库 URL 与可选子路径，开启上游跟踪（`upstreamState = tracked`），可选同时更新 `customGroup`。
- `local_custom` 模式：清除外部仓库跟踪并将来源标记为本地自定义（`upstreamState = native`，`evidenceKind = user_bound`），可选同时更新 `customGroup`。
- `group_only` 模式：仅修改或清空自定义分组 `customGroup`（长度上限 64 字符），不影响现有上游跟踪信息。

canonical 路径直接纳管规则：

- 若扫描发现候选 Skill 目录已位于 Skill King canonical store 路径下、但尚未登记进 `assets.json` manifest，采纳 Plan 生成单一动作 `register_canonical_candidate`，仅校验目录 `contentHash` 并在 manifest 中直接注册纳管，不移动或覆盖原目录文件。

只有 Skill King 已接管的独立 Skill 才能编辑。待确认 Skill、外部目录、Git 工作区、Harness cache 和 Plugin Component 均不得原地编辑。

Plugin 提供的 Skill 不允许直接执行独立编辑、更新、卸载或永久删除。这些操作必须跳转到所属 Plugin。用户需要独立管理时，可通过明确的“复制为独立 Skill”操作进入统一库存；独立副本保存 `pluginId + componentPath` 作为可选上游定位，Plugin 新版本只能产生 Incoming，不能直接覆盖独立副本。

### 18.4 待确认处理

- 内容完全一致：允许单项或批量采纳。
- 同名不同内容：分别展示各来源的完整内容、路径、版本和修改时间，由用户选择来源。
- 已有受管版本：分别展示当前版本和候选版本，允许替换、另存或忽略。
- 解析失败：不能采纳，需先修复或选择原样导入。
- 忽略支持临时忽略和永久忽略路径。

### 18.5 更新规则

- 只有受管独立 Skill 可以编辑和执行独立更新。
- Marketplace、GitHub、带稳定 remote 的 Git 仓库，以及复制为独立 Skill 的 Plugin Component 可以继续跟踪上游。
- 普通本地目录接管后默认不继续跟踪原目录，只保留来源证据。
- 更新自动发现、手动应用；检查更新不得修改受管副本。
- 更新使用 Base、Local、Incoming 目录级三方合并；Base 必须保持为纯上游快照。
- 无本地修改时允许完整采用 Incoming；无重叠文本修改可以生成自动合并结果，但仍需用户审阅 Plan。
- 重叠文本修改、删除/修改冲突和二进制双改必须停止应用，当前受管副本和 Harness Binding 保持不变。
- 用户可以保留本地、接受上游、手动合并或脱离上游。
- 更新后重新运行结构和安全校验；上游删除文件必须在 Plan 中单独标记。
- 完整规则见 [`受管 Skill 编辑与上游更新需求`](docs/requirements/managed-skill-editing-and-updates.md)。

### 18.6 验收标准

- AC-F06-01：用户可查看 Skill 在每个 Harness 的状态。
- AC-F06-02：冲突 Skill 不允许一键覆盖。
- AC-F06-03：本地修改存在时不能静默更新。
- AC-F06-04：Skill 删除前可查看文件清单和备份状态。
- AC-F06-05：Skill 页面可查看独立 Skill 和 Plugin 提供的 Skill，并明确区分来源。
- AC-F06-06：Plugin 详情只展示该 Plugin 自己拥有的组件。
- AC-F06-07：只有 Skill King 已接管的独立 Skill 可以编辑。
- AC-F06-08：本地修改与上游更新不冲突时，可以生成可审阅的三方合并 Plan。
- AC-F06-09：更新冲突期间当前 Skill 和 Harness Binding 保持可用且内容不变。
- AC-F06-10：更新自动发现，但任何更新应用都必须由用户确认。
- AC-F06-11：扫描能自动识别 Git、ccswitch、skill-manager、Plugin 与 skills.sh 多管理器来源证据，并在证据冲突或非法路径时降级为未知来源并输出诊断。
- AC-F06-12：已纳管 Skill 可通过 `PATCH /api/skills/{id}/source` 切换 `github`、`local_custom` 或 `group_only` 来源归因与自定义分组；未纳管 Skill 返回 `409`。
- AC-F06-13：已位于 canonical 路径下的未登记 Skill 可直接通过 `register_canonical_candidate` Plan 注册纳管，且不破坏原目录内容。

## 19. F-07 Slash Command 管理

### 19.1 现行实现模式（MVP/V1）与后续增强（V2）

- **现行实现模式（MVP/V1）**：
  - 直接扫描 5 个客户端的命令目录中的 Markdown（`.md`）命令文件：Codex（`~/.codex/prompts`）、Claude Code（`~/.claude/commands`）、Cursor（`~/.cursor/commands`）、OpenCode（`~/.config/opencode/commands`）、Antigravity（`~/.gemini/antigravity/global_workflows`）。
  - 按命令名聚合跨端文件，自动提取描述（优先解析 YAML frontmatter 中的 `description`，否则取正文首行），并检测各端内容是否一致（`synced` / `drifted` 跨端漂移检测）。
  - 通过 `GET /api/commands`、`POST /api/commands`、`DELETE /api/commands/{name}` 支持创建、编辑、按勾选目标客户端同步写入及跨端删除；修改、覆盖或删除前默认自动备份至 `<SK_DATA>/backups/commands-*`（删除支持可选跳过备份）。
- **后续增强项（V2）**：
  - 接入统一 Canonical Store 与 `Plan -> Review -> Apply` 管线。
  - 支持单命令映射到不同 Harness 的自定义名称及待确认采纳工作流。

### 19.2 页面模块

1. 统计摘要（总数、已同步、存在跨端漂移）与状态筛选。
2. 新建命令。
3. 搜索（V2 补充标签筛选与使用中/待确认切换）。
4. 命令列表与漂移标识。
5. 目标客户端覆盖勾选矩阵。
6. Markdown 编辑器与内容预览。
7. 同步计划预览（V2 接入统一 Plan）。

### 19.3 命令字段

- 命令名称（标准名称，仅支持字母、数字、点、横线和下划线）与斜杠展示名（`/<name>`）。
- 描述。
- Prompt 正文内容。
- 目标客户端勾选状态（`targets`）与各端真实文件路径（`paths`）。
- 跨端一致性状态（`inSync`：`synced` / `drifted`）。
- 最后修改时间。
- 后续增强（V2）：各 Harness 映射名称、标签、来源、统一库存 Binding 与版本。

### 19.4 创建、编辑与删除规则

- 名称去除前导 `/` 与 `.md` 后缀后校验合法性，正文不得为空。
- 保存时向所有勾选目标写入 `<name>.md`，并从未勾选但原存在文件的目标移除；写入变更与移除前默认自动备份原文件。
- 删除命令会清理全部 5 个客户端目录中的同名 `.md` 文件，默认先创建备份（`commands-del-*`）。
- Prompt 支持 Markdown。
- V2 接入统一库存后：映射名称冲突阻止保存，启用/同步走 Plan/Apply。

### 19.5 待确认规则（V2 增强）

- 同名同内容：允许批量采纳。
- 同名不同内容：分别展示每个候选命令的完整内容，由用户选择采纳来源。
- 名称不兼容：要求重命名或配置 Harness 映射。
- 采纳后保留原 Harness Binding。

### 19.6 验收标准

- AC-F07-01：能扫描 Codex、Claude Code、Cursor、OpenCode、Antigravity 五端 Slash Command 目录并准确检测跨端漂移。
- AC-F07-02：创建、编辑或删除 Slash Command 写入各端前默认自动创建备份。
- AC-F07-03：编辑内容未保存时提示确认，不能无提示离开。
- AC-F07-04（V2）：接入统一库存与 Plan/Apply 后，同一命令可映射到不同 Harness 名称并在 Apply 前发现命名冲突。

## 20. F-08 MCP 管理

### 20.1 现行实现模式（MVP/V1）与后续增强（V2）

- **现行实现模式（MVP/V1）**：
  - 扫描 5 个客户端的 MCP 配置文件：Antigravity（`~/.gemini/config/mcp_config.json`）、Claude Code（`~/.claude.json`）、Cursor（`~/.cursor/mcp.json`）、OpenCode（`~/.config/opencode/opencode.json`）、Codex（`~/.codex/config.toml`）。
  - 聚合同名 `stdio` / `http` MCP Server，记录跨端绑定（`bindings`）与各端配置路径（`configPaths`），并基于命令/路径特征自动推断来源类型（`builtin` 客户端内置、`external_app` 外部桌面应用、`local_tool` 插件/本地工具、`npx_cache` npx 临时缓存、`global_cli` 全局或按需 CLI、`remote` 远程 HTTP/SSE 服务、`user` 用户自定义）。
  - 所有环境变量仅返回脱敏掩码（`maskedEnv`），不回显明文值。
  - 自动执行可执行路径健康诊断：检测绝对路径命令失效（`broken_path`）与跨端配置漂移（`drift`），并给出 `suggestedCommand` 修复建议（如 PATH 中存在同名可执行文件则建议回退为命令名）；支持对 JSON 客户端执行一键断链修复（`POST /api/mcp/servers/{id}/fix`）。
  - 通过 `POST /api/mcp/servers` 与 `DELETE /api/mcp/servers/{id}` 支持跨端新增/更新（JSON 客户端）与删除（JSON 客户端 + Codex `config.toml` 段落清理），所有修改与删除默认先备份至 `<SK_DATA>/backups/mcp-*`。
- **后续增强项（V2）**：
  - 接入统一 Canonical Store 与 `Plan -> Review -> Apply` 管线。
  - MCP 实时连接测试（启动、握手、认证、能力发现阶段诊断）。
  - 独立 Secret 加密存储与生命周期管理（与配置文件解耦）。
  - 多来源配置待确认采纳工作流。

### 20.2 MCP 字段

- 名称、Transport 类型（`stdio` / `http`）。
- Command、Args、URL。
- 推断来源类型（`sourceType`、`sourceLabel`、`sourceDetail`）。
- 脱敏 Env 列表（`maskedEnv`，仅暴露 key 名称与掩码）。
- 各端绑定状态（`bindings`）与配置文件路径（`configPaths`）。
- 健康状态（`healthy` / `broken_path` / `drift`）、健康说明（`healthNote`）与诊断问题列表（`issues`，含 `currentCommand` / `suggestedCommand`）。
- 后续增强（V2）：版本、OAuth 状态、连接测试状态与最后测试时间。

### 20.3 页面模块

1. 状态汇总（总数 / 健康 / 需修复）与筛选（全部 / 健康 / 需修复）。
2. 搜索与来源/Transport 识别展示。
3. MCP 服务列表与健康/断链诊断卡片。
4. 断链一键修复入口与配置编辑/删除弹窗。
5. 后续增强（V2）：使用中/待确认切换、Harness 矩阵视图、独立 Secret 配置、连接测试与日志摘要。

### 20.4 Secret 规则

- 只展示 env key 名称与脱敏掩码（`••••••••`），不回显已保存原值。
- Secret 不进入配置摘要、日志、Toast、诊断复制内容。
- 后续增强（V2）：独立加密 Secret 存储；编辑时允许覆盖、不允许读取原值；删除 MCP 时独立确认是否清理关联 Secret。

### 20.5 多来源配置选择与连接测试（V2 增强）

- **多来源配置选择（V2）**：同名 MCP 来自多个 AI 工具且配置不一致时，按来源分别展示规范化配置（env value 脱敏），由用户选定一份作为统一库存受管版本；完全一致时允许批量采纳；不提供字段级或行级 Diff；Adapter 不支持的字段明确提示。
- **连接测试（V2）**：测试与保存分离，展示启动、握手、认证、能力发现阶段，支持超时和取消，失败展示脱敏错误且不自动删除配置。

### 20.6 验收标准

- AC-F08-01：Secret 不以明文返回前端（`maskedEnv` 仅返回掩码）。
- AC-F08-02：能扫描 5 个客户端的 MCP 配置、推断来源并自动识别绝对路径断链（`broken_path`）。
- AC-F08-03：对 JSON 客户端断链 MCP 可一键修复并在写入/删除前默认创建自动备份。
- AC-F08-04（V2）：接入 Canonical Store 后支持连接测试定位失败阶段、多来源配置采纳及独立 Secret 生命周期管理。

## 21. F-09 商城

### 21.1 商城类型与版本分期

- **当前版本（MVP/V1）**：
  - [Skill 商城](docs/requirements/skill-marketplace.md)：基于 skills.sh 搜索目录与 GitHub 来源准入，已完成浏览、搜索、详情预览与通过 Plan/Apply 安装的完整闭环。
- **后续版本（V2）**：
  - **MCP 商城**：发现、配置与安装 MCP Server。
  - **CLI 商城**：发现与安全安装审核过的官方 CLI（可安装不等于已适配深度管理，“AI 工具”页负责已适配工具的深度管理）。
  - **Plugin 商城**：发现、权限审查、组件预览与安装 Plugin Package。
  - **商城来源管理、批量安装与批量更新**。

Prompt / Command 不设独立商城类型。新的可复用工作流优先以 Skill 发布；需要组合多个组件时以 Plugin 发布。旧 Slash Command 仍可从本机扫描和迁移。

### 21.2 通用页面模块

1. 类型切换。
2. 搜索。
3. 分类筛选。
4. 来源筛选。
5. Harness 兼容性筛选。
6. 信任等级筛选。
7. 排序。
8. 资产列表。
9. 资产详情。
10. 下载和安装任务。

### 21.3 商城卡片字段

- 名称。
- 发布者。
- 简介。
- 类型。
- 最新版本。
- 安装量或热度。
- 更新时间。
- 信任标签。
- 支持 Harness。
- 本地状态。

### 21.4 详情字段

- 完整说明。
- 来源 URL。
- 发布者信息。
- 版本历史。
- License。
- 文件清单或安装命令。
- 权限要求。
- Secret 要求。
- 支持 Harness。
- checksum 或签名状态。
- 安全扫描结果。
- 本地版本和本地修改状态。
- Plugin 包含的组件清单、组件类型和数量。
- Plugin manifest 格式和目标 Harness。
- Plugin 安装、配置和升级期间需要的权限。
- CLI 官方仓库、官方安装渠道、平台/架构、包名、目标路径和管理适配等级。

### 21.5 安装流程

1. 下载到暂存目录。
2. 校验下载完整性。
3. 解析包结构。
4. 若为 Plugin，解析 manifest、组件、安装范围、权限和配置要求。
5. 运行基础静态检查。
6. 可选运行 LLM Scan。
7. 选择目标 Harness。
8. 填写必要配置。
9. 生成 Plan。
10. Apply。
11. 验证组件所有权和实际生效状态。

CLI 安装使用审核过的官方安装模板，不允许商城数据直接下发任意 shell 命令。安装后保存渠道、版本、包名、作用域和安装收据。

### 21.6 商城状态

- 未下载。
- 下载中。
- 下载失败。
- 已下载未纳管。
- 已纳管未启用。
- 部分启用。
- 全部目标启用。
- 有更新。
- 本地已修改。
- 不兼容。
- 已下架。
- CLI 可安装。
- CLI 已安装，暂不支持深度管理。
- CLI 已进入 AI 工具管理。

### 21.7 商城来源

- 来源通过 Adapter 接入。
- 每个来源保存名称、URL、类型、信任级别、更新时间和启用状态。
- 来源失败不影响其他来源结果。
- 离线时允许浏览缓存，并显示缓存时间。
- 已下架资产保留本地管理能力。

Skill 商城的首批搜索目录、GitHub 来源准入、信任、安全、预览和安装规则见 [`Skill 商城需求`](docs/requirements/skill-marketplace.md)。

### 21.8 验收标准

- AC-F09-01：点击资产卡片先进入详情，不直接安装。
- AC-F09-02：下载、纳管和启用状态分开展示。
- AC-F09-03：不兼容资产不能进入 Apply。
- AC-F09-04：下载失败可重试并清理暂存文件。
- AC-F09-05（V2）：商城保留 CLI 分类，并明确区分“可安装”与“已适配管理”。
- AC-F09-06（V2）：Plugin 安装前展示组件、权限、配置要求和目标 Harness。
- AC-F09-07（V2）：Plugin 组件不被登记成独立安装资产。
- AC-F09-08（V2）：CLI 只能使用审核过的官方来源和安装模板。
- AC-F09-09（V2）：商城安装的 CLI 即使暂无管理 Adapter，也保存可追溯的安装收据。

## 22. F-10 Plan 与 Apply

### 22.1 Plan 内容

- Operation 类型。
- 目标资产。
- 目标 Harness。
- 新增文件。
- 修改文件。
- 删除文件。
- 变更摘要。
- 风险等级。
- 冲突。
- Secret 脱敏信息。
- 备份路径。
- 可回滚性。
- 预计步骤。

Plan 只展示操作摘要、目标、路径和新增/修改/删除文件清单，不提供文件内容 Diff。

### 22.2 Plan 状态

- 生成中。
- 可执行。
- 需要补充配置。
- 存在冲突。
- 已过期。
- 已执行。
- 已取消。

### 22.3 Plan 失效规则

以下情况 Plan 自动失效：

- 目标文件 hash 变化。
- Harness 路径变化。
- 资产版本变化。
- 用户修改目标 Harness。
- Secret 配置状态变化。
- 另一个 Operation 修改同一目标。

### 22.4 Apply 阶段

1. 重新验证 Plan。
2. 获取文件锁。
3. 创建备份。
4. 写入临时文件。
5. 原子替换。
6. 更新 Manifest。
7. 验证目标文件。
8. 更新资产和 Binding 状态。
9. 写入 Audit。
10. 释放锁。

### 22.5 部分失败规则

- 每个 Harness 独立记录成功或失败。
- 成功结果不得被模糊成整体失败。
- 用户可重试失败项。
- 如一致性受损，提供整次 Operation 回滚。
- 回滚失败必须升级为最高优先级待处理事项。

### 22.6 验收标准

- AC-F10-01：任何文件写入前均存在 Plan。
- AC-F10-02：任何 Apply 前均创建备份。
- AC-F10-03：Plan 生成后文件变化会阻止执行。
- AC-F10-04：部分失败能逐 Harness 查看结果。
- AC-F10-05：重复点击 Apply 不产生重复任务。

## 23. F-11 操作历史与回滚

### 23.1 Operation 类型

- Scan。
- Adopt。
- Import。
- Install。
- Configure。
- Enable。
- Disable。
- Update。
- Remove management。
- Uninstall。
- Delete。
- Rollback。

### 23.2 操作历史字段

- Operation ID。
- 类型。
- 发起来源：Web 或 CLI。
- 操作对象：Asset、Plugin Package、Plugin Installation 或 Plugin Component。
- Harness。
- 开始和结束时间。
- 状态。
- Plan 摘要。
- 备份位置。
- 错误码。
- 是否可回滚。
- 原版本和目标版本。
- 执行渠道、退出码、失败阶段和脱敏失败摘要。
- 是否请求系统授权、是否执行恢复。

### 23.3 页面模块

1. **Skill / Plugin / AI Tool 三类操作聚合筛选面板**：统一拉取并合并 Skill 操作（`GET /api/operations`）、Plugin 操作（`GET /api/plugin-operations`）与 AI Tool 操作（`GET /api/tool-operations`），按时间倒序展示；支持按**实体类型**（全部 / Skill / Plugin / AI Tool）、**操作动作**（安装 / 更新 / 修复 / 卸载等）、**执行结果**（成功 / 失败 / 已取消）与**关键词**组合筛选。
2. Operation 列表（含动作徽标、目标对象、实体类型标签、开始时间与执行结果）。
3. Operation 详情弹窗（查看事件时间线、错误详情、执行渠道、退出码与失败摘要）。
4. 文件变更与备份信息。
5. 重试与历史手动回滚入口（历史手动回滚为当前版本待补齐项）。

全局侧边栏使用统一「操作记录 / 日志」入口，页内分为「应用日志」和「操作日志」。操作日志即结构化 Operation 历史，不保存完整 stdout/stderr。

### 23.4 临时实时执行输出

- 安装、更新、修复和卸载开始后，自动打开当次操作的实时输出窗口。
- 窗口只展示当前连接期间的脱敏 stdout/stderr、阶段、耗时和退出码。
- 用户关闭窗口后，已展示的输出立即销毁，不缓存、不回放、不持久化。
- 操作在窗口关闭后可继续后台执行；全局操作日志仅更新结构化状态和最终结果。
- 再次打开时不补发已错过的输出。

### 23.5 回滚规则

- **Apply / Update 失败自动回滚（已落地）**：
  - Skill 与 Codex Plugin 在 Apply 或 Update 阶段发生错误时自动触发回滚，恢复原目录/软连接/manifest 或原 Plugin selector、版本与启用状态，并在回滚后执行状态复核。
  - 回滚过程与结果写入 Operation 事件时间线（`rollback_started`、`rollback_succeeded`、`rollback_failed`）及 `rolledBack` 字段。
- **历史手动 Rollback（当前版本待补齐项）**：
  - 支持用户从操作历史页面打开已完成 Operation 并主动发起回滚，补齐时须遵循以下约束：
  - 回滚前生成 Rollback Plan。
  - 检查目标文件是否被外部修改；外部修改存在时必须展示冲突，默认不覆盖 Operation 之后的用户修改。
  - 手动回滚本身也记录为独立 Operation。

### 23.6 备份保留规则

- 默认保留最近 20 次写入操作备份。
- 默认最长保留 30 天。
- 两个条件任一达到即可清理更旧备份。
- 回滚失败关联的备份禁止自动清理。
- 用户可在设置中手动清理。

### 23.7 验收标准

- AC-F11-01：Web 和 CLI 操作进入同一历史。
- AC-F11-02：回滚前展示恢复文件清单。
- AC-F11-03：回滚不会静默覆盖后续外部修改。
- AC-F11-04：备份清理规则可查看和配置。
- AC-F11-05：侧边栏“日志 / 操作记录”在同一页内提供应用日志与聚合操作日志（支持按 Skill / Plugin / AI Tool 实体类型、动作、结果与关键词筛选）。
- AC-F11-06：关闭实时执行窗口后，原始输出不再可读，操作记录仍保留最终状态。
- AC-F11-07：Skill / Codex Plugin 的 Apply 或 Update 失败时自动触发回滚并记录回滚事件结果。

## 24. F-12 LLM 安全扫描

> **版本归属：V2 / 后续迭代（当前版本尚未开工）**。本节保留完整产品规格作为后续版本实施依据；当前版本通过路径校验、哈希核验、来源准入与备份机制保障写入安全，不阻塞本机资产管理闭环。

### 24.1 适用范围

- Skill 内容。
- Skill 附带脚本。
- MCP 安装命令和配置。
- 商城下载包。
- Slash Command 内容可选扫描。

### 24.2 Provider 配置字段

- 配置名称。
- Provider 类型。
- API endpoint。
- Model。
- API key。
- 是否启用。
- 最后验证时间。

### 24.3 扫描结果

- 总体风险等级。
- Finding 列表。
- Finding 类型。
- 严重级别。
- 文件和位置。
- 说明。
- 建议。
- 模型和扫描时间。
- 扫描版本。

### 24.4 风险类型

- 可疑命令执行。
- 文件系统高权限访问。
- Secret 收集或外传。
- 网络访问。
- Prompt injection。
- 隐藏指令。
- 破坏性操作。
- 供应链风险。
- 依赖下载。

### 24.5 业务规则

- LLM Scan 结果是辅助判断，不自动判定绝对安全。
- 高风险结果阻止默认一键安装，但允许用户查看后强制继续。
- 强制继续必须记录原因。
- Provider API key 本地加密或使用系统安全存储。
- 扫描请求不包含本机无关 Secret。

### 24.6 验收标准

- AC-F12-01：未配置 Provider 时仍可使用基础静态检查。
- AC-F12-02：扫描历史可追踪模型和时间。
- AC-F12-03：高风险强制继续会记录审计。
- AC-F12-04：Provider Secret 不回显。

## 25. F-13 导入与导出

> **版本归属：V2 / 后续迭代（当前版本尚未开工）**。本节保留本地目录/压缩包导入与脱敏资产清单跨机导出的完整规格，作为 V2 实施依据。

### 25.1 导入来源

- 单个目录。
- 多个目录。
- 压缩包。
- Git 仓库本地目录。
- Skill King Manifest。

### 25.2 导入流程

1. 选择来源。
2. 扫描候选资产。
3. 展示识别结果。
4. 标记无效项、重复项和冲突项。
5. 用户选择导入项。
6. 运行安全检查。
7. 生成 Plan。
8. Apply。

### 25.3 导出内容

- 资产清单。
- 版本。
- 来源。
- Harness Binding。
- 非敏感配置。
- 不导出 Secret value。

### 25.4 验收标准

- AC-F13-01：导入预览不会写入文件。
- AC-F13-02：无效资产不会进入批量 Apply。
- AC-F13-03：导出文件不包含 Secret value。
- AC-F13-04：导出清单可用于另一台机器的计划预览。

## 26. F-14 全局搜索与命令

> **版本归属：V2 / 后续迭代（当前版本尚未开工）**。注：macOS SwiftUI 客户端已在菜单栏与工具栏预留 `Cmd+K` 命令面板入口骨架；跨全量资产、Plugin、操作历史与设置的统一检索及快捷命令闭环在 V2 完整交付。

### 26.1 搜索范围

- 资产名称。
- Plugin 名称和 Plugin Component 名称。
- 描述。
- 来源。
- Harness。
- Operation ID。
- 设置页面。

### 26.2 快捷命令

- 打开首页。
- 扫描全部。
- 导入目录。
- 打开待确认 Skill。
- 打开待确认 MCP。
- 新建 Slash Command。
- 浏览商城。
- 查看失败 Operation。
- 运行 Doctor。

### 26.3 业务规则

- 写入类命令只负责进入对应流程，不在命令菜单中直接 Apply。
- 搜索结果标明类型和当前状态。
- 最近使用命令保存在本机。

### 26.4 验收标准

- AC-F14-01：用户可通过名称快速打开资产详情。
- AC-F14-02：命令菜单不能绕过 Plan。
- AC-F14-03：搜索不返回 Secret 内容。

## 27. F-15 设置

### 27.1 交互形态与分组架构（应用内全屏设置工作区）

设置中心正从传统单页表单转向**应用内全屏设置工作区方向（对标 Orca 风格）**，Web 端与 macOS SwiftUI 客户端均沿此交互架构演进：

- **左侧分组设置导航栏**：
  - 顶部固定「返回应用」按钮与实时关键字检索框（支持按分组名与设置关键词即时过滤）。
  - 导航分为三大分组：
    - **偏好设置**：通用（语言、更新策略）、快捷键（macOS 原生端）。
    - **AI 工具与资产**：工具更新源（npm 镜像源模式、自定义镜像 URL / `npmmirror` 快捷配置与失败回退官方源，联动 F-16）、存储与备份（共享库存、Plugin 仓库、备份与日志路径）。
    - **系统**：Go Core 引擎（macOS 端 Sidecar 状态、端口、版本与一键重启）、关于（版本与架构信息）。
- **右侧内容画布**：顶部展示面包屑（`设置 / <当前分组>`）与关闭按钮（macOS 端支持 `ESC` 快捷退出设置模式），主体采用单栏居中卡片分组展示具体配置项。

### 27.2 Harness 与工具更新源设置

- **工具更新源（已落地）**：配置 AI CLI 的 `npmRegistryMode`（`official` / `system` / `custom`）、自定义镜像地址（含 `npmmirror` 快捷填充）与 `fallbackToOfficial` 失败回退开关，实时预览当前生效源（`effectiveNpmRegistry`）与检测到的系统源。
- **Harness 设置**：
  - 启用状态、检测状态、根路径、配置路径、支持资产类型、重新检测与路径验证。

### 27.3 本地存储设置

- 统一库存路径。
- Manifest 路径。
- Database 路径。
- Backup 路径。
- Marketplace cache 路径。
- Log 路径。

### 27.4 扫描设置（V2 增强）

- Provider 管理。
- 默认 Model。
- 测试连接。
- 默认扫描范围。
- 高风险阻止策略。

### 27.5 商城设置（V2 增强）

- 来源列表。
- 启用开关。
- 信任级别。
- 最近同步时间。
- 刷新索引。
- 清理缓存。

### 27.6 写入与备份设置

- Apply 前确认，默认开启且不可关闭。
- 自动备份，默认开启且不可关闭。
- 保留次数。
- 保留天数。
- 外部修改检测。

### 27.7 通用设置

- 语言：中文、English。
- 主题偏好只保存选项，不在本 PRD 定义视觉方案。
- 启动后自动打开浏览器（CLI/Web 场景）。
- 版本检查。

### 27.8 诊断与引擎

- 运行 Doctor。
- 查看服务状态与 macOS Sidecar 引擎状态（支持一键重启 Sidecar）。
- 查看日志路径。
- 复制脱敏诊断信息。
- 重建索引。

### 27.9 验收标准

- AC-F15-01：路径修改前必须验证。
- AC-F15-02：保存单个设置分组不阻塞其他分组。
- AC-F15-03：复制诊断信息自动脱敏。
- AC-F15-04：自动备份不能被关闭。
- AC-F15-05：设置工作区支持分组导航、关键词即时过滤与快捷返回应用（macOS 端支持 `Cmd+,` 切入、`ESC` 返回），工具更新源配置保存后立即生效于后续 AI CLI 安装/更新操作。

## 28. F-16 AI 工具安装管理

### 28.1 管理范围

当前管理注册表已扩展至 12 个 AI 工具：

- **完整生命周期管理（AI CLI，支持安装、更新、修复、卸载，6 个）**：
  - Codex CLI（`@openai/codex` / Homebrew `codex`）
  - Claude Code CLI（`@anthropic-ai/claude-code` / Homebrew `claude-code`）
  - OpenCode（`opencode-ai` / Homebrew `opencode`）
  - OpenClaw（`openclaw`）
  - Gemini CLI（`@google/gemini-cli` / Homebrew `gemini-cli`）
  - Qwen Code（`@qwen-code/qwen-code`）
- **仅检测、版本/路径展示与资产接入（桌面应用，6 个）**：
  - Cursor（`Cursor.app` / `cursor`）
  - Antigravity（`Antigravity.app` / `Antigravity Prism.app` / `agy`）
  - Windsurf（`Windsurf.app` / `windsurf`）
  - VS Code（`Visual Studio Code.app` / `code`）
  - Trae（`Trae.app` / `trae`）
  - Kiro（`Kiro.app` / `kiro`）

后续计划继续扩展 Kimi Code 等更多 AI CLI 与桌面端工具。商城可安装的 CLI（V2）不会自动进入 AI 工具页；只有实现并验证管理 Adapter 的工具才进入管理注册表。

### 28.2 AI 工具字段

- 工具名称。
- 工具类型。
- 已安装 / 未安装 / 检测异常。
- 当前版本。
- 最新可用版本。
- 安装渠道。
- 安装路径。
- 可执行文件状态。
- 资产目录接入状态。
- 最后检测时间。

### 28.3 支持操作

- 安装。
- 选择稳定版或指定版本。
- 更新。
- 重新安装或修复。
- 卸载。
- 重新检测。
- 打开官方文档。
- 查看该工具下的 Skill、MCP、Slash Command 和 Plugin。

工具列表始终保留“管理”入口。存在更新时，“更新”作为额外快捷操作，不替换“管理”。管理界面内同样提供更新、修复和卸载。

### 28.4 安装渠道

- 每个 AI CLI 使用官方推荐安装方式。
- 可支持 npm、Homebrew、官方安装脚本或官方二进制包。
- 同一工具存在多个渠道时，默认推荐官方优先渠道。
- 已安装工具尽量识别原安装渠道，并使用相同渠道更新或卸载。
- 无法识别安装渠道时，禁止直接自动卸载；必须在 Web 界面展示风险和预计命令，由用户在弹窗中确认，不引导用户转到终端手工处理。

### 28.5 npm 镜像源与失败回退设置

针对通过 npm 渠道安装或更新 AI CLI 的网络稳定性需求，提供全局镜像源配置接口（`GET /api/tools/settings`、`PUT /api/tools/settings`）：

- **镜像源模式（`npmRegistryMode`）**：
  - `official`（默认）：使用官方 npm 源（`https://registry.npmjs.org/`）。
  - `system`：继承本机 npm 系统配置的 registry（未检测到时回退至官方源）。
  - `custom`：使用用户自定义的 HTTP/HTTPS 镜像 URL（服务端校验协议与主机名合法性并自动补齐尾斜杠）；前端设置提供一键填充 `npmmirror`（`https://registry.npmmirror.com/`）快捷按钮。
- **失败自动回退（`fallbackToOfficial`，默认开启）**：
  - 当选定非官方镜像源执行 npm 安装或更新失败时，自动回退至官方源重试并在操作日志中记录回退过程。
  - 单次工具操作（`POST /api/tools/{toolId}/actions/{action}`）亦支持传入 `forceOfficialRegistry: true` 强制走官方源。
- **配置视图回显**：接口返回 `effectiveNpmRegistry`（当前生效源）、`systemNpmRegistry`（探测到的系统源）与 `officialNpmRegistry`（官方源），便于用户在设置工作区直观核对。

### 28.6 安装流程

1. 检测平台、架构和依赖。
2. 获取可安装版本。
3. 用户选择版本和安装范围。
4. 展示安装渠道、完整命令、目标路径和预计影响。
5. 用户确认。
6. 执行安装。
7. 验证可执行文件和版本。
8. 检测资产目录。
9. 记录 Operation。

安装流程不提供命令文本 Diff。

### 28.7 更新流程

- 检测当前版本和最新版本。
- 展示版本号、发布时间和安装渠道。
- 用户点击更新后直接执行，不增加应用内二次确认。
- 更新完成后验证命令版本和资产目录。
- 更新失败时保留原版本状态，并提供重试或修复入口。
- 更新、修复、卸载执行时自动打开临时实时输出窗口。

### 28.8 卸载规则

- 展示安装渠道、可执行文件和受影响路径。
- 默认只卸载 AI CLI 程序。
- Skill、MCP、Slash Command、Plugin 和用户配置默认保留。
- 用户可单独选择是否清理缓存。
- 用户配置和资产目录不得默认删除。
- 需要管理员权限时，明确展示原因和命令；用户允许后由 Skill King 调起系统授权并继续执行，不静默提权，也不要求用户改用 CLI 执行。

### 28.9 AI 工具状态

- 未检测。
- 未安装。
- 安装中。
- 已安装。
- 有更新。
- 更新中。
- 安装失败。
- 更新失败。
- 卸载中。
- 卸载失败。
- 路径异常。
- 安装渠道未知。

### 28.10 Skill King 自身版本

- 在设置页显示当前版本、commit 和构建时间。
- 只提示 GitHub Release、Homebrew 或 npm wrapper 升级方式。
- Skill King 不在应用内自动更新自身。

### 28.11 验收标准

- AC-F16-01：可以检测管理注册表中全部 6 个 AI CLI 与 6 个桌面应用（含 Antigravity）的安装状态与版本。
- AC-F16-02：可以显示当前版本、安装路径和安装渠道。
- AC-F16-03：未安装 AI CLI 可从 AI 工具页发起安装。
- AC-F16-04：更新和卸载使用已识别的原安装渠道。
- AC-F16-05：卸载 AI CLI 默认保留资产和用户配置。
- AC-F16-06：需要提权时不静默执行。
- AC-F16-07：Cursor、Antigravity 等桌面应用只检测，不提供应用安装按钮。
- AC-F16-08：工具有更新时仍保留“管理”入口，更新作为额外操作。
- AC-F16-09：更新、修复和卸载展示当次临时实时输出，关闭后不可回放。
- AC-F16-10：用户点击“更新”后直接执行，不出现应用内二次确认。
- AC-F16-11：卸载确认在应用内弹窗完成，确认后由 Skill King 执行，不引导用户手工运行 CLI。
- AC-F16-12：需要管理员权限时，用户可在界面允许系统授权并继续操作。
- AC-F16-13：可通过 `GET/PUT /api/tools/settings` 切换 `official` / `system` / `custom`（含 `npmmirror` 快捷配置）npm 镜像源；开启 `fallbackToOfficial` 后镜像源失败能自动回退官方源重试。

## 29. F-17 Plugin 管理

### 29.1 产品定位

Plugin 是版本化安装包和组件生命周期所有者，不是普通 Asset。Plugin 可以包含 Skill、MCP、Slash Command / Prompt、Hook、Agent、App 或 Connector。

Plugin 页面管理安装包；Skill、MCP 等能力页面管理可用能力。Plugin Component 可以同时出现在所属 Plugin 详情和对应能力页面，但必须共用同一所有权记录，不能产生独立安装副本。

### 29.2 功能范围

1. 发现与来源分组：扫描 Plugin 安装目录、注册链与 manifest，识别来源（`marketplaceName` / `sourceKind`）、版本、运行路径和健康诊断。
2. 完全接管：把 Codex Plugin 完整包与注册链纳入 Skill King 管理链路，并通过目标 Harness 官方 Plugin 管理能力重新安装和持续管理。
3. 组件管理：展示 Plugin 内全部组件、类型、路径、状态和实际生效来源。
4. 启用与停用：通过 Plan/Apply 管线执行 Plugin 启用（`enable`）与停用（`disable`），并在变更后校验生效状态。
5. 版本更新与失败自动回滚：通过 Plan/Apply 执行 Plugin 更新（`update`）；更新过程中任意步骤失败或状态复核未通过时，自动回滚恢复原 selector、原版本与原启用状态并验证。
6. 卸载与审计：通过 Plan/Apply 执行 Plugin 卸载（`uninstall`）并校验移除完成，全部操作审计进入 `/api/plugin-operations`。
7. 多工具适配与商城扩展（V2）：扩展 Claude Code、Cursor 等 Harness 的 Plugin 生命周期管理，补齐 Plugin 商城浏览、全新下载安装、细粒度权限与 Secret 配置审查。

**版本分期**：当前版本（MVP/V1）已完成 **Codex Plugin** 的第 1–6 项完整本地生命周期管理（`GET/POST /api/plugins`、`GET /api/plugins/{pluginId}`、`POST /api/plugins/{pluginId}/plans/{enable|disable|update|uninstall}`、`POST /api/plans/{planId}/apply`、`GET /api/plugin-operations`）；多工具 Plugin 适配（Claude Code / Cursor）与 Plugin 商城归入 V2 后续阶段。

### 29.3 完全接管与 Harness 投放

Skill King 完全接管 Plugin，表示 Skill King 成为 Plugin Package 的唯一受管来源和操作入口；不表示 Codex、Claude Code 等 Harness 直接读取 Skill King 的包目录。

```text
Skill King 受管 Plugin Package
  -> Skill King 本地 Marketplace / Harness Adapter
  -> Harness 官方安装、更新、启停和卸载能力
  -> Harness 自己的安装记录与运行副本
  -> Harness 加载 Plugin
```

- Skill King 在 `<SK_DATA>/plugins/packages/<plugin-id>/<version>/` 保存完整、版本化、不可变的 Plugin Package。
- Skill King 为支持的 Harness 提供本地 Marketplace 或等价 Adapter，并把受管 Package 暴露为该 Harness 可安装的官方来源。
- Codex、Claude Code 等 Harness 仍使用自己的安装记录、配置和 Plugin cache。Harness 侧内容属于运行投放副本，不是 Skill King 规范源。
- 安装、更新、启用、停用和卸载必须调用 Harness 已公开的官方 CLI、API 或稳定配置契约。不得把直接改写 Harness 私有 cache 当作正式安装方式。
- `hardlink` 不属于 Plugin 投放模式。只有 Harness 官方明确支持目录软链接并直接从该目录加载时，Adapter 才能使用 `symlink`；否则使用官方 Marketplace、原生安装或官方允许的复制方式。
- 同一个受管 Plugin 可以分别投放到多个 Harness 和 scope。每次投放都创建独立 Plugin Installation，共享同一个受管 Plugin Package。
- Package 变更后，Skill King 根据 Harness 能力选择官方 `update`、重新安装、启停或卸载动作，而不是统一重复执行安装。
- Harness 不支持热加载时，操作完成后将 Installation 标记为“重启后生效”，不得宣称当前运行进程已经切换版本。

新 Plugin 的管理链路：

```text
获取完整 Plugin
  -> 写入 Skill King Package 版本仓库
  -> 注册或刷新 Skill King 本地 Marketplace
  -> 调用目标 Harness 官方安装能力
  -> 记录 Harness Installation、运行路径和所有权
```

已有 Plugin 的完全接管链路：

```text
识别现有来源、版本和安装范围
  -> 优先从原始可信来源取得同版本完整包
  -> 原始来源不可用时复制并校验现有完整安装包
  -> 写入 Skill King Package 版本仓库
  -> 确认目标 Harness 能从 Skill King 来源识别该 Plugin
  -> 解除原来源安装
  -> 通过 Harness 官方能力从 Skill King 来源重新安装
  -> 成功后切换所有权；失败则恢复原安装
```

- 接管前不得先删除原安装。
- 接管成功前，原 Plugin 的来源、版本、scope、启用状态和配置必须可恢复。
- Codex bundled、系统级 Plugin 或其他不允许替换来源的 Plugin 只能保持“已发现未纳管”，不得伪装成完全接管。

### 29.4 页面模块

- 概览。
- 组件。
- 目标工具与作用域。
- 配置与权限。
- 版本。
- 操作记录。

主要操作：安装、启用、停用、配置、更新、回滚、卸载和修复。

### 29.5 组件所有权与同名处理

假设存在独立 Skill `a`，同时 Plugin `b` 内也包含 Skill `a`：

```text
Standalone Skill: a
Plugin: b
  └── Plugin Component: a
```

- 系统保存两个来源和两套所有权，不自动合并。
- Skill 页面可显示为两项，或聚合为 `a` 的两个来源；无论采用哪种视图，都必须明确标记“独立安装”和“来自 Plugin b”。
- Plugin `b` 详情只显示属于 `b` 的组件，不显示独立 Skill `a`。
- 两个来源内容 hash 相同，只能标记内容重复，不能合并安装和所有权记录。
- 两个来源同时对同一 Harness 和作用域生效时，必须显示实际生效来源、覆盖顺序或冲突状态。

### 29.6 生命周期规则

- Plugin Component 默认不能单独更新、卸载或永久删除。
- Plugin 更新、回滚和卸载必须以 Plugin Package 为操作单位，并覆盖其所有受管组件。
- Plugin 更新先新增不可变 Package 版本，再通过目标 Harness Adapter 切换对应 Installation；不得原地覆盖当前 Package 版本。
- 停用和卸载先调用 Harness 官方能力移除运行投放和安装状态，再更新 Skill King Installation 记录。
- 卸载 Plugin 只能删除所有权记录确认属于该 Plugin 的文件、目录和配置投影。
- 删除某个 Harness 的 Installation 不得删除其他 Harness 仍在使用的 Package。只有 Package 已无 Installation 引用时，才能清理受管版本。
- 同名独立资产不受 Plugin 卸载影响。
- 用户可显式选择“复制为独立 Skill”。复制操作将组件写入统一库存并创建新的独立所有权记录。
- 独立副本不参与原 Plugin Installation 的整体更新和卸载，但可以保存 `pluginId + componentPath`，通过独立 Skill 更新流程继续跟踪对应上游组件。

### 29.7 验收标准

- AC-F17-01：能识别 Plugin manifest、版本、来源、目标 Harness 和组件清单。
- AC-F17-02：Plugin Component 不会被误记为独立安装资产。
- AC-F17-03：同名独立资产与 Plugin Component 均可查看，并明确显示来源和管理归属。
- AC-F17-04：Plugin 详情只展示该 Plugin 拥有的组件。
- AC-F17-05：安装和更新前展示新增权限、配置要求和全部受影响组件。
- AC-F17-06：卸载 Plugin 不删除同名独立资产或其他 Plugin 的组件。
- AC-F17-07：同一 Harness 存在多个同名来源时，能显示实际生效来源或冲突。
- AC-F17-08：Plugin 安装、更新、回滚、卸载和修复均有 Plan、Backup 和 Operation。
- AC-F17-09：受管 Plugin 通过目标 Harness 的官方 Marketplace、CLI、API 或稳定配置契约完成安装，不直接改写私有 cache 冒充安装。
- AC-F17-10：Harness 能正常识别并加载由 Skill King 来源安装的 Plugin，且 Skill King 能显示对应 Installation 和实际运行路径。
- AC-F17-11：已有 Plugin 接管成功后，Package 规范源位于 Skill King，Harness 侧保留自己的安装记录和运行副本。
- AC-F17-12：已有 Plugin 接管失败时恢复原来源、版本、scope、启用状态和配置，不留下两个同时生效的来源。
- AC-F17-13：同一 Package 投放到多个 Harness 时，各 Installation 可独立更新、启停和卸载；删除一个 Installation 不影响其他 Harness。
- AC-F17-14：不支持热加载的 Harness 在 Plugin 变更后明确显示“重启后生效”。
- AC-F17-15：Plugin 投放不使用 hardlink；symlink 仅在 Harness 官方契约明确支持时使用。

## 30. F-18 Rules 全局规则管理

### 30.1 产品定位与分层模型

不同 AI 工具各自维护全局指令文件（如 `AGENTS.md`、`CLAUDE.md`、`GEMINI.md`、`global.mdc`），手工维护极易导致规范漂移、重复片段堆积与相互覆盖。F-18 提供「**通用基线（`base`） + 工具专属（`harness`）**」的分层全局规则管理：

- 受管规则与排序状态持久化存储于 `<SK_DATA>/shared/rules/rules.json`。
- 同步至各客户端规则文件时，采用显式托管区块标记（`<!-- SKILL_KING_MANAGED_START -->` ... `<!-- SKILL_KING_MANAGED_END -->`）执行安全合并：只重写托管区块内容，保留区块外的用户本地手写规则。

### 30.2 目标覆盖矩阵

当前支持扫描、预览与同步 5 个 AI 工具的全局规则文件：

| 目标 ID | AI 工具 | 默认全局规则路径 |
|---|---|---|
| `codex` | Codex CLI | `~/.codex/AGENTS.md` |
| `antigravity` | Antigravity | `~/.gemini/GEMINI.md` |
| `claude` | Claude Code | `~/.claude/CLAUDE.md` |
| `cursor` | Cursor | `~/.cursor/rules/global.mdc` |
| `opencode` | OpenCode | `~/.config/opencode/AGENTS.md` |

### 30.3 核心能力与业务规则

1. **多端规则扫描与状态识别（`GET /api/rules`）**：
   - 检查每个目标文件是否存在、托管区块是否与最新规则基线一致、区块外是否存在已收编的旧重复段落。
   - 计算目标状态：`synced`（已同步）、`drift`（存在差异或待去重，需要同步）、`unmanaged`（仅存在未纳管本地内容）、`missing`（文件尚未创建）。
2. **规则 CRUD 与目标绑定（`POST /api/rules`、`DELETE /api/rules/{id}`）**：
   - 支持创建、编辑和删除规则块（标题、摘要、Markdown 正文、作用域 `base`/`harness` 及逐目标生效开关 `targets`）。
3. **未纳管规则块解析与去重采纳（`POST /api/rules/targets/{targetId}/adopt`）**：
   - 自动解析托管区块外的显式注释块（`<!-- <NAME>_START --> ... <!-- <NAME>_END -->`）与二级标题 Markdown 章节（`## ...`），并与现有受管规则比对标记为 `synced`、`conflict` 或 `local_only`。
   - 支持逐块决策：采纳为通用基线（`base`）、采纳为当前工具专属（`harness`）、保留现有基线（`use_base`）、忽略（`ignore`）或丢弃清理（`discard`，清理前默认备份至 `<SK_DATA>/backups/rules-discard-*`）。
   - 同步时自动检测并剥离区块外与受管规则同名或正文等价的旧重复片段，避免同一规则在文件中重复出现。
4. **全局排序与单目标自定义排序**：
   - `POST /api/rules/reorder`：按作用域调整通用基线或工具专属规则的全局默认顺序（Web 与 macOS 端均支持拖拽/上下调整）。
   - `POST /api/rules/targets/{targetId}/order`：为指定目标覆盖生效顺序（`targetOrder`），传空列表时恢复继承全局顺序。
5. **Unified Diff 预览与一键同步**：
   - `GET /api/rules/targets/{targetId}/diff`：实时计算目标文件当前内容与合并后结果的 Unified Diff（`meta` / `add` / `del` / `ctx` 行）、生效规则数及预计备份路径。
   - `POST /api/rules/sync`：支持按指定 `targetIds` 单端同步或对全部 `needsSync = true` 目标一键同步；写入前自动备份原文件至 `<SK_DATA>/backups/rules-*`。

### 30.4 验收标准

- AC-F18-01：能扫描 Codex、Antigravity、Claude Code、Cursor、OpenCode 五端全局规则文件并准确识别 `synced`、`drift`、`unmanaged` 与 `missing` 状态。
- AC-F18-02：能正确解析托管区块外的显式注释块与 `##` 章节，支持逐块采纳为通用基线或工具专属规则，并在同步时自动去重已收编旧内容。
- AC-F18-03：支持全局规则排序及单目标自定义生效排序，且排序变化立即体现在目标 Diff 预览中。
- AC-F18-04：同步写入前能预览完整 Unified Diff；执行同步时保留托管区块外未收编的本地手写内容，并自动备份原文件。
- AC-F18-05：Web 端与 macOS 原生客户端均通过同一 Rules API 完成创建、采纳、排序、Diff 预览与一键同步。

## 31. F-19 Hooks 钩子治理

### 31.1 产品定位与阶段范围

各 AI 工具及插件注册的生命周期 Hook 在卸载工具、移动目录或更换工作区后常遗留指向不存在脚本的「僵尸 Hook」，导致每次会话启动或工具调用反复报错或拖慢执行。F-19 提前从原 V2 规划落地为**跨工具 Hook 盘点、断链健康诊断与带备份一键清理**能力；Hook 创建、编辑与受管模板同步留待后续版本（V3）。

### 31.2 扫描范围与配置适配

通过 `GET /api/hooks` 盘点以下 5 类本机 Hook 注册源：

| 工具 / 来源 | 配置文件路径 | 解析结构 | 是否允许清理 |
|---|---|---|---|
| Claude Code | `~/.claude/settings.json` | 嵌套事件 `hooks.<Event>[].hooks[].command` | 允许 |
| Gemini CLI | `~/.gemini/settings.json` | 嵌套事件 `hooks.<Event>[].hooks[].command` | 允许 |
| Cursor | `~/.cursor/hooks.json` | 扁平事件 `hooks.<Event>[].command` | 允许 |
| Antigravity | `~/.gemini/config/hooks.json` | 分组事件 `<groupName>.<Event>[].command` | 允许 |
| Antigravity 插件 | `~/.gemini/config/plugins/*/hooks.json` | 分组事件（标记为插件来源） | 只读（`removable = false`） |

### 31.3 健康诊断与清理规则

1. **脚本路径提取与断链诊断**：
   - 从 Hook 命令中提取引号包裹的绝对路径、常见脚本绝对路径（`.sh`/`.mjs`/`.js`/`.cjs`/`.py`/`.rb`/`.zsh`/`.bash`）及相对路径（`./...`），忽略 `/bin/sh`、`/dev/*` 等系统路径。
   - 检查脚本文件是否存在，判定状态：`healthy`（健康）、`zombie`（脚本路径不存在，附具体缺失路径说明）、`disabled`（配置中 `enabled: false`）。
   - 列表默认将 `zombie` 置顶排序，便于优先处理。
2. **来源归因**：
   - 自动识别并标注来源：插件注册标注 `插件: <pluginName>`；路径/命令含 Orca 或 Dimo 特征分别标注 `Orca 残留` / `Dimo`；其余标注 `用户配置`。
3. **带备份一键清理（`POST /api/hooks/clean`）**：
   - 支持指定 `ids` 单项清理，或传空 `ids` 一键清理全部可移除的 `zombie` Hook；只读插件 Hook 始终被跳过。
   - 按配置文件聚合修改，每个受影响配置文件只备份一次、重写一次；当 `backup: true` 时备份至 `<SK_DATA>/backups/hooks-*`。
   - 前端（Web 与 macOS 端）在执行清理前提供明确确认弹窗，支持选择「备份并清理」或「直接清理」。

### 31.4 验收标准

- AC-F19-01：能准确扫描 Claude Code、Gemini CLI、Cursor、Antigravity 及 Antigravity 插件的 Hook 注册记录并汇总健康/僵尸/禁用统计。
- AC-F19-02：当 Hook 引用的绝对或相对脚本路径不存在时，必须标记为 `zombie` 并展示具体断链路径原因。
- AC-F19-03：Antigravity 插件注册的 Hook 标记为只读（`removable = false`），不得被一键清理误删。
- AC-F19-04：执行带备份清理后，受影响配置文件先落盘备份，再精确移除目标 Hook 条目且不破坏同一配置文件中的其他健康 Hook 与配置字段。
- AC-F19-05：清理完成后自动复扫并返回最新 Hook 快照。

## 32. F-20 macOS SwiftUI 原生客户端

### 32.1 产品定位与「一核双壳」原则

为在 macOS 主力开发平台上提供原生响应速度、系统级窗口层次与独立桌面工作区，Skill King 采用「**一核双壳（One Core, Two Shells）**」架构（详设见 [`macOS SwiftUI 原生客户端设计规范`](docs/superpowers/specs/2026-12-14-macos-swiftui-app-design.md)）：

- **唯一核心引擎（Go Core）**：`internal/*` 独占全部扫描、Plan/Apply、Backup/Rollback、Harness 适配、Rules/Hooks/MCP/Commands 治理与本地持久化逻辑。
- **双端外壳**：macOS SwiftUI 原生客户端与 Vue 3 Web UI 共用同一套 `api/openapi.yaml` 契约与本地 HTTP API；严禁 UI 层直接读写 `~/.codex`、`~/.claude`、`~/.cursor`、`~/.gemini` 或 SQLite。

### 32.2 Go Sidecar 生命周期与 Bearer Token 鉴权

- **内嵌与启动**：`SkillKing.app` 内嵌 `Contents/Helpers/skill-king-core`（开发态支持 `SKILL_KING_CORE_BIN` 与本地构建产物回退），由 `SidecarSupervisor` 拉起：
  ```text
  skill-king-core serve --host 127.0.0.1 --port 0 --headless --auth-token-stdin
  ```
- **环境继承与端口隔离**：
  - 启动前采集用户登录交互 Shell 环境（`PATH`、代理变量、`NVM_DIR`、`NPM_CONFIG_REGISTRY`、`HOMEBREW_PREFIX`）并补充常见 macOS 开发者工具目录（nvm/volta/fnm/asdf/Homebrew/`~/.local/bin`），避免 Finder 启动 App 找不到 CLI 工具。
  - 绑定随机空闲本地端口并从 `stdout` 解析单行 JSON 就绪握手（`{"host","port","pid","version"}`），不写全局 `runtime.json`，与终端 `skill-king start` 完全隔离、可安全共存。
- **临时 Bearer Token 鉴权**：
  - 每次拉起 Sidecar 时生成 32 字节随机高熵 Token，通过 `stdin` 传给 Go Core 并保持管道打开；Go Core 对全部 `/api/*` 请求使用常量时间比对校验 `Authorization: Bearer <token>`，防止本机其他未授权进程调用。
- **优雅回收与异常自愈**：
  - App 正常退出（`applicationWillTerminate`）时关闭 `stdin`、发送 `SIGTERM` 等待优雅回收，超时后兜底 `SIGKILL`。
  - App 异常崩溃时，`stdin` EOF 触发 Go Core 自动退出，避免僵尸进程；Sidecar 意外退出时客户端展示错误状态并支持在设置工作区「Go Core 引擎」一键重启。

### 32.3 原生导航与交互规范

- **macOS 26 Liquid Glass 双层约束**：
  - **功能层（Functional Layer）**：原生左侧边栏、顶部悬浮胶囊工具栏（上下文分段控件与操作按钮）、Sheets/Popovers 采用 Liquid Glass 材质。
  - **内容层（Content Layer）**：主画布、列表行、详情卡片、代码/Markdown 预览与 Diff 视图严禁使用玻璃材质，使用高对比度语义底色，并自动适配系统浅/深色外观及无障碍降级（Reduce Transparency / Increase Contrast / Reduce Motion）。
- **导航分组与视图结构**：
  - 左侧原生分栏导航分为**工作区**（总览、Skills、Plugin、全局规则、MCP 服务器、Slash command、Hooks、AI 工具）与**系统与生态**（发现商城、日志与审计）。
  - 中间主内容区配合模块上下文分段工具栏（如 Skills 使用中/待确认、Rules 通用基线/工具专属/各端生效状态、MCP 全部/健康/需修复、Hooks 全部/僵尸/正常、Logs 应用日志/操作日志）。
  - 右侧支持可折叠 Inspector 详情栏，以及应用内 **Orca 风格全屏设置工作区**（`Cmd+,` 切入，`ESC` 返回应用）。
  - 系统菜单提供 `Cmd+R` 重新扫描本机、`Cmd+,` 打开设置、`Cmd+K` 命令面板入口骨架。

### 32.4 验收标准

- AC-F20-01：启动 `SkillKing.app` 能自动拉起内嵌 Go Sidecar、完成 stdout JSON 端口握手，且与同时运行的 `skill-king start` 互不冲突。
- AC-F20-02：Sidecar 强制校验 `Authorization: Bearer <token>`，未授权或错误 Token 请求 `/api/*` 返回 `401`。
- AC-F20-03：App 正常退出或异常终止后，系统进程列表中不残留 `skill-king-core` 僵尸进程。
- AC-F20-04：通过 Finder 直接启动 App 时，Sidecar 能正确识别 nvm/Homebrew/`~/.local/bin` 中的 AI CLI（如 `codex`、`claude`、`opencode`）。
- AC-F20-05：SwiftUI 端覆盖总览、Skills、Plugin、Rules、MCP、Slash Command、Hooks、AI 工具、Skill 商城、日志审计与全屏设置工作区，且全部读写均经由 Go Core HTTP API 完成。
- AC-F20-06：Sidecar 异常断开时界面给出明确状态提示，并支持在设置中一键重启引擎。

## 33. 状态模型

### 33.1 资产生命周期

```text
未发现
  ↓
已发现未纳管
  ↓ Adopt / Download
已进入统一库存
  ↓ Configure
已配置
  ↓ Enable
部分 Harness 启用 / 全部目标启用
  ↓ Disable
已停用
  ↓ Remove / Uninstall / Delete
已移除纳管 / 已卸载 / 已删除
```

附加状态：

- 有更新。
- 本地已修改。
- 存在冲突。
- 缺少配置。
- 扫描风险。
- 操作失败。
- 不兼容。

### 33.2 Operation 状态

- Pending。
- Planning。
- Awaiting review。
- Running。
- Partially succeeded。
- Succeeded。
- Failed。
- Cancelled。
- Rolling back。
- Rolled back。
- Rollback failed。

### 33.3 Harness 状态

- 未检测。
- 未安装。
- 已检测可用。
- 已检测只读。
- 路径异常。
- Adapter 不支持。
- 已禁用。

### 33.4 AI CLI 状态

- 未检测。
- 未安装。
- 安装中。
- 已安装。
- 有更新。
- 更新中。
- 安装失败。
- 更新失败。
- 卸载中。
- 卸载失败。
- 安装渠道未知。

### 33.5 Plugin 状态

- 未发现。
- 已发现未纳管。
- 已安装。
- 部分启用。
- 全部目标启用。
- 有更新。
- 权限待确认。
- 缺少配置。
- 组件冲突。
- 安装损坏。
- 更新失败。
- 卸载失败。

### 33.6 Rules 目标状态

- `synced`：已与最新受管规则基线同步，无重复旧片段。
- `drift`：托管区块存在差异、尚未写入托管区块或区块外存在待去重的已收编旧内容。
- `unmanaged`：目标文件存在本地规则但尚未接入托管区块。
- `missing`：目标全局规则文件尚未创建。

### 33.7 Hooks 健康状态

- `healthy`：Hook 引用的脚本路径存在且处于启用状态。
- `zombie`：Hook 引用的绝对或相对脚本路径不存在（失效僵尸 Hook）。
- `disabled`：Hook 在客户端配置中已禁用。

## 34. 空状态

### 34.1 首次使用空状态

- 无资产：扫描本机、浏览 Skill 商城（V2 补充本地目录导入）。
- 无 AI CLI：进入 AI 工具页安装 Codex CLI、Claude Code CLI 等已适配 AI CLI。
- 无 Harness：重新检测、手动添加路径。
- 无商城来源：启用默认来源。

### 34.2 筛选无结果

- 展示当前筛选条件。
- 提供清除筛选。
- 不误导用户再次安装资产。

### 34.3 已完成状态

- 无待确认项：显示当前配置已对齐。
- 无冲突：显示最近扫描时间。
- 无失败 Operation：说明当前无待恢复任务。
- 无僵尸 Hook：显示当前客户端 Hook 配置健康。

### 34.4 能力不可用

- 权限不足、平台不支持、Adapter 不支持必须单独说明。
- 不可伪装为普通空数据。

## 35. 加载状态

### 35.1 首屏加载

- 页面框架先显示。
- 各模块独立加载。
- 超过 10 秒显示当前步骤和取消入口。

### 35.2 刷新

- 保留旧数据。
- 标记正在刷新。
- 完成后更新最近扫描时间。

### 35.3 长任务

- 下载、扫描、Apply、Rollback 可后台继续。
- 用户离开页面后任务不终止。
- 全局任务入口显示进度。
- 支持取消的阶段必须提供取消操作。

### 35.4 写入任务

展示阶段：

1. 生成 Plan。
2. 等待确认。
3. 创建备份。
4. 写入。
5. 验证。
6. 完成或失败。

## 36. 错误处理

### 36.1 错误类型

- 服务连接失败 / Sidecar 启动或握手失败。
- 鉴权失败（Bearer Token 缺失或无效）。
- 路径不存在。
- 权限不足。
- 文件锁失败。
- 文件被外部修改。
- 解析失败。
- 下载失败。
- checksum 不匹配。
- Secret 缺失。
- MCP 路径断链 / 连接失败（V2）。
- Hook 脚本路径断链（僵尸 Hook）。
- Apply 部分失败。
- Rollback 失败。

### 36.2 错误展示要求

- 短提示说明结果。
- 详情包含错误码、阶段、目标和建议。
- 日志内容必须脱敏。
- 错误详情可复制脱敏版本。
- 提供重试、重新扫描、重新生成 Plan、一键重启 Sidecar 或回滚入口。

### 36.3 降级规则

- 单个模块失败不阻塞其他模块。
- 单个 Harness 失败不阻塞其他 Harness。
- 商城来源失败不阻塞本地管理。
- 非官方 npm 镜像源失败且开启 `fallbackToOfficial` 时自动回退官方源重试。
- LLM Provider 失败不阻塞基础静态扫描（V2）。

## 37. 批量操作

### 37.1 支持操作

- 批量采纳完全一致资产。
- 批量启用缺失 Harness。
- 批量停用。
- 批量同步漂移 Rules 目标。
- 一键清理全部可移除僵尸 Hook。
- 批量扫描。
- 批量检查更新。
- 批量更新无冲突资产（V2）。
- 批量卸载。

### 37.2 规则

- 批量操作先分类：可自动处理、需要人工确认、存在冲突。
- 冲突项不进入自动 Apply。
- 每项保留独立结果。
- 部分失败允许只重试失败项。
- 批量永久删除要求二次确认。

## 38. 搜索、筛选与排序

### 38.1 搜索字段

- 名称。
- 描述。
- 来源。
- 标签 / 自定义分组。
- Harness。

### 38.2 筛选条件

- 资产类型。
- 使用状态 / 健康状态。
- Harness。
- 来源。
- 风险（V2）。
- 更新状态。
- 本地修改。
- 兼容平台。

### 38.3 排序

- 名称。
- 最近修改。
- 最近安装。
- Harness 覆盖。
- 规则生效顺序（全局顺序 / 单目标自定义顺序）。
- 风险等级（V2）。
- 更新可用。
- 商城热度。

### 38.4 规则

- 条件写入 URL（Web 端）。
- 刷新后保留。
- 提供清除全部条件。
- 显示结果数量。

## 39. 移动端功能要求

移动端是辅助管理入口。支持查看状态、搜索、轻量启停、审批 Plan 和查看 Operation。

### 39.1 必须支持

- 首页。
- 资产列表和详情。
- 搜索和筛选。
- 单项启用、停用。
- Plan 审查。
- Operation 进度和结果。
- 设置查看。
- 错误处理和回滚确认。

### 39.2 可降级

- Harness 大型矩阵。
- 多来源内容同时查看。
- 大批量冲突处理。
- 复杂 Slash Command 与 Rules 排序/Diff 编辑。
- 大型 MCP 配置对比。

降级能力仍提供入口，并提示使用桌面端完成。

### 39.3 功能规则

- 长路径可复制和横向查看。
- 表格数据转为逐项详情。
- 关键写入操作不因移动端省略风险信息。
- 批量操作不能遮挡任务结果。

## 40. 数据对象要求

### 40.1 Asset

- `id`
- `kind`
- `name`
- `description`
- `version`
- `source`（含多管理器 provenance 与可选 `customGroup`）
- `managed_status`
- `content_hash`
- `local_modified`
- `update_available`
- `risk_status`
- `created_at`
- `updated_at`

### 40.2 Binding

- `subject_type`：`asset` 或 `plugin_component`
- `subject_id`
- `harness_id`
- `enabled`
- `target_path`
- `observed_hash`
- `sync_status`
- `effective_source`
- `shadowed_by`
- `last_applied_at`
- `last_error`

### 40.3 Harness

- `id`（`codex`、`claude_code`、`cursor`、`opencode`、`openclaw`、`antigravity`）
- `kind`
- `display_name`
- `detected`
- `enabled`
- `root_path`
- `config_path`
- `writable`
- `supported_asset_kinds`
- `adapter_version`

### 40.4 Plan

- `id`
- `operation_type`
- `subjects`：操作对象类型和 ID 列表
- `target_harnesses`
- `file_changes`
- `change_summary`
- `risk_level`
- `conflicts`
- `backup_required`
- `expires_at`
- `status`

### 40.5 Operation

- `id`
- `plan_id`
- `type`
- `source`
- `status`
- `started_at`
- `finished_at`
- `events`
- `backup_id`
- `error_code`
- `rolled_back`
- `rollback_available`

### 40.6 Scan Report（V2）

- `id`
- `subject_type`
- `subject_id`
- `scanner_type`
- `provider`
- `model`
- `risk_level`
- `findings`
- `created_at`

### 40.7 Plugin Package

- `id`
- `format`
- `name`
- `description`
- `version`
- `source`
- `manifest`
- `checksum`
- `management_state`
- `canonical_path`
- `supported_harnesses`
- `permissions`
- `risk_status`
- `created_at`
- `updated_at`

### 40.8 Plugin Component

- `origin_plugin_id`
- `component_id`
- `kind`
- `name`
- `relative_path`
- `content_hash`
- `managed_by`，固定为 `plugin`
- `detachable`
- `status`

### 40.9 Plugin Installation

- `id`
- `plugin_id`
- `harness_id`
- `scope`
- `enabled`
- `installed_version`
- `distribution_adapter`
- `deployment_mode`
- `marketplace_id`
- `installation_ref`
- `target_path`
- `runtime_path`
- `ownership_manifest`
- `config_projection`
- `requires_restart`
- `health_status`
- `installed_at`
- `updated_at`

### 40.10 RuleItem & RuleTargetStatus

- `RuleItem`：`id`、`scope`（`base` / `harness`）、`harness`、`order`、`title`、`summary`、`body`、`targets`、`updatedAt`。
- `RuleTargetStatus`：`id`、`label`、`path`、`exists`、`status`（`synced` / `drift` / `unmanaged` / `missing`）、`needsSync`、`customOrder`、`effectiveOrder`、`activeRuleCount`、`discoveredBlocks`。

### 40.11 HookItem

- `id`、`harness`、`harnessLabel`、`group`、`source`、`configPath`、`scriptPath`、`events`、`command`、`status`（`healthy` / `zombie` / `disabled`）、`reason`、`removable`。

### 40.12 ToolSettings

- `npmRegistryMode`（`official` / `system` / `custom`）、`customNpmRegistry`、`fallbackToOfficial`、`effectiveNpmRegistry`、`systemNpmRegistry`、`officialNpmRegistry`。

## 41. 安全与隐私

### 41.1 Secret

- API key、token、password、env value 默认视为 Secret。
- API 不向前端返回已保存 Secret 原值（MCP `maskedEnv` 仅返回掩码）。
- 日志禁止记录 Secret。
- 复制诊断信息自动脱敏。
- 导出文件不包含 Secret value（V2）。

### 41.2 本地服务与 Sidecar 鉴权

- 默认监听 `127.0.0.1`。
- 不默认开放远程访问。
- Web UI 与 API 使用同源访问，非预期 Origin 请求应拒绝。
- macOS 原生客户端通过 `--headless --auth-token-stdin` 启动内嵌 Sidecar 时，强制使用 32 字节临时随机 Bearer Token 校验全部 `/api/*` 请求（常量时间比对），并在父进程退出导致 `stdin` EOF 时自动终止 Sidecar。

### 41.3 文件写入

- 原子写。
- 文件锁。
- Apply / 同步 / 清理前自动备份。
- 写入后 hash 验证（Skill / Plugin 管线）。
- 删除操作记录路径。

### 41.4 远程下载

- 使用 HTTPS。
- 支持 checksum 或签名验证。
- 下载到暂存区后再解析。
- 不直接执行下载包中的脚本。

## 42. 非功能要求

### 42.1 性能

- 本地服务（含 macOS Sidecar）启动目标：2 秒内进入可连接状态。
- 首页首屏目标：本地 API 正常时 1 秒内显示框架和缓存数据。
- 1000 个资产内，搜索和筛选响应目标低于 200ms。
- 扫描和下载不能阻塞 UI 浏览。

### 42.2 可靠性

- Apply 过程中进程退出后，重启可识别未完成 Operation。
- Manifest 损坏时可从备份或扫描重建。
- SQLite 操作使用事务。
- 写入失败不能留下半写文件。

### 42.3 可访问性

- 核心功能可键盘操作。
- 状态不能只依赖颜色。
- Dialog 和 Sheet 管理焦点。
- 图标按钮有可访问名称。
- macOS 原生客户端自动响应 Reduce Transparency、Increase Contrast 与 Reduce Motion 无障碍设置。

### 42.4 国际化

- 首批支持简体中文和 English（Web 与 macOS 双端）。
- 资产原文不强制翻译。
- 错误码与展示文案分离。
- 日期、数量和路径按本机环境展示。

### 42.5 兼容性

- macOS ARM64、x64（macOS 原生客户端要求 macOS 26+ Liquid Glass 环境）。
- Linux x64、ARM64（CLI + Web UI）。
- Chromium、Safari、Firefox 当前稳定版。
- Windows 后置，但数据模型不写死 POSIX 路径。

### 42.6 隐私

- 默认不发送产品使用遥测。
- 商城请求只发送必要查询参数。
- LLM Scan 请求在提交前排除本机无关内容和 Secret（V2）。

## 43. 验收总表

### 43.1 资产发现

- 能识别 6 个 Harness 注册表（Codex、Claude Code、Cursor、Antigravity、OpenCode、OpenClaw）及其能力边界。
- 能检测管理注册表中全部 12 个 AI 工具（6 个 AI CLI + 6 个桌面应用，含 Antigravity）的安装状态与版本。
- 能扫描 Skill（含 Git / ccswitch / skill-manager / Plugin / skills.sh 来源识别）、Rules、MCP、Slash Command、Hooks 与 Codex Plugin。
- 能识别一致、冲突、漂移、断链、僵尸 Hook、缺失和本地修改。

### 43.2 资产管理

- Skill 能采纳到统一库存（含 canonical 路径直接纳管）、手动修改来源归因与自定义分组、按 Harness 启停、编辑与三方合并更新。
- Codex Plugin 能按来源分组查看组件、完成注册链完全接管，并通过 Plan/Apply 执行启用、停用、更新（含失败自动回滚）与卸载。
- MCP 与 Slash Command 能跨 5 端扫描、识别断链/漂移，并带自动备份执行一键修复/编辑/删除。
- 能区分独立资产与 Plugin Component，并追踪组件所有权。

### 43.3 AI 工具

- 能查看管理注册表中 6 个 AI CLI 与 6 个桌面应用（含 Antigravity）的检测状态、版本、路径与安装渠道。
- 能安装、更新、修复和卸载已适配 AI CLI，卸载默认保留用户配置和扩展资产。
- 能通过 `GET/PUT /api/tools/settings` 配置 npm 镜像源（`official` / `system` / `custom` 含 `npmmirror` 快捷配置）与失败自动回退官方源。
- 更新快捷操作不替换管理入口；写操作存在临时实时输出，关闭后不保存原始输出。

### 43.4 商城

- 当前版本（MVP/V1）能完成 Skill 商城搜索、详情预览与通过 Plan/Apply 安装。
- 能区分下载、纳管和启用状态。
- V2 补齐 MCP、CLI、Plugin 商城，并在安装前展示组件、权限、配置要求与目标 Harness，区分 CLI 可安装与已适配深度管理。

### 43.5 安全写入与回滚

- Skill 与 Codex Plugin 写入前生成 Plan、Apply 前创建备份、外部修改阻止旧 Plan，且 Apply/Update 失败自动回滚并记录审计事件。
- Rules、MCP、Slash Command、Hooks 写入与清理前默认创建自动备份（Rules 同步前提供 Unified Diff 预览）。
- 统一日志中心聚合 Skill / Plugin / AI Tool 三类操作历史；用户从历史主动发起手动 Rollback Plan 为当前待补齐项。

### 43.6 Secret 与本地安全

- UI 不回显 Secret 原值（MCP `maskedEnv` 脱敏）。
- 日志、错误、配置摘要、导出均脱敏。
- macOS Sidecar 强制启用 32 字节临时 Bearer Token 鉴权与父进程退出自动回收。

### 43.7 状态完整性

- 每个页面具备加载、空、错误和成功状态。
- 长任务可离开页面后继续查看。
- 部分失败能逐项定位。

### 43.8 响应式与双壳体验

- Web 桌面端支持完整管理，移动端支持查看、搜索、轻量操作和审批且不省略危险操作影响信息。
- macOS SwiftUI 原生客户端覆盖全部核心工作区与 Orca 风格全屏设置工作区，全部读写经由 Go Sidecar API 完成。

### 43.9 Rules 与 Hooks 专项验收

- Rules 能完成五端扫描、未纳管块解析与去重采纳、全局/单目标排序、Unified Diff 预览与带备份一键同步。
- Hooks 能完成跨工具扫描、脚本断链僵尸诊断、只读插件 Hook 保护与带备份一键清理。

## 44. 实施优先级

### P0：已落地核心闭环（当前版本基线）

- CLI 启停、Doctor 与 Sidecar 模式（`--headless` / `--auth-token-stdin` / Bearer Token 鉴权）。
- 6 个 Harness 注册表与 12 个 AI 工具检测/管理注册表（含 Antigravity、npm 镜像源与回退设置）。
- Skill 扫描、多管理器来源识别、手动来源归因修改、canonical 直接纳管、编辑、三方合并更新、Plan/Apply/Backup/Audit 与失败自动回滚。
- Codex Plugin 扫描、来源分组、注册链完全接管、启用/停用/更新/卸载与失败自动回滚。
- Rules 全局规则五端扫描、去重采纳、全局/单目标排序、Unified Diff 预览与一键同步（F-18）。
- Hooks 跨工具扫描、僵尸 Hook 诊断与带备份一键清理（F-19）。
- MCP 与 Slash Command 跨 5 端扫描、断链一键修复 / 漂移检测与带备份直写。
- Skill 商城搜索、预览与安装闭环。
- 统一日志中心（持久化应用日志 + Skill/Plugin/AI Tool 聚合操作日志 + CLI 写操作临时实时输出窗口）。
- macOS SwiftUI 原生客户端（一核双壳，F-20）。

### P1：当前版本待补齐与体验升级

- 设置中心全面完成应用内全屏设置工作区（Orca 风格）升级与全部配置分组补齐（Web + macOS 双端）。
- 用户从操作历史页面主动发起手动 Rollback（生成并执行 Rollback Plan）。
- 持续扩展 AI 工具注册表（Kimi Code 等更多 CLI 与桌面端）。
- 移动端基础体验打磨与 macOS 原生客户端分发打包（DMG / 公证）。

### P2：V2 版本（高级治理、效率工具与全类型商城）

- **F-12 LLM 安全扫描**（Provider 配置、AI 辅助扫描任务、风险报告与强制继续审计）。
- **F-13 本地目录导入与清单导出**（目录/压缩包/Manifest 导入预览与脱敏跨机导出）。
- **F-14 全局搜索与命令面板（Cmd+K）**（跨全量资产、操作与设置的统一检索及快捷命令闭环）。
- **F-09 MCP 商城、CLI 商城、Plugin 商城**、多商城来源管理、批量安装与批量更新。
- MCP 与 Slash Command 接入统一 Canonical Store 与 Plan/Apply 管线、MCP 连接测试与独立 Secret 管理。
- 多工具 Plugin 适配（Claude Code、Cursor 等）。

### P3：远期扩展（V3）

- Hook 创建、编辑与受管模板同步。
- Agent 独立组件类型、通用 Prompt 与配置片段。
- 更多 Harness 深度写入适配（含 OpenCode / OpenClaw Skill 写入）。
- Windows 平台写入支持。
- 团队清单和跨设备迁移增强。

## 45. 已确定业务决策

1. 产品采用「一核双壳」架构：Go Core 为唯一业务核心，macOS SwiftUI 原生客户端为 macOS 旗舰桌面入口，Web UI 覆盖 Linux、远程开发机与轻量 CLI 场景，Skill King CLI 负责启停、自动化与 Sidecar 承载；双端 UI 严禁绕过 Go Core 直接读写本机配置或数据库。
2. 统一库存和 Harness Binding 分开管理（Skill 与 Plugin 优先落地；MCP 与 Slash Command 现行采用带自动备份直写模式，V2 接入 Canonical Store 与 Plan/Apply）。
3. Skill 与 Codex Plugin 写入先 Plan，所有高风险写入/同步/清理前强制或默认创建备份；Skill 与 Codex Plugin 支持 Apply/Update 失败自动回滚，历史手动 Rollback 为当前待补齐项。
4. 冲突内容不自动覆盖。
5. 移除纳管默认保留 Harness 文件。
6. 本地修改存在时阻止静默更新。
7. Secret 不允许从后端回显原值；macOS Sidecar 强制使用 32 字节临时 Bearer Token 保护本地 `/api/*` 接口。
8. AI CLI 只使用官方支持且可审计的安装渠道，并允许用户配置 npm 镜像源与失败自动回退官方源。
9. 移动端定位为辅助入口。
10. 备份默认保留最近 20 次或 30 天。
11. 默认不发送产品遥测。
12. Skill King 自身只提示更新，不自动更新。
13. 不提供通用代码 IDE 或任意资产的结构化 Diff；Skill 编辑与更新提供目录级、文件级和文本三方 Diff，Rules 全局规则同步提供 Unified Diff 预览。
14. 首页内容以第 15 节为唯一依据。
15. 首页优先展示 AI 工具状态、待处理事项和扩展资产概览。
16. Stitch 必须使用第 15 节规定的演示名称和数据，不得自行生成业务内容。
17. Plugin 是版本化 Package，不属于普通 AssetKind；当前版本已完成 Codex Plugin 完整本地生命周期管理，多工具适配（Claude Code / Cursor）与 Plugin 商城归入 V2。
18. Plugin Component 可出现在对应能力页面，但生命周期默认由所属 Plugin 管理。
19. 同名独立资产与 Plugin Component 保留不同来源和所有权，不按名称或内容 hash 自动合并。
20. 商城当前版本聚焦 Skill 商城完整闭环；MCP、CLI、Plugin 商城归入 V2（CLI 商城负责发现和安装，“AI 工具”只管理已适配 Adapter 的工具）。
21. 侧边栏使用统一「操作记录 / 日志」入口，包含持久化的应用日志和 Skill / Plugin / AI Tool 聚合结构化操作日志。
22. 单次 CLI 实时输出只存在于执行窗口，关闭后不缓存、不回放、不持久化。
23. Rules 全局规则采用 `SKILL_KING_MANAGED_START/END` 显式托管区块合并策略，保留区块外用户手写内容，并在同步时自动对已收编的旧重复段落去重。
24. Hooks 治理提前落地为跨工具盘点、脚本断链僵尸诊断与带备份一键清理（只读插件 Hook 禁止误删）；Hook 创建与编辑留待后续版本。
25. 原 PRD 中尚未开工的 4 项——F-12 LLM 安全扫描、F-13 本地目录导入与清单导出、F-14 全局搜索与命令面板（Cmd+K）以及 F-09 中的 MCP/CLI 商城——明确调整至 V2 / 后续迭代；当前版本聚焦现行核心闭环、Orca 风格全屏设置工作区升级、历史手动回滚补齐与 AI 工具矩阵扩展。
