# ADR-003 HTTP 接口契约策略：采用 OpenAPI 3.1 契约先行与三端生成

> 版本：v1.0 ｜ 状态：已采纳 ｜ 负责人：小李总

| 版本 | 日期 | 变更内容 | 关联 CR |
|---|---|---|---|
| v1.0 | 2026-12-17 | 从 `api/README.md` 与 V1 契约实践沉淀为正式 ADR | - |

---

## 1. 背景与约束（Context）

- **关联需求 / 变更**：REQ-001~REQ-026（全部 HTTP API）
- **核心技术约束**：
  1. Go Core 同时向 Vue（TypeScript）和 macOS（Swift）暴露数十个 REST 端点和大量领域枚举（Harness、PlanKind、OperationStatus 等）。
  2. 手写三套 DTO 极易导致字段名、可选性、枚举值或错误响应结构漂移，运行时才暴露解析失败。
  3. 后端希望保持标准库 `net/http` 的简洁，不被重型代码生成框架绑架业务 Handler 实现。
- **待决策问题**：如何保证 Go、TypeScript、Swift 三端 HTTP 接口定义与领域枚举长期一致？

---

## 2. 可选方案对比（Options Considered）

| 对比维度 | 方案 A：OpenAPI 3.1 Schema-First（`api/openapi.yaml` 驱动 Go/TS 生成 + 契约单测） | 方案 B：手写三端结构体 + 文档同步 | 方案 C：Protobuf / gRPC |
|---|---|---|---|
| 实现成本 | 低–中：配置 `oapi-codegen`（仅生成 models）+ `openapi-typescript` + `api/contract_test.go` | 初期极低，后期排错成本指数级上升 | 高：浏览器前端需要 gRPC-Web 代理层，调试不如 JSON 直观 |
| 性能与能力 | 复用标准 HTTP/JSON + SSE，curl/浏览器/Swift 零门槛直连 | 同样是 HTTP/JSON，但无机器校验 | 二进制序列化快，但本地回环毫秒级场景无明显收益 |
| 迁移与维护复杂度 | 低：`npm run api:generate` 一键同步，CI 自动拦截漂移 | 高：每次改字段易漏改前端或 Swift 端 | 高：引入 protoc 工具链与代理层 |
| 主要优点 | 唯一契约源 + 保留 Go `net/http` 简洁度 + `contract_test.go` 守卫领域枚举一致 | 无工具链依赖 | 强类型 RPC 契约 |
| 主要缺点 | 新增路由需先改 YAML 再生成；早期快速迭代的 4 个模块曾绕开契约产生历史债务 | 极易产生运行时类型漂移与文档过期 | 对本地 Web + SSE 过重 |

---

## 3. 最终决定（Decision）

- **决定**：采用 **方案 A：以 `api/openapi.yaml` 作为唯一 HTTP 契约源，通过 `npm run api:generate` 自动生成 Go Models（`oapi-codegen v2.7.2`）与 TypeScript 类型（`openapi-typescript 7.13.0`），并辅以 `api/contract_test.go` 与 `scripts/check.sh` 自动化防漂移校验**。
- **核心理由**：
  1. `oapi-codegen` 仅生成模型（`models: true`）不绑定路由框架，既获得强类型契约又保持 Go `net/http` 简洁可控。
  2. `api/contract_test.go` 直接比对 `api/openapi.yaml` 枚举与 `internal/domain` 常量，杜绝后端枚举与契约失步。
  3. `scripts/check.sh` 检查 8 自动校验路径、operationId 与 Schema 是否已同步到生成物，形成 CI 门禁。

---

## 4. 后果与缓解措施（Consequences）

- **正面收益**：
  - 前后端联调与重构可通过 `vue-tsc` 和 `go test ./api/...` 在编译/测试阶段即时发现接口破坏性变更。
  - `api/openapi.yaml` 同时作为精确机器文档，减少手写接口文档重复劳动。
- **负面代价与引入的新约束**：
  - 早期 Rules / Hooks / MCP / Commands 四个模块未先写 OpenAPI 留下了契约债务。
  - Swift 端目前仍由手写 `SkillKingAPIClient.swift` 消费，需注意与 OpenAPI 同步（已预留 `api/swift-openapi-generator-config.yaml`）。
- **缓解措施与后续跟进**：
  - 将补齐 Rules / Hooks / MCP / Commands 四个模块纳入 **`CR-001`** 立即闭环，并在 `AGENTS.md` 严禁后续绕开 OpenAPI 新增路由。
  - 后续版本评估全面切换 Swift 端至 `swift-openapi-generator` 自动生成。
