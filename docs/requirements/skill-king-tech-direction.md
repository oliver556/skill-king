# skill-manager vs skill-king 技术方向对比

## 阅读方式

每一行都是一个技术点。

| 列 | 含义 |
|---|---|
| 模块 | 技术所属位置 |
| 技术点 | 具体框架、能力或设计点 |
| skill-manager 当前做法 | 当前项目实际使用方式 |
| skill-king 方向 | 我们要保留、替换或新增什么 |
| 结论 | 一致 / 替换 / 新增 / 后置 |
| 原因 | 为什么这么定 |

## 总结

| 模块 | 技术点 | skill-manager 当前做法 | skill-king 方向 | 结论 | 原因 |
|---|---|---|---|---|---|
| 产品形态 | 第一入口 | `skill-manager start` 启动本地 Web UI | CLI 启动 Web UI，Web UI 主导资产管理；先做 `skill-king start/stop/status/doctor` | 调整 | 先沿用成熟的“CLI 启动、本地 Web UI 操作”路径；V1 补完整资产管理 CLI |
| 产品形态 | Web UI | React 管理台，由 CLI 拉起 | Vue 管理台，由 CLI 拉起 | 替换 | 目标偏 Vue；Web UI 仍保留为可视化入口 |
| 产品形态 | 桌面 App | 当前没有桌面 App | macOS 提供 SwiftUI 原生独立窗口客户端（内嵌 Go Sidecar）；Linux/远程保留 CLI + Vue Web UI | 演进 | 一核双壳：macOS 主力开发机获得原生 Liquid Glass 体验，同时保留跨平台 Web 能力 |
| 核心策略 | Local-first | 本地读写配置，本机保存状态 | 保留并加强 | 一致 | AI 工具配置天然在本机 |
| 核心策略 | Canonical store | 统一 Skill/MCP/Slash 规范库存 | 保留独立资产规范库存；Plugin 只记录宿主 Installation、状态和 Component 归属 | 调整 | 普通 Plugin Package 由 Harness/Marketplace 管理，Skill King 不复制或接管 Package |
| 核心策略 | Adapter per harness | Codex/Claude/Cursor/OpenCode/Hermes/OpenClaw 各自适配 | 保留，适配范围扩大 | 一致 | 每个 AI 工具配置格式不同，必须隔离 |
| 核心策略 | Plan/apply | 已有 review、mutation、部分原子写 | 强化为统一 `scan -> diff -> plan -> review -> backup -> apply -> audit` | 加强 | 防止误写用户配置，支持 dry-run 和 rollback |

## 后端

| 模块 | 技术点 | skill-manager 当前做法 | skill-king 方向 | 结论 | 原因 |
|---|---|---|---|---|---|
| 后端 | 语言 | Python 3.11+ | Go | 替换 | Go 单二进制、启动快、内存低，macOS/Linux 分发更简单；Windows 后置 |
| 后端 | Web 框架 | FastAPI | Go `net/http` | 替换 | API 不复杂，标准库足够；后续路由复杂再评估轻量 router |
| 后端 | 服务运行 | Uvicorn | Go 内置 HTTP server | 替换 | Go 不需要额外 ASGI server |
| 后端 | 依赖装配 | `BackendContainer` 手动组装 service | Go app composition，显式构造 service | 一致思路 | 保留清晰依赖边界，不引入重 DI 框架 |
| 后端 | 业务层 | `application/*` service | `internal/app` use case service | 一致思路 | CLI、HTTP、未来桌面都调用同一业务层 |
| 后端 | 领域模型 | 分散在 skills/mcp/slash_commands 子模块 | `internal/domain` 定义 Asset/Binding/Plan/Operation，并独立定义 PluginRecord/PluginComponent/PluginInstallationEvidence | 调整 | Plugin 不是普通 AssetKind，但普通 Package 所有权仍归 Harness/Marketplace |
| 后端 | Harness 定义 | `skill_manager/harness/catalog.py` 静态定义 | `internal/harness` registry + adapter | 一致思路 | 保留 catalog 思想，Go 重写实现 |
| 后端 | 文件写入 | Python 原子写、file lock | Go 原子写、file lock、backup、audit | 加强 | 本地配置管理必须以安全写入为核心 |
| 后端 | 并发 | Python 常规同步逻辑为主 | Go context + goroutine，用在扫描和 probe | 调整 | Go 更适合并发扫描多个 harness |
| 后端 | 跨平台路径 | Python `pathlib` + 平台上下文 | Go `filepath` + platform resolver；先覆盖 macOS/Linux，预留 Windows | 替换 | 先按对方平台范围推进，Windows 后置但不把抽象写死 |
| 后端 | Secret 脱敏 | MCP/scan 层有 redaction | 全局 redaction policy | 加强 | 所有 API key、token、env 都必须统一脱敏 |

## CLI

| 模块 | 技术点 | skill-manager 当前做法 | skill-king 方向 | 结论 | 原因 |
|---|---|---|---|---|---|
| CLI | CLI 框架 | Python `argparse` | Cobra | 替换 | Go 多命令 CLI 用 Cobra，命令树、帮助、completion 更完整 |
| CLI | 命令范围 | `serve/start/stop/status` | MVP 做 `serve/start/stop/status/doctor`；V1 补 `scan/list/plan/apply/backup/rollback` 高级 CLI | 调整 | 先保证 CLI 启动 Web UI；高级 CLI 仍进 V1，但不是第一操作入口 |
| CLI | 默认命令 | 无参数默认 `serve` | 无参数显示帮助；引导用户使用 `skill-king start` | 调整 | 避免无参数直接启动或写入，让入口更可控 |
| CLI | 后台服务 | `start` 后台起本地 server，写 runtime state | 保留 `start/stop/status` | 一致 | 本地 Web UI 仍需要守护进程状态 |
| CLI | dry-run | 分散在具体流程中 | `plan` 默认 dry-run，`apply` 才写入 | 加强 | 降低误操作风险 |
| CLI | 输出格式 | 人类可读为主 | 支持 human + JSON | 新增 | JSON 方便脚本、自动化和未来 UI 调用 |

## API / 接口

| 模块 | 技术点 | skill-manager 当前做法 | skill-king 方向 | 结论 | 原因 |
|---|---|---|---|---|---|
| API | API 形态 | FastAPI REST `/api/*` | Go REST `/api/*` | 一致思路 | Vue UI 消费 HTTP API，简单直接 |
| API | OpenAPI | FastAPI 自动生成，前端有 generated types | OpenAPI schema-first；`oapi-codegen` 生成 Go 类型/接口，`openapi-typescript` 生成 Vue 类型，`swift-openapi-generator` 生成 SwiftUI 客户端 | 加强 | 三端（Go / Vue / SwiftUI）共用唯一 OpenAPI 契约源，避免手写模型漂移 |
| API | Handler 职责 | router 调 application service | handler 只调 `internal/app` | 一致 | 防止业务逻辑散在 HTTP 层 |
| API | 错误模型 | FastAPI exception handlers | 统一 JSON error envelope | 调整 | CLI、HTTP、未来桌面要共享错误码 |
| API | Overview | `/api/health`、各模块 API 聚合 | `/api/overview` | 新增 | UI 首页需要统一资产状态 |
| API | Scan | `/api/skills`、`/api/mcp` 各自查询 | `/api/scan` 返回统一 observed assets | 调整 | 资产范围不只 Skill/MCP |
| API | Plan | 当前没有统一 plan endpoint | `POST /api/plan` | 新增 | 所有写入先生成计划 |
| API | Apply | 各模块 mutation endpoint | `POST /api/apply` + 模块专用 mutation 后置 | 调整 | 先统一安全写入，再做细颗粒操作 |
| API | Rollback | 当前不突出 | `POST /api/rollback` | 新增 | 本地配置管理必须可恢复 |
| API | Operation history | 当前不突出 | `GET /api/operations` | 新增 | 用户要知道改过什么 |

## 数据存储

| 模块 | 技术点 | skill-manager 当前做法 | skill-king 方向 | 结论 | 原因 |
|---|---|---|---|---|---|
| 数据 | SQLite | 主要存 LLM scan config | 存操作历史、audit log、scan report、索引、LLM scan provider config | 加强 | 关系查询、历史记录、审计追踪、LLM scan 配置适合 SQLite |
| 数据 | Manifest | JSON manifest 保存 Skill/MCP/Slash 状态 | JSON manifest 保存独立资产库存和 projection state；Plugin 保存扫描快照、Plan 与 Operation | 调整 | Plugin 生命周期通过宿主 adapter 控制，不建立 King Package ownership manifest |
| 数据 | 共享库存 | `Application Support/skill-manager/shared` | macOS: `$HOME/Library/Application Support/skill-king/shared`；其他平台走平台数据目录 | 一致思路 | 这是本机统一资产库存，对应截图里的 Skill Manager 存储概念 |
| 数据 | Settings | `settings.json` | `settings.json` | 一致 | 简单配置用 JSON 足够 |
| 数据 | Runtime state | `runtime.json`、`server.log` | `runtime.json`、`server.log` | 一致 | `start/stop/status` 需要 |
| 数据 | Backup | 部分流程有安全考虑，但不是主线产品能力 | `backups/` 一等能力 | 加强 | apply 前必须可回滚 |
| 数据 | Audit log | 当前不突出 | SQLite `operations` / `operation_events` table | 新增 | 需要查询、过滤、关联 rollback；JSONL 只可作为调试日志，不作为主审计库 |

## 前端

| 模块 | 技术点 | skill-manager 当前做法 | skill-king 方向 | 结论 | 原因 |
|---|---|---|---|---|---|
| 前端 | 框架 | React 19 | Vue 3 | 替换 | 目标偏 Vue；React 代码直接迁移成本高 |
| 前端 | 语言 | TypeScript | TypeScript | 一致 | 配置模型复杂，类型很有价值 |
| 前端 | 构建 | Vite | Vite | 一致 | Vue/React 都成熟支持 |
| 前端 | 路由 | React Router | Vue Router | 替换 | Vue 生态对应方案 |
| 前端 | 数据请求 | TanStack React Query | TanStack Vue Query + fetch/OpenAPI client | 调整 | TanStack Query 管 server state 缓存、loading、error、invalidation；fetch/client 负责真实 HTTP |
| 前端 | 状态管理 | React context + hooks | composables 为主，Pinia 只放全局 UI/session/preferences | 替换 | 业务数据交给 Query；多数页面状态局部化，避免大 store |
| 前端 | UI 基础 | Radix UI | shadcn-vue + TailwindCSS | 替换 | 采用 Vue 生态高质量组件底座，Tailwind 承接设计 token |
| 前端 | 图标 | lucide-react | lucide-vue-next | 替换 | 同一 icon family，Vue 绑定不同 |
| 前端 | Markdown | react-markdown | markdown-it + 自定义 renderer/plugins | 替换 | Vue 没有完全 1:1 对标 react-markdown 的主流方案；markdown-it 足够做运行时 Skill/Prompt 预览、代码高亮、自定义链接和安全过滤 |
| 前端 | CSS | 原生 CSS + tokens | 保留 tokens 思路，重写 CSS | 一致思路 | 设计系统可参考，组件实现重写 |
| 前端 | 测试 | Vitest + Testing Library + jsdom | Vitest + Vue Testing Library + Playwright smoke/e2e | 调整 | 单元测覆盖逻辑；Playwright 只覆盖核心页面、主题切换、弹窗、关键写入流程，避免重型全量 e2e |
| 前端 | 页面 | Overview/Skills/MCP/Marketplace/Slash/Settings | Overview/Assets/Plugins/Marketplace/Review/Plans/Operations/Settings | 调整 | Plugin 使用独立页面管理包生命周期；组件仍可在 Skill/MCP 等能力页面查看 |

## 打包 / 分发

| 模块 | 技术点 | skill-manager 当前做法 | skill-king 方向 | 结论 | 原因 |
|---|---|---|---|---|---|
| 打包 | 后端打包 | PyInstaller | Go build 单二进制 | 替换 | Go 分发更轻，少运行时问题 |
| 打包 | 前端静态文件 | PyInstaller datas 包 `frontend/dist` | Go `embed` 包 `web/dist` | 替换 | 单 binary 直接托管 UI |
| 分发 | GitHub Release | tar.gz artifact | 保留 | 一致 | 通用分发入口 |
| 分发 | Homebrew | macOS formula | 保留 | 一致 | macOS 用户安装顺手 |
| 分发 | npm wrapper | `npm install -g` 下载原生包 | 保留：`npm install -g` 下载对应平台原生包 | 一致 | Node 用户安装路径顺手，不改变 Go 单二进制主体 |
| 分发 | 平台范围 | macOS ARM64/x64 + Linux x64/ARM64 | 先同对方：macOS ARM64/x64 + Linux x64/ARM64 | 一致 | Windows 置后 |
| 分发 | Windows | 当前 release matrix 无 Windows | Windows 后置 | 后置 | 对方 release 未覆盖 Windows；我们先做 macOS/Linux，Windows 写入语义和安装渠道后置 |
| 分发 | Windows 包管理 | 无 | Scoop / winget 后置 | 后置 | 这里说的是 Windows CLI 二进制安装渠道，对应 Windows 平台支持；不是桌面 App |
| 分发 | 自动更新 | GitHub Release + npm wrapper + Homebrew tap，无内置自动更新 | 不做内置自动更新；沿用 GitHub Release、npm wrapper、Homebrew tap | 一致 | 只做版本检查提示，不自动替用户升级 |
| 分发 | 版本检查 | 无明显主线 | `doctor/status` 可提示新版本 | 新增 | 只提示，不执行更新；用户仍走 GitHub Release、npm wrapper、Homebrew tap 更新 |

## 桌面 App

| 模块 | 技术点 | skill-manager 当前做法 | skill-king 方向 | 结论 | 原因 |
|---|---|---|---|---|---|
| 桌面 | 是否做 macOS 原生端 | 不做 | 做（一核双壳，核心稳定后推进） | 演进 | 在保留 CLI + Vue Web 覆盖 Linux/远程的前提下，为 macOS 提供旗舰原生体验 |
| 桌面 | 首选方案 | 无 | **SwiftUI 原生独立窗口 App（macOS 26 Liquid Glass）+ 内嵌 Go Sidecar** | 定稿 | 极致的 macOS 原生质感、低内存与系统集成，且零重写 Go 业务逻辑 |
| 桌面 | 备选方案 | 无 | Wails（封装现有 Go + Vue） | 备选 | 改造成本最低，但无法获得纯血 macOS 26 Liquid Glass 原生控件体验 |
| 桌面 | 不优先方案 | 无 | Electron | 不优先 | 包大、资源占用高 |
| 桌面 | 不建议方案 | 无 | Swift + WinUI 双原生 | 不建议 | 仍不做跨平台双原生；非 macOS 平台通过 CLI + Web UI 覆盖 |
| 桌面 | 核心复用 | 无 | SwiftUI 通过本地动态端口 + 临时 Bearer Token 调用内嵌 Go Sidecar 的 OpenAPI HTTP 接口 | 定稿 | 防止桌面版重写业务逻辑，且与终端 `skill-king start` 端口隔离共存 |

## AI 资产模型

| 模块 | 技术点 | skill-manager 当前做法 | skill-king 方向 | 结论 | 原因 |
|---|---|---|---|---|---|
| 资产 | Skill | 一等能力 | MVP 一等资产，归入统一 Asset 模型的 `skill` 类型 | 一致 | Skill 是第一批核心资产，不被 Hook 替代 |
| 资产 | MCP | 一等能力 | 一等能力 | 一致 | 核心资产 |
| 资产 | Slash command / Prompt | 一等能力 | 合并进 Prompt/Command 资产 | 调整 | 不同工具叫法不同，本质是可复用 prompt |
| 资产 | Hook | README 里列为后续 | V2 做，优先级 P1；不是 Skill，也不是 Skill 之前的基础前置 | 新增后置 | Hook 是工具生命周期触发器/脚本/工作流配置；Skill 已在 MVP 作为核心资产先做 |
| Package | Plugin | README 里列为后续 | 定义独立宿主生命周期模型；只管理已安装 Plugin 的发现、启停、更新、卸载与查看 | 调整并前置建模 | Plugin 可包含多种组件；新 Plugin 安装与分发仍由 Harness/Marketplace 负责 |
| 关系 | Plugin Component | 当前无统一模型 | 保存 `origin_plugin_id`、组件类型、相对路径、内容 hash、管理归属 | 新增 | 防止 Plugin 内 Skill/MCP 被误识别成独立安装资产 |
| 关系 | Plugin Installation | 当前无统一模型 | 按 Harness 和 scope 保存 selector、版本、路径、启用状态、能力和健康证据 | 新增 | 同一 Plugin 可在不同工具和作用域产生不同安装实例，不表示 King 接管 Package |
| 资产 | Agent | 当前不是主线 | V2 做，优先级 P3 | 新增后置 | 子 Agent、角色配置、工作流会变多，但跨工具抽象更不稳定 |
| AI Tool | CLI tool | marketplace 只预览 | 商城保留 CLI 发现与安装；AI 工具页只管理已适配 Adapter 的工具 | 调整 | 安装能力与深度管理能力分层，通用 CLI 不自动成为 Harness |
| AI Client | 客户端产品清单 | 当前无统一模型 | 统一按产品记录 App、CLI 等安装形态；任一能消费资产的形态存在即判定产品已安装 | 新增 | Skill、Plugin 和 AI 工具共用同一客户端存在性事实，不能再用资产目录冒充客户端检测 |
| AI Client | Skill 接入状态 | 当前无统一模型 | 客户端存在、Harness 接入能力、资产 Binding 三层独立；App 与 CLI 共用 Skill 目录时只建立一次 Binding | 新增 | 防止重复投放，也避免“CLI 已安装但 Skill 页显示未检测”这类语义冲突 |
| 可观测性 | 日志 | 系统日志与操作输出边界不清 | 统一日志页展示应用日志和结构化操作日志；实时 stdout/stderr 仅在单次执行窗口中临时展示 | 新增 | 关闭执行窗口后原始输出销毁，不缓存、不回放、不持久化 |
| AI Tool | 权限与确认 | CLI 中手工确认或自行提权 | 更新点击后直接执行；卸载在 Web 弹窗确认；需要管理员权限时调起系统授权 | 调整 | 用户不需要转到终端复制命令或二次执行 |
| 资产 | LLM provider config | LLM scan config 可创建、更新、验证、激活、删除，保存在 SQLite | MVP 允许编辑，但只作为 LLM Scan 配置管理，不做通用 provider 资产管理 | 调整 | 扫描需要 provider config；API key 敏感，必须脱敏、本机保存、避免纳入广义资产同步 |

## Harness 适配

| 模块 | 技术点 | skill-manager 当前做法 | skill-king 方向 | 结论 | 原因 |
|---|---|---|---|---|---|
| Harness | Codex | 支持 Skill/MCP/Slash | 支持，优先 | 一致 | 当前用户强依赖 |
| Harness | Claude Code | 支持 Skill/MCP/Slash | 支持，优先 | 一致 | 主流 AI 编码工具 |
| Harness | Cursor | 支持 Skill/MCP/Slash | 支持，优先 | 一致 | 主流工具 |
| Harness | OpenCode | 支持 Skill/MCP/Slash | 第二批再定 | 后置 | MVP 先做 Codex、Claude Code、Cursor |
| Harness | Hermes | 支持 Skill/MCP | 第二批再定 | 后置 | 做到第二批 Harness 时再按真实需求排序 |
| Harness | OpenClaw | 部分支持 | 第二批再定 | 后置 | 做到第二批 Harness 时再按真实需求排序 |
| Harness | Gemini CLI | 未支持，README roadmap | 第二批再定 | 后置 | 做到第二批 Harness 时再按真实需求排序 |
| Harness | Qwen Code | 未支持，README roadmap | 第二批再定 | 后置 | 做到第二批 Harness 时再按真实需求排序 |
| Harness | Kimi Code | 未支持，README roadmap | 第二批再定 | 后置 | 做到第二批 Harness 时再按真实需求排序 |
| Harness | Cline/Windsurf | 未支持，README roadmap | 第二批再定 | 后置 | 做到第二批 Harness 时再按真实需求排序 |

## 安全写入与 Windows

| 模块 | 技术点 | skill-manager 当前做法 | skill-king 方向 | 结论 | 原因 |
|---|---|---|---|---|---|
| 安全 | 原子写 | 已有 `atomic_files.py` | Go 原子写封装 | 一致 | 防止配置写坏 |
| 安全 | 文件锁 | 已有 lock 思路 | Go 跨平台 lock | 一致 | 防止并发写 |
| 安全 | 备份 | 非核心主线 | apply 前强制备份 | 加强 | 用户本地配置不能丢 |
| 安全 | 回滚 | 非核心主线 | 一等 CLI/API 能力 | 新增 | 配置管理工具必须可恢复 |
| 安全 | 冲突检测 | MCP/Slash 有 review 思路 | 所有资产统一 conflict review | 加强 | 外部工具可能同时改配置 |
| 安全 | Secret | 局部 redaction | 全局 redaction + never log secret；LLM provider config 编辑时必须遮蔽/显隐受控 | 加强 | 防止 API key 泄露 |
| Windows | Symlink | 主要按 POSIX 友好路径设计 | Windows 阶段再做 `symlink/junction/copy` binding mode | 后置 | 不是桌面 App 专属问题，是 Windows CLI/Web 后端写入问题；当前阶段先后置 |
| Windows | 路径 | macOS/Linux 更完整 | Windows 后置；设计层预留 `%APPDATA%`、`%LOCALAPPDATA%`、drive letter | 后置 | 对方尚未发布 Windows；我们先把抽象留好，不在 MVP/V1 阻塞 |
| Windows | Shell | 主要 Unix shell 脚本 | Windows 后置；后续再做 PowerShell/cmd 分离处理 | 后置 | 跨平台 CLI 不能依赖 bash，但当前先不做 Windows 写入支持 |

## 建议 MVP

| 模块 | 技术点 | skill-manager 当前做法 | skill-king 方向 | 结论 | 原因 |
|---|---|---|---|---|---|
| MVP | `doctor` | 无独立主线命令 | 做 | 新增 | 先检测环境、路径、权限 |
| MVP | `scan` | 页面/API 查询各模块库存 | 做统一扫描服务，由 Web UI 触发；CLI `scan` 进 V1 高级命令 | 调整 | 统一 observed assets 是核心，但用户入口先放 Web UI |
| MVP | `list` | UI 展示为主 | Web UI 展示统一资产；CLI `list` 进 V1 高级命令 | 调整 | Web UI 主导，CLI 保留脚本化能力 |
| MVP | `plan` | 分散 mutation | 做统一计划服务，由 Web UI 展示和确认；CLI `plan` 进 V1 高级命令 | 新增 | 所有写入前仍必须先审查，但主入口是 Web UI |
| MVP | `apply` | 模块各自 mutation | 做统一 apply 服务，由 Web UI 调用；CLI `apply` 进 V1 高级命令 | 调整 | 安全写入主线保留，CLI 不是第一操作入口 |
| MVP | `rollback` | 不突出 | 做回滚能力和操作历史；CLI `rollback` 进 V1 高级命令 | 新增 | 本地配置管理底线，Web UI 和 CLI 都应能恢复 |
| MVP | `start` | 核心启动方式 | 保留为主要启动入口 | 一致 | CLI 启动本地 Web UI |
| MVP | Marketplace | 一等页面 | Skill/MCP 远程商城后置；Plugin 不进入 Skill King Marketplace | 调整 | Plugin 分发和新安装由 Harness 及其已配置 Marketplace 负责 |
| MVP | Plugin lifecycle | 当前只在 README 后置 | 扫描已安装 Plugin 的 manifest、运行目录和组件，并提供启停、更新、卸载与查看 | 新增 | 统一控制已安装 Plugin 的宿主生命周期，不承担新 Plugin 发现与安装 |
| MVP | LLM Scan | 一等功能 | MVP 完整做，一等功能 | 新增 | 这是产品差异点；需要完整扫描、报告、脱敏、历史记录 |
| MVP | 桌面 App | 无 | 后置 | 后置 | 避免过早绑定 UI 壳 |

## 最终方向

| 决策 | 定稿 |
|---|---|
| 是否 fork `skill-manager` | 不建议 |
| 是否复用架构思想 | 强烈建议 |
| 是否复用代码 | 不建议，除少量规则参考 |
| 后端 | Go |
| 前端 | Vue 3 + TypeScript + Vite |
| 第一入口 | CLI 启动 Web UI |
| 主要操作入口 | Web UI |
| Web UI | `skill-king start` 拉起本地 Vue 管理台 |
| 桌面 App | macOS SwiftUI 原生独立窗口客户端（Liquid Glass）+ 内嵌 Go Sidecar；详见 `docs/superpowers/specs/2026-12-14-macos-swiftui-app-design.md` |
| 数据策略 | SQLite + manifest + backup + audit |
| Manifest | JSON |
| Plugin 模型 | PluginRecord + PluginComponent + PluginInstallationEvidence；不归入普通 AssetKind，不接管普通 Package |
| 扩展商城类型 | Skill + MCP + CLI；Plugin 不进入 Skill King Marketplace |
| 共享库存路径 | macOS: `$HOME/Library/Application Support/skill-king/shared` |
| CLI 框架 | Cobra |
| API 类型生成 | OpenAPI schema-first + `oapi-codegen` + `openapi-typescript` + `swift-openapi-generator` |
| 前端数据请求 | TanStack Vue Query + fetch/OpenAPI client |
| 前端状态管理 | composables 为主，Pinia 只放全局状态 |
| UI 基础组件 | shadcn-vue + TailwindCSS |
| Markdown 渲染 | markdown-it + 自定义 renderer/plugins |
| 测试策略 | Vitest + Vue Testing Library + Playwright smoke/e2e |
| 首批 Harness | Codex、Claude Code、Cursor |
| 第二批 Harness | 做到第二批再定 |
| LLM Scan | MVP 完整做 |
| LLM provider config | MVP 允许编辑；只作为 LLM Scan 配置管理，不做通用 provider 资产管理 |
| 安装平台 | macOS ARM64/x64 + Linux x64/ARM64；Windows 后置 |
| 安装渠道 | GitHub Release + Homebrew + npm wrapper；Windows Scoop/winget 随 Windows 后置 |
| 自动更新 | 不做内置自动更新，沿用 GitHub Release、npm wrapper、Homebrew tap |
| 版本检查 | 只提示新版本，用户自行走安装渠道更新 |
| Windows | 后置；先预留路径和 binding 抽象 |
| 写入策略 | dry-run plan 默认，apply 才写 |
| 重点风险 | Windows 路径、symlink、外部修改冲突、Plugin 组件所有权、secret 脱敏 |

## 已确认补充

| 编号 | 决策 | 定稿 |
|---|---|---|
| 4 | 平台范围 | 先同对方：macOS ARM64/x64 + Linux x64/ARM64；Windows 置后 |
| 5 | 安装 | 这是 CLI 安装；Windows Scoop/winget 对应第 4 点的 Windows CLI 安装渠道，后置 |
| 6 | 更新 | 不内置自动更新；走 GitHub Release、npm wrapper、Homebrew tap；版本检查只提示 |
| 7 | Hook 与 Skill | Hook 不是 Skill，也不是 Skill 前置基础；Skill 是 MVP 一等资产，Hook 是 V2 资产 |
| 8 | LLM provider config | MVP 允许编辑，但限定为 LLM Scan 配置，不升级成通用 provider 资产管理 |
| 9 | Plugin | 定义宿主 Plugin、Component、Installation evidence；只管理已安装 Plugin 的启停、更新、卸载和查看，不做商城、新安装或 Package 复制 |

## 后置决策

| 编号 | 问题 | 当前状态 |
|---|---|---|
| 1 | V2 组件优先级 | 暂写 Hook P1、Agent P3；Plugin 生命周期按 Harness adapter 逐项实现，不设置接管阶段 |
| 2 | 第二批 Harness | 做到第二批再定 |
| 3 | Windows binding mode | Windows 阶段再定 `symlink/junction/copy` 细节 |
