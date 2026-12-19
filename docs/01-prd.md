# Skill King · 产品需求文档（01-prd）

> 版本：v1.1 ｜ 状态：基线对齐（含 CR-002 待确认 MCP 统一管理设计） ｜ 负责人：小李总

| 版本 | 日期 | 变更内容 | 关联 CR |
|---|---|---|---|
| v1.0 | 2026-12-17 | 从根目录 `PRD.md` 迁移重构至大厂规范格式；编号化 `REQ-001`~`REQ-026`；同步主干最新已合入能力（手动回滚 `f0012b3`、全屏设置与 Doctor `22e0e29`、首页真实聚合 `37a2315`）；将 V2 项收敛至 Out of Scope | - |
| v1.1 | 2026-12-19 | 升级 `REQ-012`（原 F-08 MCP 管理）至一期+二期统一管理验收标准（6 端投影含 Gemini CLI、Canonical 主库存、点胶囊启停、Args/URL/Header 全链路脱敏、动态外部宿主只读锁、Plan/Apply/F-11 手动回滚、协议级真探测与 `0600` Secret 保险库），同步 §4 非功能需求与 §6 已拍板问题 Q-04/Q-05 | CR-002 |

> **关联专题细则与权威事实库**（引用不复制，避免多源漂移）：
> - Skill 商城安全与安装细则：[skill-marketplace.md](requirements/skill-marketplace.md)
> - 受管 Skill 编辑与三方合并更新细则：[managed-skill-editing-and-updates.md](requirements/managed-skill-editing-and-updates.md)
> - Skill 路径与管理策略权威库：[skill-path-policy.md](reference/skill-path-policy.md)
> - Harness 官方配置路径权威库：[harness-official-configuration-paths.md](reference/harness-official-configuration-paths.md)
> - AI 工具官方安装渠道权威库：[ai-tool-official-install-channels.md](reference/ai-tool-official-install-channels.md)

---

## 1. 背景与目标

- **关联立项文档**：`docs/00-discovery.md`
- **本版本目标（v0.1.0 / V1 基线）**：交付「一核双壳（Go Core + Vue Web UI + macOS SwiftUI 客户端）」的本地 AI 编程工具资产控制面，完整打通 Skill、Slash Command、MCP Server、Rules、Hooks、Codex Plugin、AI 工具生命周期、统一日志与手动回滚、全屏设置与 Doctor 诊断闭环。
- **核心衡量指标引用（见 `docs/00-discovery.md §5`）**：
  - 北极星指标：受管写入对宿主配置的零损坏率 = **100%**。
  - 效率指标：跨 ≥ 3 个 Harness 同步单条 Skill / Rule / Command 耗时 **≤ 30 秒**。
  - 稳定性与护栏：冷启动 **≤ 2 秒**、沙盒回归通过率 **100%**、Sidecar 退出僵尸进程 **= 0**、历史操作回滚恢复成功率 **100%**（RTO ≤ 10 秒）。

---

## 2. 用户故事

| 编号 | 用户故事（作为…我想…以便…） | 关联 REQ |
|---|---|---|
| US-01 | 作为个人开发者，我想通过一条 CLI 命令或打开 macOS 原生 App 快速启动本地服务并检查环境权限，以便 2 秒内进入可控工作台且不污染公网端口。 | REQ-001, REQ-002, REQ-003, REQ-026 |
| US-02 | 作为多工具重度用户，我想在首页一眼看到各资产使用数、待处理队列、AI 工具状态与服务健康度，以便快速定位需要确认或修复的项。 | REQ-004, REQ-020 |
| US-03 | 作为 Skill 维护者，我想只读扫描 6 大 Harness 的 Skill、识别来源与冲突、采纳至共享库存并按工具独立启停，以便一份 Skill 多端复用且不误覆盖冲突文件。 | REQ-005, REQ-006, REQ-007 |
| US-04 | 作为 Skill 定制者，我想编辑已纳管独立 Skill、跟踪上游 Git 变更并执行三方合并更新或安全删除，以便保留本地修改且冲突时零破坏。 | REQ-008, REQ-009, REQ-010 |
| US-05 | 作为多工具使用者，我想集中管理 Slash Command、MCP Server、全局 Rules 与 Hooks，自动检测漂移/断链/僵尸项并在备份保护下修复或同步，以便消除跨端配置漂移。 | REQ-011, REQ-012, REQ-023, REQ-024, REQ-025 |
| US-06 | 作为扩展探索者，我想在商城搜索 `skills.sh` 热门 Skill 并以不可变 GitHub revision 校验后安全安装到库存，以便避免路径逃逸与越界软链风险。 | REQ-013, REQ-014 |
| US-07 | 作为谨慎的配置管理者，我想查看统一应用日志与操作审计，并在必要时对历史操作生成 Rollback Plan 预览后一键回滚，以便任何误操作都能在 10 秒内还原。 | REQ-010, REQ-015, REQ-016 |
| US-08 | 作为本机环境维护者，我想统一检测 12 项 AI 工具、通过可配置 npm 镜像源管理 6 个 CLI 生命周期、管理 Codex Plugin，并在全屏设置工作区调整偏好与运行 Doctor，以便告别零散终端命令。 | REQ-017, REQ-018, REQ-019, REQ-021, REQ-022 |

---

## 3. 需求清单

> 说明：编号按 `REQ-001`~`REQ-026` 递增，保留原 `PRD.md` 模块映射（`F-01`~`F-20`）便于追溯。所有 26 条均为当前 V1 实装基线有效需求；状态列严格遵循 `scripts/check.sh` 规范枚举。

| ID | 需求描述（原模块映射） | 优先级（P0/P1/P2） | 验收标准（Given / When / Then，可测量） | 状态（有效 / 已废弃（CR-xxx）） |
|---|---|---|---|---|
| REQ-001 | CLI 本地服务启停、单实例复用与回环隔离（F-01） | P0 | 1. Given 本机未运行受管服务，When 执行 `skill-king start`，Then 2s 内在 `127.0.0.1` 启动服务并写入 `runtime.json`；重复执行 `start` 复用现有进程不新起实例。2. Given 服务运行中，When 执行 `status` / `stop`，Then 返回 PID/URL 或优雅终止并清理 `runtime.json`；无参数执行仅输出帮助不启动服务。 | 有效 |
| REQ-002 | Sidecar 无头模式、stdout JSON 握手与 Bearer Token 鉴权（F-01/F-20） | P0 | 1. Given 以 `serve --host 127.0.0.1 --port 0 --headless --auth-token-stdin` 启动并通过 stdin 传入 Token，When 服务就绪，Then stdout 首行输出单行 JSON 握手（含 `host`/`port`/`pid`/`version`）且不写 `runtime.json`。2. Given 启用了 Token 鉴权，When 缺失或错误 `Authorization: Bearer` 请求 `/api/*`，Then 返回 HTTP `401`；stdin 关闭（EOF）后进程自动优雅退出，不残留僵尸进程。 | 有效 |
| REQ-003 | 首次诊断与 Doctor 环境/路径/权限检查及脱敏报告（F-02） | P0 | 1. Given 调用 `skill-king doctor` 或 `GET /api/doctor` / `POST /api/doctor/run`，When 本机存在可用、只读或缺失的 Harness 目录及 7 类数据目录，Then 逐项返回状态（`healthy`/`warning`/`error`/`not_installed`/`disabled`）、路径与可执行修复建议。2. Given 单个 Harness 目录权限异常，When 运行 Doctor，Then 不阻塞其余检查项，且 `sanitizedReport` 将 `$HOME` 脱敏为 `~`。 | 有效 |
| REQ-004 | 首页全资产真实聚合统计、待处理中心与降级隔离（F-03） | P0 | 1. Given 调用 `GET /api/overview` 打开首页，When 本地服务正常，Then 1s 内返回 Skills/SlashCommands/MCP/Plugins/Rules/Hooks 唯一去重汇总、7 类待处理队列、Harness 状态与服务信息。2. Given 任一子模块查询失败，When 请求 `/api/overview`，Then 其余模块正常返回并在 `serviceStatus.degradedModules` 标明降级模块名，不返回 500。 | 有效 |
| REQ-005 | 多 Harness 资产只读扫描、Plugin 优先归属与冲突识别（F-04/F-06） | P0 | 1. Given 6 个 Harness 目录（Codex/Claude Code/Cursor/OpenCode/OpenClaw/Antigravity）存在本地 Skill 与 Plugin 组件，When 执行 `POST /api/skills/scan` 或 `GET /api/skills`，Then 零文件写入，先识别 Plugin 组件归属再识别独立 Skill。2. Given 同名 Skill 在多处内容哈希不同，When 扫描完成，Then 标记 `conflict` 冲突状态并归入待确认视图，不自动合并覆盖。 | 有效 |
| REQ-006 | 多管理器 Skill 来源归因与手动修改来源/分组（F-04/F-06） | P1 | 1. Given 本地 Skill 来自 Git remote、ccswitch、skill-manager、Codex Plugin 或 `skills.sh`，When 扫描归因，Then 输出可信来源类型与证据链；非法或冲突来源证据降级为 `local_unknown` 并记录诊断。2. Given 已纳管独立 Skill，When 调用 `PATCH /api/skills/{skillId}/source`，Then 允许更新自定义分组或来源归属并持久化至 `assets.json`；Plugin 组件或未纳管项拒绝修改。 | 有效 |
| REQ-007 | Skill 统一库存采纳、canonical 原地纳管与按 Harness 独立启停（F-05/F-06） | P0 | 1. Given 待确认 USER 作用域 Skill 或未登记 canonical 目录，When 生成 Adopt/Bind/Unbind Plan 并 Apply，Then USER Skill 经备份复制到 `<SK_DATA>/shared/skills/<name>` 且原目录替换为受管软链；canonical 候选通过原地登记纳管不破坏文件。2. Given 已纳管 Skill，When 切换单个 Harness 绑定开关，Then 仅影响目标 Harness 软链；同名冲突 Skill 禁止一键覆盖。 | 有效 |
| REQ-008 | 受管 Skill 文档编辑、上游跟踪与三方合并更新（F-06） | P0 | 1. Given 已纳管独立 Skill（`managed` 且非 `plugin`），When 发起编辑保存或更新 Plan，Then 未纳管或 Plugin 组件拒绝编辑；上游与本地修改无重叠时生成可审阅三方合并结果并走 Plan/Apply 落盘。2. Given 上游与本地存在同区重叠或二进制双改冲突，When 生成或应用更新 Plan，Then 阻止 Apply 且原运行副本、Binding 与 Manifest 保持不变（详见专题细则）。 | 有效 |
| REQ-009 | 受管独立 Skill 删除边界与清理验证（F-06） | P0 | 1. Given 已纳管独立 Skill，When 发起删除 Plan 并 Apply，Then 先备份受管副本与关联受管软链，再移除副本、受管绑定与 Manifest 记录，并复扫验证清理完成。2. Given Skill 为未纳管项或 Plugin 组件，When 发起删除请求，Then 明确拒绝，不误删宿主或 Plugin 文件。 | 有效 |
| REQ-010 | Plan / Apply 安全写入管线、并发锁、过期失效与失败自动回滚（F-10） | P0 | 1. Given 任一 Skill/Plugin/Rollback 写入 Plan 已生成，When 目标路径在 Apply 前被外部修改或超出 15 分钟 TTL，Then `POST /api/plans/{planId}/apply` 返回 `409`/`422` 阻止写入。2. Given 并发发起两个 Apply，When 前者持有 `apply.lock`，Then 后者返回 `423`；执行前强制备份、原子替换、复扫验证，中途失败自动从备份恢复并记录 `rollback_*` 审计事件。 | 有效 |
| REQ-011 | Slash Command 跨五端扫描、漂移检测与带备份同步/删除（F-07） | P0 | 1. Given 五端命令目录存在 `.md` 命令，When 调用 `GET /api/commands`，Then 聚合全部命令并准确标出 `inSync` 与漂移计数。2. Given 新增/更新或删除命令（`POST /api/commands`、`DELETE /api/commands/{name}`），When 命令名含非法字符或路径穿越，Then 返回 `400`；合法操作写入/删除前默认备份至 `<SK_DATA>/backups/commands-*`。 | 有效 |
| REQ-012 | MCP Server 6 端统一纳管、全链路脱敏、点胶囊投影、Plan/Apply/回滚、协议探测与 `0600` Secret 保险库（F-08） | P0 | **一期（统一管控底座）**：1. Given 6 端（Codex CLI `~/.codex/config.toml`、Antigravity `~/.gemini/config/mcp_config.json`、Claude Code `~/.claude.json`、Cursor `~/.cursor/mcp.json`、OpenCode `~/.config/opencode/opencode.json`、Gemini CLI `~/.gemini/settings.json`）存在 MCP 配置，When 扫描聚合，Then 维护 Canonical 主库存（`mcp_registry.json`）与 5 态正交状态机（`observed`/`managed`/`drifted`/`disabled`/`external_readonly`），多端漂移显式对比选主源不静默覆盖；2. Given 配置含敏感 `Env`/`Args`（如 `--server-token`、`--api-key=`、`Bearer`）/`URL`/`Headers`，When 返回列表、详情、Plan Diff 或日志，Then 严禁明文回显；命中动态外部宿主（含 `--parent-pid`/临时 Token 如 Dimo.app）或内置运行时/插件所有权的项强制锁定 `external_readonly` 并返回 `409` 拒绝跨端同步或删除；3. Given 用户点击 Web/macOS 客户端胶囊启停、采纳、编辑、修复 `broken_path` 或删除，When 触发变更，Then 全部走 `Plan → Diff 预览 → ApplyLock → 强制 BackupStore 备份（废除不备份路径）→ 无损局部写入（Codex TOML 保注释、JSON 保无关字段）→ SQLite Audit → F-11 手动回滚`。<br>**二期（深度治理）**：4. Given 调用 `POST /api/mcp/servers/{id}/probe`，When 执行 `stdio`/`http` 真实 `initialize` + `tools/list` 探测，Then 返回连通性、延迟 ms、协议版本与工具清单，且超时强杀独立进程组保证 0 孤儿进程；5. Given 本机启用 `0600` 权限独立 Secret 保险库（`<SK_DATA>/secrets/mcp_secrets.json`），When 在 Canonical 定义使用 `${secret:KEY_NAME}`，Then 主库存/Plan/API/日志零明文，Apply 时渲染注入且权限异常由 Doctor 阻断告警。详见 [MCP 统一管理设计规范](superpowers/specs/2026-12-19-mcp-unified-management-design.md)。 | 有效 |
| REQ-013 | Skill 商城热门浏览、搜索与 GitHub 不可变来源校验（F-09） | P1 | 1. Given 打开商城或输入 ≥ 2 字符搜索，When 调用 `GET /api/marketplace/skills` 与详情接口，Then 返回 `skills.sh` 列表并仅放行公开 GitHub 仓库来源。2. Given 解析仓库目标目录，When 存在路径逃逸、越界软链或非法结构，Then 拒绝准入并锁定不可变 `revision`、`sourcePath` 与 `contentHash`（详见商城细则）。 | 有效 |
| REQ-014 | Skill 商城单次获取 InstallIntent 事务安装（F-09） | P1 | 1. Given 用户在商城详情确认安装，When 调用安装 Plan 与 Apply，Then 通过短期不可伪造 `InstallIntent` 复用同一已校验暂存产物经 Plan/Apply 写入共享库存，无需二次拉取远端。2. Given 安装完成，Then Skill 默认入库但不自动建立 Harness Binding，由用户按需启用；失败或过期时自动清理暂存目录。 | 有效 |
| REQ-015 | 统一日志中心：应用日志流式查看与三类操作聚合筛选（F-11） | P0 | 1. Given 本地服务持续产生应用日志且 SQLite 存有 Skill/Plugin/AI Tool 操作记录，When 调用 `/api/logs/application`、`/api/logs/application/stream` 与 `/api/operations`、`/api/tool-operations`，Then 支持实时 SSE 追加与按类型/状态筛选。2. Given AI Tool 执行产生实时 stdout/stderr 流，When 关闭执行窗口，Then 原始输出立即销毁，不持久化至 SQLite 或日志文件。 | 有效 |
| REQ-016 | 操作历史手动回滚 Plan/Apply 闭环与外部修改冲突阻止（F-11） | P0 | 1. Given 已完成且存在有效备份的历史 Operation（`canRollback=true`），When 调用 `POST /api/operations/{operationId}/plans/rollback`，Then 生成 `kind=rollback` Plan（TTL 15 分钟）列出受影响路径与风险提示；确认 Apply 后恢复备份内容、将原操作标为 `rolledBack=true` 并写入独立回滚 Operation。2. Given 原操作之后目标路径被外部修改，When 生成或 Apply 回滚 Plan，Then 检出 `external_modification` 冲突并默认阻止覆盖（`canApply=false` / `409`）。 | 有效 |
| REQ-017 | 统一设置 API 与 Web/macOS 全屏设置工作区（F-15） | P1 | 1. Given 调用 `GET /api/settings` / `PUT /api/settings`，When 修改通用偏好（语言/主题/启动扫描）、Harness 启用与自定义路径、备份保留天数（1–365）/上限（1–500）或工具更新源，Then 校验合法性并原子持久化至 `settings.json`。2. Given 请求试图关闭 `autoBackup` 或 `confirmBeforeApply`，When 提交更新，Then 返回 `400` 拒绝；Web 与 macOS 全屏设置工作区支持分组导航、关键词过滤及 `Cmd+,` 切入 / `ESC` 返回。 | 有效 |
| REQ-018 | AI 工具 12 项注册表检测与 6 个 CLI 生命周期管理（F-16） | P0 | 1. Given 注册表定义 6 个受管 CLI（Codex/Claude Code/OpenCode/OpenClaw/Antigravity/Cursor CLI）与 6 个桌面应用，When 调用 `GET /api/tools` / `POST /api/tools/scan`，Then 准确检测安装态、当前/最新版本与健康状态；桌面端仅只读检测不提供安装/卸载按钮。2. Given 对受管 CLI 发起安装/更新/修复/卸载，Then 更新单击直发、卸载二次弹窗确认且默认保留用户资产与配置；重复相同 `Idempotency-Key` 幂等复用既有操作。 | 有效 |
| REQ-019 | AI 工具 npm 镜像源配置与失败自动回退官方源（F-16） | P1 | 1. Given 调用 `GET /api/tools/settings` / `PUT /api/tools/settings`，When 配置 `official` / `system` / `custom`（含 `npmmirror` 预设）及自动回退开关，Then 持久化至 SQLite `tool_settings` 表并校验自定义 URL 合法性。2. Given 使用自定义镜像源执行 npm 安装/更新失败且开启自动回退，When 命令失败，Then 自动回退官方源重试并在操作结果中记录实际生效源。 | 有效 |
| REQ-020 | AI 客户端产品清单聚合（App / CLI 共存存在性事实）（F-05/F-16） | P1 | 1. Given 本机同时或单独安装某产品的桌面 App 与 CLI（如 Codex App + Codex CLI），When 调用 `GET /api/clients` 或 `POST /api/clients/scan`，Then 按统一产品维度聚合全部安装形态，任一可消费资产的形态存在即判定产品已安装。2. Given App 与 CLI 共用同一 Skill 目录，When 展示接入状态与执行绑定，Then 仅建立一次 Binding，不重复投放。 | 有效 |
| REQ-021 | Codex Plugin 发现、来源分组与注册链完全接管（F-17） | P0 | 1. Given 本机 Codex 存在已安装 Plugin，When 调用 `GET /api/plugins` 或 `POST /api/plugins/scan`，Then 扫描 manifest、运行目录与组件清单，按来源分组展示，并将内部 Skill/MCP 组件标记 `origin_plugin_id` 避免与独立资产合并。2. Given 存在待接管注册链，When 执行接管流程，Then 遵循 Codex 官方配置契约写入并校验安装证据。 | 有效 |
| REQ-022 | Codex Plugin 启停、更新（含自动回滚）与非破坏卸载（F-17） | P0 | 1. Given 已安装 Codex Plugin，When 发起 `enable`/`disable`/`update`/`uninstall` Plan 并 Apply，Then 全部走 Plan/Apply/Backup/Audit 闭环。2. Given 更新中途失败，Then 自动回滚恢复原 selector 与版本；执行卸载时仅移除 Plugin 安装与注册链，严禁删除同名独立 Skill 资产。 | 有效 |
| REQ-023 | Rules 全局规则五端扫描、未纳管块去重采纳与排序（F-18） | P0 | 1. Given 五端全局规则文件（Codex `AGENTS.md`、Claude `CLAUDE.md`、Cursor、OpenCode、Antigravity）存在本地手写规则或托管区块，When 调用 `GET /api/rules`，Then 返回基线/专属规则及各端状态（`synced`/`drift`/`unmanaged`/`missing`）。2. Given 存在未纳管内容，When 调用 `POST /api/rules/targets/{targetId}/adopt` 或排序接口（`/api/rules/reorder`、`/api/rules/targets/{targetId}/order`），Then 支持采纳入库去重并按全局或单目标顺序持久化。 | 有效 |
| REQ-024 | Rules Diff 预览与托管区块安全同步（F-18） | P0 | 1. Given 目标规则文件已有用户手写内容，When 调用 `GET /api/rules/targets/{targetId}/diff` 与 `POST /api/rules/sync`，Then 预览精确文本 Diff 且同步仅重写 `SKILL_KING_MANAGED_START` 与 `SKILL_KING_MANAGED_END` 之间区块。2. Given 同步写入目标文件，Then 区块外用户手写内容字节级保留，且写入前默认自动备份至 `<SK_DATA>/backups/`。 | 有效 |
| REQ-025 | Hooks 跨工具扫描、僵尸 Hook 诊断与只读插件保护清理（F-19） | P0 | 1. Given 五类 Hook 源（Claude/Cursor/Codex/OpenCode/Antigravity 插件）含失效脚本路径，When 调用 `GET /api/hooks`，Then 缺失脚本标为 `zombie` 并优先置顶统计；Antigravity 插件 Hook 标为 `removable=false`。2. Given 调用 `POST /api/hooks/clean`，When 清理选中僵尸 Hook，Then 拒绝删除 `removable=false` 项；按配置文件聚合单次备份并保留同文件内其余健康 Hook 与无关配置；非法 JSON 返回 `400`。 | 有效 |
| REQ-026 | macOS SwiftUI 原生客户端一核双壳集成与环境继承（F-20） | P0 | 1. Given 从 Finder 启动 `SkillKing.app`（macOS 26+），When `SidecarSupervisor` 拉起内嵌 `skill-king-core`，Then 自动继承登录 Shell `PATH`（识别 Homebrew/nvm/`~/.local/bin`），完成随机回环端口握手与 32B Bearer Token 鉴权，覆盖全部工作区与全屏设置且零直写宿主配置。2. Given Sidecar 异常断开，When 客户端检测到断连，Then 明确提示错误原因并提供一键重启恢复；内容层严禁 Liquid Glass 材质并响应系统无障碍降级。 | 有效 |

---

## 4. 非功能需求

| 维度 | 具体指标与验收要求 |
|---|---|
| 性能 | 1. CLI / Sidecar 冷启动至 `/api/health` 返回 `200` 耗时 **≤ 2.0s**；2. `GET /api/overview` 与本地扫描（≤ 200 个 Skill）响应 P95 **≤ 1.0s**；3. 单次 Plan 生成 **≤ 300ms**，单次本地 Apply（含备份与校验）**≤ 1.5s**。 |
| 安全与权限 | 1. 本地服务默认仅监听 `127.0.0.1`，禁止默认暴露 `0.0.0.0`；2. Sidecar 强制 32 字节临时 Bearer Token 常量时间比对（`subtle.ConstantTimeCompare`）且 stdin EOF 自动退出；3. 所有文件写操作强制路径白名单校验、拒绝 `..` 路径逃逸/绝对路径成员/越界软链/FIFO/device、跨进程 `apply.lock` 锁与写入前强制备份（不可关闭）；4. 禁止整文件软链宿主主配置文件。 |
| 隐私与合规 | 1. 默认 **零产品遥测**，除用户显式触发商城/工具更新检查外零外部网络上报；2. MCP `Env`/`Args`/`URL`/`Headers` 与 Plan Diff、日志输出、Doctor `sanitizedReport`（`$HOME` → `~`）严禁回显或落盘明文 Secret/Token；二期 MCP Secret 保险库严格采用 `0700` 目录 / `0600` 本地文件权限且无明文读取 API；3. MCP `stdio` 协议探测采用独立进程组超时强回收，确保 0 孤儿进程；AI Tool 实时 stdout/stderr 仅内存流式展示，窗口关闭即销毁；4. 项目采用 `AGPL-3.0` 开源协议（见根目录 `LICENSE`）。 |
| 兼容性 | 1. Go 核心支持 macOS (`arm64`/`amd64`) 与 Linux (`amd64`/`arm64`)；2. Vue Web UI 兼容最新两版 Chrome / Safari / Firefox，桌面端最小宽 1024px，移动端 390px 辅助可用（通过 Playwright Axe 无障碍检查）；3. macOS 原生客户端要求 **macOS 26.0+**（SwiftUI Liquid Glass）。 |
| 可用性与容错 | 1. 纯本地离线可用（除远程商城与工具在线升级外所有扫描、编辑、Plan/Apply、回滚、Rules/Hooks/MCP/Commands 均可离线运行）；2. Apply 中途任意一步失败必须触发自动回滚，进程崩溃重启时自动将残留活跃 `tool_operations` 标记为 `operation_interrupted`；3. 首页单模块异常降级不阻塞其余模块渲染。 |
| 本地可观测性与度量 | 零外部埋点；采用本地结构化审计与日志支撑 `08-retro` 指标核算：① SQLite `operations`（`id`/`kind`/`status`/`rolled_back`/`started_at`/`completed_at`/`failure_code`）与 `operation_events`；② SQLite `tool_operations`；③ 滚动应用日志 `<SK_DATA>/runtime/server.log`；④ `skill-king doctor` 脱敏诊断报告。 |

---

## 5. 不做的事（Out of Scope）

以下能力明确排除在当前 V1（`v0.1.0`）范围之外，防止范围蔓延，统一沉淀至 `docs/08-retro.md` 下一版需求池：

- **LLM 安全扫描与 Provider 配置（原 F-12）**：暂不引入外部大模型调用与 API Key 托管，避免增加敏感密钥存储面与网络复杂度；排入 V2 候选。
- **配置全量导入与导出打包（原 F-13）**：V1 优先夯实本机自动备份与单操作精确回滚，跨机迁移包导出排入 V2 候选。
- **全局跨模块语义搜索与统一命令面板（原 F-14 完整版）**：V1 各页面已具备模块内检索与 macOS 基础命令面板，跨资产统一索引排入 V2 候选。
- **非 Skill 远程商城（MCP / Slash Command / CLI / Plugin 商城安装）**：V1 商城仅支持经 GitHub 不可变校验的 Skill 安装；Plugin 分发继续由各 Harness 官方生态负责。
- **账号登录、云端同步与团队多租户权限**：违背本地优先与零遥测自用定位，不做。
- **Windows 原生写入支持与商业渠道分发（Apple 公证、Homebrew tap、npm wrapper）**：V1 仅覆盖 macOS/Linux 及 GitHub Release + 本地构建；Windows 符号链接/Junction 与签名公证渠道列为后续版本规划。

---

## 6. 待定问题与门禁自检

| 编号 | 待定问题 | 备选方案 | 决策人 | 截止日期 | 状态与结论 |
|---|---|---|---|---|---|
| Q-01 | 四个治理模块（Rules/Hooks/MCP/Commands）的 OpenAPI 契约补齐时机 | 本轮通过 `CR-001` 补齐 vs 留待 V2 | 小李总 | 2026-12-17 | **已关闭**：作为 `CR-001` 立即补齐并生成 Go/TS 类型 |
| Q-02 | 首版正式发布版本号与渠道范围 | `v0.1.0`（GitHub Release + 本地构建）vs `v1.0.0` 全渠道公证 | 小李总 | 2026-12-17 | **已关闭**：定为 `v0.1.0`，仅 GitHub Release + 本地构建 |
| Q-03 | 自用成功指标口径 | 外部 Star/下载量 vs 本地可验证体验与稳定性 | 小李总 | 2026-12-17 | **已关闭**：自用为主，纯本地可验证，零遥测 |
| Q-04 | MCP 统一管理分端配置投影覆盖范围 | 维持现有 5 端 vs 新增 Gemini CLI（`~/.gemini/settings.json`）至 6 端 | 小李总 | 2026-12-19 | **已关闭（CR-002）**：拍板覆盖 **6 端**（Codex / Antigravity / Claude Code / Cursor / OpenCode + Gemini CLI） |
| Q-05 | 二期 MCP 敏感 Secret 本机保管方案 | macOS Keychain 系统钥匙串 vs `0600` 权限本地独立保险库文件 | 小李总 | 2026-12-19 | **已关闭（CR-002）**：拍板统一使用 **`0600` 权限本地独立保险库文件**（跨 macOS/Linux 一致、沙盒测试无弹窗） |

- **第 1 阶段出口门禁**：
  - [x] 全部 26 条需求均有唯一 `REQ-xxx` 编号、P0/P1 优先级、Given/When/Then 可测验收标准及规范状态
  - [x] 非功能需求（性能、安全、隐私、兼容、容错、本地观测）全部量化
  - [x] 已明确列出「不做的事（Out of Scope）」
  - [x] 所有待定问题已关闭，待随基线评审写入 `docs/reviews.md` 供小李总签核
