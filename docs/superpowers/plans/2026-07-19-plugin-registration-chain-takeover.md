# Plugin Registration Chain Takeover Implementation Plan

> Superseded: Plugin takeover and Skill King Package ownership were removed from current requirements. This file remains only as implementation history.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make Codex Plugin takeover copy the exact installed cache package and expose the real Marketplace -> Codex -> Skill King registration chain in the management UI.

**Architecture:** Keep `sourcePath`, `runtimePath`, and `canonicalPath` as distinct evidence. Discovery inspects installed Plugins through `runtimePath`; planning copies that verified path into the canonical Package. A focused Vue component renders the chain from existing API fields, while the operation dialog displays the server-authored copy action.

**Tech Stack:** Go, Codex Plugin CLI adapter, OpenAPI-generated TypeScript, Vue 3 `<script setup lang="ts">`, Vitest, Vue Testing Library, Playwright.

---

### Task 1: Correct the takeover evidence contract

**Files:**
- Modify: `internal/app/plugins/service_test.go`
- Modify: `internal/app/plugins/planner_test.go`
- Modify: `internal/app/plugins/discovery.go`
- Modify: `internal/app/plugins/planner.go`

- [ ] Add a discovery test where `sourcePath` and `runtimePath` contain different package versions; assert manifest, components, and hash come from `runtimePath`.
- [ ] Add a test asserting a missing installed `runtimePath` produces `incomplete`/`drifted` and no takeover action.
- [ ] Add a planner assertion that both `plan.SourcePath` and the copy action use `plugin.RuntimePath`.
- [ ] Run `go test ./internal/app/plugins -run 'TestDiscover|TestTakeoverPlan'`; confirm the new assertions fail because discovery and planning still use `SourcePath`.
- [ ] Inspect installed Plugins using `RuntimePath`; retain `SourcePath` only for Marketplace provenance and updates.
- [ ] Build takeover Plans with `source := plugin.RuntimePath` and a copy action sourced from that same verified path.
- [ ] Re-run the focused Go tests and require PASS.

### Task 2: Render the registration chain

**Files:**
- Create: `frontend/src/features/plugins/components/PluginRegistrationChain.vue`
- Modify: `frontend/src/features/plugins/components/PluginDetailContent.vue`
- Modify: `frontend/src/features/plugins/components/__tests__/PluginDetailContent.spec.ts`
- Modify: `frontend/src/features/plugins/components/__tests__/PluginOperationDialog.spec.ts`
- Modify: `frontend/src/features/plugins/i18n.ts`

- [ ] Add a component test asserting four distinct labels: Marketplace package, Codex installed copy, Skill King managed package, and active registration.
- [ ] Add an unmanaged fixture assertion proving the Skill King managed-package step is absent.
- [ ] Change the takeover dialog fixture so its copy source is the Codex cache path; assert both source and canonical destination are visible.
- [ ] Run the two focused Vitest files; confirm the registration-chain assertions fail before implementation.
- [ ] Implement `PluginRegistrationChain.vue` as a presentational component with typed `plugin` prop and no local state.
- [ ] Replace the flat path rows in Overview with the chain; retain version and checksum as Package facts.
- [ ] Update copy so the takeover description explicitly says it copies the installed Codex package and re-registers through the Skill King Marketplace.
- [ ] Re-run focused frontend tests and require PASS.

### Task 3: Verify the real management effect

**Files:**
- Modify if required: `frontend/e2e/plugin-workflows.spec.ts`

- [ ] Run `go test ./internal/app/plugins ./internal/pluginadapter ./internal/httpserver`.
- [ ] Run `npm run test:unit --prefix frontend`.
- [ ] Run `npm run typecheck --prefix frontend`.
- [ ] Run `npm run lint --prefix frontend`.
- [ ] Run `npm run build --prefix frontend`.
- [ ] Open `/plugins`, inspect a real Plugin detail, and verify the Marketplace and Codex cache paths appear as separate ordered steps.
- [ ] Open takeover review for an adoptable Plugin and verify the copy action starts at `plugins/cache`, ends in the Skill King Package store, and uses official Codex registration actions.
- [ ] Capture desktop and 390px mobile screenshots; require no horizontal overflow and no console errors.
- [ ] Run `git diff --check`.

No commit step: the user explicitly requested implementation in the current worktree without automatic commits.
