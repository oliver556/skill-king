# Skill King · 本地运维与故障处理手册（07-ops）

> 版本：v1.0 ｜ 状态：基线对齐（待小李总签核） ｜ 负责人：小李总

| 版本 | 日期 | 变更内容 | 关联 CR |
|---|---|---|---|
| v1.0 | 2026-12-17 | 建立本地优先零遥测 SLO、本地诊断入口、4 份核心故障 Runbook（RB-01~RB-04）、备份 RPO/RTO 策略与事故记录表 | - |

---

## 1. 服务等级目标（本地可验证 SLO）

> 说明：Skill King 为纯本地零遥测客户端，无云端服务器与外部告警平台；SLO 全部基于本机日志、SQLite 审计与沙盒测试可客观度量。

| SLO 名称 | 指标定义（SLI） | 目标值 | 统计窗口与错误预算 |
|---|---|---|---|
| 宿主配置零损坏率 | 受管写操作未造成宿主配置文件损坏或用户非托管内容丢失的占比 | **100%** | 滚动 30 天（错误预算 = **0 次**） |
| 冷启动与握手达标率 | CLI `start` 与 macOS Sidecar 握手在 2.0s 内返回健康响应的占比 | **≥ 99%** | 滚动 30 天（允许偶发首次系统冷缓存 ≤ 1%） |
| Sidecar 进程零泄漏率 | 退出 `SkillKing.app` 或关闭 stdin 后 3s 内无残留 `skill-king-core` 进程占比 | **100%** | 滚动 30 天（错误预算 = **0 次**） |
| 手动/自动回滚恢复成功率 | 触发自动回滚或历史手动回滚后目标路径哈希精确还原的占比 | **100%**（RTO **≤ 10s**） | 滚动 30 天（错误预算 = **0 次**） |

---

## 2. 本地诊断与巡检入口（替代云端监控）

| 观测维度 | 本地入口 / 命令 | 异常判定阈值 | 级别 | 处理动作 | 关联 Runbook |
|---|---|---|---|---|---|
| 环境与路径健康度 | `skill-king doctor` 或设置页 `Doctor` 面板 | 任一必填数据目录或已启用 Harness 目录状态为 `error` | P0 | 按 `remediation` 命令修复权限或路径 | RB-04 |
| Sidecar 握手与鉴权 | macOS 侧栏底部状态灯 + `<SK_DATA>/runtime/server.log` | 状态灯变红（`Core 连接失败`）或 `/api/*` 持续返 `401` | P0 | 查看 `server.log` 并重启 Sidecar | RB-01 |
| 数据文件与审计库完整度 | `GET /api/operations` + `skill-king doctor` | 启动报 `decode asset manifest` / SQLite I/O 错误 | P0 | 停服后按备份还原或重建索引库 | RB-02 |
| 写入锁与 Apply 异常 | 日志页操作列表 + `POST /api/plans/{id}/apply` 状态码 | Apply 持续返 `423`（锁残留）或 `500` 且 `rolledBack=false` | P0 | 核验并清理残留锁，手动执行备份还原 | RB-03 |

---

## 3. 故障处理手册（Runbook）

### RB-01：macOS Sidecar 握手失败或 `/api/*` 持续 401 鉴权失败
- **触发条件**：`SkillKing.app` 显示“Go Core Sidecar 启动失败”，或界面请求持续返回 HTTP `401 unauthorized`。
- **排查步骤**：
  1. 检查是否有残留旧进程：`ps aux | grep skill-king`。
  2. 检查最近应用日志：`tail -n 80 "$HOME/Library/Application Support/skill-king/runtime/server.log"`。
  3. 手动在终端用无头模式验证二进制可执行性：
     `printf 'test-token-32bytes-placeholder\n' | ./output/macos/SkillKing.app/Contents/Helpers/skill-king-core serve --host 127.0.0.1 --port 0 --headless --auth-token-stdin`（观察 stdout 首行是否输出合法 JSON 握手，结束后 Ctrl+C）。
- **止损与恢复**：
  1. 在 macOS 界面点击「重试连接」；若仍失败，完全退出 `SkillKing.app`（`Cmd+Q`）。
  2. 清理异常残留进程（如有）：`pkill -f skill-king-core || true`。
  3. 若二进制缺失或签名损坏，重新运行 `bash packaging/macos/build-dev-app.sh` 再启动。
- **恢复验证**：侧栏左下角状态灯变绿显示 `Core :<port>`，且首页总览正常加载数据；退出 App 3 秒后 `pgrep -f skill-king-core` 返回空。

### RB-02：`assets.json` / `settings.json` 或 `skill-king.db` 损坏恢复
- **触发条件**：启动或扫描报错 `decode asset manifest`、`parse settings file` 或 SQLite 查询报错 `database disk image is malformed`。
- **排查步骤**：
  1. 停止服务：`skill-king stop` 并退出 `SkillKing.app`。
  2. 校验 JSON 文件语法：`python3 -m json.tool "$HOME/Library/Application Support/skill-king/manifests/assets.json" >/dev/null`。
  3. 校验 SQLite 完整性：`sqlite3 "$HOME/Library/Application Support/skill-king/skill-king.db" "PRAGMA integrity_check;"`。
- **止损与恢复**：
  1. 先保留现场副本：`cp -R "$HOME/Library/Application Support/skill-king" "/tmp/skill-king-incident-$(date +%Y%m%d%H%M%S)"`。
  2. 若 `assets.json` 损坏：从最新一次包含 `assets.json` 的备份目录 `<SK_DATA>/backups/<opId>/` 还原，或暂时移走后启动重新扫描 canonical 候选原地纳管（`shared/skills/` 真实文件不会丢失）。
  3. 若 `skill-king.db` 损坏：优先用升级前备份 `.bak` 还原；若无备份则移走损坏文件，重启后 `AuditStore`/`ToolStore` 自动重建空表（不影响 `shared/skills/` 与宿主配置）。
- **恢复验证**：运行 `skill-king doctor` 确认 `Canonical Store`、`Manifest Directory`、`SQLite Database` 全部为 `healthy`。

### RB-03：Apply/Rollback 失败或 `apply.lock` 残留导致持续 423
- **触发条件**：写入操作返回 HTTP `423`（`apply locked`），或 Apply 异常中断后文件状态不一致。
- **排查步骤**：
  1. 检查锁文件持有人：`cat "$HOME/Library/Application Support/skill-king/runtime/apply.lock"`，记录其中的 `pid` 与 `operationId`。
  2. 检查该 PID 是否仍在运行：`ps -p <pid>`。
  3. 检查对应备份是否存在：`ls -la "$HOME/Library/Application Support/skill-king/backups/<operationId>/"`。
- **止损与恢复**：
  1. 若 `<pid>` 已退出（孤儿锁），安全移除锁文件：`rm "$HOME/Library/Application Support/skill-king/runtime/apply.lock"`。
  2. 若目标操作已入库且带备份，在日志页（P-10）点击「回滚」生成 Rollback Plan 并 Apply；若需手工恢复，查看 `backups/<opId>/metadata.json` 中 `entries[].targetPath` 与 `snapshotPath`，逐项复制还原。
- **恢复验证**：重新执行扫描并触发一次只读 Plan 与测试性 Apply，确认不再报 `423` 且受影响路径哈希正常。

### RB-04：宿主目录失效、只读权限或 Finder 启动找不到 CLI
- **触发条件**：`skill-king doctor` 报告某个 Harness 目录为 `error`（只读/非目录），或 macOS App 中已安装的 `codex`/`claude` 显示未安装。
- **排查步骤**：
  1. 运行 `skill-king doctor`（或在设置页 Doctor 复制脱敏诊断报告）查看具体 `assetPath`、`readable`/`writable` 与 `remediation`。
  2. 在终端运行 `which codex claude opencode` 确认真实 CLI 所在路径是否在登录 Shell `PATH`（如 `~/.zprofile` / `~/.zshrc`）中导出。
- **止损与恢复**：
  1. 权限异常按 Doctor 建议执行：`chmod u+rwX "<assetPath>"`；路径为同名普通文件时手动移走后重试。
  2. 若 CLI 安装在自定义目录，确保登录 Shell 初始化脚本正确导出 `PATH`，然后重启 `SkillKing.app`。
- **恢复验证**：在设置页点击「重新运行诊断」，目标 Harness 状态变为 `healthy`，AI 工具页准确显示版本号。

---

## 4. 备份与灾难恢复

- **备份策略与保留周期**：
  - 所有 Skill / Plugin / Rollback Apply 强制执行写入前备份（`settings.json` 中 `autoBackup=true` 不可关闭），默认保留 **30 天** / 最多 **50 份**（可在设置页调至 `1–365` 天、`1–500` 份）。
  - Commands / MCP / Rules / Hooks 治理写入默认在 `<SK_DATA>/backups/{commands|mcp|rules|hooks}-<timestamp>/` 生成带时间戳备份，且 Hooks 清理按目标文件聚合仅备份一次。
  - 备份目录与元数据文件权限强制收紧为 `0o700` / `0o600`。
- **RPO / RTO 目标**：
  - **RPO = 0**（每次受管写操作均在修改磁盘前原子拍摄完整快照）。
  - **RTO ≤ 10 秒**（自动回滚秒级完成；手动回滚经日志页一键触发）。
- **恢复操作步骤**：
  1. 首选应用内回滚：日志页（`/logs`）选中历史操作 → 点击「回滚」→ 审阅 M-03 影响路径 → 确认 Apply。
  2. 应急 CLI 手工恢复：查看 `<SK_DATA>/backups/<opId>/metadata.json`，按 `entries` 逆序将 `snapshots/00000x` 拷回 `targetPath`（`existed=false` 项删除）。
- **最近一次恢复演练记录**：2026-12-17 ｜ 通过自动化回归演练（`internal/store/backup_test.go`、`internal/app/skills/rollback_test.go`、`internal/app/skills/apply_test.go`）全部 PASS，待 `v0.1.0` 发布前在小李总本机完成一次真实沙盒升级回滚手工演练。

---

## 5. 事故记录

> 无事故时保留表头并注明观察状态；后续日常使用若触发任何配置异常或崩溃，必须在此记录根因与改进项。

| 事故编号 | 发生日期 | 等级 | 影响时长与范围 | 根因摘要 | 后续改进项 |
|---|---|---|---|---|---|
| - | 2026-12-17 | - | 尚未正式发布（`v0.1.0` 筹备期，观察期零事故） | - | 发布 `v0.1.0` 后启动 30 天日常使用观察 |

- **第 8 阶段出口门禁**：
  - [x] 本地 SLO 与 4 个核心 Runbook（RB-01~RB-04）均含可执行排查/止损/验证命令
  - [x] 备份 RPO/RTO 策略明确且具备自动化恢复验证
  - [ ] `v0.1.0` 发布后完成 7 天 / 30 天自用观察期并将结果回填至 `docs/08-retro.md` 与 `docs/reviews.md`
