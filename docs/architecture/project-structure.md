# skill-king 项目目录结构

## 目标

这份文档先固定 `skill-king` 的工程骨架。

设计原则：

- 一核双壳：Go 后端作为唯一核心引擎，同时支撑 CLI 启动的 Vue Web UI（macOS/Linux）与 SwiftUI macOS 原生独立窗口客户端。
- Go 后端负责本地扫描、计划、写入、备份、审计，并可作为 macOS `.app` 内嵌 Sidecar 运行。
- 前端（Vue Web 与 macOS SwiftUI）按统一信息架构分模块：总览、AI 工具、资产、Plugins、商城、操作日志、设置。
- OpenAPI 作为三端（Go / Vue / SwiftUI）唯一契约源。

## 总体目录

```text
skill-king/
├── cmd/
│   └── skill-king/                 # Go binary 入口，只做 main wiring
│       └── main.go
│
├── internal/                       # Go 私有代码，外部不可 import
│   ├── cli/                        # Cobra 命令树：serve/start/stop/status/doctor/V1 高级命令
│   ├── runtime/                    # 后台进程、端口选择、runtime state、server.log、打开浏览器
│   ├── httpserver/                 # net/http server、API 路由、静态前端托管
│   ├── app/                        # 应用服务层：Web/CLI 共用的 use case
│   ├── domain/                     # 领域模型：Asset、Harness、Plan、Binding、Operation
│   ├── harness/                    # Codex/Claude Code/Cursor 适配器和 registry
│   ├── store/                      # 本地库存、manifest、SQLite、backup、audit
│   ├── platform/                   # macOS/Linux 路径、权限、平台能力；Windows 预留
│   └── version/                    # 版本号、构建信息、版本检查提示
│
├── api/                            # OpenAPI 契约源和生成物
│   ├── openapi.yaml                # schema-first API 定义
│   └── generated/                  # 生成文件，按工具输出归档
│
├── frontend/                       # Vue 3 + TypeScript + Vite 前端
│   ├── index.html                  # Vite 默认入口 HTML
│   ├── package.json                # 前端依赖和 scripts
│   ├── vite.config.ts              # Vite 配置
│   ├── tsconfig.json               # TypeScript 配置
│   ├── src/
│   │   ├── main.ts                 # Vite Vue 默认入口
│   │   ├── App.vue                 # Vite Vue 默认根组件
│   │   ├── router/                 # 我们新增：Vue Router
│   │   ├── features/               # 我们新增：按业务能力分 feature
│   │   ├── components/             # 我们新增：跨 feature 复用组件
│   │   ├── api/                    # 我们新增：OpenAPI TS 类型、fetch client、query keys
│   │   ├── composables/            # 我们新增：Vue composables
│   │   ├── stores/                 # 我们新增：Pinia，只放全局 UI/session/preferences
│   │   └── styles/                 # 我们新增：Tailwind 入口、tokens、全局样式
│   ├── public/                     # Vite 默认 public 资源
│   └── dist/                       # Vite build 输出；Go embed/托管使用
│
├── macos/                          # SwiftUI macOS 原生独立窗口客户端（内嵌 Go Sidecar）
│   ├── Sources/                    # App / Core(Sidecar, API, State) / DesignSystem / Features
│   └── Resources/                  # AppIcon、Harness 矢量资源
│
├── packaging/                      # 发布和安装渠道
│   ├── homebrew/                   # Homebrew formula 模板
│   ├── macos/                      # macOS DMG 打包、Entitlements 与公证配置
│   └── npm/                        # npm wrapper，下载原生包
│
├── scripts/                        # 开发、生成、校验、打包脚本
├── tests/                          # Go/集成/e2e 测试资料和 fixture
├── docs/                           # 需求、架构、设计文档
├── go.mod
├── package.json                    # 前端和 codegen 脚本入口
└── README.md
```

## Go 后端目录

```text
internal/
├── cli/
│   ├── root.go                     # Cobra root command、全局 flags、version
│   ├── serve.go                    # 前台启动 HTTP server
│   ├── start.go                    # 后台启动、写 runtime state、打开浏览器
│   ├── stop.go                     # 停止托管进程
│   ├── status.go                   # 查看运行状态、base URL、pid
│   ├── doctor.go                   # 环境诊断、路径、权限、版本提示
│   └── asset_commands.go           # V1 高级 CLI：scan/list/plan/apply/backup/rollback
│
├── runtime/
│   ├── state.go                    # runtime.json 读写
│   ├── process.go                  # pid 检测、停止进程
│   ├── port.go                     # 端口选择、健康等待
│   ├── browser.go                  # 打开默认浏览器
│   └── logs.go                     # server.log 路径和写入策略
│
├── httpserver/
│   ├── server.go                   # net/http server 构造、启动、关闭
│   ├── router.go                   # API 路由注册；不放业务逻辑
│   ├── static.go                   # 托管 frontend/dist，SPA fallback
│   ├── middleware/
│   │   ├── logging.go              # 请求日志，必须脱敏
│   │   └── recovery.go             # panic -> JSON error
│   └── handlers/
│       ├── health.go               # GET /api/health
│       ├── overview.go             # GET /api/overview
│       ├── skills.go               # Skill 使用中/待确认/详情/操作
│       ├── slash_commands.go       # Slash command 使用中/待确认/操作
│       ├── mcp.go                  # MCP 使用中/待确认/操作
│       ├── marketplace.go          # 商城 Skill/MCP/CLI 查询
│       ├── scan.go                 # LLM Scan 和 provider config
│       ├── operations.go           # 操作历史、backup、rollback
│       └── settings.go             # 设置、harness 开关、路径信息
│
├── app/
│   ├── container.go                # 显式组装 service，替代重 DI
│   ├── overview/                   # 总览聚合
│   ├── skills/                     # Skill scan/read/plan/apply
│   ├── slashcommands/              # 可复用 prompt/command 管理
│   ├── mcp/                        # MCP server 管理
│   ├── marketplace/                # marketplace 本地/远程数据查询
│   ├── scan/                       # LLM Scan、报告、provider config
│   ├── operations/                 # audit log、backup、rollback
│   └── settings/                   # harness 支持状态、用户设置
│
├── domain/
│   ├── asset.go                    # AssetKind: skill/slash_command/mcp/hook/agent/cli_tool；Plugin 独立建模
│   ├── harness.go                  # HarnessKind: codex/claude_code/cursor/...
│   ├── binding.go                  # 资产绑定到 harness 的状态
│   ├── plan.go                     # dry-run plan、diff、风险等级
│   ├── operation.go                # apply/rollback/audit 记录模型
│   ├── scan.go                     # LLM scan 报告、finding、severity
│   └── errors.go                   # 领域错误码，供 HTTP/CLI 共用
│
├── harness/
│   ├── registry.go                 # harness catalog 和启用状态
│   ├── adapter.go                  # 适配器接口
│   ├── codex/                      # Codex 目录、manifest、MCP、slash command 解析
│   ├── claude/                     # Claude Code 适配
│   └── cursor/                     # Cursor 适配
│
├── store/
│   ├── paths.go                    # app data/config/cache 路径
│   ├── manifest.go                 # JSON manifest 读写
│   ├── sqlite.go                   # SQLite 连接、迁移
│   ├── backup.go                   # apply 前备份
│   ├── audit.go                    # operations / operation_events
│   ├── shared_store.go             # <SK_DATA>/shared
│   └── atomic.go                   # 原子写、文件锁
│
├── platform/
│   ├── resolver.go                 # 平台路径解析入口
│   ├── darwin.go                   # macOS 路径和权限
│   ├── linux.go                    # Linux XDG 路径
│   └── windows_stub.go             # Windows 后置，先保留接口边界
│
└── version/
    ├── version.go                  # 当前版本、commit、build date
    └── check.go                    # 只提示新版本，不自动更新
```

### 后端分层规则

```text
handler -> app service -> domain/store/harness
```

- `httpserver/handlers` 只负责 HTTP 入参、出参、错误转换。
- `app/*` 放业务流程，比如扫描、生成计划、执行 apply。
- `domain/*` 放稳定模型，不依赖 HTTP、CLI、SQLite。
- `harness/*` 只处理各工具自己的文件格式。
- `store/*` 只处理本地存储、安全写入、备份、审计。
- CLI 和 HTTP 都调用同一套 `app/*` service。

## OpenAPI 目录

```text
api/
├── openapi.yaml                    # 唯一 API 契约源
├── generated/
│   ├── go/                         # oapi-codegen 输出
│   └── ts/                         # openapi-typescript 输出
└── README.md                       # codegen 命令和生成规则
```

使用方式：

```text
api/openapi.yaml
  ├── oapi-codegen -> internal/httpserver/openapi 或 internal/api/generated
  ├── openapi-typescript -> frontend/src/api/generated.ts
  └── swift-openapi-generator -> macos/Sources/Core/API/Generated
```

规则：

- API 先在 `openapi.yaml` 定义。
- Go 和 TypeScript 类型都从 OpenAPI 生成。
- 业务模型不直接暴露给前端；通过 DTO/API schema 输出。

## Vue 前端目录

```text
frontend/
├── index.html                      # Vite 默认入口 HTML
├── package.json                    # 前端依赖、dev/build/test/codegen 脚本
├── vite.config.ts                  # Vite 配置
├── tsconfig.json                   # TypeScript 配置
├── public/                         # Vite 默认 public 目录
├── dist/                           # Vite build 输出；Go 托管这个目录
└── src/
    ├── main.ts                     # Vite Vue 默认入口
    ├── App.vue                     # Vite Vue 默认根组件，只承载 provider/shell/router-view
    ├── query.ts                    # TanStack Vue Query client
    ├── router/
    │   └── index.ts                # 路由：overview/assets/marketplace/settings
    │
    ├── shell/
    │   ├── AppShell.vue            # 主应用框架
    │   ├── Sidebar.vue             # 主导航：总览/资产/商城/设置
    │   ├── TopBar.vue              # Refresh、Light/Dark、语言、设置入口
    │   └── theme.ts                # 主题初始化
    │
    ├── features/
    │   ├── overview/
    │   │   ├── api.ts              # overview query
    │   │   ├── components/         # 状态卡、harness 覆盖、最近操作
    │   │   └── pages/
    │   │       └── OverviewPage.vue
    │   │
    │   ├── assets/
    │   │   ├── pages/
    │   │   │   └── AssetsPage.vue  # 资产页外壳：切换 Skill、Slash command、MCP
    │   │   ├── components/         # 资产页通用 tab、计数、筛选、详情抽屉
    │   │   ├── skills/
    │   │   │   ├── api.ts          # Skill API client/query/mutation
    │   │   │   ├── components/     # Skill 列表、详情、Scan、Adopt、Plan dialog
    │   │   │   └── pages/
    │   │   │       └── SkillPanel.vue # 页面内切换：使用中 / 待确认
    │   │   ├── slash-commands/
    │   │   │   ├── api.ts
    │   │   │   ├── components/     # Prompt/Command 编辑、预览、同步
    │   │   │   └── pages/
    │   │   │       └── SlashCommandPanel.vue # 页面内切换：使用中 / 待确认
    │   │   └── mcp/
    │   │       ├── api.ts
    │   │       ├── components/     # Server card、config diff、secret display
    │   │       └── pages/
    │   │           └── McpPanel.vue # 页面内切换：使用中 / 待确认
    │   ├── tools/
    │   │   ├── i18n.ts            # AI 工具页双语 copy
    │   │   └── pages/
    │   │       └── ToolsPage.vue  # AI CLI/桌面应用检测、安装和更新状态
    │   ├── plugins/
    │   │   ├── components/        # Plugin 列表、详情区域、生命周期弹窗
    │   │   ├── pages/             # 已安装/待处理与 Plugin 详情
    │   │   ├── types.ts           # Package、Component、Installation 界面模型
    │   │   └── index.ts           # 供商城复用的明确公开边界
    │   │
    │   ├── marketplace/
    │   │   ├── api.ts
    │   │   ├── components/         # Feed、Card、Detail sheet、Install/Detect
    │   │   └── pages/
    │   │       └── MarketplacePage.vue # 页面内切换：Skill / MCP / Plugin
    │   │
    │   ├── scan/
    │   │   ├── api.ts
    │   │   └── components/         # Scan result、provider config dialog；被 Skill 详情调用
    │   │
    │   └── settings/
    │       ├── api.ts
    │       ├── components/         # Harness 开关、路径、版本提示、Doctor
    │       └── pages/
    │           └── SettingsPage.vue
    │
    ├── components/
    │   ├── ui/                     # shadcn-vue 包装和本地基础组件
    │   ├── layout/                 # 通用布局
    │   ├── data/                   # table/list/empty/error/loading
    │   ├── dialogs/                # 通用确认、diff、plan dialog
    │   └── markdown/               # markdown-it renderer
    │
    ├── api/
    │   ├── generated.ts            # openapi-typescript 输出
    │   ├── client.ts               # fetch wrapper、error envelope
    │   ├── queryKeys.ts            # TanStack query keys
    │   └── errors.ts               # API error 显示映射
    │
    ├── composables/
    │   ├── usePersistentViewMode.ts # 视图模式持久化
    │   ├── useTheme.ts             # 亮/暗主题
    │   └── useDisclosure.ts        # dialog/sheet 状态
    │
    ├── stores/
    │   ├── preferences.ts          # 全局 UI 偏好
    │   └── session.ts              # 极少量跨页面 session 状态
    │
    ├── styles/
    │   ├── index.css               # Tailwind 入口
    │   ├── tokens.css              # 设计 token
    │   └── themes.css              # light/dark 主题变量
    │
    └── test/
        ├── render.ts               # Vue Testing Library helper
        ├── server.ts               # API mock helper
        └── fixtures/
```

说明：

- `index.html`、`src/main.ts`、`src/App.vue`、`public/`、`vite.config.ts` 是 Vite Vue 项目常见骨架。
- `router/`、`features/`、`components/`、`api/`、`composables/`、`stores/`、`styles/` 是我们在 Vite 骨架上新增的工程分层。
- 顶层目录叫 `frontend/`，不叫 `web/`。

### 前端主导航

```text
总览
AI 工具
资产
  Skill
  Slash command
  MCP 服务器
Plugins
商城
  Skill
  MCP
  Plugin
设置
```

说明：

- `资产` 是主导航的一项。
- `Skill`、`Slash command`、`MCP 服务器` 是资产页里的一级切换。
- 每个资产面板内部再切换 `使用中 / 待确认`。
- `AI 工具` 管理 Codex CLI、Claude Code CLI 等宿主工具，不属于扩展商城。
- `Plugins` 独立管理版本化 Package、Installation 和组件所有权，不属于普通 AssetKind。
- `商城` 是主导航的一项，页面内部切换 `Skill / MCP / Plugin`。
- `LLM Scan` 是 Skill 详情和设置里的操作，不做主导航。
- `计划 / Apply / Backup / Rollback` 是操作弹窗和历史能力，不做主导航。

## 本地数据目录

```text
<SK_DATA>/
├── shared/                         # 统一资产库存
│   ├── skills/                     # 采纳后的 Skill 包
│   ├── prompts/                    # 可复用 Prompt/Command 规范源
│   ├── instructions/               # Instruction/Rule 只读规范记录
│   └── mcp/
│       └── servers/                # 规范化 MCP server 定义
│
├── plugins/
│   ├── packages/                   # Plugin Package 版本目录
│   └── installations/              # Plugin Installation ownership manifest
│
├── manifests/
│   ├── assets.json                 # 资产库存 manifest
│   ├── projections.json            # 资产投影到 harness 的状态
│   └── plans/                      # 待审阅与已执行 Plan
│
├── backups/                        # apply 前备份
├── skill-king.db                   # SQLite：audit、scan report、provider config
├── settings.json                   # 用户设置、harness 开关
└── runtime/
    ├── runtime.json                # CLI start/status 使用
    └── server.log                  # 本地 server 日志
```

## 构建顺序

```text
1. OpenAPI 契约
   ├── api/openapi.yaml
   ├── 先覆盖 health / overview / error envelope
   └── 先定义 Skill 基础 DTO，但不开始 Skill 真实实现

2. Go 工程骨架
   ├── go.mod
   ├── cmd/skill-king/main.go
   ├── internal/cli                 # Cobra: serve/start/stop/status/doctor
   ├── internal/runtime             # runtime.json、pid、端口、日志、打开浏览器
   └── internal/platform            # macOS/Linux 路径；Windows 后置

3. HTTP 最小闭环
   ├── internal/httpserver          # net/http server
   ├── GET /api/health
   ├── GET /api/overview
   └── 托管 frontend/dist，支持 SPA fallback

4. 前端 Vite 骨架
   ├── frontend/                    # Vue 3 + TypeScript + Vite
   ├── AppShell / Sidebar / TopBar
   ├── 总览页
   ├── 资产页
   │   └── Skill 空页，先用 mock 数据
   ├── 商城空页
   └── 设置空页

5. Skill 纵向闭环
   ├── 契约与领域模型                 # 作用域、来源、位置、直接/间接绑定、Plugin ownership
   ├── 显式路径上下文                 # USER 默认；REPO_ROOT/CWD 必须由用户选择
   ├── Plugin ownership 只读发现      # 必须先于独立 Skill 扫描
   ├── 扫描 Codex / Claude Code / Cursor Skill
   ├── 使用中 / 待确认 / 详情
   ├── adopt / bind / unbind plan
   ├── review -> backup -> apply
   └── rescan -> audit log

   详细设计和执行顺序见：
   ├── docs/superpowers/specs/2026-07-15-skill-vertical-slice-design.md
   └── docs/superpowers/plans/2026-07-15-skill-vertical-slice.md

6. Slash command 纵向闭环
   ├── 复用 Prompt / Command 模型
   ├── 使用中 / 待确认
   ├── 详情
   └── plan/apply/audit

7. MCP 服务器纵向闭环
   ├── 使用中 / 待确认
   ├── config diff
   ├── env/secret 脱敏
   └── plan/apply/audit

8. 商城
   ├── Skill
   ├── MCP
   └── CLI 只检测不管理

9. LLM Scan
   ├── Skill 详情里触发
   ├── provider config 允许编辑
   ├── API key 脱敏和显隐受控
   └── scan report 存 SQLite

10. 高级 CLI
    ├── scan
    ├── list
    ├── plan
    ├── apply
    ├── backup
    └── rollback

11. 打包发布
    ├── GitHub Release
    ├── Homebrew
    ├── npm wrapper
    ├── macOS ARM64/x64
    ├── Linux x64/ARM64
    └── Windows 后置
```

## 不放进第一版目录的内容

```text
desktop/                            # 暂不做桌面 App
windows/                            # Windows 支持后置，不单独建顶层目录
plugins/ hooks/ agents/             # V2 资产，先在 domain 预留 AssetKind
```
