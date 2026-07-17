# User Skill Management Boundary Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** Restrict Skill King discovery and new bindings to user-managed Skills while preserving canonical Skill editing and safe removal of legacy REPO bindings.

**Architecture:** Harness registry exposes USER discovery roots only. HTTP and planner boundaries reject project scans and new REPO bindings, while unbind resolves a legacy REPO target exclusively from an owned manifest entry. Edit, update, delete, canonical storage, and USER bindings remain unchanged.

**Tech Stack:** Go 1.24, net/http, OpenAPI/oapi-codegen, Vue 3 `<script setup>` with TypeScript, Vitest.

---

## File Map

- `internal/harness/registry.go`: return USER roots only; remove ADMIN and project root construction.
- `internal/harness/registry_test.go`: prove ADMIN and REPO roots are absent.
- `internal/app/skills/planner.go`: reject new REPO binds; resolve legacy REPO unbind from manifest ownership.
- `internal/app/skills/planner_test.go`: cover REPO bind rejection, legacy unbind, and unchanged Edit Plan behavior.
- `internal/domain/plan.go`: reject REPO marketplace binding targets.
- `internal/domain/plan_test.go`: cover USER-only marketplace targets.
- `api/openapi.yaml`: make scans USER-only; split bind and unbind request contracts.
- `internal/httpserver/skills.go`: decode USER bind and legacy unbind separately; scan with nil project context.
- `internal/httpserver/skills_test.go`: cover project scan rejection and bind/unbind scope rules.
- `internal/httpserver/openapi/types.gen.go`: generated from OpenAPI.
- `frontend/src/api/generated.ts`: generated from OpenAPI.
- `frontend/src/features/assets/skills/api.ts`: remove project scan argument.
- `frontend/src/features/assets/skills/queries.ts`: expose USER-only scan mutation.
- `frontend/src/features/assets/skills/types.ts`: remove scan project context model.
- `frontend/src/features/assets/skills/mappers.ts`: remove scan project context mapping.
- `frontend/src/features/assets/components/SkillWorkspace.vue`: stop attaching project context; preserve edit flow.
- `frontend/src/features/assets/components/SkillHarnessPanel.vue`: allow USER bind and legacy REPO unbind only.
- Related frontend unit tests: verify request payloads and emitted scopes.
- `docs/reference/skill-path-policy.md`: update current implementation status after code alignment.

### Task 1: USER-Only Discovery Roots

- [x] Add registry tests asserting Codex roots contain only `$HOME/.agents/skills` and `$HOME/.codex/skills`, never `/etc/codex/skills` or REPO roots.
- [x] Run `go test ./internal/harness -run 'TestRegistryP0UserAndAdminRoots|TestRegistryAddsEveryExplicitRepoLayer' -count=1` and confirm failure against current behavior.
- [x] Remove ADMIN and project root generation from `internal/harness/registry.go`; keep USER direct/shared/compatible roots unchanged.
- [x] Run `go test ./internal/harness ./internal/app/skills -count=1` and confirm pass.

### Task 2: New REPO Bind Rejection And Legacy Unbind

- [x] Add planner tests:
  - `PlanKindBind` with `ScopeRepo` returns `ErrInvalidBindingRequest`.
  - `PlanKindUnbind` with `ScopeRepo` succeeds only when one exact owned manifest binding exists.
  - Ambiguous or missing legacy binding returns a non-applicable error/conflict without deleting anything.
  - `PlanKindEdit` still targets `ManagedSkill.CanonicalPath` and has no project dependency.
- [x] Run targeted planner tests and confirm the new bind rejection and project-free unbind tests fail.
- [x] Add an early REPO bind guard in `resolveBindingPlanContext`.
- [x] Resolve REPO unbind target from `Manifest.Bindings` by exact harness, scope, and canonical source; do not derive a project path or require `ProjectContext`.
- [x] Change `SkillBindingTarget.Valid()` to accept only `ScopeUser`, preventing new marketplace REPO targets.
- [x] Run `go test ./internal/app/skills ./internal/domain -count=1` and confirm pass.

### Task 3: USER-Only Public Scan And Bind Contracts

- [x] Add HTTP tests:
  - `/skills/scan` rejects a `projectContext` property as unknown input.
  - bind accepts only `scope=user`.
  - bind rejects `scope=repo`.
  - unbind accepts `scope=repo` without `projectContext` for a manifest-owned legacy binding.
- [x] Run targeted HTTP tests and confirm failure.
- [x] Update OpenAPI:
  - `SkillScanRequest` has no `projectContext`.
  - `SkillScanResponse` has no `projectContext`.
  - bind uses `UserSkillScope` (`user` only).
  - unbind uses `WritableSkillScope` (`user`, `repo`) for cleanup compatibility.
  - binding requests no longer accept `projectContext`.
- [x] Run `npm run api:generate`; do not hand-edit generated files.
- [x] Update handler decoding and scan execution to match the generated contract.
- [x] Run `go test ./internal/httpserver ./api -count=1` and confirm pass.

### Task 4: Frontend Contract Cleanup

- [x] Update frontend tests so `scanSkills()` posts `{}` and no API accepts a project scan argument.
- [x] Update binding tests so normal bind always emits `scope=user`; existing `scope=repo` rows can emit unbind only.
- [x] Run targeted Vitest files and confirm failure.
- [x] Remove `ProjectContextDto`, `ProjectContextModel`, scan mapping, optional scan argument, and project-context request spreading.
- [x] Keep `SkillHarnessPanel` component boundary unchanged: props down, typed `bindingRequest` event up.
- [x] Run `npm run test:unit --prefix frontend -- --run` for affected tests, then `npm run typecheck --prefix frontend`.

### Task 5: Documentation And Full Verification

- [x] Update `docs/reference/skill-path-policy.md` current implementation differences: USER-only scan aligned, ADMIN root removed, new REPO binds blocked, legacy unbind retained.
- [x] Run `gofmt` on modified Go files.
- [x] Run `go test ./...`.
- [x] Run `npm run test:unit --prefix frontend`.
- [x] Run `npm run typecheck --prefix frontend`.
- [x] Run `npm run lint --prefix frontend`.
- [x] Run `git diff --check` and inspect `git diff` plus untracked files. Leave changes uncommitted because the user did not request a commit.
