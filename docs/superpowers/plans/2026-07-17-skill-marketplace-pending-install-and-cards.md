# Skill Marketplace Managed Install And Cards Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Match the approved Skill Manager-style marketplace presentation and make marketplace installation create a managed Skill without enabling any Harness.

**Architecture:** Enrich `skills.sh` catalog rows with detail-page descriptions and render GitHub owner avatars with a local fallback. Marketplace Apply writes a validated Skill directly into managed canonical inventory, saves its Base snapshot and marketplace identity, and creates zero Harness Bindings. Frontend installation remains one user command while Intent, Plan, Apply, rescan, rollback, and Audit stay backend concerns; success opens the managed local Skill detail.

**Tech Stack:** Go, OpenAPI, Vue 3 Composition API, TanStack Vue Query, Vitest.

---

## Component Map

- `internal/app/marketplace/skills_sh.go`: hydrate catalog descriptions from structured `skills.sh` detail metadata.
- `internal/store/manifest.go`: persist marketplace identity on managed inventory.
- `internal/app/skills/scanner.go` and `merge.go`: expose the installed Skill as managed and unavailable on every Harness until explicitly enabled.
- `internal/app/skills/marketplace_install.go` and `apply.go`: install directly as managed with a Base snapshot and zero Bindings.
- `internal/app/marketplace/install.go` and `service.go`: report the exact managed local state.
- `api/openapi.yaml`: remove frontend-selected install targets and return local workflow state.
- `MarketplaceSkillLogo.vue`: render GitHub owner avatar with deterministic fallback.
- `MarketplaceSkillList.vue`: own compact list and card layouts plus explicit Install/Open actions.
- `MarketplaceSkillsView.vue`: run hidden Intent -> Plan -> Apply pipeline and route to managed detail.

### Task 1: Lock Requirements And Catalog Metadata

- [x] Update `docs/requirements/skill-marketplace.md`: list/card fields, direct action, no Harness selection, managed result with zero Bindings.
- [x] Add adapter tests proving detail metadata descriptions hydrate popular/search items and failure leaves a non-empty fallback.
- [x] Implement bounded concurrent metadata hydration and cache the enriched page through the existing service cache.
- [x] Run `go test ./internal/app/marketplace -count=1`.

### Task 2: Managed Marketplace Install Lifecycle

- [x] Replace pending-candidate tests with managed marketplace identity validation.
- [x] Add scanner tests proving installed entries are `in_use`, `managed`, and unavailable on all Harnesses.
- [x] Change marketplace Plan tests to require one copy action into shared storage and zero Binding actions.
- [x] Change Apply tests to prove one managed Skill and no Binding is created; marketplace identity, Base snapshot, and audit survive rescan.
- [x] Keep read/adopt compatibility for legacy pending records, but ensure new installs never write pending state.
- [x] Implement minimal manifest, scanner, Plan, Apply, and lookup changes.
- [x] Run `go test ./internal/store ./internal/app/skills ./internal/app/marketplace -count=1` and focused race tests.

### Task 3: One-command API And UI

- [x] Update OpenAPI tests and schema: Plan request has no targets; catalog item returns `localSkillState`.
- [x] Regenerate Go and TypeScript contracts.
- [x] Add Vue RED tests for avatar, description, repository, install count, explicit Install/Open buttons, compact card/list layouts, and automatic install pipeline.
- [x] Implement `MarketplaceSkillLogo.vue` with `https://github.com/<owner>.png?size=80` plus `SK` fallback.
- [x] Rebuild `MarketplaceSkillList.vue` so card and list contain the same required information without nested buttons.
- [x] Remove `MarketplaceInstallDialog.vue`; make View execute Intent -> Plan -> Apply and route to `/assets?kind=skills&state=in-use&skillId=<id>`.
- [x] Keep detail Install as the same one-command flow.
- [x] Run focused Vitest, `typecheck`, and `lint`.

### Task 4: Verification

- [x] Run `go test ./... -count=1` and marketplace/skills race tests.
- [x] Run frontend unit tests, typecheck, lint, and production build.
- [x] Verify desktop and mobile screenshots: real avatars, descriptions, compact height, left install count, right action, no overlap.
- [x] Verify installation produces an exact managed local route and no Harness Binding.
- [ ] Commit only files owned by this correction.
