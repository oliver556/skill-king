# Skill Discovery And Harness Icons Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 只展示有效 Skill，按名称稳定排序，对齐 Harness discovery roots，并使用带状态提示的官方图标。

**Architecture:** 后端 scanner 负责 Skill 资格门禁，Harness registry 负责 direct/compatible 证据；前端只消费 Binding 状态。`HarnessIcon.vue` 统一图标和 Tooltip，列表与详情不重复状态渲染逻辑。

**Tech Stack:** Go、Vue 3、TypeScript、Vitest、Tailwind CSS、SVG

---

### Task 1: Skill Entry Validation

**Files:**
- Modify: `internal/app/skills/scanner.go`
- Modify: `internal/app/skills/scanner_test.go`

- [ ] 写失败测试：根目录有 `.system/child/SKILL.md`，但 `.system/SKILL.md` 缺失时不得生成 `.system` candidate。
- [ ] 运行 `go test ./internal/app/skills -run 'TestScanRejectsDirectoryWithoutRootSkillDocument' -count=1`，确认 RED。
- [ ] 在候选加入 merge 前解析根目录；只有 `Document.Parsed` 才加入，diagnostic 仍收集。
- [ ] 重跑定向与 `go test ./internal/app/skills -count=1`，确认 GREEN。

### Task 2: Harness Discovery Roots

**Files:**
- Modify: `internal/harness/registry.go`
- Modify: `internal/harness/registry_test.go`
- Modify: `internal/app/skills/scanner_test.go`

- [ ] 写失败测试：Codex legacy root 为 compatible；OpenCode direct、Claude compatible、Agents compatible roots 可返回。
- [ ] 运行 `go test ./internal/harness ./internal/app/skills -run 'CodexLegacy|OpenCode|Compatible' -count=1`，确认 RED。
- [ ] 增加 `opencodeRoots`，将 OpenCode capability 改为 available；Codex 增加 `.codex` compatible root。
- [ ] 验证 Caveman 的四个 observation 不改变 ownership，Binding 仍 disabled。

### Task 3: Alphabetical Default

**Files:**
- Modify: `frontend/src/features/assets/components/SkillWorkspace.vue`
- Modify: related component tests

- [ ] 写失败测试：默认 sort 为 `name`，来源组和组内 Skill 均按 locale 名称升序。
- [ ] 把初始值及 reset 值从 `coverage` 改为 `name`，给 `visibleSources` 增加来源名 comparator。
- [ ] 运行定向 Vitest，确认 GREEN。

### Task 4: Harness Icons And Tooltip

**Files:**
- Create: `frontend/src/assets/harness-logos/*.svg`
- Create: `frontend/src/features/assets/components/HarnessIcon.vue`
- Create: `frontend/src/features/assets/components/__tests__/HarnessIcon.spec.ts`
- Modify: `frontend/src/features/assets/components/SkillSourceGroup.vue`
- Modify: `frontend/src/features/assets/components/SkillHarnessPanel.vue`

- [ ] 复制五个 SVG，保持原始内容。
- [ ] 写失败测试：每个 Harness 映射正确图标；hover/focus 提示为“名称 · 状态”；`aria-label` 含状态。
- [ ] 实现 `HarnessIcon.vue`，用 props 接收 harness、state、label、size；Tooltip 支持 hover 与 focus-visible。
- [ ] 替换列表和详情文字缩写，保留 `data-state` 与现有 enabled/external 视觉语义。
- [ ] 运行组件测试、全量 unit、lint、typecheck、build。

### Task 5: Regression And Browser Check

**Files:**
- No production files unless verification finds a scoped defect.

- [ ] 运行 `go test ./...`。
- [ ] 运行 `npm run test:unit && npm run lint && npm run typecheck && npm run build`。
- [ ] 打开 review 页面，确认 `.system` 不存在、Caveman 显示四个可发现 Harness、名称排序、五个 SVG 和 Tooltip。

### Task 6: Candidate And Managed Presentation

**Files:**
- Modify: `frontend/src/features/assets/components/HarnessIcon.vue`
- Modify: `frontend/src/features/assets/components/SkillSourceGroup.vue`
- Modify: `frontend/src/features/assets/components/SkillDetailDialog.vue`
- Modify: `frontend/src/features/assets/components/SkillLocationsPanel.vue`
- Modify: related component tests and copy

- [x] 写失败测试：Candidate 不显示启用矩阵和 `0/5`，只显示 discovery evidence。
- [x] Candidate 列表显示实际发现 Harness 小图标和发现数量。
- [x] Candidate 详情隐藏 Harness 管理矩阵及预期绑定路径，只保留物理发现位置。
- [x] Harness 图标移除边框和背景；Managed 图标增大，未启用状态灰度显示。
- [x] 定向测试、全量测试、lint、typecheck、build 和真实页面检查通过。

### Task 7: Counts And Candidate Detail Corrections

- [x] 搜索 Input 禁用内部 focus border 和 shadow，只保留外层 focus ring。
- [x] 同时查询 managed/review，向状态切换项和侧栏提供真实数量。
- [x] 移除侧栏未接入数据模块的硬编码数字。
- [x] 将 detail API 的 `discoveryObservations` 映射到页面模型。
- [x] Candidate 详情新增只读 Harness discovery evidence。
- [x] `SKILL.md` 默认折叠并保留独立全屏入口。
- [x] Candidate Locations 聚合软链接目标，原始 discovery paths 默认折叠。
- [x] 组件测试、全量测试和真实浏览器状态验证通过。
