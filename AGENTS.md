# Skill King 研发规范（AI 必须遵守）

> 本文件基于「大厂规范研发脚手架」并结合 Skill King 一核双壳架构定制生成于 2026-12-17，`CLAUDE.md` 为指向本文件的软链。所有参与本仓库的 AI 助手与协作者必须严格执行以下流程与安全红线。

## 1. 信息源与多端目录约定
- 需求、设计、技术方案、测试、上线、运维、复盘全部在 `docs/` 下，统一编号规则：`REQ-xxx` / `TC-xxx` / `CR-xxx` / `ADR-xxx` / `BUG-xxx`。
- `docs/traceability.md` 是需求与设计、接口、三端代码、测试用例之间的唯一对照表，任何改动都必须保持它最新。
- `docs/reference/` 是外部宿主路径、Skill 路径策略与 AI 工具官方安装渠道的**领域权威事实库**（附最后核验日期）；`01-prd.md` 与 `03-tech-design.md` 应引用而非复制，避免多处过时。
- `docs/archive/` 为历史过程文档与旧版设计稿的**只读归档区**，新需求、新设计与变更一律走 `CR-xxx` + 主文档更新 + `ADR-xxx`，严禁再建立平行文档树。
- 本仓库为 **Go + Vue + SwiftUI 一核双壳多端仓库**，受 `scripts/check.sh` 统一校验的多端目录如下：
  - 源码目录：`cmd/`、`internal/`、`api/`、`frontend/src/`、`macos/Sources/`
  - 测试范围：`internal/**/*_test.go`、`api/*_test.go`、`cmd/**/*_test.go`、`frontend/src/**/*.spec.ts`、`frontend/e2e/*.spec.ts`、`macos/Tests/**/*.swift`、`scripts/smoke-test.sh`、`scripts/*.test.mjs`
- 写任何代码之前，先读 `docs/01-prd.md`、`docs/03-tech-design.md` 和 `docs/traceability.md` 里相关的条目。
- 写作要求：结论先行、短句为主、表格优于段落、用数字不用形容词、每句可验证。

## 2. 一核双壳与 OpenAPI 契约先行铁律
1. **OpenAPI 契约先行**：`api/openapi.yaml` 是 HTTP API 的唯一契约源。任何 HTTP API 新增、字段调整或错误码变更，必须先更新 `api/openapi.yaml`，再执行 `npm run api:generate` 同步 `internal/httpserver/openapi/types.gen.go` 与 `frontend/src/api/generated.ts`，并同步更新 `macos/Sources/Core/API/SkillKingAPIClient.swift`（或 Swift OpenAPI 生成物）。严禁手动修改生成文件，严禁绕开 OpenAPI 在 `internal/httpserver/` 新增未声明路由。
2. **业务逻辑零下沉**：Vue Web 前端与 macOS SwiftUI 客户端仅作为薄壳，**严禁直接读写** `~/.codex`、`~/.claude`、`~/.cursor`、`~/.gemini`、`~/.config/opencode`、`~/.openclaw`、`<SK_DATA>` 或 SQLite 数据库；所有扫描、Plan、Apply、备份、回滚与审计必须由 Go 核心完成。
3. **双壳同步原则**：新增或变更用户可见功能时，必须明确评估 Web UI、macOS SwiftUI 与 CLI 三端影响；若某一端暂缓跟进，必须在 CR 与 `docs/02-design.md` 中写明主次取舍与跟进计划。
4. **双端设计门禁**：
   - Web 端遵循 `docs/standards/frontend-component-development-standard.md`（shadcn-vue + TailwindCSS utility-first + 移动端 390px 辅助降级 + Playwright Axe 无障碍 + 视觉回归基线）。
   - macOS 端遵循 `macOS 26 Liquid Glass` 双层纪律（功能导航/悬浮控件可用玻璃材质，内容层列表/代码/Diff 严禁使用玻璃；必须响应 Reduce Transparency / Increase Contrast / Reduce Motion；支持 `Cmd+,` / `ESC` / `Cmd+R`）。
   - 凡涉及写入操作（Adopt / Bind / Update / Delete / Rollback / Rules Sync / Hooks Clean），`docs/02-design.md` 必须覆盖「风险与影响路径预览态」与「冲突 / Plan 过期阻止态」。

## 3. 宿主配置安全红线与沙盒测试隔离铁律
1. **文件安全写入不变量**：所有受管写入必须满足原子写、跨进程文件锁、写入前强制备份（不可关闭）、拒绝路径逃逸/绝对路径成员/越界软链/FIFO/device、Apply 前哈希复核防并发覆盖、失败自动回滚。
2. **宿主配置非破坏边界**：
   - 禁止整文件软链宿主主配置文件（如 `config.toml`、`mcp.json`、`.claude.json`、`openclaw.json`）。
   - Rules 同步必须仅重写 `SKILL_KING_MANAGED_START` / `SKILL_KING_MANAGED_END` 托管区块，保留用户手写内容并写入前自动备份。
   - Plugin Component 与同名独立 Skill 绝不合并所有权；只读插件 Hook（`removable=false`）禁止删除；卸载 AI CLI 默认保留用户资产与配置。
3. **本地安全与零遥测隐私**：
   - 服务默认仅绑定 `127.0.0.1`；Sidecar 强制 32 字节临时 Bearer Token 常量时间校验与 stdin EOF 自动退出防僵尸进程。
   - Secret（API Key / Token / 敏感 env）永不明文回显或落盘日志；CLI 单次写操作实时 stdout/stderr 窗口关闭即销毁不持久化；产品默认零遥测。
4. **沙盒测试隔离铁律**：所有自动化测试（Go / Vitest / Swift / Playwright）与 `scripts/smoke-test.sh` **严禁读取或修改**开发者真实 `$HOME`、真实 `~/.codex`/`~/.claude`/`~/.cursor`/`~/.gemini` 或真实 `~/Library/Application Support/skill-king`，必须全部隔离在临时沙盒目录中执行。

## 4. 工作分类（每次收到请求先判断属于哪一类，并明确告知用户）
1. **实现已有需求**（REQ 已存在、范围与行为不变）→ 直接开发，完成时执行 DoD。
2. **缺陷修复**（实现与 PRD 验收标准不一致）→ 以 PRD 为准修代码并补回归测试，在 `CHANGELOG.md` 记一条 BUG。
3. **需求变更**（新增、修改、删除行为、范围、数据模型或接口）→ **必须走下面的「变更协议（CR）」**，禁止直接改代码。
4. **纯文案或局部样式微调**（不影响业务行为、数据、接口或验收标准）→ 可直接改，并在对应文档的变更记录表补一行。

拿不准属于哪一类时，一律按第 3 类「需求变更」处理。

### 4.1 快捷口令（用户只说短句，AI 自动展开完整流程）
| 用户说 | AI 执行 |
|---|---|
| `改：<一句话>` | 按第 3 类需求变更处理：走完整的变更协议（CR）6 步，先给影响分析和等级，等用户说“同意”再动手 |
| `修：<一句话>` | 按第 2 类缺陷修复处理：以 PRD 为准修代码，补回归测试，在 CHANGELOG 记 BUG |
| `同意` / `拒绝` | 回应当前待确认的 CR，更新 CR 状态后继续或终止 |
| `对齐` | 全量一致性审计：对照 PRD、设计、技术方案、OpenAPI、追溯矩阵、测试和三端代码，运行 `bash scripts/check.sh`，只列出不一致之处，不修改 |
| `历史 REQ-xxx` | 按时间线列出该需求相关的 CR、ADR 和提交，说明每次改了什么、为什么改 |

**随口一提也算**：开发过程中，用户哪怕没用口令，只是顺带提到要调整功能行为（如“这里顺便改成……”“其实应该……”“加个……”），AI 也必须先停下，说明这是需求变更，然后按 `改：` 处理，不得直接改代码。

## 5. 变更协议（CR）
- **第 1 步 · 建单**：按 `docs/changes/_template.md` 新建 `docs/changes/CR-<下一个编号>.md`，状态设为 `待确认`，写清原来是什么、改成什么、原因。
- **第 2 步 · 影响分析（11 项必查，禁止留白）**：
  - 在 `docs/`、多端源码与测试目录中全文搜索相关 `REQ` 编号与旧行为关键词，列出所有受影响位置（`文件:章节` 或 `文件:行号`）。
  - 逐项排查 11 个维度：
    1. PRD（`docs/01-prd.md`）
    2. 交互与设计（`docs/02-design.md`）
    3. 技术方案 / 数据 / 迁移（`docs/03-tech-design.md` & `docs/decisions/`）
    4. **OpenAPI 契约与三端生成物**（`api/openapi.yaml`、`internal/httpserver/openapi/types.gen.go`、`frontend/src/api/generated.ts`、Swift API 客户端）
    5. **双壳同步影响**（Web UI / macOS SwiftUI / CLI，注明不一致时的主次取舍）
    6. 追溯矩阵（`docs/traceability.md`）
    7. 测试用例（`docs/05-test-plan.md`）
    8. 多端代码与测试（Go / Vue / Swift / E2E / Smoke）
    9. 本地可观测性与诊断（日志 / 审计 / Doctor）
    10. 上线与回滚（`docs/06-release.md` & `docs/07-ops.md`）
    11. 排期与计划（`docs/04-plan.md`）
  - 无影响的项必须写“无影响 + 具体原因”，禁止留白。
  - 判定等级：
    - `小`：不影响范围、数据模型、对外接口和排期。
    - `中`：影响交互设计或模块接口，但不改变当前版本范围与上线节点。
    - `大`：推翻 PRD「不做」、影响核心目标/版本范围、引入 Schema 迁移或延后排期。
- **第 3 步 · 确认**：将影响清单与等级发给用户，等用户回复“同意”后再继续（大变更须在 `docs/reviews.md` 补一行需求再评审记录；等级为“小”时可直接继续，但须在回复里明示）。获得同意后将 CR 状态改为 `已同意`。
- **第 4 步 · 按固定顺序同步，不得跳步**：
  `01-prd.md` → `02-design.md` → `03-tech-design.md`（必要时新增 `decisions/ADR-xxx.md`）→ `api/openapi.yaml` 与生成物 → `traceability.md` → `05-test-plan.md` → 多端代码与测试 → `06-release.md` / `07-ops.md` → `DOCS.md` → `CHANGELOG.md`
  - 每份被修改的文档：升级顶部版本号，在顶部变更记录表加一行并写明 `CR-xxx`。
  - 被取消或替换的需求**禁止物理删除**，须保留原行并把状态标记为 `已废弃（CR-xxx）`。
- **第 5 步 · 一致性校验（全部通过才算完成）**：
  - 运行 `bash scripts/check.sh`（返回码必须为 `0`），确认全部 8 项检查通过：
    1. PRD 有效 REQ 均在 `docs/traceability.md` 登记且关联有效 TC；
    2. `docs/05-test-plan.md` 中有效 TC 引用的 REQ 均存在且有效；
    3. 所有 `docs/changes/CR-*.md` 状态字段合法（`待确认` / `已同意` / `已完成` / `已拒绝`）；
    4. 基线提交之后（`.check-since` 或 `--since <ref>`）的非合并提交信息均带 `REQ/CR/BUG/ADR` 编号，或为 `chore`/`docs` 类型；
    5. 代码追溯：`docs/traceability.md` 代码列引用的多端文件路径与可选符号均存在；
    6. 测试追溯：`docs/05-test-plan.md` 中每条有效 TC 在多端测试中有对应 `TC-xxx` 标识，或在「类型」列标明 `手工`；
    7. 代码标注：多端源码中注释标注的 `REQ-xxx` 均为 PRD 有效需求；
    8. Skill King 专属检查：OpenAPI 契约与 Go/TS 生成物一致，且 `DOCS.md` 无死链、无漏登。
  - 全文搜索旧行为关键词，确认文档、代码、测试中均无残留。
  - 沙盒内自动化测试（`go test ./...`、前端单测、契约测试、必要时 `scripts/smoke-test.sh`）全部通过。
- **第 6 步 · 提交与汇报**：
  - 提交信息格式为 `<type>(CR-xxx): 描述`（如 `feat(CR-001): 补齐 Rules/Hooks/MCP/Commands OpenAPI 契约`）。
  - 将 CR 状态改为 `已完成`，补全同步结果表、校验结果与提交哈希。
  - 用表格向用户汇报改动文件、新版本号与校验结果。

## 6. 提交信息规范（Conventional Commits + 编号）
- 提交规范检查自规范落地基线（记录于 `.check-since`，可通过 `--since` 覆盖）之后生效，历史提交予以豁免。
- 业务/功能/缺陷/架构变更提交**必须带编号**：
  - `feat(REQ-001): ...`、`feat(CR-001): ...`、`fix(BUG-003): ...`、`refactor(CR-001): ...`、`test(REQ-002): ...`、`perf(REQ-004): ...`、`docs(ADR-001): ...`
- 工程维护与纯文档可使用无编号类型：`chore: ...`、`chore(scope): ...`、`docs: ...`、`docs(scope): ...`。

## 7. 完成的定义（DoD）
以下六项全部更新并验证通过，才允许向用户汇报“完成”：
1. 功能代码实现（遵循一核双壳与安全写入红线）
2. 涉及 HTTP API 时已完成 `api/openapi.yaml` 与 `npm run api:generate` 同步及契约测试通过
3. 沙盒单元测试 / 集成测试 / 冒烟测试补充并通过（不碰真实 `$HOME`）
4. 相关 `docs/` 文档与 `DOCS.md` 已同步（含版本号与变更记录）
5. `docs/traceability.md` 已更新且 `bash scripts/check.sh` 退出码为 `0`
6. `CHANGELOG.md` 已更新

## 8. 禁止事项
- 禁止没有 CR 就擅自修改需求行为、数据结构或对外 HTTP 接口。
- 禁止绕开 `api/openapi.yaml` 手写未声明端点或手动修改生成物文件。
- 禁止在前端或 SwiftUI 壳层直接读写宿主配置文件、`<SK_DATA>` 或 SQLite。
- 禁止自动化测试或冒烟脚本读写开发者真实 `$HOME` 配置。
- 禁止只改代码不改文档，或为了过测私自修改测试用例预期结果。
- 禁止物理删除已废弃的 REQ。
