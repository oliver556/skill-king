# Skill King 产品需求文档（PRD）

## 1. 文档信息

- 产品名称：Skill King
- 产品定位：本地优先的 AI 扩展资产管理平台
- 产品形态：CLI 驱动，本地 Web 管理
- 文档范围：产品功能、页面模块、业务规则、状态、异常处理、验收标准
- 不包含：视觉风格、设计系统、原型布局细节
- 当前目标平台：macOS、Linux
- 首批管理适配工具：Codex CLI、Claude Code CLI、Cursor
- 首批可安装 AI CLI：Codex CLI、Claude Code CLI
- 后续可安装 AI CLI：Gemini CLI、Qwen Code、Kimi Code、OpenCode
- CLI 商城：保留通用 CLI 发现与安装；可安装不等于已适配深度管理
- 后续资产适配工具：OpenClaw、Windsurf、Cline

## 2. 项目背景

AI 编程工具的扩展能力分散在不同目录、配置文件、仓库和商城中。用户需要分别管理：

- Agent Skill
- MCP Server
- Slash Command / Prompt
- Plugin，以及 Plugin 内包含的 Skill、MCP、Command、Hook、Agent、App 等组件
- AI CLI，例如 Codex CLI、Claude Code CLI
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

Skill King CLI 启动本地 HTTP 服务并打开 Web UI。Web UI 是日常管理主入口。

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
2. 统一管理 Skill、MCP 和 Slash Command，并识别 Plugin 及其组件归属。
3. 统一安装 CLI，并对已适配的 AI 工具提供检测、更新、修复、卸载和资产接入。
4. 统一管理资产在不同 AI 工具中的启用状态。
5. 提供扩展商城浏览、下载、安装、更新和卸载能力。
6. 所有配置写入均可预览、可审计、可回滚。
7. 识别重复、冲突、缺失配置和本地修改。
8. 保护 API key、token、env value 等敏感信息。
9. 为 Plugin 安装包、组件所有权，以及 Hook、Agent 等后续组件预留统一模型。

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
- 不做桌面 App。
- 首版不支持 Windows 写入。
- 不自动升级 Skill King 自身。
- MVP 只读发现 Plugin 及其组件，不执行 Plugin 安装、更新和卸载；Hook、Agent 不做独立资产管理。
- 不对商城中所有通用 CLI 承诺深度管理；管理能力按 Adapter 逐个增加。
- 不提供通用代码 IDE 或任意资产的结构化 Diff；Skill 编辑与更新流程可以提供目录级、文件级和文本三方 Diff。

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
- `slash_command`
- `mcp`
- 后续：`hook`、`agent`

Plugin 不属于普通 Asset。Plugin 是可包含多个 Asset 或其他组件的版本化安装包，使用独立的 Plugin Package 模型管理。

AI CLI 不属于扩展资产。AI CLI 是承载 Skill、MCP、Slash Command 和 Plugin 的宿主工具，使用独立的 AI Tool 模型管理。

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

- AI CLI：Codex CLI、Claude Code CLI、Gemini CLI、Qwen Code、Kimi Code、OpenCode。
- AI 应用：Cursor、Windsurf 等。

AI Tool 页只展示已进入管理注册表的工具。首批为 Codex CLI、Claude Code CLI 和 Cursor；其中 Cursor 只支持检测和资产接入。商城 CLI 可先支持安装，再通过 Adapter 逐步增加深度管理。

### 6.6 Harness

被 Skill King 管理的 AI 工具，例如 Codex、Claude Code、Cursor。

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

### 8.1 MVP：本机资产管理闭环

- CLI 启停和状态检查。
- 首次启动和环境诊断。
- Codex CLI、Claude Code CLI 安装状态检测。
- Codex CLI、Claude Code CLI 安装、更新和卸载。
- Cursor 检测和资产目录接入。
- Skill、MCP、Slash Command 扫描。
- Plugin 安装目录、manifest 和内含组件只读扫描。
- 区分独立资产与 Plugin 提供的组件，并记录组件所有权。
- 使用中、待确认、冲突状态展示。
- 采纳到统一库存。
- 按 Harness 启用、停用。
- 本地文件夹导入。
- Plan、Apply、Backup、Rollback、Audit。
- Skill LLM 安全扫描。
- 商城浏览、搜索、详情和下载预览。

### 8.2 V1：商城全生命周期

- Skill 安装、更新、移除和删除。
- MCP 下载、配置、安装、测试、更新和卸载。
- Plugin 下载、权限审查、安装、配置、启停、更新、回滚和卸载。
- Prompt / Command 通过 Skill 或 Plugin 导入，不设置独立商城类型。
- 商城来源管理。
- 批量安装和批量更新。
- Gemini CLI、Qwen Code、Kimi Code、OpenCode 安装管理。

### 8.3 V2：组件类型扩展

- Hook。
- Agent。
- 通用 Prompt。
- 配置片段。
- 第二批 Harness。

## 9. 信息架构

主导航：

```text
首页
AI 工具
资产
  Skill
  Slash Command
  MCP
Plugins
商城
操作记录
设置
```

辅助入口：

- 首次启动 / Doctor
- 待处理队列
- 资产详情
- 安装和配置流程
- Plan 审查
- Operation 执行进度
- 操作历史
- Rollback
- LLM Scan
- 全局命令菜单

## 10. 页面清单

| 页面 | 主要用途 | MVP | V1 |
|---|---|---:|---:|
| 首次启动 / Doctor | 检测环境、路径和权限 | 是 | 是 |
| 首页 | 查看 AI 工具、扩展资产和待处理事项 | 是 | 是 |
| AI 工具 | 安装、更新、卸载 Codex CLI、Claude Code CLI 等 | 是 | 是 |
| Skill 使用中 | 管理受管 Skill | 是 | 是 |
| Skill 待确认 | 采纳、对比、忽略扫描结果 | 是 | 是 |
| Slash Command 使用中 | 创建、编辑和同步命令 | 是 | 是 |
| Slash Command 待确认 | 采纳本机命令 | 是 | 是 |
| MCP 使用中 | 配置、测试和管理 MCP | 是 | 是 |
| MCP 待确认 | 处理重复和差异配置 | 是 | 是 |
| Plugins | 发现 Plugin、查看组件和来源；V1 管理完整生命周期 | 只读 | 完整管理 |
| 商城 | 浏览 Skill、MCP、Plugin | 只读/预览 | 完整管理 |
| 资产详情 | 查看内容、来源、路径和绑定 | 是 | 是 |
| Plan | 审查写入影响 | 是 | 是 |
| Operation | 查看任务进度和结果 | 是 | 是 |
| 操作历史 | 审计和回滚 | 是 | 是 |
| 设置 | Harness、路径、扫描、商城、备份设置 | 是 | 是 |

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

| 编号 | 模块 | 说明 |
|---|---|---|
| F-01 | CLI 与本地服务 | 启动、停止、状态、Doctor |
| F-02 | 首次启动与诊断 | 检测环境、Harness、路径、权限 |
| F-03 | 首页 | 聚合 AI 工具、扩展资产和待处理状态 |
| F-04 | 扫描与发现 | 扫描本机资产并识别差异 |
| F-05 | 统一资产库存 | 管理资产主副本和 Binding |
| F-06 | Skill 管理 | 采纳、启用、扫描、更新、删除 |
| F-07 | Slash Command 管理 | 创建、编辑、同步、冲突处理 |
| F-08 | MCP 管理 | 配置、Secret、连接测试、同步 |
| F-09 | 商城 | 搜索、下载、安装、更新、卸载扩展资产 |
| F-10 | Plan 与 Apply | 预览、备份、写入、验证 |
| F-11 | 操作历史与回滚 | 审计、详情、恢复 |
| F-12 | LLM 安全扫描 | Provider、扫描任务、报告 |
| F-13 | 导入与导出 | 本地目录导入、清单导出 |
| F-14 | 全局搜索与命令 | 快速定位和执行常用操作 |
| F-15 | 设置 | Harness、路径、商城、备份、语言 |
| F-16 | AI 工具安装管理 | 安装、更新、卸载 Codex CLI、Claude Code CLI 等 |
| F-17 | Plugin 管理 | 发现、组件归属、权限、安装、启停、更新、回滚、卸载 |

## 13. F-01 CLI 与本地服务

### 13.1 功能要求

- `skill-king start`：后台启动服务并打开浏览器。
- `skill-king serve`：前台启动服务。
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
- 来源仓库或本地来源。
- 信任标签。
- Harness Binding。
- `SKILL.md` 渲染内容。
- 原始文件内容。
- 文件清单。
- 统一库存路径。
- Harness 路径。
- LLM Scan 最新结果和历史。
- 本地修改状态。
- 上游更新状态。
- 管理归属：独立 Skill 或来源 Plugin。
- 同名 Skill 的其他来源和实际生效来源。

### 18.3 Skill 操作

- 采纳。
- 编辑受管 Skill。
- 启用缺失 Harness。
- 停用指定 Harness。
- 批量启用。
- 运行安全扫描。
- 比较上游版本。
- 更新。
- 移除纳管。
- 卸载。
- 永久删除。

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

## 19. F-07 Slash Command 管理

### 19.1 页面模块

1. 使用中 / 待确认切换。
2. 新建命令。
3. 搜索和标签筛选。
4. 命令列表。
5. Harness 覆盖。
6. 编辑器。
7. 内容预览。
8. 同步计划。

### 19.2 命令字段

- 显示名称。
- 标准名称。
- 各 Harness 映射名称。
- 描述。
- Prompt 内容。
- 参数说明。
- 标签。
- 来源。
- Harness Binding。
- 版本和最后修改时间。

### 19.3 创建和编辑规则

- 标准名称必须唯一。
- 不同 Harness 命名限制由 Adapter 校验。
- 映射名称冲突时阻止保存。
- Prompt 支持 Markdown。
- 离开未保存编辑器时提示确认。
- 保存只更新统一库存，启用需经过 Plan。

### 19.4 待确认规则

- 同名同内容：允许批量采纳。
- 同名不同内容：分别展示每个候选命令的完整内容，由用户选择采纳来源。
- 名称不兼容：要求重命名或配置 Harness 映射。
- 采纳后保留原 Harness Binding。

### 19.5 验收标准

- AC-F07-01：同一命令可映射到不同 Harness 名称。
- AC-F07-02：命名冲突在 Apply 前被发现。
- AC-F07-03：编辑内容未保存时不能无提示离开。
- AC-F07-04：同步结果逐 Harness 展示。

## 20. F-08 MCP 管理

### 20.1 MCP 字段

- 名称。
- 描述。
- 来源。
- 版本。
- Transport 类型。
- Command。
- Args。
- URL。
- Env key 列表。
- OAuth 状态。
- Harness Binding。
- 连接状态。
- 配置完整性。
- 最后测试时间。

### 20.2 页面模块

1. 使用中 / 待确认切换。
2. 搜索和 Transport 筛选。
3. 卡片 / 矩阵视图。
4. MCP 列表。
5. 配置详情。
6. Harness 配置预览。
7. Secret 配置。
8. 连接测试。
9. 日志摘要。

### 20.3 Secret 规则

- 只展示 env key 名称和是否已配置。
- 已保存 Secret 不回显原值。
- 编辑时允许覆盖，不允许读取原值。
- Secret 不进入配置摘要、日志、Toast、诊断复制内容。
- 删除 MCP 时，Secret 是否删除需单独确认。

### 20.4 多来源配置选择

- 同名 MCP 来自多个 AI 工具时，按来源分别展示完整规范化配置。
- 展示 command、args、URL、env key 名称和来源路径。
- env value 始终显示为脱敏值。
- 完全一致配置允许批量采纳。
- 配置不一致时，用户选择一份来源配置作为受管版本。
- 不提供字段级或行级 Diff。
- Adapter 不支持的字段必须明确提示。

### 20.5 连接测试

- 测试与保存分离。
- 显示启动、握手、认证、能力发现阶段。
- 支持超时和取消。
- 失败展示脱敏错误。
- 测试失败不自动删除配置。

### 20.6 验收标准

- AC-F08-01：Secret 不以明文返回前端。
- AC-F08-02：连接测试能定位失败阶段。
- AC-F08-03：不同 AI 工具配置可按来源分别查看和选择。
- AC-F08-04：卸载前能看到受影响 Harness 和 Secret 处理选项。

## 21. F-09 商城

### 21.1 商城类型

- [Skill](docs/requirements/skill-marketplace.md)。
- MCP。
- Plugin。
- CLI。

CLI 商城负责发现和安全安装。“AI 工具”页负责已适配工具的深度管理。一个 CLI 可以已安装，但尚未提供更新、修复、资产接入等管理 Adapter。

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
- AC-F09-05：商城保留 CLI 分类，并明确区分“可安装”与“已适配管理”。
- AC-F09-06：Plugin 安装前展示组件、权限、配置要求和目标 Harness。
- AC-F09-07：Plugin 组件不被登记成独立安装资产。
- AC-F09-08：CLI 只能使用审核过的官方来源和安装模板。
- AC-F09-09：商城安装的 CLI 即使暂无管理 Adapter，也保存可追溯的安装收据。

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

1. 时间、类型、资产、结果筛选。
2. Operation 列表。
3. Operation 详情。
4. 事件时间线。
5. 文件变更。
6. 错误详情。
7. 备份信息。
8. 重试和回滚。

全局侧边栏使用一个“日志”入口，页内分为“应用日志”和“操作日志”。操作日志即结构化 Operation 历史，不保存完整 stdout/stderr。

### 23.4 临时实时执行输出

- 安装、更新、修复和卸载开始后，自动打开当次操作的实时输出窗口。
- 窗口只展示当前连接期间的脱敏 stdout/stderr、阶段、耗时和退出码。
- 用户关闭窗口后，已展示的输出立即销毁，不缓存、不回放、不持久化。
- 操作在窗口关闭后可继续后台执行；全局操作日志仅更新结构化状态和最终结果。
- 再次打开时不补发已错过的输出。

### 23.5 回滚规则

- 回滚前生成 Rollback Plan。
- 检查目标文件是否被外部修改。
- 外部修改存在时必须展示冲突。
- 默认不覆盖 Operation 之后的用户修改。
- 回滚本身也记录为 Operation。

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
- AC-F11-05：侧边栏“日志”在同一页内提供应用日志和操作日志。
- AC-F11-06：关闭实时执行窗口后，原始输出不再可读，操作记录仍保留最终状态。

## 24. F-12 LLM 安全扫描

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

### 27.1 Harness 设置

- 启用状态。
- 检测状态。
- 根路径。
- 配置路径。
- 支持资产类型。
- 重新检测。
- 路径验证。

### 27.2 本地存储设置

- 统一库存路径。
- Manifest 路径。
- Database 路径。
- Backup 路径。
- Marketplace cache 路径。
- Log 路径。

### 27.3 扫描设置

- Provider 管理。
- 默认 Model。
- 测试连接。
- 默认扫描范围。
- 高风险阻止策略。

### 27.4 商城设置

- 来源列表。
- 启用开关。
- 信任级别。
- 最近同步时间。
- 刷新索引。
- 清理缓存。

### 27.5 写入与备份设置

- Apply 前确认，默认开启且不可关闭。
- 自动备份，默认开启且不可关闭。
- 保留次数。
- 保留天数。
- 外部修改检测。

### 27.6 通用设置

- 语言：中文、English。
- 主题偏好只保存选项，不在本 PRD 定义视觉方案。
- 启动后自动打开浏览器。
- 版本检查。

### 27.7 诊断

- 运行 Doctor。
- 查看服务状态。
- 查看日志路径。
- 复制脱敏诊断信息。
- 重建索引。

### 27.8 验收标准

- AC-F15-01：路径修改前必须验证。
- AC-F15-02：保存单个设置分组不阻塞其他分组。
- AC-F15-03：复制诊断信息自动脱敏。
- AC-F15-04：自动备份不能被关闭。

## 28. F-16 AI 工具安装管理

### 28.1 管理范围

首批管理注册表：

- Codex CLI：完整生命周期管理。
- Claude Code CLI：完整生命周期管理。
- Cursor：只检测、版本/路径展示和资产接入。

后续：

- Gemini CLI。
- Qwen Code。
- Kimi Code。
- OpenCode。

商城可安装的 CLI 不会自动进入 AI 工具页。只有实现并验证管理 Adapter 的工具才进入管理注册表。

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

### 28.5 安装流程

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

### 28.6 更新流程

- 检测当前版本和最新版本。
- 展示版本号、发布时间和安装渠道。
- 用户点击更新后直接执行，不增加应用内二次确认。
- 更新完成后验证命令版本和资产目录。
- 更新失败时保留原版本状态，并提供重试或修复入口。
- 更新、修复、卸载执行时自动打开临时实时输出窗口。

### 28.7 卸载规则

- 展示安装渠道、可执行文件和受影响路径。
- 默认只卸载 AI CLI 程序。
- Skill、MCP、Slash Command、Plugin 和用户配置默认保留。
- 用户可单独选择是否清理缓存。
- 用户配置和资产目录不得默认删除。
- 需要管理员权限时，明确展示原因和命令；用户允许后由 Skill King 调起系统授权并继续执行，不静默提权，也不要求用户改用 CLI 执行。

### 28.8 AI 工具状态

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

### 28.9 Skill King 自身版本

- 在设置页显示当前版本、commit 和构建时间。
- 只提示 GitHub Release、Homebrew 或 npm wrapper 升级方式。
- Skill King 不在应用内自动更新自身。

### 28.10 验收标准

- AC-F16-01：可以检测 Codex CLI、Claude Code CLI 是否已安装。
- AC-F16-02：可以显示当前版本、安装路径和安装渠道。
- AC-F16-03：未安装工具可从 AI 工具页发起安装。
- AC-F16-04：更新和卸载使用已识别的原安装渠道。
- AC-F16-05：卸载 AI CLI 默认保留资产和用户配置。
- AC-F16-06：需要提权时不静默执行。
- AC-F16-07：Cursor 等桌面应用只检测，不提供应用安装按钮。
- AC-F16-08：工具有更新时仍保留“管理”入口，更新作为额外操作。
- AC-F16-09：更新、修复和卸载展示当次临时实时输出，关闭后不可回放。
- AC-F16-10：用户点击“更新”后直接执行，不出现应用内二次确认。
- AC-F16-11：卸载确认在 Web 弹窗内完成，确认后由 Skill King 执行，不引导用户手工运行 CLI。
- AC-F16-12：需要管理员权限时，用户可在界面允许系统授权并继续操作。

## 29. F-17 Plugin 管理

### 29.1 产品定位

Plugin 是版本化安装包和组件生命周期所有者，不是普通 Asset。Plugin 可以包含 Skill、MCP、Slash Command / Prompt、Hook、Agent、App 或 Connector。

Plugin 页面管理安装包；Skill、MCP 等能力页面管理可用能力。Plugin Component 可以同时出现在所属 Plugin 详情和对应能力页面，但必须共用同一所有权记录，不能产生独立安装副本。

### 29.2 功能范围

1. 发现：扫描 Plugin 安装目录和 manifest，识别来源、格式和安装范围。
2. 安装：下载、校验、解析组件、兼容性检查、Plan 和 Apply。
3. 组件管理：展示 Plugin 内全部组件、类型、路径、状态和实际生效来源。
4. 启用与作用域：按 Harness、用户级或项目级管理 Plugin Installation 和组件生效状态。
5. 配置与 Secret：管理 Plugin 设置、环境变量、MCP 配置和 Secret 完整性。
6. 权限与安全：审查文件、网络、命令执行、MCP、外部应用和安装脚本权限。
7. 版本管理：查看当前版本、可用更新、更新说明、版本锁定和回滚。
8. 卸载与修复：卸载受管文件、检查残留、校验所有权、修复损坏并记录审计。
9. 完全接管：把 Plugin 完整包纳入 Skill King 版本仓库，并通过目标 Harness 的官方 Plugin 管理能力重新安装和持续管理。

MVP 只实现第 1、3 项的只读能力。V1 / P2 完成其余生命周期管理。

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

## 30. 状态模型

### 30.1 资产生命周期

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

### 30.2 Operation 状态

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

### 30.3 Harness 状态

- 未检测。
- 未安装。
- 已检测可用。
- 已检测只读。
- 路径异常。
- Adapter 不支持。
- 已禁用。

### 30.4 AI CLI 状态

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

### 30.5 Plugin 状态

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

## 31. 空状态

### 31.1 首次使用空状态

- 无资产：扫描本机、导入目录、浏览商城。
- 无 AI CLI：进入 AI 工具页安装 Codex CLI 或 Claude Code CLI。
- 无 Harness：重新检测、手动添加路径。
- 无商城来源：启用默认来源。

### 31.2 筛选无结果

- 展示当前筛选条件。
- 提供清除筛选。
- 不误导用户再次安装资产。

### 31.3 已完成状态

- 无待确认项：显示当前配置已对齐。
- 无冲突：显示最近扫描时间。
- 无失败 Operation：说明当前无待恢复任务。

### 31.4 能力不可用

- 权限不足、平台不支持、Adapter 不支持必须单独说明。
- 不可伪装为普通空数据。

## 32. 加载状态

### 32.1 首屏加载

- 页面框架先显示。
- 各模块独立加载。
- 超过 10 秒显示当前步骤和取消入口。

### 32.2 刷新

- 保留旧数据。
- 标记正在刷新。
- 完成后更新最近扫描时间。

### 32.3 长任务

- 下载、扫描、Apply、Rollback 可后台继续。
- 用户离开页面后任务不终止。
- 全局任务入口显示进度。
- 支持取消的阶段必须提供取消操作。

### 32.4 写入任务

展示阶段：

1. 生成 Plan。
2. 等待确认。
3. 创建备份。
4. 写入。
5. 验证。
6. 完成或失败。

## 33. 错误处理

### 33.1 错误类型

- 服务连接失败。
- 路径不存在。
- 权限不足。
- 文件锁失败。
- 文件被外部修改。
- 解析失败。
- 下载失败。
- checksum 不匹配。
- Secret 缺失。
- MCP 连接失败。
- Apply 部分失败。
- Rollback 失败。

### 33.2 错误展示要求

- 短提示说明结果。
- 详情包含错误码、阶段、目标和建议。
- 日志内容必须脱敏。
- 错误详情可复制脱敏版本。
- 提供重试、重新扫描、重新生成 Plan 或回滚入口。

### 33.3 降级规则

- 单个模块失败不阻塞其他模块。
- 单个 Harness 失败不阻塞其他 Harness。
- 商城来源失败不阻塞本地管理。
- LLM Provider 失败不阻塞基础静态扫描。

## 34. 批量操作

### 34.1 支持操作

- 批量采纳完全一致资产。
- 批量启用缺失 Harness。
- 批量停用。
- 批量扫描。
- 批量检查更新。
- 批量更新无冲突资产。
- 批量卸载。

### 34.2 规则

- 批量操作先分类：可自动处理、需要人工确认、存在冲突。
- 冲突项不进入自动 Apply。
- 每项保留独立结果。
- 部分失败允许只重试失败项。
- 批量永久删除要求二次确认。

## 35. 搜索、筛选与排序

### 35.1 搜索字段

- 名称。
- 描述。
- 来源。
- 标签。
- Harness。

### 35.2 筛选条件

- 资产类型。
- 使用状态。
- Harness。
- 来源。
- 风险。
- 更新状态。
- 本地修改。
- 兼容平台。

### 35.3 排序

- 名称。
- 最近修改。
- 最近安装。
- Harness 覆盖。
- 风险等级。
- 更新可用。
- 商城热度。

### 35.4 规则

- 条件写入 URL。
- 刷新后保留。
- 提供清除全部条件。
- 显示结果数量。

## 36. 移动端功能要求

移动端是辅助管理入口。支持查看状态、搜索、轻量启停、审批 Plan 和查看 Operation。

### 36.1 必须支持

- 首页。
- 资产列表和详情。
- 搜索和筛选。
- 单项启用、停用。
- Plan 审查。
- Operation 进度和结果。
- 设置查看。
- 错误处理和回滚确认。

### 36.2 可降级

- Harness 大型矩阵。
- 多来源内容同时查看。
- 大批量冲突处理。
- 复杂 Slash Command 编辑。
- 大型 MCP 配置对比。

降级能力仍提供入口，并提示使用桌面端完成。

### 36.3 功能规则

- 长路径可复制和横向查看。
- 表格数据转为逐项详情。
- 关键写入操作不因移动端省略风险信息。
- 批量操作不能遮挡任务结果。

## 37. 数据对象要求

### 37.1 Asset

- `id`
- `kind`
- `name`
- `description`
- `version`
- `source`
- `managed_status`
- `content_hash`
- `local_modified`
- `update_available`
- `risk_status`
- `created_at`
- `updated_at`

### 37.2 Binding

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

### 37.3 Harness

- `id`
- `kind`
- `display_name`
- `detected`
- `enabled`
- `root_path`
- `config_path`
- `writable`
- `supported_asset_kinds`
- `adapter_version`

### 37.4 Plan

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

### 37.5 Operation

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
- `rollback_available`

### 37.6 Scan Report

- `id`
- `subject_type`
- `subject_id`
- `scanner_type`
- `provider`
- `model`
- `risk_level`
- `findings`
- `created_at`

### 37.7 Plugin Package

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

### 37.8 Plugin Component

- `origin_plugin_id`
- `component_id`
- `kind`
- `name`
- `relative_path`
- `content_hash`
- `managed_by`，固定为 `plugin`
- `detachable`
- `status`

### 37.9 Plugin Installation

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

## 38. 安全与隐私

### 38.1 Secret

- API key、token、password、env value 默认视为 Secret。
- API 不向前端返回已保存 Secret 原值。
- 日志禁止记录 Secret。
- 复制诊断信息自动脱敏。
- 导出文件不包含 Secret value。

### 38.2 本地服务

- 默认监听 `127.0.0.1`。
- 不默认开放远程访问。
- Web UI 与 API 使用同源访问。
- 非预期 Origin 请求应拒绝。

### 38.3 文件写入

- 原子写。
- 文件锁。
- Apply 前备份。
- 写入后 hash 验证。
- 删除操作记录路径。

### 38.4 远程下载

- 使用 HTTPS。
- 支持 checksum 或签名验证。
- 下载到暂存区后再解析。
- 不直接执行下载包中的脚本。

## 39. 非功能要求

### 39.1 性能

- 本地服务启动目标：2 秒内进入可连接状态。
- 首页首屏目标：本地 API 正常时 1 秒内显示框架和缓存数据。
- 1000 个资产内，搜索和筛选响应目标低于 200ms。
- 扫描和下载不能阻塞 UI 浏览。

### 39.2 可靠性

- Apply 过程中进程退出后，重启可识别未完成 Operation。
- Manifest 损坏时可从备份或扫描重建。
- SQLite 操作使用事务。
- 写入失败不能留下半写文件。

### 39.3 可访问性

- 核心功能可键盘操作。
- 状态不能只依赖颜色。
- Dialog 和 Sheet 管理焦点。
- 图标按钮有可访问名称。

### 39.4 国际化

- 首批支持简体中文和 English。
- 资产原文不强制翻译。
- 错误码与展示文案分离。
- 日期、数量和路径按本机环境展示。

### 39.5 兼容性

- macOS ARM64、x64。
- Linux x64、ARM64。
- Chromium、Safari、Firefox 当前稳定版。
- Windows 后置，但数据模型不写死 POSIX 路径。

### 39.6 隐私

- 默认不发送产品使用遥测。
- 商城请求只发送必要查询参数。
- LLM Scan 请求在提交前排除本机无关内容和 Secret。

## 40. 验收总表

### 40.1 资产发现

- 能检测首批 Harness。
- 能检测 Codex CLI、Claude Code CLI 安装状态。
- 能扫描 Skill、MCP、Slash Command。
- 能只读扫描 Plugin、manifest 和内含组件。
- 能识别一致、冲突、缺失和本地修改。

### 40.2 资产管理

- 能采纳到统一库存。
- 能按 Harness 启用和停用。
- 能查看来源、版本、内容、路径和 Binding。
- 能区分独立资产与 Plugin Component，并追踪组件所有权。
- 能安全移除、卸载和删除。

### 40.3 AI 工具

- 能查看管理注册表中 Codex CLI、Claude Code CLI 和 Cursor 的检测状态。
- 能查看当前版本、最新版本、路径和安装渠道。
- 能安装、更新、修复和卸载 AI CLI。
- 卸载默认保留用户配置和扩展资产。
- 更新快捷操作不替换管理入口。
- 写操作存在临时实时输出，关闭后不保存原始输出。

### 40.4 商城

- 能搜索和查看详情。
- 能区分下载、纳管和启用状态。
- V1 能完成 Skill、MCP、Plugin 和审核过的 CLI 安装。
- Plugin 安装前能查看组件、权限、配置要求和目标 Harness。
- CLI 商城能区分可安装与已适配深度管理。

### 40.5 安全写入

- 所有写入前生成 Plan。
- Apply 前创建备份。
- 外部修改会阻止旧 Plan。
- Operation 有完整审计记录。
- 能生成并执行 Rollback Plan。

### 40.6 Secret

- UI 不回显 Secret 原值。
- 日志、错误、配置摘要、导出均脱敏。
- MCP 配置能显示 Secret 完整性。

### 40.7 状态完整性

- 每个页面具备加载、空、错误和成功状态。
- 长任务可离开页面后继续查看。
- 部分失败能逐项定位。

### 40.8 响应式

- 桌面端支持完整管理。
- 移动端支持查看、搜索、轻量操作和审批。
- 移动端不省略危险操作影响信息。

## 41. 实施优先级

### P0：必须完成

- CLI 启停。
- 首次诊断。
- Codex CLI、Claude Code CLI 安装管理。
- Harness 检测。
- 扫描与发现。
- Skill 使用中和待确认。
- 统一库存和 Binding。
- Plugin Package、Plugin Component、Plugin Installation 和所有权模型。
- Plugin 只读发现、组件清单和来源展示。
- Plan、Apply、Backup、Audit、Rollback。
- 基础设置。

### P1：首版完整体验

- Slash Command 管理。
- MCP 管理和 Secret。
- LLM Scan。
- 操作历史。
- 统一日志中心（应用日志 + 结构化操作日志）。
- CLI 写操作临时实时输出窗口。
- 导入和导出。
- 移动端基础支持。

### P2：商城闭环

- [Skill 商城安装和更新](docs/requirements/skill-marketplace.md)。
- MCP 商城配置和安装。
- Plugin 商城安装、权限审查、配置、启停、更新、回滚、卸载和修复。
- 商城来源管理。
- CLI 商城发现与安装。
- 批量更新。

### P3：后续扩展

- Hook、Agent 作为独立组件类型。
- 第二批 Harness。
- Windows。
- 团队清单和跨设备迁移增强。

## 42. 已确定业务决策

1. Web UI 是日常管理主入口，Skill King CLI 是启动和自动化入口。
2. 统一库存和 Harness Binding 分开管理。
3. 所有写入先 Plan，Apply 前强制备份。
4. 冲突内容不自动覆盖。
5. 移除纳管默认保留 Harness 文件。
6. 本地修改存在时阻止静默更新。
7. Secret 不允许从后端回显原值。
8. AI CLI 只使用官方支持且可审计的安装渠道。
9. 移动端定位为辅助入口。
10. 备份默认保留最近 20 次或 30 天。
11. 默认不发送产品遥测。
12. Skill King 自身只提示更新，不自动更新。
13. 不提供通用代码 IDE 或任意资产的结构化 Diff；Skill 编辑与更新提供必要的目录级、文件级和文本三方 Diff。
14. 首页内容以第 15 节为唯一依据。
15. 首页优先展示 AI 工具状态、待处理事项和扩展资产概览。
16. Stitch 必须使用第 15 节规定的演示名称和数据，不得自行生成业务内容。
17. Plugin 是版本化 Package，不属于普通 AssetKind。
18. Plugin Component 可出现在对应能力页面，但生命周期默认由所属 Plugin 管理。
19. 同名独立资产与 Plugin Component 保留不同来源和所有权，不按名称或内容 hash 自动合并。
20. 商城类型为 Skill、MCP、Plugin、CLI；CLI 商城负责发现和安装，“AI 工具”只管理已适配 Adapter 的工具。
21. 侧边栏使用统一“日志”入口，包含持久化的应用日志和结构化操作日志。
22. 单次 CLI 实时输出只存在于执行窗口，关闭后不缓存、不回放、不持久化。
