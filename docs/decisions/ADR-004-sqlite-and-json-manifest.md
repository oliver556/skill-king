# ADR-004 本地持久化架构：采用 SQLite + JSON Manifest 混合存储

> 版本：v1.0 ｜ 状态：已采纳 ｜ 负责人：小李总

| 版本 | 日期 | 变更内容 | 关联 CR |
|---|---|---|---|
| v1.0 | 2026-12-17 | 从 `internal/store/` 真实实现沉淀为正式 ADR | - |

---

## 1. 背景与约束（Context）

- **关联需求 / 变更**：REQ-006, REQ-007, REQ-010, REQ-015, REQ-016, REQ-017, REQ-018, REQ-019
- **核心技术约束**：
  1. 操作审计（`operations`/`operation_events`）与 AI 工具操作/幂等键需要按时间倒序分页、按 ID 关联外键级联查询与原子事务提交。
  2. 资产库存（`assets.json`）、用户设置（`settings.json`）、待确认 Plan（`plans/<id>.json`）和备份元数据（`backups/<opId>/metadata.json`）需要高度透明、人类可读、便于故障排查与独立文件备份。
  3. Go 单二进制需支持跨平台（macOS/Linux）零 CGO 依赖构建，避免 SQLite C 库交叉编译问题。
- **待决策问题**：本地数据是全部存 SQLite、全部存 JSON 文件，还是按读写与查询特征分层混合存储？

---

## 2. 可选方案对比（Options Considered）

| 对比维度 | 方案 A：Pure-Go SQLite (`modernc.org/sqlite`) + JSON Manifest 混合存储 | 方案 B：全部数据存单一 SQLite 数据库 | 方案 C：全部数据存 JSON / JSONL 文件 |
|---|---|---|---|
| 实现成本 | 中：审计与工具表走 SQLite，库存/设置/Plan/备份走原子 JSON | 低–中：统一走 SQL，但每个 Plan 与备份快照需额外序列化 | 低：无需 SQL，但审计查询与幂等键去重代码复杂 |
| 性能与能力 | 兼顾毫秒级索引分页查询与直观文件可检视性 | 查询能力强，但人工检视/恢复单个 Plan 或备份目录门槛高 | 操作日志超数千条后全量解析 JSONL 延迟显著上升且无事务保障 |
| 迁移与维护复杂度 | 低–中：JSON 带 `schemaVersion`，SQLite 事务化增量建表/加列 | 中：所有小配置变动都需 SQL 迁移 | 高：多文件并发一致性与幂等键难以保证 |
| 主要优点 | 零 CGO（Pure Go）；审计有 ACID 事务与外键；核心配置/备份损坏可单文件独立恢复 | 单文件集中管理 | 极致简单，完全文本化 |
| 主要缺点 | 需同时维护 SQLite 与 JSON 两类存储边界与备份规则 | 单库损坏可能同时波及资产库存与操作历史 | 缺少原子索引与外键级联，易在崩溃时写坏日志 |

---

## 3. 最终决定（Decision）

- **决定**：采用 **方案 A：Pure-Go SQLite（`modernc.org/sqlite`）承载关系型审计、工具快照、工具操作与幂等键；原子 JSON 文件承载 `assets.json`、`settings.json`、`plans/*.json`、`backups/<opId>/metadata.json` 与 `runtime.json`**。
- **核心理由**：
  1. `modernc.org/sqlite` 无需 CGO，完美契合 Go 跨平台单二进制发布；单连接（`SetMaxOpenConns(1)`）+ `PRAGMA foreign_keys = ON` + `busy_timeout = 5000` 保证本地并发写入无锁冲突崩溃。
  2. 将高价值资产库存（`assets.json` + `shared/skills/`）与审计库（`skill-king.db`）物理隔离，即使审计库损坏重建也不会丢失任何已纳管 Skill 或用户设置。
  3. 每个 Plan 与备份元数据以独立人类可读 JSON 落盘，极大降低 `07-ops.md` 灾难排查与人工应急恢复门槛。

---

## 4. 后果与缓解措施（Consequences）

- **正面收益**：
  - 操作历史查询、回滚关联与工具幂等校验拥有 ACID 保障；故障时可直接 `cat` 检查 `assets.json`、`settings.json` 与 `backups/<opId>/metadata.json`。
  - 零 CGO 使 GitHub Release 跨平台交叉编译与沙盒测试极为顺畅。
- **负面代价与引入的新约束**：
  - 存在“文件系统/Manifest 更新”与“SQLite 审计写入”两阶段一致性边界，不能靠单一数据库事务包裹磁盘文件操作。
- **缓解措施与后续跟进**：
  - 通过 `ADR-005` 的 `apply.lock` + 先写 `running` 审计 + 强制备份 + 失败自动回滚 + 后置复扫校验闭环兜底一致性。
  - 所有 JSON 写入统一强制走 `store.AtomicWriteFile`，禁止直接 `os.WriteFile` 覆盖关键状态文件。
