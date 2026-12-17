# ADR-001 核心后端与 Web 前端技术栈：采用 Go + Vue 3（shadcn-vue）

> 版本：v1.0 ｜ 状态：已采纳 ｜ 负责人：小李总

| 版本 | 日期 | 变更内容 | 关联 CR |
|---|---|---|---|
| v1.0 | 2026-12-17 | 从既有选型文档与 V1 实装基线沉淀为正式 ADR | - |

---

## 1. 背景与约束（Context）

- **关联需求 / 变更**：REQ-001, REQ-004, REQ-005, REQ-010
- **核心技术约束**：
  1. 工具面向个人开发机本地优先运行，要求冷启动 ≤ 2.0s、低内存占用且分发时尽量减少运行时环境依赖。
  2. 需要频繁执行并发文件系统扫描、原子写、跨进程文件锁与多 Harness 适配，强依赖静态类型与高可靠文件 I/O。
  3. 前端需承载 10 个高密度管理工作区与弹窗交互，要求组件风格统一、TypeScript 强类型且可内嵌打包进单二进制。
- **待决策问题**：选择何种后端语言/HTTP 框架与 Web 前端技术栈作为 Skill King 的长期主干？

---

## 2. 可选方案对比（Options Considered）

| 对比维度 | 方案 A：Go (`net/http` + Cobra) + Vue 3 (shadcn-vue + TailwindCSS) | 方案 B：Python (FastAPI) + React 19（沿用 `skill-manager` 路线） | 方案 C：Rust (Axum) + SvelteKit |
|---|---|---|---|
| 实现成本 | 低–中：Go 标准库开箱即用，Vue 3 + shadcn-vue 组件生态成熟 | 低：Python 原型快，但打包单二进制（PyInstaller）踩坑多 | 高：Rust 编译与借用检查在密集文件系统/JSON 业务下研发迭代慢 |
| 性能与能力 | 单二进制无运行时依赖，冷启动 ~80ms，原生 goroutine 并发扫描 | 启动偏慢（PyInstaller 解包 ~1–2s），运行时体积大（≥ 50MB） | 运行性能最高，但生态对 OpenAPI 代码生成与桌面联调成本高 |
| 迁移与维护复杂度 | 低：标准库 `net/http` 路由直观；Vue 3 + Pinia + Vue Query 分层清晰 | 中：依赖 Python 虚拟环境或冻结包，跨 macOS/Linux 易出动态库问题 | 中–高：维护门槛高，AI 协作编译反馈周期长 |
| 主要优点 | 单二进制极简分发；强类型与快速编译；契合小李总 Vue 技术偏好 | 生态熟悉，可直接参考 `skill-manager` 写法 | 极致内存安全与执行速度 |
| 主要缺点 | Go 错误处理略显冗长；需自行维护 `net/http` 路由与 DTO 转换 | 分发体积大、启动慢，不适合作为 macOS `.app` 内嵌 Sidecar | 开发周期长，性价比不适合自用工具快速迭代 |

---

## 3. 最终决定（Decision）

- **决定**：采用 **方案 A：Go（标准库 `net/http` + Cobra）作为唯一核心后端，Vue 3 + TypeScript + Vite + shadcn-vue + TailwindCSS 作为 Web 管理台**。
- **核心理由**：
  1. Go 单二进制可直接作为 CLI、本地 Web 服务和 macOS 内嵌 Sidecar 三种形态运行，冷启动远优于 2.0s 目标且零外部运行时依赖。
  2. Go 标准库 `net/http`（Go 1.22+ 支持方法+路径参数匹配）足够满足本地 API 路由，减少第三方框架升级风险。
  3. Vue 3 + TypeScript + shadcn-vue + TanStack Vue Query 契合团队技术栈，支持清晰的组件分层与自动化无障碍/视觉回归测试。

---

## 4. 后果与缓解措施（Consequences）

- **正面收益**：
  - 后端可一键编译为 macOS/Linux 独立可执行文件，轻松嵌入 `SkillKing.app/Contents/Helpers/skill-king-core`。
  - 编译期类型检查与快速单测反馈（`go test ./...` 数秒内完成）大幅降低重构回归风险。
- **负面代价与引入的新约束**：
  - Go 端需显式编写 `internal/httpserver/` 路由与错误封装，且多端（Go/TS）间存在类型同步负担。
  - Vue 端组件若缺乏约束容易出现样式碎片化与弹窗逻辑分散。
- **缓解措施与后续跟进**：
  - 通过 `ADR-003` 引入 OpenAPI 契约先行与自动生成，消除 Go/TS 模型漂移。
  - 通过 `docs/standards/frontend-component-development-standard.md` 与 Playwright Axe/视觉基线约束前端组件质量。
