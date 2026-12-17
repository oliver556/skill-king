## 变更摘要

- 关联编号：REQ-___ / CR-___ / BUG-___ / ADR-___
- 工作类型：[ ] 实现已有需求  [ ] 缺陷修复  [ ] 需求变更（已附 CR）  [ ] 工程维护/文档

## 改动说明

- 

## DoD 自检清单（全部勾选方可合并）

- [ ] 沙盒测试已补充并全部通过（`go test ./...`、前端单测/类型检查、不碰真实 `$HOME`）
- [ ] 如涉及 HTTP API 变更：已先改 `api/openapi.yaml`，已执行 `npm run api:generate`，且 `go test ./api/...` 通过
- [ ] 已评估 Web UI / macOS SwiftUI / CLI 双壳同步影响（如存在暂缓项已在 CR 与 `02-design.md` 注明）
- [ ] 相关 `docs/` 文档与 `DOCS.md` 已同步（含顶部版本号与变更记录表）
- [ ] `docs/traceability.md` 已更新
- [ ] `CHANGELOG.md` 已更新
- [ ] `bash scripts/check.sh` 全部 8 项校验 0 失败
- [ ] `bash scripts/smoke-test.sh --quick`（或全量）沙盒冒烟通过
- [ ] 不涉及需求变更，或已有状态为「已同意/已完成」的 CR 单（路径：`docs/changes/CR-___`）
- [ ] 涉及存储结构/备份策略变更时，已同步更新 `docs/06-release.md` 与 `docs/07-ops.md` 回滚与恢复步骤
