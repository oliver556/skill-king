# Skill King macOS 原生客户端（SwiftUI + Liquid Glass）设计规范

## 1. 背景与定位演进

Skill King 最初以 **CLI 驱动 + 本地 Vue Web UI** 为起点，覆盖 macOS 与 Linux。随着核心引擎（Go 后端、统一资产模型、Plan/Apply 安全写入、LLM 安全扫描、Codex Plugin 生命周期管理）逐步成熟，为了在主力开发平台 macOS 上提供更低延迟、更贴合系统生态的桌面体验，Skill King 演进为 **“一核双壳（One Core, Two Shells）”** 架构：

| 端形态 | 技术栈 | 目标平台与定位 |
| --- | --- | --- |
| **Core 引擎（唯一业务核心）** | Go (`internal/*`) + SQLite + JSON Manifest + OpenAPI | 跨平台（macOS / Linux，Windows 后置）。独占所有扫描、Plan/Apply、Backup/Rollback、LLM Scan 与 Harness 适配逻辑。 |
| **macOS 旗舰桌面端（新增）** | **SwiftUI（macOS 26 Liquid Glass）** + 内嵌 Go Sidecar | macOS 独立窗口原生 App。主打极致响应、原生三栏交互、Liquid Glass 层次、`Cmd+K` 快捷检索与系统级集成。 |
| **Web 通用管理端（保留）** | Vue 3 + TypeScript + Vite（Go `embed`） | Linux、远程 SSH 开发机及轻量 CLI 场景的默认可视化入口（`skill-king start`）。 |

### 双前端协作与防漂移约定

1. **单一契约真相源**：所有接口与数据模型变更必须先改 `api/openapi.yaml`，再同步生成三端代码：
   - Go：`oapi-codegen`
   - Vue：`openapi-typescript`
   - SwiftUI：`swift-openapi-generator`
2. **严禁业务逻辑下沉到 UI**：SwiftUI 与 Vue 均不得直接读写 `~/.claude`、`~/.codex`、`~/.cursor` 或 SQLite，所有读取与变更必须通过 Go Core HTTP API 完成。
3. **主次节奏清晰**：macOS 原生专属交互（窗口工具栏、Inspector、原生快捷键、FSEvents 实时推送、系统通知等）由 SwiftUI 旗舰端优先演进；Vue Web 端保持核心管理闭环可用，不要求像素级 1:1 复刻 macOS 原生细节。

---

## 2. 系统架构与 Go Sidecar 生命周期

```text
┌────────────────────────────────────────────────────────────────────┐
│  SkillKing.app (SwiftUI, macOS 26+)                                │
│  ├── UI Layer (NavigationSplitView + Inspector + Cmd+K + Settings) │
│  ├── OpenAPI Client (swift-openapi-generator)                      │
│  └── SidecarSupervisor (Process + Healthcheck + Graceful Shutdown) │
└───────────────────────────────┬────────────────────────────────────┘
                                │ 127.0.0.1:<ephemeral-port>
                                │ Header: Authorization: Bearer <ephemeral-token>
                                ▼
┌────────────────────────────────────────────────────────────────────┐
│  SkillKing.app/Contents/Helpers/skill-king-core (Go Binary)        │
│  ├── net/http server (--host 127.0.0.1 --port 0 --token-stdin)     │
│  ├── internal/app/* (Scan / Plan / Apply / Rollback / LLM Scan)    │
│  └── internal/store/* (Atomic Write + File Lock + SQLite + Backup) │
└────────────────────────────────────────────────────────────────────┘
```

### 2.1 Sidecar 启动、鉴权与共存策略

- **内嵌打包**：编译与当前架构匹配的 `skill-king-core`（支持 `arm64` / `x86_64` 或 Universal Binary），放入 `.app/Contents/Helpers/skill-king-core`。
- **端口与进程隔离**：
  - App 启动时通过 `Process` 拉起 `skill-king-core serve --host 127.0.0.1 --port 0 --headless --auth-token-stdin`。
  - Sidecar 启动成功后在 `stdout` 输出单行 JSON 就绪握手（`{"port": 54321, "pid": 12345, "version": "..."}`），不写全局 `runtime.json`，也不自动打开浏览器。
  - 这样即使用户同时在终端运行 `skill-king start`，两者端口完全隔离、互不冲突；底层文件与 SQLite 写入通过现有跨进程文件锁和 SQLite WAL 模式保障一致性。
- **临时访问令牌**：SwiftUI 每次拉起 Sidecar 时生成 32 字节随机 Token 并通过 `stdin` 传给 Go 进程；Sidecar 仅接受携带该 `Bearer` Token 的本地请求，防止本机其他进程未授权调用。
- **优雅回收与异常自愈**：
  - App 正常退出（`applicationWillTerminate`）时先发 `SIGTERM` 给 Sidecar，等待最多 3 秒后兜底 `SIGKILL`。
  - Go Sidecar 监听父进程存活（stdin EOF 或 parent PID 监测），即使 App 异常崩溃也能自动退出，避免僵尸进程。
  - 若 Sidecar 意外退出，SwiftUI 展示非阻塞顶部状态提示并支持一键重启。

---

## 3. 工程目录规划

在仓库根目录新增 `macos/` 与 `packaging/macos/`，不破坏现有 Go 与 Vue 目录边界：

```text
skill-king/
├── api/
│   ├── openapi.yaml                         # 三端唯一契约源
│   └── swift-openapi-generator-config.yaml  # Swift OpenAPI 生成配置
├── cmd/skill-king/                          # 现有 Go CLI + Server 入口（增加 headless/sidecar flags）
├── internal/                                # 现有 Go 核心引擎（完全复用）
├── frontend/                                # 现有 Vue 3 Web UI（保留，Linux/远程通用）
├── macos/                                   # 新增：SwiftUI macOS 原生客户端（SwiftPM / Xcode 工程）
│   ├── Package.swift / SkillKing.xcodeproj
│   ├── Sources/
│   │   ├── App/                             # App 入口、MenuBarCommands、SettingsScene、WindowGroup
│   │   ├── Core/
│   │   │   ├── Sidecar/                     # SidecarSupervisor、握手解析、进程回收
│   │   │   ├── API/                         # OpenAPI 生成代码 + APIClient 封装 + 错误映射
│   │   │   └── State/                       # AppStore (@Observable)、Selection、CommandPaletteState
│   │   ├── DesignSystem/                    # 语义色、字体阶梯、Liquid Glass 辅助 Modifier、Badge
│   │   └── Features/
│   │       ├── Overview/                    # 总览仪表盘
│   │       ├── Assets/                      # Skills / MCP / Slash Commands 列表、筛选、Inspector、Plan Sheet
│   │       ├── Plugins/                     # Plugin 列表、注册链与组件归属详情
│   │       ├── Tools/                       # AI Tools 检测、版本、更新与接入状态
│   │       ├── Marketplace/                 # 商城浏览、搜索、预览与安装 Plan
│   │       ├── Operations/                  # 操作审计日志、备份与回滚
│   │       ├── CommandPalette/              # Cmd+K 悬浮命令面板
│   │       └── Settings/                    # 独立设置窗口（General / Harnesses / LLM Scan / Storage）
│   └── Resources/                           # Assets.xcassets（AppIcon、Harness 矢量图标）
└── packaging/
    └── macos/                               # DMG 打包脚本、Entitlements、公证配置
```

---

## 4. macOS 26 Liquid Glass 视觉与交互设计规范

本客户端严格遵循 Apple Human Interface Guidelines（macOS 26 Liquid Glass）：

### 4.1 严格双层模型（Layer Discipline）

1. **Functional Layer（功能层 — 唯一允许使用 Liquid Glass 的层级）**：
   - 左侧浮动导航侧边栏（`NavigationSplitView` Sidebar）
   - 顶部悬浮胶囊工具栏（Floating Glass Toolbar：筛选分段控件、刷新、搜索、主操作按钮）
   - `Cmd+K` 全局悬浮命令面板、Popovers 与 Modal Sheets
   - 特性：Regular Liquid Glass 材质、柔和胶囊/大圆角、细微高光描边、内容滚动至工具栏下方时呈现 Scroll Edge Effect 柔和过渡。
2. **Content Layer（内容层 — 严禁使用 Liquid Glass）**：
   - 主画布背景、资产列表行、详情卡片、代码/Markdown 预览区、Plan Diff 视图。
   - 使用标准语义表面（`windowBackgroundColor`、`controlBackgroundColor`、`underPageBackgroundColor`）与高对比度文本（正文与次级标签均达到 WCAG AA ≥ 4.5:1），保证长时间阅读与工程配置排查的清晰度。

### 4.2 窗口布局：三栏 + 悬浮命令面板

- **左侧原生侧边栏（220–250pt，可折叠 `Cmd+Ctrl+S`）**：
  - 顶部保持简洁，不放冗余大 Logo；按两组组织导航：
    - **工作区**：总览（Overview）、Skills、MCP 服务器、斜杠命令（Commands）、插件（Plugins）
    - **系统与生态**：AI 工具（AI Tools）、发现商城（Marketplace）、操作日志（Operations）
  - 仅在有真实待办时显示克制的数字徽标（例如待处理资产数、待审冲突数），底部不堆砌关键操作按钮。
- **中间主内容区（弹性宽度，最小 520pt）**：
  - 顶部悬浮工具栏：左侧显示当前模块标题与状态摘要，中间为分段筛选（如 `使用中 / 待处理 / 全部`），右侧为触发 `Cmd+K` 的搜索胶囊、全局刷新按钮与**最多 1 个** Prominent 主操作按钮（如“导入 Skill”、“扫描本机”）。
  - 主列表采用高信息密度但呼吸感良好的 macOS 原生行样式：资产名称、来源标识、生效 Harness 胶囊、安全扫描状态徽章、一键启停或审查入口。
- **右侧可折叠 Inspector 详情栏（320–380pt，可折叠 `Cmd+Option+I`）**：
  - 选中任意 Skill / MCP / Command / Plugin / Tool / Operation 时即时展示详情，无需频繁跳转打断浏览上下文。
  - 内容分区：基本信息与来源溯源、Harness 绑定开关矩阵（Codex / Claude Code / Cursor）、LLM 安全扫描发现项、文件/配置预览、快捷操作（生成 Plan / 编辑 / 回滚 / 移除）。
- **全局命令面板（`Cmd+K`）**：
  - 悬浮 Liquid Glass 面板，支持秒级搜索任意 Skill / MCP / Plugin / 商城项，以及直接执行高频动作（如“重新扫描本机”、“切换 Codex 启用状态”、“查看最近备份”）。
- **独立设置窗口（`Cmd+,`）**：
  - 遵循 macOS 规范使用独立的 `Settings` Scene（顶部固定标签工具栏：通用、Harness 管理、LLM 扫描配置、存储与引擎），不在主窗口侧边栏底部塞入复杂表单。

### 4.3 色彩、字体与无障碍规范

- **色彩预算**：
  - 遵循系统浅色/深色外观（设计稿阶段提供主题切换器以便双模式验收，App 本体默认跟随系统外观）。
  - 系统强调色（macOS Blue / Indigo）仅用于选中态与每视图 1 个 Prominent 主按钮；状态语义色（绿色正常、琥珀色待处理/警告、红色风险/冲突）必须配文字或图标，绝不单靠颜色传递信息。
- **排版**：
  - 严格使用系统字体栈（SF Pro + SF Mono），正文 13pt、标题 20–24pt、次级元信息 11–12pt，路径/哈希/命令/JSON 统一使用等宽字体（SF Mono）。
- **无障碍降级**：
  - 自动响应系统 `Reduce Transparency`（玻璃层降级为不透明语义底色）、`Increase Contrast`（增强边框与文本对比度）与 `Reduce Motion`（取消形变与位移动画）。

---

## 5. 核心安全写入交互（Plan → Review → Apply → Rollback）

Skill King 区别于普通软链工具的核心护城河必须在 macOS 端一等呈现：

1. **Plan 预览 Sheet**：任何会修改本机文件或 Harness 配置的操作（Adopt 接管、安装商城 Skill、开关 Harness Binding、更新 Plugin、修改 MCP 配置）先弹出原生 **Change Plan Sheet**，清晰列出：
   - 影响的目标 Harness 与文件路径
   - 变更类型（新增软链 / 替换接管 / 写入配置 / 备份原目录）
   - 风险等级与 Secret 脱敏确认
2. **Apply 与非阻塞进度**：确认后调用 `/api/apply`，完成后通过轻量顶部 Toast / 状态条反馈，并提供“查看操作日志”或“撤销/回滚”快捷入口。
3. **LLM 安全扫描卡片**：在 Inspector 与详情中清晰展示安全等级、扫描模型、发现项列表与风险摘要，帮助用户在采纳或启用前做决策。

---

## 6. 分阶段实施路线

| 阶段 | 目标 | 核心交付物 |
| --- | --- | --- |
| **Phase 0：文档与视觉定稿（当前）** | 固定“一核双壳”架构规范，产出并评审 macOS 26 Liquid Glass 高保真可点击设计稿 | 本设计文档、修订后的 PRD/技术方向/目录结构、`output/designs/skill-king-macos-liquid-glass.html` |
| **Phase 1：工程骨架与 Sidecar 连通** | 搭建 `macos/` SwiftUI 工程，Go 后端补齐 `--headless` / `--auth-token-stdin` / 端口握手，跑通 `swift-openapi-generator` | 可启动的 `.app`，状态栏显示 Sidecar 已连接并成功请求 `/api/health` 与 `/api/overview` |
| **Phase 2：只读全景闭环** | 实现三栏框架 + Overview、Assets（Skills/MCP/Commands）、Plugins、AI Tools、Operations 只读视图与 Inspector | 完整的本机资产浏览、筛选、详情查看与 `Cmd+K` 检索 |
| **Phase 3：完整写入与安全闭环** | 接入 Plan Sheet、Apply、Rollback、Adopt 冲突解决、LLM 安全扫描、Marketplace 安装与独立 Settings 窗口 | 功能对标核心业务闭环，满足日常主力使用 |
| **Phase 4：原生打磨与分发** | FSEvents 变更刷新、快捷键菜单栏完善、Universal Binary 构建、签名公证 DMG 与发布脚本 | 可直接分发的 `SkillKing.dmg` |
