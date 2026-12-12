# Codex Plugin Management Implementation Plan

> **Superseded scope:** This plan predates the 2026-07-21 decision to manage only Plugins already installed in Codex. Plugin takeover, a Skill King Plugin Marketplace, available-Plugin discovery, and new-Plugin installation are no longer product scope. Use `2026-07-19-codex-plugin-lifecycle-management.md` and its remaining-work section for current execution.

> Superseded: this takeover-based plan is retained only as implementation history. Current requirements use host lifecycle management; see `docs/superpowers/specs/2026-07-19-codex-plugin-management-design.md`.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace Plugin mocks with a real Codex user-scope management flow covering discovery, detail, full takeover, managed update, uninstall, rollback, and responsive UI.

**Architecture:** Add a focused Codex Plugin CLI adapter, a Plugin application service, canonical Package/Installation stores, and schema-first HTTP endpoints. Reuse the existing PlanStore, Backup/Audit stores, runtime command runner, Vue Query, and current Plugin presentation components; Codex receives managed Plugins only through a Skill King local Marketplace and official `codex plugin` commands.

**Tech Stack:** Go 1.24, `net/http`, existing SQLite/file stores, OpenAPI, Vue 3 Composition API, TypeScript, TanStack Vue Query, Vitest, Playwright.

---

### Task 1: Plugin Domain And Storage Paths

**Files:**
- Create: `internal/domain/plugin.go`
- Modify: `internal/domain/plan.go`
- Modify: `internal/platform/paths.go`
- Test: `internal/domain/plugin_test.go`
- Test: `internal/platform/paths_test.go`

- [ ] **Step 1: Write failing domain and path tests**

Cover source-qualified IDs, management/health enums, Codex user Installation validation, Plugin Plan kinds, and `<SK_DATA>/plugins/.agents/plugins/marketplace.json` resolution.

```go
func TestPluginObservedIDIncludesMarketplace(t *testing.T) {
    got := domain.NewObservedPluginID("codex", "openai-curated", "github")
    if got != "codex:openai-curated:github" {
        t.Fatalf("got %q", got)
    }
}

func TestPluginInstallationRequiresCodexUserScope(t *testing.T) {
    installation := domain.PluginInstallation{
        ID: "plugin-installation-1", PluginID: "github", Harness: domain.HarnessCodex,
        Scope: domain.ScopeUser, InstallationRef: "github@skill-king",
    }
    if err := installation.Validate(); err != nil {
        t.Fatal(err)
    }
}
```

- [ ] **Step 2: Run tests and require RED**

Run: `go test ./internal/domain ./internal/platform -run 'TestPlugin|TestResolvePaths' -count=1`

Expected: FAIL because Plugin types and Marketplace path do not exist.

- [ ] **Step 3: Add minimal types and paths**

Define:

```go
type PluginManagementState string
const (
    PluginManagementManaged    PluginManagementState = "managed"
    PluginManagementAdoptable  PluginManagementState = "adoptable"
    PluginManagementSystem     PluginManagementState = "system"
    PluginManagementIncomplete PluginManagementState = "incomplete"
)

type PluginInstallation struct {
    ID, PluginID, InstalledVersion, MarketplaceID, InstallationRef string
    Harness HarnessKind
    Scope Scope
    RuntimePath, OwnershipManifest string
    RequiresRestart bool
}
```

Add `PlanKindPluginTakeover`, `PlanKindPluginUpdate`, `PlanKindPluginUninstall`, `PluginID`, and a typed `PluginPlanContext` to `domain.Plan`. Add `PluginMarketplaceFile` to `platform.Paths`.

- [ ] **Step 4: Run tests and format**

Run: `gofmt -w internal/domain/plugin.go internal/domain/plugin_test.go internal/domain/plan.go internal/platform/paths.go internal/platform/paths_test.go && go test ./internal/domain ./internal/platform -count=1`

Expected: PASS.

### Task 2: Canonical Package, Installation, And Marketplace Stores

**Files:**
- Create: `internal/store/plugin_package.go`
- Create: `internal/store/plugin_installation.go`
- Create: `internal/store/plugin_marketplace.go`
- Test: `internal/store/plugin_package_test.go`
- Test: `internal/store/plugin_installation_test.go`
- Test: `internal/store/plugin_marketplace_test.go`

- [ ] **Step 1: Write failing store tests**

Test immutable Package writes, duplicate same-hash idempotency, different-hash collision, atomic Installation JSON, sorted Marketplace entries, bounded relative `source.path`, and preservation of unrelated entries.

```go
func TestPluginMarketplaceStoreUpsertsBoundedPackage(t *testing.T) {
    store := NewPluginMarketplaceStore(filepath.Join(t.TempDir(), ".agents", "plugins", "marketplace.json"))
    err := store.Upsert(PluginMarketplaceEntry{Name: "github", Version: "1.0.0", SourcePath: "./packages/github/1.0.0"})
    if err != nil { t.Fatal(err) }
    catalog, err := store.Load()
    if err != nil { t.Fatal(err) }
    if catalog.Name != "skill-king" || len(catalog.Plugins) != 1 { t.Fatalf("%+v", catalog) }
}
```

- [ ] **Step 2: Run tests and require RED**

Run: `go test ./internal/store -run 'TestPlugin(Package|Installation|Marketplace)' -count=1`

Expected: FAIL because stores do not exist.

- [ ] **Step 3: Implement focused stores**

Use existing atomic file helpers. Reject absolute, `..`, symlink, and special-file package members. JSON collections serialize empty slices as `[]`.

- [ ] **Step 4: Run store tests**

Run: `gofmt -w internal/store/plugin_*.go && go test ./internal/store -run 'TestPlugin(Package|Installation|Marketplace)' -count=1`

Expected: PASS.

### Task 3: Codex Plugin CLI Adapter

**Files:**
- Create: `internal/pluginadapter/adapter.go`
- Create: `internal/pluginadapter/codex.go`
- Create: `internal/pluginadapter/codex_json.go`
- Test: `internal/pluginadapter/codex_test.go`
- Test data: `internal/pluginadapter/testdata/codex_plugin_list.json`
- Test data: `internal/pluginadapter/testdata/codex_marketplace_list.json`

- [ ] **Step 1: Write failing parser and command tests**

Assert exact argument arrays and normalize Marketplace, selector, version, installed/system state, source root, and runtime path.

```go
func TestCodexAddUsesOfficialSelector(t *testing.T) {
    runner := &recordingRunner{result: runtime.CommandResult{Stdout: `{"installed":true}`}}
    adapter := NewCodex(runner, "codex")
    if err := adapter.Add(context.Background(), "github@skill-king"); err != nil { t.Fatal(err) }
    assertArgs(t, runner.spec.Args, "plugin", "add", "github@skill-king", "--json")
}
```

- [ ] **Step 2: Run tests and require RED**

Run: `go test ./internal/pluginadapter -count=1`

Expected: FAIL because adapter package does not exist.

- [ ] **Step 3: Implement minimal Adapter**

Expose:

```go
type Adapter interface {
    Discover(context.Context) (Snapshot, error)
    EnsureMarketplace(context.Context, string) error
    Add(context.Context, string) error
    Remove(context.Context, string) error
    Capabilities() domain.PluginCapabilities
}
```

Use `domain.ToolCommandSpec`, argument arrays, bounded/redacted runner output, strict JSON parsing, and typed diagnostics. Do not invoke a shell.

- [ ] **Step 4: Run adapter tests**

Run: `gofmt -w internal/pluginadapter && go test ./internal/pluginadapter -count=1`

Expected: PASS.

### Task 4: Plugin Discovery And Application Service

**Files:**
- Create: `internal/app/plugins/service.go`
- Create: `internal/app/plugins/discovery.go`
- Create: `internal/app/plugins/models.go`
- Test: `internal/app/plugins/service_test.go`
- Modify: `internal/app/skills/plugin_ownership.go`
- Test: `internal/app/skills/plugin_ownership_test.go`

- [ ] **Step 1: Write failing classification tests**

Cover `managed`, `adoptable`, `system`, `incomplete`, cache-only evidence, same-name/different-Marketplace identity, broken Marketplace diagnostics, component ownership, and stable empty arrays.

```go
func TestDiscoverClassifiesInstalledRestorablePluginAsAdoptable(t *testing.T) {
    service := newTestService(installedPluginFixture("github@openai-curated"))
    snapshot, err := service.Scan(context.Background())
    if err != nil { t.Fatal(err) }
    if snapshot.Plugins[0].ManagementState != domain.PluginManagementAdoptable {
        t.Fatalf("%+v", snapshot.Plugins[0])
    }
}
```

- [ ] **Step 2: Run tests and require RED**

Run: `go test ./internal/app/plugins ./internal/app/skills -run 'TestDiscover|TestPluginOwnership' -count=1`

Expected: FAIL because Plugin service does not exist or classification is absent.

- [ ] **Step 3: Implement discovery composition**

Combine official CLI state, Marketplace metadata, cache/package evidence, and Skill King Installation manifests. CLI state decides installed; cache-only stays cached. Feed the resulting ownership snapshot into the existing Skill scanner.

- [ ] **Step 4: Run discovery tests**

Run: `gofmt -w internal/app/plugins internal/app/skills/plugin_ownership.go internal/app/skills/plugin_ownership_test.go && go test ./internal/app/plugins ./internal/app/skills -run 'TestDiscover|TestPluginOwnership' -count=1`

Expected: PASS.

### Task 5: Plugin Plans, Apply, Rollback, Update, And Uninstall

**Files:**
- Create: `internal/app/plugins/planner.go`
- Create: `internal/app/plugins/apply.go`
- Create: `internal/app/plugins/package_copy.go`
- Test: `internal/app/plugins/planner_test.go`
- Test: `internal/app/plugins/apply_test.go`
- Modify: `internal/store/plan_store.go`
- Modify: `internal/domain/operation.go`

- [ ] **Step 1: Write failing planner tests**

Assert stale-hash refusal, system refusal, immutable target, local Marketplace action, official add/remove actions, restart risk, and no cache-write action.

```go
func TestTakeoverPlanUsesOfficialCodexActions(t *testing.T) {
    plan, err := planner.Takeover(adoptablePlugin(), "sha256:expected")
    if err != nil { t.Fatal(err) }
    assertActionKinds(t, plan, "copy_plugin_package", "upsert_plugin_marketplace", "codex_plugin_add", "verify_plugin_installation")
    assertNoActionKind(t, plan, "write_codex_cache")
}
```

- [ ] **Step 2: Run planner tests and require RED**

Run: `go test ./internal/app/plugins -run 'Test(Takeover|Update|Uninstall)Plan' -count=1`

Expected: FAIL because planner is absent.

- [ ] **Step 3: Implement minimal planners**

Create server-side Plan context containing original selector, original Package backup reference, expected hash, target version, canonical path, and rollback actions. Save through existing `PlanStore`.

- [ ] **Step 4: Run planner tests**

Run: `gofmt -w internal/app/plugins/planner.go internal/app/plugins/planner_test.go internal/domain && go test ./internal/app/plugins -run 'Test(Takeover|Update|Uninstall)Plan' -count=1`

Expected: PASS.

- [ ] **Step 5: Write failing Apply tests**

Cover add-before-remove, remove-before-add fallback, original reinstall after injected add failure, update rollback, uninstall verification, retained Package versions, audit events, and per-Plugin locking.

- [ ] **Step 6: Run Apply tests and require RED**

Run: `go test ./internal/app/plugins -run 'TestApply' -count=1`

Expected: FAIL because executor is absent.

- [ ] **Step 7: Implement Apply transaction**

Use official Adapter methods only. Write Package and Marketplace before Codex mutation, verify through `Discover`, persist Installation last, and restore original selector through a temporary rollback Marketplace when required.

- [ ] **Step 8: Run Apply tests**

Run: `gofmt -w internal/app/plugins && go test ./internal/app/plugins -count=1`

Expected: PASS.

### Task 6: OpenAPI, HTTP Routes, And Composition

**Files:**
- Modify: `api/openapi.yaml`
- Generate: `internal/httpserver/openapi/types.gen.go`
- Generate: `frontend/src/api/generated.ts`
- Create: `internal/httpserver/plugins.go`
- Test: `internal/httpserver/plugins_test.go`
- Modify: `internal/httpserver/server.go`
- Modify: `internal/cli/root.go`
- Modify: `frontend/src/api/queryKeys.ts`

- [ ] **Step 1: Write failing HTTP contract tests**

Test list, scan, detail, takeover/update/uninstall Plan creation, service unavailable, unknown Plugin, stale hash, system refusal, and Plan Apply dispatch.

```go
func TestPluginListRouteReturnsRealSummary(t *testing.T) {
    request := httptest.NewRequest(http.MethodGet, "/api/plugins", nil)
    response := httptest.NewRecorder()
    NewRouterWithAllServices("", nil, nil, nil, nil, nil, fakePluginService()).ServeHTTP(response, request)
    if response.Code != http.StatusOK { t.Fatalf("%d %s", response.Code, response.Body.String()) }
}
```

- [ ] **Step 2: Run contract tests and require RED**

Run: `go test ./internal/httpserver -run 'TestPlugin' -count=1`

Expected: FAIL because Plugin routes and service wiring are absent.

- [ ] **Step 3: Add schemas and thin handlers**

Add `PluginSummary`, `PluginDetail`, `PluginComponent`, `PluginInstallation`, `PluginCapability`, `PluginScan`, and Plugin Plan request/response schemas. Handlers delegate to `internal/app/plugins` and use existing error envelopes.

- [ ] **Step 4: Generate API types**

Run: `go generate ./internal/httpserver/openapi && npm run api:generate --prefix frontend`

Expected: generated Go and TypeScript types include Plugin endpoints.

- [ ] **Step 5: Wire service composition**

Construct Plugin stores, Codex Adapter, Plugin service, and shared PlanStore/AuditStore in `internal/cli/root.go`. Extend router config without changing unrelated service behavior.

- [ ] **Step 6: Run backend contract tests**

Run: `gofmt -w internal/httpserver internal/cli/root.go && go test ./internal/httpserver ./internal/cli -count=1`

Expected: PASS.

### Task 7: Vue Data Layer And Real Plugin List

**Component map:**

- `PluginsPage.vue`: route/query composition only.
- `PluginEntityList.vue`: stable list and empty/error presentation.
- `PluginOperationDialog.vue`: Plan review and Apply command; props down, typed events up.
- `api.ts`: HTTP transport only.
- `queries.ts`: Vue Query server state and invalidation.
- `mappers.ts`: generated DTO to UI model mapping.

**Files:**
- Create: `frontend/src/features/plugins/api.ts`
- Create: `frontend/src/features/plugins/queries.ts`
- Create: `frontend/src/features/plugins/mappers.ts`
- Modify: `frontend/src/features/plugins/types.ts`
- Modify: `frontend/src/features/plugins/pages/PluginsPage.vue`
- Modify: `frontend/src/features/plugins/components/PluginEntityList.vue`
- Modify: `frontend/src/features/plugins/components/PluginOperationDialog.vue`
- Modify: `frontend/src/features/plugins/i18n.ts`
- Test: `frontend/src/features/plugins/__tests__/queries.spec.ts`
- Test: `frontend/src/features/plugins/__tests__/mappers.spec.ts`
- Test: `frontend/src/features/plugins/components/__tests__/PluginEntityList.spec.ts`

- [ ] **Step 1: Write failing data and list tests**

Assert managed/detected mapping, server-provided capabilities, system read-only actions, no fake canonical path, loading/error/empty states, and hidden folder-import/Marketplace controls.

```ts
it("keeps system plugins read-only", () => {
  const model = mapPluginSummary(systemPluginDto());
  expect(model.actions).toEqual(["view"]);
  expect(model.canonicalPath).toBeUndefined();
});
```

- [ ] **Step 2: Run frontend tests and require RED**

Run: `npm run test:unit --prefix frontend -- src/features/plugins/__tests__/mappers.spec.ts src/features/plugins/components/__tests__/PluginEntityList.spec.ts`

Expected: FAIL because real data modules and states are absent.

- [ ] **Step 3: Implement data layer and list orchestration**

Use `<script setup lang="ts">`, TanStack Vue Query, minimal `shallowRef` local dialog state, pure `computed` derivations, typed props/emits, and no watcher-assigned derived state. Delete list-page imports of `pluginMocks.ts`.

- [ ] **Step 4: Run focused frontend tests and typecheck**

Run: `npm run test:unit --prefix frontend -- src/features/plugins && npm run typecheck --prefix frontend`

Expected: PASS.

### Task 8: Real Plugin Detail And Mutations

**Files:**
- Modify: `frontend/src/features/plugins/pages/PluginDetailPage.vue`
- Modify: `frontend/src/features/plugins/components/PluginDetailContent.vue`
- Modify: `frontend/src/features/plugins/components/PluginOverviewPanel.vue`
- Modify: `frontend/src/features/plugins/components/PluginComponentsDetailPanel.vue`
- Modify: `frontend/src/features/plugins/components/PluginTargetsDetailPanel.vue`
- Modify: `frontend/src/features/plugins/components/PluginVersionsPanel.vue`
- Modify: `frontend/src/features/plugins/components/PluginOperationsPanel.vue`
- Modify: `frontend/src/features/plugins/components/PluginUninstallDialog.vue`
- Test: `frontend/src/features/plugins/components/__tests__/PluginDetailContent.spec.ts`
- Test: `frontend/src/features/plugins/components/__tests__/PluginOperationDialog.spec.ts`
- Test: `frontend/e2e/plugin-workflows.spec.ts`

- [ ] **Step 1: Write failing detail and mutation tests**

Cover real Package/Installation panels, takeover Plan review, managed update, uninstall, restart-required result, failed rollback, server capability gating, query invalidation, and not-found state.

- [ ] **Step 2: Run tests and require RED**

Run: `npm run test:unit --prefix frontend -- src/features/plugins/components/__tests__/PluginDetailContent.spec.ts src/features/plugins/components/__tests__/PluginOperationDialog.spec.ts`

Expected: FAIL because detail still uses mocks and dialogs emit mock success.

- [ ] **Step 3: Implement thin detail composition**

`PluginDetailPage.vue` owns route ID and Query/Mutation orchestration. Panels remain presentational. Dialogs receive typed Plan data and emit only `apply`/`close`; they never mutate server state directly.

- [ ] **Step 4: Run Plugin frontend tests**

Run: `npm run test:unit --prefix frontend -- src/features/plugins && npm run typecheck --prefix frontend`

Expected: PASS.

### Task 9: Full Verification And Documentation

**Files:**
- Modify: `docs/reference/harness-official-configuration-paths.md` only if implementation reveals a verified contract correction.
- Modify: `docs/reference/ai-tool-management-acceptance.md` or create a focused Plugin acceptance record if needed.

- [ ] **Step 1: Run backend suites**

Run: `go test ./internal/domain ./internal/platform ./internal/store ./internal/pluginadapter ./internal/app/plugins ./internal/app/skills ./internal/httpserver ./internal/cli -count=1`

Expected: PASS.

- [ ] **Step 2: Run race-sensitive Plugin suites**

Run: `go test -race ./internal/pluginadapter ./internal/app/plugins ./internal/httpserver -count=1`

Expected: PASS.

- [ ] **Step 3: Run frontend suites**

Run: `npm run test:unit --prefix frontend -- src/features/plugins && npm run typecheck --prefix frontend && npm run lint --prefix frontend && npm run build --prefix frontend`

Expected: PASS with zero warnings.

- [ ] **Step 4: Run isolated Codex integration fixture**

Use a temporary `CODEX_HOME` and a local test Marketplace. Verify discovery, takeover, restart state, managed update reinstall, uninstall, and rollback without touching the user's real Codex installation.

- [ ] **Step 5: Run browser verification**

Start the local app with isolated Skill King data and Codex fixture. Verify desktop and mobile Plugin list/detail/takeover/update/uninstall/error states, no overflow, and no console errors.

- [ ] **Step 6: Review final diff against design acceptance criteria**

Run: `git diff --check && git status --short`

Expected: no whitespace errors; only intended Plugin implementation files plus pre-existing unrelated user changes.
