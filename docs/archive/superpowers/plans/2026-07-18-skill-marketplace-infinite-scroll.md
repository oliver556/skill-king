# Skill Marketplace Infinite Scroll Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Load all available skills.sh catalog results in 20-item batches through resilient infinite scrolling instead of stopping after the first page.

**Architecture:** Keep the existing `limit/offset/nextOffset/hasMore` HTTP contract. Use Vue Query infinite queries to own page state, flatten pages with stable item-ID deduplication, and isolate `IntersectionObserver` behavior in one composable. Cache the complete popular leaderboard snapshot in the adapter so changing offsets does not refetch the skills.sh homepage.

**Tech Stack:** Go, Vue 3 Composition API, TypeScript, TanStack Vue Query, Vitest.

---

### Task 1: Record Pagination Contract

**Files:**
- Modify: `docs/requirements/skill-marketplace.md`

- [x] Specify 20-item infinite-scroll batches using `nextOffset` and `hasMore`.
- [x] Require item-ID deduplication, retained content on errors, retry, and a manual load-more fallback.
- [x] Require popular-page offsets to share one cached leaderboard snapshot.
- [x] Add AC-SM-23 through AC-SM-25.

### Task 2: Prove Frontend Page Acquisition

**Files:**
- Modify: `frontend/src/features/marketplace/__tests__/queries.spec.ts`
- Modify: `frontend/src/features/marketplace/components/__tests__/MarketplaceSkillsView.spec.ts`

- [x] Add a failing API test requiring `offset` in popular and search requests.
- [x] Add a failing view integration test requiring `nextOffset` and stable item-ID deduplication.
- [x] Add failing view tests for automatic loading, manual fallback, retained items after a page error, and no request after `hasMore=false`.
- [x] Run focused Vitest tests and confirm each fails because pagination behavior is absent.

### Task 3: Implement Infinite Query And Sentinel

**Files:**
- Modify: `frontend/src/features/marketplace/api.ts`
- Modify: `frontend/src/features/marketplace/queries.ts`
- Create: `frontend/src/features/marketplace/composables/useInfiniteScrollSentinel.ts`
- Create: `frontend/src/features/marketplace/components/MarketplaceLoadMore.vue`
- Modify: `frontend/src/features/marketplace/components/MarketplaceSkillsView.vue`
- Modify: `frontend/src/features/marketplace/i18n.ts`

- [x] Pass `limit=20&offset=<pageParam>` from the API client.
- [x] Replace the single-page query with `useInfiniteQuery`; derive flattened unique items without mutating cached pages.
- [x] Observe a bottom sentinel with a 240px root margin and prevent concurrent next-page requests.
- [x] Render loading, retry, and manual load-more states while preserving loaded cards.
- [x] Run focused tests until green.

### Task 4: Cache Popular Leaderboard Snapshot

**Files:**
- Modify: `internal/app/marketplace/skills_sh.go`
- Modify: `internal/app/marketplace/skills_sh_test.go`

- [x] Add a failing test requesting two offsets and requiring only one skills.sh homepage request.
- [x] Add a mutex-protected one-hour complete leaderboard snapshot to `SkillsShAdapter`.
- [x] Slice each page from the snapshot, then hydrate only the requested page.
- [x] Run Marketplace Go tests and race detection until green.

### Task 5: Final Verification

**Files:**
- Verify all modified files.

- [x] Run `go test ./... -count=1`.
- [x] Run `go test -race ./internal/app/marketplace -count=1`.
- [x] Run frontend unit tests, typecheck, lint, and build.
- [x] Verify a real isolated browser flow grows the catalog from 20 to 40 to 60 items.
- [x] Run `git diff --check` and inspect the scoped diff.
