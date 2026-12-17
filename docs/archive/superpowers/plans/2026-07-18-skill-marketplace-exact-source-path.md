# Skill Marketplace Exact Source Path Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Install Marketplace Skills from the exact GitHub folder selected by `skills.sh`, including repositories containing duplicate Skill names.

**Architecture:** `SkillsShAdapter.FindItem` reads the item detail page and records a validated internal source-path hint derived from same-repository GitHub folder/file links. `GitHubResolver` uses that hint before name-based discovery and still pins the repository revision and validates the selected `SKILL.md`. Frontend installation errors remain visible at every scroll position.

**Tech Stack:** Go, `net/http`, `net/url`, Vue 3 Composition API, Vitest.

---

### Task 1: Resolve Exact skills.sh Folder

**Files:**
- Modify: `internal/app/marketplace/models.go`
- Modify: `internal/app/marketplace/skills_sh.go`
- Test: `internal/app/marketplace/skills_sh_test.go`

- [x] Add a failing adapter test whose detail page links into `.github/plugins/azure-skills/skills/azure-ai/references/...` and require:

```go
if item.SourcePathHint != ".github/plugins/azure-skills/skills/azure-ai" {
	t.Fatalf("SourcePathHint = %q", item.SourcePathHint)
}
```

- [x] Run `go test ./internal/app/marketplace -run TestSkillsShFindItemResolvesExactSourcePath -count=1`; expect failure because `SourcePathHint` is missing.
- [x] Add internal-only `SourcePathHint string \`json:"-"\`` to `CatalogItem`, parse same-repository GitHub `tree` links first and `blob` ancestors second, then hydrate the exact item in `FindItem`.
- [x] Reject external repositories, traversal segments, and multiple conflicting inferred paths.
- [x] Re-run focused adapter tests; expect pass.

### Task 2: Select Exact GitHub Directory

**Files:**
- Modify: `internal/app/marketplace/github.go`
- Test: `internal/app/marketplace/github_test.go`

- [x] Add a failing resolver test containing both `skills/azure-ai/SKILL.md` and `.github/plugins/azure-skills/skills/azure-ai/SKILL.md`, with `SourcePathHint` pointing to the plugin path.
- [x] Run `go test ./internal/app/marketplace -run TestGitHubResolverUsesExactSourcePathHint -count=1`; expect ambiguous-Skill failure.
- [x] Filter candidates by normalized exact `SourcePathHint` before basename/frontmatter fallback.
- [x] Validate the selected directory contains a regular `SKILL.md` whose declared name equals `SkillID`; invalid or missing hints fail closed.
- [x] Keep the existing ambiguous fallback test unchanged; no heuristic path guessing.
- [x] Re-run `go test ./internal/app/marketplace -count=1`; expect pass.

### Task 3: Keep Installation Failure Visible

**Files:**
- Modify: `frontend/src/features/marketplace/components/MarketplaceSkillsView.vue`
- Test: `frontend/src/features/marketplace/components/__tests__/MarketplaceSkillsView.spec.ts`

- [x] Change the existing failure test to require a fixed-position `role="alert"` and restored Install button.
- [x] Run focused Vitest; expect failure because the alert is currently in document flow.
- [x] Render the alert as a fixed bottom-right notification with responsive width and no layout shift.
- [x] Re-run focused Vitest; expect pass.

### Task 4: Verification And Requirements Record

**Files:**
- Modify: `docs/requirements/skill-marketplace.md`

- [x] Record that `skills.sh` exact folder evidence takes precedence over repository name discovery; ambiguous fallback remains rejected.
- [x] Run `go test ./... -count=1` and focused race tests.
- [x] Run frontend unit tests, typecheck, lint, and production build.
- [x] Use an isolated data directory to install real `azure-ai`; verify managed `in_use`, exact `.github/plugins/azure-skills/skills/azure-ai`, zero pending records, and zero Harness Bindings.
- [x] Verify Marketplace changes to “Open in Skills” and opens the exact local Skill detail.
