# Skill King · 复盘与迭代规划（08-retro）

> 版本：v1.1 ｜ 状态：基线复盘（待小李总签核与 30 天实测回填） ｜ 负责人：小李总

| 版本 | 日期 | 变更内容 | 关联 CR |
|---|---|---|---|
| v1.0 | 2026-12-17 | 汇总 V1 研发基线阶段复盘、对照 `00-discovery.md` 指标基线、沉淀 Keep / Problem & Try、行动项、技术债与 V2 需求池 | - |
| v1.1 | 2026-12-18 | 标记 `AI-01` 与 `NEXT-01` 已通过 `CR-001` 完成闭环 | CR-001 |

---

## 1. 成功指标对照（目标 vs 当前基线）

> 对照原则：严格复用 `docs/00-discovery.md §5` 中小李总拍板的 4 项纯本地自用指标（零遥测，不设 Star/下载量）；当前填入 V1 基线实测值，`v0.1.0` 发布 30 天后再回填一轮真实日常使用数据。

| 指标名称（来自 `00-discovery.md`） | 目标值 | 当前基线实际值（2026-12-17） | 达标状态 | 偏差与观察说明 |
|---|---|---|---|---|
| 宿主配置零损坏率 | **100%**（0 次写坏或丢内容） | **100%**（V1 全程沙盒与实装零配置写坏事故） | ✅ 基线达标 | 强制备份 + Plan/Apply + 托管区块机制有效；待 `v0.1.0` 连续 30 天日常使用复核 |
| 跨多端同步操作耗时 | **≤ 30 秒**（≤ 4 次点击） | 单次同步预览 + 执行实测约 **5–15 秒** | ✅ 基线达标 | Rules/Commands/Skills 一次同步覆盖 5–6 端；待日常抽样记录补充 P90 数据 |
| 冷启动与沙盒全套回归通过率 | 冷启动 **≤ 2s**；沙盒测试 **100%**；僵尸进程 **= 0** | 沙盒 Sidecar 启动与握手 **< 1s**；Go/Vue/Swift/冒烟全绿；僵尸进程 **= 0** | ✅ 基线达标 | `scripts/smoke-test.sh` 已固化为隔离沙盒回归门禁 |
| 手动回滚恢复成功率 | **100%**（RTO **≤ 10s**） | 自动化回滚用例（TC-023/TC-024）**100%** 通过，恢复耗时 **< 1s** | ✅ 基线达标 | `f0012b3` 已落地日志页一键回滚闭环，并防止覆盖外部修改 |

---

## 2. 过程复盘：做得好（Keep）

- **一核双壳架构大幅降低双端维护成本（ADR-001 / ADR-002）**：Go 核心统一承载全部扫描、Plan/Apply、备份、回滚与 6 大 Harness 适配，Vue Web 端与 macOS SwiftUI 端严守薄壳边界，避免了两套高危文件逻辑分叉。
- **沙盒测试隔离铁律从底层杜绝本机污染**：74 份 Go 单测、66 份 Vue 单测、3 份 Swift 单测与 `scripts/smoke-test.sh` 全部运行在临时隔离目录，支持高频率放心重构。
- **高危写入安全不变量落地扎实（ADR-005 / ADR-006 / ADR-007）**：跨进程 `apply.lock`、不可关闭的自动备份、`SKILL_KING_MANAGED_START/END` 托管区块以及目录级三方合并冲突阻断，直接保障了“零损坏率 100%”的核心价值。
- **大厂规范与多端 `scripts/check.sh` 一次闭环**：定制化改造后的 8 项校验脚本（支持多端路径/符号、`--since` 历史基线豁免、OpenAPI 漂移与 `DOCS.md` 死链/漏登）将文档与代码一致性变成了可执行 CI 门禁。

---

## 3. 过程复盘：待改进（Problem & Try）

- **早期迭代曾绕开 OpenAPI 直接新增 4 个治理模块端点**：在 Rules/Hooks/MCP/Commands 快速开发阶段，先写了 Go Handler 未同步更新 `api/openapi.yaml`，产生契约缺口（BUG-001）。**改进**：通过 `CR-001` 立即补齐，并靠 `AGENTS.md` 铁律 + `scripts/check.sh` 检查 8 + CI 自动拦截。
- **历史过程文档按日期散落导致多源信息漂移**：此前 `docs/superpowers/` 下积累了 37 份 spec/plan，且 `PRD.md`、`README.md` 与最新代码脱节。**改进**：已完成 `docs/archive/` 只读归档与 `00~08` 主文档收敛，此后严禁另建平行文档树，统一走 `CR-xxx` + 主文档同步。
- **macOS Swift 客户端尚未使用 `swift-openapi-generator` 全自动生成**：目前 `SkillKingAPIClient.swift` 仍需手工对照 OpenAPI 同步，存在人工漏改风险。**改进**：短期通过 CR 11 项影响面中的「双壳同步影响」人工把关，中期评估全面接入 `api/swift-openapi-generator-config.yaml`。

---

## 4. 行动项（Action Items）

| 编号 | 行动项与验收产出 | 负责人 | 截止日期 | 状态 |
|---|---|---|---|---|
| AI-01 | 执行 `CR-001`：将 Rules / Hooks / MCP / Commands 14 条路径 / 17 个操作与 Schema 补齐至 `api/openapi.yaml`，重新生成 Go/TS 类型并通过 `api/contract_test.go` 与 `check.sh` | AI 助手 / 小李总 | 2026-12-18 | 已完成 |
| AI-02 | 小李总在 macOS 26 真机完成 `TC-036` 手工验收并签核 `docs/reviews.md` 基线评审记录 | 小李总 | 2026-12-19 | 待办 |
| AI-03 | 按 `docs/06-release.md` 完成 `v0.1.0` 本地构建、沙盒升级演练与 GitHub Release 发布 | 小李总 | 2026-12-20 | 待办 |
| AI-04 | `v0.1.0` 自用满 30 天后，回填 §1 真实日常使用数据（同步耗时抽样、零损坏率复核与事故数） | 小李总 | 2027-01-20 | 待办 |

---

## 5. 技术债与下一版需求池（V2 候选）

| 编号 | 事项（功能需求 / 技术债） | 类型 | 来源与依据 | 建议优先级 | 目标版本 |
|---|---|---|---|---|---|
| NEXT-01 | Rules / Hooks / MCP / Commands 补齐 `api/openapi.yaml` 契约与生成物 | 技术债（BUG-001） | 差距分析 & 复盘 §3 | P0 | `v0.1.0`（CR-001 · 已完成） |
| NEXT-02 | macOS 端评估全面切换至 `swift-openapi-generator` 自动生成客户端 | 技术债 | `ADR-003` & 复盘 §3 | P1 | `v0.2.0` |
| NEXT-03 | LLM 安全扫描与脱敏 Provider 配置（原 F-12） | 需求 | `01-prd.md §5` Out of Scope | P1 | `v0.2.0` / V2 |
| NEXT-04 | 配置全量导入与跨机导出打包（原 F-13） | 需求 | `01-prd.md §5` Out of Scope | P1 | `v0.2.0` / V2 |
| NEXT-05 | 跨资产全局语义搜索与统一命令面板增强（原 F-14） | 需求 | `01-prd.md §5` Out of Scope | P2 | `v0.2.0` / V2 |
| NEXT-06 | macOS `.dmg` Apple 签名公证、Homebrew tap 与 npm wrapper 分发渠道 | 工程 / 发布 | `06-release.md §1` 后续规划 | P2 | `v0.2.0`+ |
| NEXT-07 | Windows 平台路径与 `symlink/junction/copy` 绑定模式支持 | 需求 | `01-prd.md §5` & `ADR-005` | P2 | V3 |
| NEXT-08 | 非 Skill 远程商城（MCP / Slash Command / CLI 发现与受控安装） | 需求 | `01-prd.md §5` Out of Scope | P2 | V2 / V3 |

- **第 9 阶段出口门禁**：
  - [x] 已对照 `00-discovery.md` 全部 4 项本地成功指标完成 V1 基线复核
  - [x] 全部待改进项均已转化为带负责人与截止日期的行动项（AI-01~AI-04）
  - [x] 已清晰区分技术债与下一版需求池，待随基线评审写入 `docs/reviews.md` 供小李总签核
