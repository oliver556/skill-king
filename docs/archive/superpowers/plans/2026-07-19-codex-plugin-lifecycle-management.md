# Codex Plugin Lifecycle Management Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** Replace Plugin takeover with management of already-installed Codex Plugins: enable, disable, update, uninstall, inspect, and rescan.

> **Scope revision (2026-07-21):** Skill King does not provide a Plugin Marketplace, available-Plugin catalog, or new-Plugin install action. Existing install route, Plan kind, UI, copy, and tests are transitional cleanup work, not completed product scope.

**Architecture:** Codex CLI and `~/.codex/config.toml` remain the source of truth. Skill King discovers host state, creates reviewable Plans, invokes only supported host operations, rescans after apply, and records operations without copying Plugin packages or managing Codex cache files.

**Tech Stack:** Go 1.24, structured TOML, OpenAPI 3.1, Vue 3 Composition API, TanStack Query, Vitest, Playwright.

---

### Task 1: Lifecycle Domain And Discovery

**Files:**
- Modify: `internal/domain/plugin.go`
- Modify: `internal/app/plugins/models.go`
- Modify: `internal/app/plugins/discovery.go`
- Modify: `internal/app/plugins/service.go`
- Test: `internal/domain/plugin_test.go`
- Test: `internal/app/plugins/service_test.go`

- [x] Add orthogonal installation, enabled, update, and health states.
- [x] Make discovery return only installed, source-qualified Plugins.
- [x] Merge Marketplace source/version evidence into matching installed Plugins and ignore available-only entries.
- [x] Inspect components from the installed Codex runtime copy; use Marketplace source only for update evidence.
- [x] Remove takeover ownership classification and King package fields from Plugin API records.
- [x] Run `go test ./internal/domain ./internal/app/plugins`.

### Task 2: Native Codex Lifecycle Adapter

**Files:**
- Modify: `internal/pluginadapter/adapter.go`
- Modify: `internal/pluginadapter/codex.go`
- Modify: `internal/pluginadapter/codex_json.go`
- Create: `internal/pluginadapter/codex_config.go`
- Test: `internal/pluginadapter/codex_test.go`
- Test: `internal/pluginadapter/codex_config_test.go`

- [x] Add native add, remove, and enable-state operations to the adapter contract.
- [x] Parse `config.toml` structurally, lock it, back it up, and replace it atomically while retaining unrelated values.
- [x] Set only `[plugins."<selector>"].enabled` and reject untrusted selectors.
- [x] Reject Plugin mutations while Codex Desktop IPC is active so its in-memory state cannot overwrite Skill King changes.
- [x] Expose enable/disable capability for Codex.
- [x] Run `go test ./internal/pluginadapter`.

### Task 3: Lifecycle Plans And Apply

**Files:**
- Modify: `internal/domain/plan.go`
- Modify: `internal/app/plugins/planner.go`
- Modify: `internal/app/plugins/apply.go`
- Test: `internal/app/plugins/planner_test.go`
- Test: `internal/app/plugins/apply_test.go`

- [x] Replace takeover Plan kind with enable, disable, update, and uninstall kinds.
- [x] Build capability-driven Plans using the original discovered selector.
- [x] Apply only official CLI or config operations; never copy packages, create a King Marketplace, or write Codex cache paths.
- [x] Preserve enabled state across update and verify every result through a fresh discovery scan.
- [x] Record success and failure using existing Operation/Audit infrastructure.
- [x] Run `go test ./internal/app/plugins`.

### Task 4: API Contract

**Files:**
- Modify: `internal/httpserver/plugins.go`
- Modify: `internal/httpserver/plugins_test.go`
- Modify: `api/openapi.yaml`
- Regenerate: `internal/httpserver/openapi/types.gen.go`
- Regenerate: `frontend/src/api/generated.ts`
- Test: `api/contract_test.go`

- [x] Register enable, disable, update, and uninstall Plan routes.
- [x] Replace takeover schemas and mixed management state with lifecycle schemas.
- [x] Generate Go and TypeScript contract types.
- [x] Run `go test ./internal/httpserver ./api`.

### Task 5: Plugin Lifecycle UI

**Files:**
- Modify: `frontend/src/features/plugins/types.ts`
- Modify: `frontend/src/features/plugins/mappers.ts`
- Modify: `frontend/src/features/plugins/i18n.ts`
- Modify: `frontend/src/features/plugins/components/PluginEntityRow.vue`
- Modify: `frontend/src/features/plugins/components/PluginRegistrationChain.vue`
- Modify: `frontend/src/features/plugins/components/PluginOperationDialog.vue`
- Modify: `frontend/src/features/plugins/components/PluginDetailContent.vue`
- Modify: `frontend/src/features/plugins/pages/PluginsPage.vue`
- Test: `frontend/src/features/plugins/**/*.spec.ts`

- [x] Show installed Plugins grouped by Marketplace.
- [x] Show separate installed, enabled, update, and health signals.
- [x] Expose only capability-valid enable, disable, update, uninstall, and view actions.
- [x] Remove takeover wording, King ownership, canonical package, and selector migration UI.
- [x] Run `npm run test:unit --prefix frontend` and `npm run typecheck --prefix frontend`.

### Task 6: End-To-End Verification

**Files:**
- Modify: `frontend/e2e/plugin-workflows.spec.ts`

- [x] Run `go test ./...`.
- [x] Run `npm run lint --prefix frontend`.
- [x] Run `npm run build --prefix frontend`.
- [x] Start local development server and verify `/plugins` at desktop and mobile widths.
- [x] Run the Plugin Playwright workflow without mutating the user's real Codex Plugin state.
- [x] Confirm `git diff --check` and scan changed files for removed takeover terminology.

### Scope Revision Completion

- [x] Verify enable, disable, update, and uninstall against an isolated `CODEX_HOME` with `SKILL_KING_CODEX_INTEGRATION=1 go test ./internal/app/plugins -run CodexIntegration -v`.
- [x] Harden update failure recovery and record the actual restoration result.
- [x] Complete operation history, failure events, and actionable unsupported-operation reasons.
- [x] Remove Plugin Marketplace placeholder, Available/Install UI, install API/Plan support, and transitional tests/copy.
