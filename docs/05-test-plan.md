# Skill King · 测试计划与用例（05-test-plan）

> 版本：v1.1 ｜ 状态：基线对齐（待小李总签核） ｜ 负责人：小李总

| 版本 | 日期 | 变更内容 | 关联 CR |
|---|---|---|---|
| v1.0 | 2026-12-17 | 建立 5 层沙盒测试策略、精简主干 36 条 TC 清单（覆盖 `REQ-001`~`REQ-026`）、Go/No-Go 准出标准与基线测试报告 | - |
| v1.1 | 2026-12-18 | 补充 `TestOpenAPIDeclaresGovernanceModules` 契约守护测试并关闭 `BUG-001` | CR-001 |

---

## 1. 测试范围与策略（5 层沙盒测试金字塔）

Skill King 采用「5 层自动化测试 + 真机手工核验」体系，所有自动化测试严禁访问开发者真实 `$HOME`、真实 `~/.codex`/`~/.claude`/`~/.cursor`/`~/.gemini` 或真实 `~/Library/Application Support/skill-king`。

| 测试层级 | 覆盖范围 | 工具 / 执行命令 | 达标阈值 | 执行时机 |
|---|---|---|---|---|
| **L1 后端单测 & 契约测试** | Go 全部 `internal/`（CLI、Sidecar、Plan/Apply/Lock/Backup/Rollback、三方合并、5 端治理、Plugin、AI Tools、Settings、Doctor）与 OpenAPI 契约（74 份测试文件） | `go test ./...` | 通过率 **100%**；`api/contract_test.go` 零枚举漂移 | 每次提交 / PR |
| **L2 Web 前端单测 & 类型检查** | Vue 3 全部 10 大页面、Dialog/表单校验、API 映射与状态交互（66 份测试文件） | `cd frontend && pnpm run test:unit && pnpm run typecheck` | 通过率 **100%**；`vue-tsc` 零类型错误 | 每次提交 / PR |
| **L3 macOS Swift 单测** | `SidecarSupervisor` 握手/Token/进程回收、`SkillKingAPIClient`、`AppStore`（3 份测试文件） | `swift test --package-path macos` | 通过率 **100%** | macOS 本地发版前 / 变更 macOS 端时 |
| **L4 Playwright E2E & 视觉/无障碍回归** | 跨前后端闭环（Skill 纵向闭环、Plugin 生命周期、AI 工具管理、390px 响应式、Axe 无障碍、视觉快照，5 份文件） | `cd frontend && pnpm run test:e2e` | 核心闭环通过；Axe 零严重无障碍违规 | 里程碑 / UI 重大变更 / 发版前 |
| **L5 隔离沙盒一键冒烟 & 脚本单测** | 真实编译二进制 + 无头 Sidecar Token 握手 + 12 个读接口 + Commands/Rules/Settings CRUD + Hooks 非法 JSON 安全回归 | `bash scripts/smoke-test.sh`（或 `--quick`）与 `bash scripts/tests/run-check-selftest.sh` | 全部断言 **100% PASS**，退出后临时目录清理且零残留进程 | 每次 PR 合并前 / 发版前 |
| **L6 真机手工核验** | macOS 26 真机 Finder 启动 `.app`、登录 Shell `PATH` 继承、Liquid Glass 双层纪律与 Reduce Transparency 无障碍降级 | 人工按 TC-036 步骤核验 | 每次发版前实测通过并记录日期与 OS 版本 | 发版前 |

---

## 2. 测试环境与数据准备

- **目标运行环境**：macOS 26.x (`arm64`) 主力机、Linux (`x86_64` Ubuntu CI)、Go 1.24+、Node.js 22 + pnpm 10、Swift 6 / Xcode 工具链。
- **沙盒隔离策略**：
  - Go 单测全部使用 `t.TempDir()` 构造独立 `HOME`、`SKILL_KING_DATA_DIR` 与虚拟 Harness 目录。
  - `scripts/smoke-test.sh` 使用 `mktemp -d` 构造完全隔离的 `HOME`、`XDG_*`、`CODEX_HOME`、`SKILL_KING_DATA_DIR`、`TMPDIR`，并内置 `smoke-fixture-skill`、`smoke-fixture-mcp`、`smoke-fixture-cmd` 样本，退出时通过 `trap cleanup EXIT` 终止进程并删除沙盒。
  - Vitest 与 Playwright E2E 通过测试 fixture / 路由 mock 或隔离临时后端运行，严禁触碰真实宿主目录。

---

## 3. 测试用例清单（精简主干 · 36 条 TC）

> 说明：本表按精简主干映射原则编排 36 条高价值行为级用例（35 条自动化 + 1 条 macOS 真机手工），100% 覆盖 `docs/01-prd.md` 全部 26 条有效 `REQ`。对应测试文件已添加轻量 `TC-xxx` 注释标识，由 `scripts/check.sh` 自动校验追溯闭环。

| TC 编号 | 关联 REQ | 类型（自动化/手工） | 前置条件 | 操作步骤 | 预期结果（可判定） | 执行结果（待执行/通过/失败/已废弃） |
|---|---|---|---|---|---|---|
| TC-001 | REQ-001 | 自动化 | 沙盒未运行受管服务，端口空闲 | 1. 无参数运行 `skill-king`；2. 执行 `start`/`status`/`stop` 及重复 `start` | 无参数仅输出帮助不启服；`start` 在 `127.0.0.1` 启动并写 `runtime.json`；重复 `start` 复用同 PID；`stop` 终止并清理状态 | 通过 |
| TC-002 | REQ-002 | 自动化 | 隔离沙盒已构建二进制，生成随机 24–32B Token | 1. 以 `serve --host 127.0.0.1 --port 0 --headless --auth-token-stdin` 启动并通过 stdin 写入 Token；2. 携正确 Bearer Token 请求 `GET /api/health` | stdout 首行输出含 `host/port/pid/version` 的合法 JSON；`/api/health` 返回 `200` 与 `ok: true`；不写 `runtime.json` | 通过 |
| TC-003 | REQ-002 | 自动化 | 无头 Sidecar 带 Token 运行中 | 1. 不带或带错误 Token 请求 `GET /api/health`；2. 关闭 Sidecar stdin 管道（EOF） | 未鉴权或错误 Token 返回 HTTP `401`；stdin EOF 后进程自动优雅退出，无僵尸进程残留 | 通过 |
| TC-004 | REQ-003 | 自动化 | 沙盒构造正常/只读/缺失 Harness 目录及 7 类数据路径 | 1. 调用 `GET /api/doctor` / `POST /api/doctor/run` 与 CLI `doctor` | 返回 `overallStatus`、逐项 `harnesses[]` 与 `storage[]` 状态及修复命令；单 Harness 异常不阻塞其余项；`sanitizedReport` 将 `$HOME` 脱敏为 `~` | 通过 |
| TC-005 | REQ-004 | 自动化 | 沙盒已注入 Skills、Commands、MCP、Plugins、Rules、Hooks 与 Tools 数据 | 1. 调用 `GET /api/overview` 并渲染 `OverviewPage` | 返回去重资产统计、7 类待处理队列、Harness 状态与 `serviceStatus`；首页组件正确渲染各指标卡与快捷入口 | 通过 |
| TC-006 | REQ-004 | 自动化 | Overview 聚合中模拟单个子服务（如 skills 或 rules）返回错误 | 1. 调用 `GET /api/overview` | HTTP 仍返回 `200`；`serviceStatus.inventoryHealthy=false` 且 `degradedModules` 包含失败模块名，其余模块数据正常返回 | 通过 |
| TC-007 | REQ-005 | 自动化 | 沙盒 6 个 Harness 目录含独立 Skill、同名不同哈希冲突 Skill 与 Plugin 内部 Skill | 1. 执行只读扫描 `POST /api/skills/scan` | 磁盘零文件写入；先归属 Plugin 组件（带 `origin_plugin_id`）再扫独立 Skill；同名不同哈希标 `conflict` 进入待确认视图 | 通过 |
| TC-008 | REQ-006 | 自动化 | 沙盒含 Git remote、ccswitch、skill-manager、Plugin 等多来源 Skill 与已纳管 Skill | 1. 执行来源归因扫描；2. 对已纳管 Skill 调用 `PATCH /api/skills/{id}/source` 修改分组/来源；3. 对 Plugin 组件发起同请求 | 正确识别来源证据链，非法/冲突证据降级为 `local_unknown`；已纳管项持久化至 `assets.json`，Plugin/未纳管项拒绝修改 | 通过 |
| TC-009 | REQ-007 | 自动化 | 沙盒存在待确认 USER Skill 与未登记 canonical 候选目录 | 1. 生成 Adopt / Bind / Unbind Plan 并执行 Apply；2. 在 E2E 纵向闭环校验 UI 与审计 | USER Skill 备份后复制入 `shared/skills/<name>` 且原路径变为受管软链；canonical 原地登记不删文件；按 Harness 独立启停仅影响目标软链 | 通过 |
| TC-010 | REQ-007, REQ-010 | 自动化 | 沙盒存在同名不同内容哈希的冲突 Skill | 1. 尝试对冲突 Skill 生成并 Apply 一键采纳/绑定 Plan | 检测到同名冲突并阻止一键覆盖，保留原文件不变 | 通过 |
| TC-011 | REQ-008 | 自动化 | 已纳管独立 Skill 存在基线快照、本地修改与上游无重叠变更 | 1. 执行编辑保存或生成上游更新 Plan 并 Apply | 目录级三方合并自动合入无重叠变更，保留本地定制并更新基线快照与 `contentHash` | 通过 |
| TC-012 | REQ-008 | 自动化 | 已纳管 Skill 存在上游与本地同区重叠修改或二进制文件双改；另测未纳管/Plugin Skill | 1. 发起更新 Plan 与编辑校验 | 检出冲突后 `canApply=false` 阻断 Apply，原运行副本、Binding 与 Manifest 保持不变；未纳管或 Plugin 项禁止编辑 | 通过 |
| TC-013 | REQ-009 | 自动化 | 沙盒存在已纳管独立 Skill（含受管软链）及只读 Plugin 组件 | 1. 对已纳管独立 Skill 生成删除 Plan 并 Apply；2. 对 Plugin 组件尝试删除 | 删除前备份副本与软链，随后清理副本/软链/Manifest 并复扫确认；Plugin/未纳管项拒绝删除 | 通过 |
| TC-014 | REQ-010 | 自动化 | 沙盒配置 `ApplyLock`、`BackupStore` 与 `AtomicWriteFile` | 1. 并发抢占 `apply.lock`；2. 对越界路径（含 `..`/根目录/备份目录自身）发起备份；3. 原子写并验证内容 | 并发第二请求返回 `ErrApplyLocked`（HTTP `423`）；越界路径一律拒绝；原子写保证目标文件完整无半写 | 通过 |
| TC-015 | REQ-010 | 自动化 | 已生成待执行 Plan，分别模拟外部修改目标文件、Plan 超时及 Apply 中途写入失败 | 1. 调用 `POST /api/plans/{planId}/apply`；2. 运行 `api/contract_test.go` 校验错误契约 | 外部修改/超时返回 `409`/`422` 阻止写入；中途失败自动调用 `BackupStore.Restore` 恢复原文件并记录 `rollback_*` 事件 | 通过 |
| TC-016 | REQ-011 | 自动化 | 沙盒五端命令目录存在 `.md` 命令与漂移副本 | 1. 调用 `GET /api/commands`；2. `POST /api/commands` 创建同步；3. `DELETE /api/commands/{name}` 删除 | 正确统计 `synced`/`drifted`；写入与删除前默认生成 `commands-*` 备份；CRUD 闭环后列表状态一致 | 通过 |
| TC-017 | REQ-011 | 自动化 | 沙盒测试非法命令名（含 `../` 或特殊字符）与前端编辑器存在未保存修改 | 1. 提交非法名称至 `POST /api/commands`；2. 在 `CommandsWorkspace` 未保存时触发离开 | 非法命令名返回 HTTP `400` 拒绝写盘；前端弹出未保存离开确认保护 | 通过 |
| TC-018 | REQ-012 | 自动化 | 沙盒五端 MCP 配置含 `stdio`/`http` 服务器及无关配置字段 | 1. 调用 `GET /api/mcp/servers`、`POST /api/mcp/servers`、`DELETE /api/mcp/servers/{id}` | 准确聚合五端服务器并保留同文件无关配置；写入/删除默认备份至 `mcp-*`；前端 `McpWorkspace` 正确渲染状态 | 通过 |
| TC-019 | REQ-012 | 自动化 | 沙盒 MCP 配置含敏感环境变量（API_KEY/TOKEN）及失效绝对路径命令 | 1. 调用 `GET /api/mcp/servers`；2. 调用 `POST /api/mcp/servers/{id}/fix` | 响应 `maskedEnv` 仅返回掩码严禁明文；断链标 `broken_path` 并给 `suggestedCommand`；修复前自动备份并恢复健康状态 | 通过 |
| TC-020 | REQ-013 | 自动化 | Mock `skills.sh` 索引与 GitHub API，含合法公开仓与含越界软链/路径逃逸的恶意仓 | 1. 浏览热门与 ≥ 2 字符搜索；2. 解析合法仓与恶意仓详情 | 合法公开 GitHub 仓锁定不可变 `revision` + `sourcePath` + `contentHash`；越界软链/路径逃逸/非公开仓被准入校验拒绝 | 通过 |
| TC-021 | REQ-014 | 自动化 | 已解析合法商城 Skill，配置短期 `InstallIntent` 与暂存目录 | 1. 生成商城安装 Plan 并 Apply；2. 验证过期/重放 Intent 处理 | 单次拉取复用暂存产物经 Plan/Apply 写入 `shared/skills/`，不自动建 Binding；过期/异常自动清理暂存目录 | 通过 |
| TC-022 | REQ-015 | 自动化 | 沙盒写入应用日志与 SQLite `operations` / `tool_operations` 记录 | 1. 调用 `GET /api/logs/application`、SSE `/stream`、`GET /api/operations` 与 `GET /api/tool-operations` | 返回滚动日志并支持 SSE 实时推送；三类操作历史按时间倒序聚合查询正常；不持久化临时 CLI stdout | 通过 |
| TC-023 | REQ-016 | 自动化 | 沙盒存在已完成且含完整备份的历史 Skill Operation | 1. 调用 `POST /api/operations/{id}/plans/rollback`；2. 确认后 `POST /api/plans/{planId}/apply`；3. 验证前端 `RollbackPlanDialog` | 生成 `kind=rollback` Plan（TTL 15min）；Apply 后目标路径恢复至 `beforeState`、原操作标 `rolledBack=true` 且新增独立回滚 Operation | 通过 |
| TC-024 | REQ-016 | 自动化 | 历史 Operation 完成后，外部手动篡改目标文件内容 | 1. 调用 `POST /api/operations/{id}/plans/rollback` 或对已生成 Plan 发起 Apply | 检出 `external_modification` 冲突并令 `canApply=false`（或 Apply 返 `409`），阻止覆盖外部新改动 | 通过 |
| TC-025 | REQ-017 | 自动化 | 沙盒初始化空 `settings.json` 与 `SettingsPage` | 1. 调用 `GET /api/settings`、`PUT /api/settings` 修改语言/主题/备份保留参数并复查；2. 前端测试分组切换与搜索过滤 | 修改原子写入 `settings.json` 且再次读取与预期完全一致；前端分组导航、关键词过滤及设置保存正常 | 通过 |
| TC-026 | REQ-017 | 自动化 | 沙盒设置服务就绪 | 1. `PUT /api/settings` 尝试传 `autoBackup: false`、`confirmBeforeApply: false` 或越界 `retentionDays=0`/`maxBackups=999` | 全部返回 `400 invalid_settings` 拒绝写入，原安全策略维持开启 | 通过 |
| TC-027 | REQ-018 | 自动化 | 沙盒注册表含 12 项 AI 工具（6 CLI + 6 桌面端）及 Mock 命令执行器 | 1. 扫描 12 项工具；2. 对受管 CLI 执行更新/卸载（含相同 `Idempotency-Key`）；3. 校验桌面端只读边界 | 桌面端只读无写操作；CLI 更新直发、卸载默认保留用户配置；重复 `Idempotency-Key` 复用既有操作不重复执行 | 通过 |
| TC-028 | REQ-019 | 自动化 | 沙盒 SQLite `tool_settings` 就绪，Mock 自定义镜像源失败场景 | 1. `PUT /api/tools/settings` 配置 `custom`（含 `npmmirror`）与自动回退；2. 触发 npm 更新且自定义源返回失败 | 配置持久化并校验 URL 合法性；自定义源失败后自动回退官方源重试成功并记录实际生效源 | 通过 |
| TC-029 | REQ-020 | 自动化 | 沙盒构造同一产品同时存在桌面 App 与 CLI（或仅其一） | 1. 调用 `GET /api/clients` 与 `POST /api/clients/scan` | 按产品维度去重聚合全部安装形态，任一形态存在即标已安装，共享目录仅建一次 Binding | 通过 |
| TC-030 | REQ-021 | 自动化 | 沙盒构造 Codex Plugin 目录、manifest 与注册链配置 | 1. 调用 `GET /api/plugins` / `POST /api/plugins/scan` | 准确按来源分组识别已安装 Plugin 与注册链证据，组件标记 `origin_plugin_id` 且不与同名独立 Skill 合并 | 通过 |
| TC-031 | REQ-022 | 自动化 | 沙盒存在已安装 Codex Plugin 与同名独立 Skill | 1. 执行 enable/disable/update/uninstall Plan + Apply；2. 模拟 update 中途失败 | 生命周期操作全部经 Plan/Apply/Backup 执行；更新失败自动回滚恢复原 selector 与版本；卸载不删除同名独立 Skill | 通过 |
| TC-032 | REQ-023 | 自动化 | 沙盒五端全局规则文件含本地手写规则与托管区块 | 1. `GET /api/rules`；2. `POST /api/rules/targets/{id}/adopt` 去重采纳；3. 全局与单端排序接口 | 准确识别 `synced`/`drift`/`unmanaged`/`missing`；采纳去重入库且全局/单端顺序持久化生效 | 通过 |
| TC-033 | REQ-024 | 自动化 | 沙盒目标规则文件同时存在区块外用户手写段落与旧托管区块 | 1. `GET /api/rules/targets/{id}/diff`；2. `POST /api/rules/sync`；3. 校验 `smoke-test.sh` Rules CRUD | Diff 准确展示托管区块差异；同步前自动备份，仅重写 `SKILL_KING_MANAGED_START/END` 区间，区块外用户手写内容字节级保留 | 通过 |
| TC-034 | REQ-025 | 自动化 | 沙盒五类 Hook 源含断链僵尸脚本、健康 Hook 及 Antigravity 只读插件 Hook | 1. `GET /api/hooks`；2. `POST /api/hooks/clean` 清理选中项（含尝试删只读项与非法 JSON） | 断链标 `zombie` 置顶；插件 Hook 标 `removable=false` 拒绝删除；清理按文件单次备份并保留健康配置；非法 JSON 返 `400` | 通过 |
| TC-035 | REQ-026 | 自动化 | macOS SwiftPM 测试环境（无真实宿主写入） | 1. 运行 `swift test --package-path macos` 执行 `SidecarSupervisorTests`、`SkillKingAPIClientTests`、`AppStoreTests` | Sidecar 启动握手、Bearer Token 注入、进程回收、API 解码与 AppStore 状态管理全部通过 | 通过 |
| TC-036 | REQ-026 | 手工 | macOS 26 真机已通过 `packaging/macos/build-dev-app.sh` 构建 `SkillKing.app` | 1. 从 Finder 双击启动 `SkillKing.app`；2. 检查 Homebrew/nvm CLI 检测；3. 按 `Cmd+,` 进全屏设置再按 `ESC` 返回；4. 系统开启 Reduce Transparency 核对 Liquid Glass 降级 | Sidecar 2s 内绿灯连接并识别登录 Shell PATH 中 CLI；内容层无玻璃遮挡；开启无障碍降级后对比度清晰；退出 App 后 `ps` 无残留 `skill-king-core` | 待执行 |

---

## 4. 准出标准（Go / No-Go）

发布 `v0.1.0` 或合并重大 PR 前，以下全部条目必须同时满足：

- [x] 所有 26 条有效 `REQ` 在 `docs/traceability.md` 与本表均有有效 TC 覆盖，且 `bash scripts/check.sh` 全部 8 项退出码为 `0`
- [x] `bash scripts/tests/run-check-selftest.sh` 自测套件 100% 通过
- [x] L1 Go 单测与 OpenAPI 契约测试（`go test ./...`）通过率 = **100%**
- [x] L2 Vue 前端单测与类型检查（`pnpm run test:unit && pnpm run typecheck`）通过率 = **100%**
- [x] L5 隔离沙盒一键冒烟（`bash scripts/smoke-test.sh`）通过率 = **100%**
- [ ] L6 真机手工核验（TC-036）在 `v0.1.0` 正式打 Tag 前由小李总在 macOS 26 真机实测勾选
- [x] 遗留阻断（Blocker）/ 严重（Critical）缺陷数 = **0**

---

## 5. 基线测试报告与遗留缺陷

- **基线核验日期与版本**：2026-12-17 ｜ `v0.1.0` 基线对齐（分支 `oliver556/docs-bigco-alignment`）
- **用例统计**：总计 **36** 条 ｜ 自动化 **35** 条（全部通过）｜ 真机手工 **1** 条（TC-036，待发版前真机签核）｜ 自动化通过率 **100%**
- **历史真机验收参考**：AI 工具管理真机检测记录详见 [docs/reference/ai-tool-management-acceptance.md](reference/ai-tool-management-acceptance.md)。
- **缺陷与技术债跟踪清单**：

| BUG 编号 | 严重级别 | 关联 REQ / TC | 问题描述 | 状态与修复版本 |
|---|---|---|---|---|
| BUG-001 | P2（轻微） | REQ-011, REQ-012, REQ-023~025 | Rules/Hooks/MCP/Commands 四个治理模块曾先于 OpenAPI 实现，缺少契约声明与生成类型 | **已关闭**（通过 `CR-001` 补齐 14 条路径与生成物并通过 `TestOpenAPIDeclaresGovernanceModules`） |
| BUG-002 | P2（轻微） | REQ-018 / E2E | 2026-07-17 早期记录的 7 项旧版 E2E 快照差异（已在 `951d41a` 更新 Settings/Doctor/Overview mock 与视觉基线快照） | 已在 `951d41a` 修复，发版前结合 `--with-e2e` 复核 |

- **第 6 阶段出口门禁**：
  - [x] 自动化准出标准全部满足（35/35 自动化 TC 覆盖全部 26 条 REQ）
  - [x] 测试报告与遗留跟踪表已落盘
  - [x] 待随基线评审写入 `docs/reviews.md` 供小李总签核
