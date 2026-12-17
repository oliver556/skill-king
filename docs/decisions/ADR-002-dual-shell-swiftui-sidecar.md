# ADR-002 桌面端形态选型：采用「一核双壳（SwiftUI 原生 + 内嵌 Go Sidecar）」

> 版本：v1.0 ｜ 状态：已采纳 ｜ 负责人：小李总

| 版本 | 日期 | 变更内容 | 关联 CR |
|---|---|---|---|
| v1.0 | 2026-12-17 | 从 `macos-swiftui-app-design.md` 与 V1 实装基线沉淀为正式 ADR | - |

---

## 1. 背景与约束（Context）

- **关联需求 / 变更**：REQ-002, REQ-026
- **核心技术约束**：
  1. 小李总主力开发机为 macOS 26，期望桌面端具备纯原生 Liquid Glass 质感、系统快捷键（`Cmd+,` / `ESC` / `Cmd+R`）、低内存占用与原生文件选择器。
  2. 同时必须保留 Linux / SSH 远程环境可用的 CLI + Vue Web UI，且绝不能在 Swift 端重写一遍扫描、Plan/Apply、备份、回滚等高危本地文件逻辑。
  3. 桌面端与终端手动运行的 `skill-king start` 必须能够并行共存，互不抢占端口或破坏 `runtime.json`。
- **待决策问题**：macOS 桌面客户端采用原生 SwiftUI + Go Sidecar、Wails 封装，还是 Electron？

---

## 2. 可选方案对比（Options Considered）

| 对比维度 | 方案 A：SwiftUI 原生 + 内嵌 Go Sidecar（HTTP + Bearer Token） | 方案 B：Wails（Go + WKWebView 包装现有 Vue） | 方案 C：Electron（Chromium + Node + Go） |
|---|---|---|---|
| 实现成本 | 中：需维护一套 SwiftUI 视图与薄 API Client，但业务零重写 | 低：直接复用 Vue 页面 | 低：直接复用 Vue 页面 |
| 性能与能力 | 极佳：纯原生 macOS 26 Liquid Glass 控件、低内存（< 80MB）、无浏览器壳延迟 | 良好：共享 WebView，但无法使用原生 Liquid Glass 工具栏与系统级体验 | 差：捆绑 Chromium，包体 > 120MB，常驻内存 > 250MB |
| 迁移与维护复杂度 | 中：需要维护双壳 UI 同步与 Sidecar 进程生命周期 | 低：单套 UI，但受限于 WebView 桥接能力与样式仿真 | 中：Electron 升级与签名打包繁琐 |
| 主要优点 | 极致 macOS 原生体验 + 100% 复用 Go 安全核心 + 端口/进程完全隔离 | 双端 UI 零重复开发 | 跨平台桌面统一 |
| 主要缺点 | 需同步维护 Vue 与 SwiftUI 两套界面层；仅支持 macOS 26+ | 无法获得真正 macOS 26 Liquid Glass 原生手感 | 资源开销大，违背轻量本地工具定位 |

---

## 3. 最终决定（Decision）

- **决定**：采用 **方案 A：一核双壳——SwiftUI 原生独立窗口客户端（macOS 26+）+ 内嵌 Go Sidecar（`--headless --port 0 --auth-token-stdin`）**。
- **核心理由**：
  1. Go Core 通过随机回环端口 + stdout 单行 JSON 握手 + stdin 传入 32 字节临时 Bearer Token 与 SwiftUI 通信，完全隔离于终端 `skill-king start` 实例，且父进程关闭 stdin 时 Sidecar 自动退出零僵尸进程。
  2. 业务逻辑 100% 收敛在 Go 核心，SwiftUI 严格保持薄壳，消除两套文件安全逻辑分叉风险。
  3. 兼顾 macOS 主力机旗舰原生体验与 Linux/远程环境的 Vue Web UI 通用覆盖。

---

## 4. 后果与缓解措施（Consequences）

- **正面收益**：
  - macOS 客户端具备原生 `NavigationSplitView`、Liquid Glass 工具栏、Finder `NSOpenPanel` 与登录 Shell `PATH` 自动继承能力。
  - Go 核心单测、契约测试与 `scripts/smoke-test.sh` 一次验证同时保护 Web 与 macOS 双端核心逻辑。
- **负面代价与引入的新约束**：
  - 新增用户可见能力需要评估并同步 Web UI 与 macOS SwiftUI 两套界面，存在双壳进度不一致风险。
  - Finder 启动 `.app` 时默认丢失登录 Shell `PATH`，必须处理环境注入。
- **缓解措施与后续跟进**：
  - 在 `AGENTS.md` 与 `docs/changes/_template.md` 将「双壳同步影响」列为 CR 11 项必查之一，允许按需明确主次取舍。
  - 在 `SidecarSupervisor.swift` 中内置登录 Shell `PATH` 探针，并配 `SidecarSupervisorTests.swift` 自动化守护。
