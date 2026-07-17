# Skill Marketplace MVP Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the Skill marketplace mock with a read-only MVP backed by `skills.sh`, immutable public GitHub source resolution, validated `SKILL.md` preview, and persistent cache fallback.

**Architecture:** Add a focused `internal/app/marketplace` package. `SkillsShAdapter` owns catalog HTTP and normalization; `GitHubResolver` owns public repository validation, immutable revision resolution, bounded archive parsing, exact Skill selection, and content hashing; `Service` composes those dependencies and cache. HTTP handlers expose only read operations. Vue Query owns remote state; presentational Vue components receive typed props and emit selection events.

**Tech Stack:** Go standard library, OpenAPI 3, Vue 3 Composition API with `<script setup lang="ts">`, TanStack Vue Query, Vitest, Go `httptest`, Playwright.

---

## Component Map

- `internal/app/marketplace/models.go`: catalog, page, resolved-source, document, cache, and error types.
- `internal/app/marketplace/skills_sh.go`: `skills.sh` popular/search adapter and upstream payload validation.
- `internal/app/marketplace/github.go`: GitHub metadata/commit/archive fetch, exact Skill resolution, bounded content validation, and stable hash.
- `internal/app/marketplace/cache.go`: atomic JSON cache keyed by operation and input, with freshness metadata.
- `internal/app/marketplace/service.go`: popular/search/detail orchestration, cache fallback, and source-status policy.
- `internal/httpserver/marketplace.go`: query validation, status mapping, and JSON transport.
- `api/openapi.yaml`: public marketplace read contracts.
- `frontend/src/features/marketplace/api.ts`: generated-type-backed HTTP calls.
- `frontend/src/features/marketplace/queries.ts`: Vue Query popular/search/detail orchestration.
- `frontend/src/features/marketplace/components/MarketplaceSkillList.vue`: loading, error, empty, and result list presentation.
- `frontend/src/features/marketplace/components/MarketplaceSkillsView.vue`: search/sort/layout/selection orchestration only.
- `frontend/src/features/marketplace/components/MarketplaceSkillDialog.vue`: resolved source evidence and escaped Markdown preview; no install action in MVP.

### Task 1: Catalog Models And skills.sh Adapter

**Files:**
- Create: `internal/app/marketplace/models.go`
- Create: `internal/app/marketplace/skills_sh.go`
- Test: `internal/app/marketplace/skills_sh_test.go`

- [ ] **Step 1: Write failing adapter tests**

Cover homepage `initialSkills` parsing, `/api/search` query escaping, invalid non-GitHub sources being dropped, two-character search minimum, stable item IDs, and HTTP/upstream payload errors.

- [ ] **Step 2: Verify RED**

Run: `go test ./internal/app/marketplace -run 'TestSkillsSh' -count=1`

Expected: compile failure because the package and adapter do not exist.

- [ ] **Step 3: Implement minimal models and adapter**

Define:

```go
type CatalogItem struct {
    ID, Name, Description, Repository, SkillID, CatalogURL string
    Installs int64
}

type CatalogPage struct {
    Items []CatalogItem
    NextOffset *int
    HasMore bool
    FetchedAt time.Time
    CacheStatus CacheStatus
}

type SkillsShAdapter struct {
    BaseURL string
    Client *http.Client
}
```

Use only `https://skills.sh` by default. Accept endpoint overrides only through constructor wiring for tests/development. Normalize repository strings before returning records.

- [ ] **Step 4: Verify GREEN**

Run: `go test ./internal/app/marketplace -run 'TestSkillsSh' -count=1`

Expected: PASS.

### Task 2: Immutable GitHub Skill Resolution

**Files:**
- Create: `internal/app/marketplace/github.go`
- Test: `internal/app/marketplace/github_test.go`

- [ ] **Step 1: Write failing resolver tests**

Use `httptest.Server` fixtures for repository metadata, commit resolution, and tar.gz archive download. Cover exact directory-name match, frontmatter-name fallback, ambiguous matches, missing `SKILL.md`, private/missing repository, archive traversal, symlink/special-file rejection, file-count and byte limits, immutable revision retention, and deterministic content hash.

- [ ] **Step 2: Verify RED**

Run: `go test ./internal/app/marketplace -run 'TestGitHub' -count=1`

Expected: compile failure because `GitHubResolver` does not exist.

- [ ] **Step 3: Implement bounded archive resolver**

Define:

```go
type ResolvedSkill struct {
    Repository, RepositoryURL, Revision, SourcePath, SourceURL, ContentHash string
    Document string
    Files []SkillFile
    TotalBytes int64
}
```

Resolve default branch to immutable commit before downloading. Read archive entries without extracting to disk. Reject non-regular members inside the selected Skill, path escape, duplicate/ambiguous candidates, oversize content, and malformed frontmatter. Hash sorted repository-relative file paths plus bytes.

- [ ] **Step 4: Verify GREEN**

Run: `go test ./internal/app/marketplace -run 'TestGitHub' -count=1`

Expected: PASS.

### Task 3: Persistent Cache And Marketplace Service

**Files:**
- Modify: `internal/platform/paths.go`
- Create: `internal/app/marketplace/cache.go`
- Create: `internal/app/marketplace/service.go`
- Test: `internal/app/marketplace/cache_test.go`
- Test: `internal/app/marketplace/service_test.go`

- [ ] **Step 1: Write failing cache/service tests**

Cover atomic cache writes, fresh cache reads, stale fallback after upstream failure, corrupt cache rejection, popular/search TTLs, detail keys including repository/revision/path/hash, and detail refusal when source resolution fails.

- [ ] **Step 2: Verify RED**

Run: `go test ./internal/app/marketplace -run 'Test(Cache|Service)' -count=1`

Expected: compile failure because cache/service do not exist.

- [ ] **Step 3: Implement cache and orchestration**

Add `MarketplaceCacheDir` under `Paths.DataDir`. Store versioned JSON envelopes through a temporary file and rename. `Service.Popular`, `Service.Search`, and `Service.Detail` return fresh results when possible and stale cached results with `cacheStatus=stale` only after upstream failure.

- [ ] **Step 4: Verify GREEN**

Run: `go test ./internal/app/marketplace -count=1`

Expected: PASS.

### Task 4: HTTP Routes And OpenAPI Contract

**Files:**
- Modify: `internal/httpserver/server.go`
- Create: `internal/httpserver/marketplace.go`
- Test: `internal/httpserver/marketplace_test.go`
- Modify: `internal/cli/root.go`
- Modify: `api/openapi.yaml`
- Modify generated: `internal/httpserver/openapi/types.gen.go`
- Modify generated: `frontend/src/api/generated.ts`

- [ ] **Step 1: Write failing handler tests**

Cover `GET /api/marketplace/skills/popular`, `GET /api/marketplace/skills/search?q=`, `GET /api/marketplace/skills/items/{itemId}`, short query `400`, unknown item `404`, upstream unavailable `503`, and cache metadata serialization.

- [ ] **Step 2: Verify RED**

Run: `go test ./internal/httpserver -run 'TestMarketplace' -count=1`

Expected: `404` instead of marketplace responses.

- [ ] **Step 3: Implement routes and composition**

Add a small `MarketplaceService` interface to the HTTP package. Wire the concrete service from CLI with a bounded `http.Client` and `MarketplaceCacheDir`. Keep existing constructor helpers working by passing `nil` marketplace service.

- [ ] **Step 4: Publish and generate OpenAPI types**

Add schemas for page, summary, detail, resolved source, file, cache status, trust level, resolution status, and scan status. Run: `npm run api:generate`.

- [ ] **Step 5: Verify GREEN**

Run: `go test ./api ./internal/httpserver ./internal/app/marketplace -count=1`

Expected: marketplace suites PASS. The pre-existing `update_without_upstream` full-suite failure remains outside this task.

### Task 5: Vue Query Data Layer

**Files:**
- Modify: `frontend/src/api/queryKeys.ts`
- Create: `frontend/src/features/marketplace/api.ts`
- Create: `frontend/src/features/marketplace/queries.ts`
- Modify: `frontend/src/features/marketplace/types.ts`
- Test: `frontend/src/features/marketplace/__tests__/queries.spec.ts`

- [ ] **Step 1: Write failing data-layer tests**

Cover popular vs search endpoint selection, query encoding, query keys containing the submitted search, disabled detail query without an ID, and typed error propagation.

- [ ] **Step 2: Verify RED**

Run: `npm run test:unit -- src/features/marketplace/__tests__/queries.spec.ts`

Expected: module-not-found failure.

- [ ] **Step 3: Implement API and queries**

Use generated OpenAPI component types. Keep submitted remote query separate from the live input so typing does not replace valid results until debounce submission. Do not add global Pinia state.

- [ ] **Step 4: Verify GREEN**

Run: `npm run test:unit -- src/features/marketplace/__tests__/queries.spec.ts`

Expected: PASS.

### Task 6: Replace Mock Marketplace UI

**Files:**
- Create: `frontend/src/features/marketplace/components/MarketplaceSkillList.vue`
- Modify: `frontend/src/features/marketplace/components/MarketplaceSkillsView.vue`
- Modify: `frontend/src/features/marketplace/components/MarketplaceSkillDialog.vue`
- Modify: `frontend/src/features/marketplace/components/MarketplaceControls.vue`
- Modify: `frontend/src/features/marketplace/i18n.ts`
- Delete: `frontend/src/features/marketplace/marketplaceMocks.ts`
- Test: `frontend/src/features/marketplace/components/__tests__/MarketplaceSkillsView.spec.ts`
- Modify test: `frontend/src/features/marketplace/components/__tests__/MarketplaceSkillDialog.spec.ts`

- [ ] **Step 1: Write failing component tests**

Cover loading skeleton, upstream error with retry, cached-time notice, popular results, debounced remote search, empty search results, detail loading, escaped raw Markdown, source links, immutable source facts, and absence of install controls in MVP.

- [ ] **Step 2: Verify RED**

Run: `npm run test:unit -- src/features/marketplace/components/__tests__/MarketplaceSkillsView.spec.ts src/features/marketplace/components/__tests__/MarketplaceSkillDialog.spec.ts`

Expected: failures because the current components consume mocks and expose install controls.

- [ ] **Step 3: Implement focused Vue components**

`MarketplaceSkillsView` owns live query, submitted query, layout, sort, and selection. `MarketplaceSkillList` renders state and emits `select`/`retry`. `MarketplaceSkillDialog` consumes detail query data, renders source evidence, and uses escaped interpolation or `<pre>` for Markdown. Remove source/verified filters that imply unsupported trust facts.

- [ ] **Step 4: Verify GREEN**

Run: `npm run test:unit -- src/features/marketplace/components/__tests__/MarketplaceSkillsView.spec.ts src/features/marketplace/components/__tests__/MarketplaceSkillDialog.spec.ts`

Expected: PASS.

### Task 7: Regression And Browser Verification

**Files:**
- Modify only files required by failures found in this feature.

- [ ] **Step 1: Run focused backend verification**

Run: `go test ./api ./internal/app/marketplace ./internal/httpserver -count=1`.

- [ ] **Step 2: Run frontend verification**

Run: `npm run test:unit && npm run typecheck && npm run lint && npm run build` in `frontend/`.

- [ ] **Step 3: Run full Go suite and compare baseline**

Run: `go test ./...`.

Expected: no new failures; if `update_without_upstream` still fails, report it as the approved pre-existing baseline failure.

- [ ] **Step 4: Start full stack and verify browser states**

Open the Skill marketplace at desktop and mobile widths. Verify popular loading, search, detail, source links, cache/upstream error state, no overlap, no console errors, and no install action. Capture screenshots for evidence.

- [ ] **Step 5: Self-review against requirements**

Check AC-SM-01 through AC-SM-06, AC-SM-08, AC-SM-11, AC-SM-12, AC-SM-13, and AC-SM-15. Mark install-only ACs as V1/P2 and confirm no premature install implementation shipped.
