# Managed Skill Editing and Updates Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 让 Skill King 已接管的独立 Skill 可安全编辑，并让 Marketplace、Git 和 Plugin 独立副本在保留本地修改时通过 Base/Local/Incoming 三方合并更新。

**Architecture:** 现有 canonical Skill 目录继续作为 Local。Asset manifest 保存上游和定制状态，内容寻址快照目录保存纯上游 Base；编辑和更新都先生成带 staging 目录的 Plan，再复用现有 Backup/Apply/Audit 管线原子替换 canonical 目录。来源适配器把 Git 仓库和 Plugin 独立副本统一解析为 Incoming，前端只编排 API 和展示编辑、更新、冲突状态。

**Tech Stack:** Go 1.24、`net/http`、现有 Plan/Apply/manifest/store、系统 Git `merge-file`、OpenAPI、Vue 3 Composition API、TanStack Vue Query、Vitest、Playwright。

---

## Component Map

- `internal/store/skill_snapshot.go`：保存和读取内容寻址 Base 快照，不理解业务状态。
- `internal/app/skills/merge_directory.go`：比较 Base/Local/Incoming，输出合并目录、文件变化和冲突。
- `internal/app/skills/upstream.go`：根据 provenance 获取 Git/Plugin Incoming 快照。
- `internal/app/skills/planner.go`：生成 edit、copy、update Plan 和 staging 目录。
- `internal/app/skills/apply.go`：验证 staging/hash，备份并应用新 Plan 类型，更新 manifest。
- `internal/httpserver/skills.go`：解析新请求并复用 Service/Plan 层。
- `SkillDocumentPanel.vue`：只负责只读/编辑 SKILL.md，props down、save/cancel events up。
- `SkillUpdateDialog.vue`：只负责更新 Plan、文件变化和冲突决策展示。
- `SkillDetailDialog.vue`：组合详情、编辑入口、更新状态和 Plugin copy 操作。
- `SkillWorkspace.vue`：持有 mutation 状态并执行 Plan 创建、审阅、Apply、刷新。

## Task 1: Persist Upstream And Customization State

**Files:**
- Modify: `internal/domain/skill.go`
- Modify: `internal/store/manifest.go`
- Modify: `internal/store/manifest_test.go`
- Modify: `internal/platform/paths.go`
- Modify: `internal/platform/paths_test.go`
- Create: `internal/store/skill_snapshot.go`
- Create: `internal/store/skill_snapshot_test.go`

- [ ] Add failing manifest tests for backward-compatible defaults, tracked/modified state validation, and Base hash persistence.
- [ ] Run `go test ./internal/store ./internal/platform` and confirm failures are caused by missing fields and snapshot store.
- [ ] Add `UpstreamState`, `CustomizationState`, `BaseContentHash`, and `UpstreamRevision` to managed/domain Skill models; add `<SK_DATA>/snapshots/skills` to platform paths.
- [ ] Implement a snapshot store that copies a validated Skill directory into a content-addressed immutable directory and rejects hash/path mismatches.
- [ ] Run `go test ./internal/store ./internal/platform` and confirm pass.

## Task 2: Build Deterministic Directory Three-Way Merge

**Files:**
- Create: `internal/app/skills/merge_directory.go`
- Create: `internal/app/skills/merge_directory_test.go`

- [ ] Add failing table tests for incoming-only changes, local-only changes, different-file changes, non-overlapping text edits, overlapping text conflicts, delete/modify conflicts, local/incoming additions, and binary conflicts.
- [ ] Run `go test ./internal/app/skills -run 'TestMergeSkillDirectories' -v` and confirm missing implementation failure.
- [ ] Implement directory inventory and conservative file rules; use `git merge-file -p` for text files changed by both sides so established diff3 behavior handles non-overlapping lines.
- [ ] Return ordered file changes with `added|modified|deleted|conflict` and never mutate Base, Local, or Incoming.
- [ ] Run focused tests and then `go test ./internal/app/skills`.

## Task 3: Add Edit, Plugin Copy, And Update Plans

**Files:**
- Modify: `internal/domain/plan.go`
- Modify: `internal/domain/plan_test.go`
- Modify: `internal/app/skills/planner.go`
- Modify: `internal/app/skills/planner_test.go`
- Create: `internal/app/skills/upstream.go`
- Create: `internal/app/skills/upstream_test.go`
- Modify: `internal/app/skills/service.go`

- [ ] Add failing planner tests proving candidates and Plugin Components cannot edit, managed Skills can stage valid SKILL.md edits, Plugin copy preserves provenance, and update plans retain Local on conflict.
- [ ] Add failing Git upstream tests using a temporary local repository and a nested `sourcePath`.
- [ ] Run focused tests and confirm expected failures.
- [ ] Add `edit`, `copy`, and `update` Plan kinds plus file-change/update metadata fields.
- [ ] Implement staging under the Plan directory, optimistic expected hash checks, frontmatter/name validation, Git Incoming fetch, and Base/Local/Incoming plan creation.
- [ ] Support update strategies `merge`, `accept_upstream`, and `keep_local_detach`; conflict plans return `canApply=false` without touching Local.
- [ ] Run focused planner/upstream tests and full `go test ./internal/app/skills`.

## Task 4: Apply New Plans Atomically

**Files:**
- Modify: `internal/app/skills/apply.go`
- Modify: `internal/app/skills/apply_test.go`
- Modify: `internal/cli/root.go`
- Modify: `internal/cli/root_test.go`

- [ ] Add failing Apply tests for edit replacement, Plugin copy, clean update, merged update, detach-only update, stale Local/staging rejection, Base persistence, manifest state, audit, and rollback.
- [ ] Run focused Apply tests and confirm missing-kind failures.
- [ ] Extend allowed backup roots for snapshots and plan staging.
- [ ] Validate each new action against manifest ownership and expected hashes; backup canonical, manifest, and Base before mutation.
- [ ] Atomically replace canonical content while preserving Harness symlinks; save pure Incoming as Base and update manifest hashes/states only after filesystem success.
- [ ] Run `go test ./internal/app/skills ./internal/cli`.

## Task 5: Publish OpenAPI And HTTP Contracts

**Files:**
- Modify: `api/openapi.yaml`
- Modify: `api/contract_test.go`
- Modify: `internal/httpserver/skills.go`
- Modify: `internal/httpserver/skills_test.go`
- Regenerate: `internal/httpserver/openapi/types.gen.go`
- Regenerate: `frontend/src/api/generated.ts`

- [ ] Add failing contract/handler tests for state fields and `POST /skills/{id}/plans/edit`, `/copy`, and `/update`.
- [ ] Run `go test ./api ./internal/httpserver` and confirm contract failures.
- [ ] Define request schemas, update strategy, file-change DTOs, and new Skill detail/summary state fields.
- [ ] Implement handlers using existing error envelope and status mapping; no filesystem logic in HTTP layer.
- [ ] Run `npm run api:generate`, format generated Go, then run API and handler tests.

## Task 6: Add Vue Editing And Update Review

**Files:**
- Modify: `frontend/src/features/assets/skills/types.ts`
- Modify: `frontend/src/features/assets/skills/mappers.ts`
- Modify: `frontend/src/features/assets/skills/plans.ts`
- Modify: `frontend/src/features/assets/skills/mutations.ts`
- Modify: `frontend/src/features/assets/components/SkillDocumentPanel.vue`
- Create: `frontend/src/features/assets/components/SkillUpdateDialog.vue`
- Modify: `frontend/src/features/assets/components/SkillDetailDialog.vue`
- Modify: `frontend/src/features/assets/components/SkillWorkspace.vue`
- Modify: `frontend/src/features/assets/i18n.ts`
- Modify: `frontend/src/features/assets/components/__tests__/SkillDetailDialog.spec.ts`
- Create: `frontend/src/features/assets/components/__tests__/SkillDocumentPanel.spec.ts`
- Create: `frontend/src/features/assets/components/__tests__/SkillUpdateDialog.spec.ts`
- Modify: `frontend/src/features/assets/components/__tests__/SkillWorkspace.spec.ts`
- Modify: `frontend/src/features/assets/skills/__tests__/plans.spec.ts`
- Modify: `frontend/src/features/assets/skills/__tests__/mutations.spec.ts`

- [ ] Add failing component tests: edit button only for managed Skill, editor preserves raw document, save emits raw content, Plugin Component offers copy not edit, tracked status can check updates, conflict dialog keeps detail usable.
- [ ] Add failing API/mutation tests for edit/copy/update plan requests and query invalidation.
- [ ] Run targeted Vitest specs and confirm failures.
- [ ] Implement typed API functions/mutations and map new state fields.
- [ ] Implement `SkillDocumentPanel` local editor with Save/Cancel controls; keep raw text in local reactive state and emit typed events.
- [ ] Implement `SkillUpdateDialog` for revisions, ordered file changes, conflicts, apply, accept upstream, and detach actions.
- [ ] Keep `SkillDetailDialog` as composition surface and `SkillWorkspace` as orchestration owner; refresh detail/list after Apply.
- [ ] Add Chinese and English copy; use Lucide icons, stable control dimensions, and existing dialog/button primitives.
- [ ] Run targeted tests, full unit tests, typecheck, lint, and production build.

## Task 7: End-To-End Verification

**Files:**
- Create: `frontend/e2e/managed-skill-editing-and-updates.spec.ts`
- Save screenshots under `output/playwright/`.

- [ ] Run `gofmt` on changed Go files.
- [ ] Run `go test ./...`.
- [ ] Run `npm run test:unit --prefix frontend`, `npm run lint --prefix frontend`, and `npm run build --prefix frontend`.
- [ ] Start the full stack on an unused local port with isolated Skill King data containing one managed tracked Skill and one Plugin Component.
- [ ] In browser, verify managed edit/save, candidate read-only state, Plugin copy action, clean update preview, conflict state, and unchanged current content after conflict.
- [ ] Capture desktop and mobile screenshots; check console errors, text clipping, overlapping controls, focus behavior, and dialog scroll.
- [ ] Re-read `docs/requirements/managed-skill-editing-and-updates.md` and map every AC-SU item to automated or browser evidence.
