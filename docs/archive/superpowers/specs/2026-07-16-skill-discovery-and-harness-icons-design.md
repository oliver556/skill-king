# Skill Discovery And Harness Icons Design

## Goal

修正无效目录误识别、默认排序和 Harness 可用性差异，并用 skill-manager 的 Harness SVG 替换文字缩写。

## Discovery

- Harness 根目录中的直接子项只有在根部存在、可读取且 frontmatter 合法的 `SKILL.md` 时才进入资产列表。
- 缺失或无效 `SKILL.md` 的目录保留 recoverable diagnostic，但不生成候选 Skill。
- 不按目录名硬编码排除 `.system`；`~/.codex/skills/.system` 因自身不是 Skill 根目录而自然被排除。

## Harness Roots

- Codex：`~/.agents/skills` 为 direct；`~/.codex/skills` 为 compatible legacy discovery root。
- Claude Code：`~/.claude/skills` 为 direct。
- Cursor：`~/.cursor/skills` 为 direct；`.agents`、`.claude`、`.codex` 为 compatible。
- OpenCode：`~/.config/opencode/skills` 为 direct；`.claude`、`.agents` 为 compatible。
- OpenClaw 维持 deferred，不伪造支持。
- “外部可用”仅表示 Skill 在该 Harness 的 direct/compatible discovery root 中可发现，不表示 Skill King 已接管或启用。

## Sorting

- 默认排序改为名称。
- 来源组按展示名称排序；组内 Skill 按 Skill 名称排序。
- 用户仍可切换覆盖率和最近更新排序。

## Icons And Tooltip

- 复制 skill-manager 的 Codex、Claude Code、Cursor、OpenCode、OpenClaw SVG 到本项目。
- 新建单一职责 `HarnessIcon.vue`，负责无边框图标、键盘焦点和悬浮提示。
- 提示文本为“Harness 名称 · 当前状态”；图标本身保留本地化 `aria-label`。
- 列表和详情复用同一组件，不再维护 `Cx/Cl/Cu/OC/OW` 文字缩写。

## Candidate And Managed Presentation

- Candidate 展示 discovery evidence，不展示 Skill King 的启用覆盖率、`0/5` 或完整 Harness 管理矩阵。
- Candidate 列表只显示实际发现到的 Harness 小图标和“发现于 N 个 Harness”。
- Candidate 详情只显示真实物理发现位置；预期绑定路径和启停操作在接管前隐藏。
- Managed 展示 binding state：列表右侧显示五个较大独立图标和 `n/5`。
- Managed 已启用图标保持彩色；未启用、未检测或暂不支持图标使用灰度和低透明度。
- Managed 详情保留完整 Harness 启停矩阵和绑定路径。

## Count And Detail Corrections

- 搜索框由外层容器统一绘制 focus ring；内部 Input 禁止再次绘制边框和阴影。
- 侧栏 Skill 数量、使用中数量和待确认数量全部来自 `managed`、`review` 两个真实查询。
- 未接入真实数据源的侧栏模块不显示硬编码数量。
- Skill King 只扫描 Harness discovery roots 和自身 shared store，不扫描 SkillDock、Skill Manager 等第三方共享仓库。
- Candidate 详情保留只读 Harness discovery evidence，按 Harness 聚合 direct/compatible observation。
- `SKILL.md` 默认折叠；展开后才提供全屏阅读。
- Candidate Locations 将相同 `realPath` 聚合成一个“软链接实际目标”，并明确标注该目标未被单独扫描。
- Harness discovery paths 默认折叠，用户可按需展开查看和复制每条官方或兼容路径。

## Verification

- Go 测试覆盖无效目录、Codex legacy、OpenCode direct/compatible。
- Vue 测试覆盖默认字母排序、来源组排序、图标映射、Tooltip 和可访问名称。
- Vue 测试覆盖 Candidate discovery 与 Managed binding 两种展示分流。
- 全量 Go、unit、lint、typecheck、build 通过。
- 真实页面确认 `.system` 消失、Candidate 无启用矩阵、发现数量正确、图标提示正常。
