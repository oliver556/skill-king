# Skill Vertical Slice Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver real Skill discovery, detail, adoption, binding, backup, apply, rescan, and audit for Codex, Claude Code, and Cursor without changing the approved UI.

**Architecture:** Go domain rules remain filesystem-independent. Harness adapters declare official direct and compatibility roots; the Skill application service scans and merges observations. Every write is produced by a persisted Plan and executed through lock, backup, atomic mutation, rescan, and SQLite audit. Vue consumes generated OpenAPI DTOs through TanStack Vue Query.

**Tech Stack:** Go 1.24, `net/http`, Cobra, JSON manifests, SQLite, OpenAPI 3.1, Vue 3, TypeScript, TanStack Vue Query, Vitest, Playwright.

---

### Task 1: Backfill backend baseline tests

**Files:**
- Create: `internal/platform/paths_test.go`
- Create: `internal/runtime/state_test.go`
- Create: `internal/runtime/port_test.go`
- Create: `internal/httpserver/server_test.go`
- Create when stable behavior is reachable: `internal/cli/root_test.go`

- [ ] Write tests for platform override and platform-default path construction.
- [ ] Write state round-trip, missing-state, malformed-state, and clear-state tests.
- [ ] Write preferred-port and occupied-port tests without fixed external ports.
- [ ] Test health, overview, unknown API, static asset, SPA fallback, and missing frontend responses with `httptest`.
- [ ] Run `go test ./...`; expected result: all Go packages pass and the covered packages no longer report `[no test files]`.

### Task 2: Align path decision documents

**Files:**
- Modify: `docs/architecture/project-structure.md`
- Modify: `docs/requirements/asset-binding-target-map.md`

- [ ] Replace shell home abbreviations with `$HOME`.
- [ ] Replace `<repo>` with `$REPO_ROOT` and `<workspace>` with `$OPENCLAW_WORKSPACE`.
- [ ] Expand build step 5 to reference the approved design and staged read/write sequence.
- [ ] Run `rg -n '~|<repo>|<workspace>' docs/architecture/project-structure.md docs/requirements/asset-binding-target-map.md`; expected result: no matches.

### Task 3: Define filesystem-independent Skill domain rules

**Files:**
- Create: `internal/domain/skill.go`
- Create: `internal/domain/skill_test.go`
- Create: `internal/domain/plan.go`
- Create: `internal/domain/operation.go`

- [ ] Write failing tests for workflow、management、availability 与 binding 三轴组合，确保 direct/indirect 不覆盖 conflict、drifted、plugin-provided 或 deferred。
- [ ] Run `go test ./internal/domain`; expected result: failure because domain types and reducer do not exist.
- [ ] Add `HarnessKind`, `Scope`, `LocationRelation`, `EntryType`, `WorkflowState`, `ManagementState`, `AvailabilityState`, `BindingState`, `PhysicalLocation`, `DiscoveryObservation`, `SkillBinding`, `SkillAsset`, `Plan`, `PlanAction`, and `Operation`.
- [ ] Implement deterministic reducer rules without filesystem imports.
- [ ] Run `go test ./internal/domain`; expected result: pass.

### Task 4: Resolve scan context and P0 Harness roots

**Files:**
- Modify: `internal/platform/paths.go`
- Modify: `internal/platform/paths_test.go`
- Create: `internal/harness/adapter.go`
- Create: `internal/harness/registry.go`
- Create: `internal/harness/registry_test.go`
- Create: `internal/harness/codex/skills.go`
- Create: `internal/harness/claude/skills.go`
- Create: `internal/harness/cursor/skills.go`

- [ ] Add failing tests proving USER roots use the injected home directory and REPO roots require an explicit validated project context.
- [ ] Add a failing test proving process CWD is ignored when no project context is supplied.
- [ ] Extend `platform.Paths` with `HomeDir`, `SharedSkillsDir`, `ManifestDir`, `BackupDir`, and `DatabaseFile`.
- [ ] Implement Harness root declarations exactly from the reference path document.
- [ ] Generate Codex root-to-CWD `.agents/skills` layers only when `$CWD` is inside `$REPO_ROOT`.
- [ ] Run `go test ./internal/platform ./internal/harness/...`; expected result: pass.

### Task 5: Implement Plugin ownership and read-only Skill scanner

**Files:**
- Create: `internal/store/plugin_ownership.go`
- Create: `internal/store/plugin_ownership_test.go`
- Create: `internal/app/skills/parser.go`
- Create: `internal/app/skills/parser_test.go`
- Create: `internal/app/skills/scanner.go`
- Create: `internal/app/skills/scanner_test.go`
- Add dependency: YAML frontmatter parser in `go.mod` and `go.sum`

- [ ] Write fixture-driven failing tests for valid and invalid `SKILL.md`, real directories, correct and foreign symlinks, broken links, duplicate compatibility roots, and inaccessible entries.
- [ ] Write failing tests where installed Plugin-owned Skill is not emitted as an independent candidate，而 catalog/cache 不能冒充已安装。
- [ ] Parse frontmatter into name, description, and version while retaining raw Markdown.
- [ ] Scan `<SK_DATA>/plugins/installations` as installed evidence；Codex/Claude cache 与 Marketplace 只产生 cached/catalog evidence；Cursor 未公开契约只产生诊断。
- [ ] Deduplicate by normalized real path while retaining every Harness observation.
- [ ] Return diagnostics per failed entry without failing the whole snapshot.
- [ ] Run `go test ./internal/app/skills ./internal/store`; expected result: pass.

### Task 6: Add Skill OpenAPI and read-only HTTP endpoints

**Files:**
- Modify: `api/openapi.yaml`
- Create: `internal/app/skills/service.go`
- Create: `internal/app/skills/service_test.go`
- Modify: `internal/httpserver/server.go`
- Create or modify: `internal/httpserver/skills_test.go`
- Create: `frontend/src/api/generated.ts` through the existing generation command

- [ ] Add schemas for project context, source group, Skill summary, Skill detail, location, binding, diagnostic, and scan response.
- [ ] Add `GET /skills`, `GET /skills/{id}`, and `POST /skills/scan`.
- [ ] Write failing `httptest` cases for managed/review filtering, detail not found, explicit project context, and invalid repo/CWD relation.
- [ ] Inject the Skill service into the HTTP router; handlers only decode, validate, and encode.
- [ ] Generate Go/TypeScript API types if the project generator exists; otherwise keep schema as contract and add a documented generation script before hand-written DTOs.
- [ ] Run `go test ./...` and `npm run typecheck --prefix frontend`; expected result: pass.

### Task 7: Replace Skill mock data with real queries

**Files:**
- Create: `frontend/src/features/assets/skills/api.ts`
- Create: `frontend/src/features/assets/skills/queries.ts`
- Create: `frontend/src/features/assets/skills/mappers.ts`
- Create: `frontend/src/features/assets/skills/__tests__/mappers.spec.ts`
- Modify: `frontend/src/features/assets/components/SkillWorkspace.vue`
- Modify: `frontend/src/features/assets/components/SkillHarnessPanel.vue`
- Modify: `frontend/src/features/assets/components/SkillLocationsPanel.vue`
- Modify: `frontend/src/features/assets/components/SkillDetailDialog.vue`
- Modify: focused existing component tests

- [ ] Write failing mapper tests for availability direct/indirect/none 与 binding conflict/drifted/plugin-provided/deferred 的组合。
- [ ] Add query keys and TanStack Vue Query list/detail/scan operations.
- [ ] Keep `SkillWorkspace` as orchestration; pass API models down through typed props.
- [ ] Remove path generation and `/Users/jamison` literals from location components.
- [ ] Use server loading, empty, and error state while preserving approved skeleton and layout.
- [ ] Delete `skillMocks.ts` only after no production import remains.
- [ ] Run `npm run test:unit`, `npm run lint`, and `npm run build` in `frontend`; expected result: pass.

### Task 8: Persist canonical inventory and build adoption Plans

**Files:**
- Create: `internal/store/manifest.go`
- Create: `internal/store/manifest_test.go`
- Create: `internal/store/atomic.go`
- Create: `internal/store/atomic_test.go`
- Create: `internal/app/skills/planner.go`
- Create: `internal/app/skills/planner_test.go`
- Modify: `api/openapi.yaml`
- Modify: Skill HTTP service and tests

- [ ] Write failing tests for deterministic manifest round-trip, atomic replacement, duplicate name conflicts, and stale scan hash rejection.
- [ ] Add adopt Plan generation without performing writes.
- [ ] Persist Plans with source hash, destination, actions, conflicts, and expiry metadata.
- [ ] Add `POST /skills/{id}/plans/adopt` and `GET /plans/{id}`.
- [ ] Verify Plan creation leaves both candidate and canonical directories unchanged.
- [ ] Run focused store/app/API tests; expected result: pass.

### Task 9: Implement backup, apply, rescan, and SQLite audit

**Files:**
- Create: `internal/store/backup.go`
- Create: `internal/store/backup_test.go`
- Create: `internal/store/audit.go`
- Create: `internal/store/audit_test.go`
- Create: `internal/app/skills/apply.go`
- Create: `internal/app/skills/apply_test.go`
- Modify: `api/openapi.yaml`
- Modify: Skill HTTP service and tests
- Add dependency: pure-Go SQLite driver in `go.mod` and `go.sum`

- [ ] Write failing tests for adopt copy, atomic canonical activation, bind symlink, idempotent same-source bind, conflict refusal, safe unbind, stale hash refusal, rollback after injected failure, and audit events.
- [ ] Acquire an operation lock before backup and mutation.
- [ ] Back up every affected existing path and manifest under the operation ID.
- [ ] Apply only actions present in the persisted Plan.
- [ ] Rescan before reporting success; on failure restore and audit the failure.
- [ ] Add bind/unbind Plan endpoints and `POST /plans/{id}/apply`.
- [ ] Run `go test ./...`; expected result: pass with filesystem tests isolated to temporary directories.

### Task 10: Connect Plan UI and verify the complete flow

**Files:**
- Create: `frontend/src/features/assets/skills/mutations.ts`
- Modify: existing Skill import/remove/detail dialogs
- Create or modify: focused Vitest tests
- Create: `tests/e2e/skill-vertical-slice.spec.ts` or the repository-standard Playwright location

- [ ] Replace mock import/enable/remove notifications with Plan preview and apply mutations.
- [ ] Keep dialog header/footer fixed and content scroll behavior unchanged.
- [ ] Invalidate Skill list, detail, and overview queries after successful apply.
- [ ] Add E2E fixtures under an isolated `SKILL_KING_DATA_DIR` and HOME.
- [ ] Verify scan -> detail -> adopt Plan -> apply -> bind Plan -> apply -> unbind without deleting canonical source.
- [ ] Run `go test ./...`, `npm run test:unit`, `npm run lint`, `npm run build`, and the focused Playwright suite.
- [ ] Review the full diff against the design, path reference, binding map, and frontend component standard.
