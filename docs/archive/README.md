# Skill King · 历史文档与设计稿归档说明（只读）

> 归档日期：2026-12-17 ｜ 维护原则：本目录（`docs/archive/`）为**只读历史参考区**，不再更新。所有现行需求、设计、技术方案、测试与变更请以主文档与 `CR-xxx` 为唯一信息源。

---

## 现行权威文档入口（请优先阅读）

| 历史文档类型 | 已被收敛 / 替代到的现行主文档 |
|---|---|
| 原根目录 `PRD.md` | 已迁移重构至 [docs/01-prd.md](../01-prd.md)（`REQ-001`~`REQ-026`） |
| 历史选型对比与架构规划（`legacy/`） | 已沉淀至 [docs/00-discovery.md](../00-discovery.md)、[docs/03-tech-design.md](../03-tech-design.md) 与 [docs/decisions/ADR-001~007](../decisions/) |
| 历史单特性设计稿（`superpowers/specs/`） | 已汇聚至 [docs/02-design.md](../02-design.md) 与 [docs/03-tech-design.md](../03-tech-design.md) |
| 历史单特性实施计划（`superpowers/plans/`） | 已汇聚至 [docs/04-plan.md](../04-plan.md)（M1~M5 历史里程碑） |
| 旧版 HTML 原型（`designs/`） | 现行主原型保留于 `output/designs/skill-manager-sidebar-v13.html` 与 `output/designs/skill-king-macos-liquid-glass.html` |

---

## 归档目录清单

1. **`docs/archive/legacy/`（4 份）**：早期技术选型对照、资产绑定目标地图、旧版项目目录结构与前端组件基础设施迁移记录（部分条目已过时并与现行代码存在差异，仅作历史溯源参考）：
   - `skill-king-tech-direction.md`
   - `asset-binding-target-map.md`
   - `project-structure.md`
   - `frontend-component-infrastructure-migration.md`
2. **`docs/archive/superpowers/specs/`（12 份）**：2026-07 ~ 2026-12 期间按单特性编写的设计规范文档（含 Skill 纵向闭环、来源归因、AI 工具管理、商城安装、Codex Plugin、macOS SwiftUI 原生客户端设计等）。
3. **`docs/archive/superpowers/plans/`（25 份）**：2026-07 期间按单特性编写的逐任务实施计划文档。
4. **`docs/archive/designs/`（13 份）**：已过时的 Web 端早期交互原型 `skill-manager-premium.html`、`skill-manager-sidebar-v2.html` ~ `v12.html` 及 `v12` 原型测试脚本。

> **防漂移约定**：依据根目录 `AGENTS.md`，今后凡涉及行为、范围、数据模型或接口的新增与修改，一律新建 `docs/changes/CR-xxx.md` 并同步更新主文档，不再向 `docs/archive/` 或新建平行目录堆放过程文档。
