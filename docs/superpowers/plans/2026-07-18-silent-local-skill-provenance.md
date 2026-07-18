# Silent Local Skill Provenance Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Silently infer uniquely provable GitHub repositories for local unknown Skills, group repository siblings, and show repository owner avatars without asking users for source URLs.

**Architecture:** The Skill service publishes its complete local snapshot immediately, then runs an injected catalog matcher in the background. skills.sh results discover candidates. Exact content hashes produce immutable provenance. Version-drifted external copies may establish a repository-only anchor when a local file directly names that GitHub repository and the repository resolves the exact Skill path; siblings propagate only through one uniquely anchored repository. Repository-only matches never claim the current revision. The service atomically replaces the snapshot only after a complete batch and only while the original snapshot is still current. Managed copies retain historical Plugin and repository lineage while remaining detached.

**Tech Stack:** Go, Vue 3, TypeScript, Vitest, skills.sh HTTP API.

---

### Task 1: Define Verified Matcher Contract

**Files:**
- Create: `internal/app/skills/catalog_match.go`
- Create: `internal/app/skills/catalog_match_test.go`

- [x] Write failing tests proving a high-coverage mirror cannot win without a content match, identical mirrors remain unknown, and cancellation returns no partial batch.
- [ ] Run `go test ./internal/app/skills -run Catalog -count=1`; expect missing matcher symbols.
- [x] Add `ContentHash` to matcher input and return an error with the all-or-nothing result.
- [x] Re-run focused tests; PASS.

### Task 2: Integrate Matching Into Scan

**Files:**
- Modify: `internal/app/skills/service.go`
- Modify: `internal/app/skills/scanner.go`
- Modify: `internal/app/skills/merge.go`
- Test: `internal/app/skills/service_test.go`

- [ ] Write a failing service test with two `local_unknown` Skills and a fake matcher returning one repository; expect one source group and both Skills under it.
- [ ] Run the focused service test; expect separate local groups.
- [x] Inject `CatalogMatcher` through `ServiceOptions`; publish local scan before starting remote work.
- [x] Atomically apply a complete match batch only if the original snapshot is still current.
- [x] Keep catalog evidence detached from managed-upstream logic.
- [x] Re-run focused Skill service and merge tests; PASS.

### Task 3: Implement skills.sh Catalog Matcher

**Files:**
- Create: `internal/app/marketplace/catalog_matcher.go`
- Create: `internal/app/marketplace/catalog_matcher_test.go`
- Modify: `internal/app/marketplace/skills_sh.go`
- Modify: `internal/cli/root.go`

- [x] Search raw `/api/search` candidates without detail-page hydration.
- [x] Stage each exact Skill candidate through the cached GitHub resolver and compare stable content hashes.
- [x] Reject ambiguous mirrors and any input whose candidates cannot be fully verified.
- [x] Wire the verified matcher into Skill service construction.
- [x] Re-run focused marketplace and CLI tests; PASS.

### Task 4: Preserve Plugin Lineage On Independent Copy

**Files:**
- Modify: `internal/domain/skill.go`
- Modify: `internal/domain/plan.go`
- Modify: `internal/store/manifest.go`
- Modify: `internal/app/skills/planner.go`
- Modify: `internal/app/skills/apply.go`
- Modify: `internal/app/skills/merge.go`
- Modify: `internal/httpserver/skills.go`

- [x] Carry `originPluginId` from Plugin Component into copy Plan.
- [x] Persist Plugin ID, repository provenance, revision, source path, and base content hash in manifest.
- [x] Restore lineage during scan and expose it through summary/detail API.
- [x] Mark independent copies `managed` and `detached`.

### Task 5: Remove User Source Confirmation

**Files:**
- Modify: `api/openapi.yaml`
- Regenerate: `internal/httpserver/openapi/types.gen.go`
- Regenerate: `frontend/src/api/generated.ts`
- Modify: `internal/app/skills/planner.go`
- Modify: `internal/app/skills/apply.go`
- Modify: `internal/httpserver/skills.go`
- Modify: `frontend/src/features/assets/components/SkillWorkspace.vue`
- Modify: `frontend/src/features/assets/i18n.ts`
- Delete: `frontend/src/features/assets/components/SkillSourceConfirmDialog.vue`
- Delete: `frontend/src/features/assets/components/__tests__/SkillSourceConfirmDialog.spec.ts`
- Test: existing planner, apply, HTTP, plans, and workspace tests.

- [ ] Restore direct adopt behavior for unknown sources; no dialog and no URL field.
- [ ] Remove `exactSourceUrl` from API and generated types.
- [ ] Remove confirmed-source planner/apply branches and their tests.
- [ ] Run focused Go and frontend tests; expect PASS.

### Task 6: Requirements And Verification

**Files:**
- Modify: `docs/requirements/skill-marketplace.md`
- Delete: `docs/superpowers/plans/2026-07-18-confirm-local-skill-source.md`

- [ ] Document silent background inference, unique evidence requirement, repository grouping, avatar behavior, and display-only trust semantics.
- [ ] Run `go test ./...`.
- [ ] Run frontend unit tests, lint, and build using repository scripts.
- [ ] Run `git diff --check`.
- [ ] Inspect final diff; confirm no service process was started and unrelated user changes remain intact.
