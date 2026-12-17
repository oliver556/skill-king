# Skill Marketplace Installation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add reviewed, atomic installation of validated `skills.sh` Skills into Skill King's canonical store, create selected Harness Bindings, expose exact installed state, and open installed Skills locally.

**Architecture:** Keep catalog and immutable GitHub resolution in `internal/app/marketplace`; add in-memory expiring install intents and a narrow planner/validator bridge into `internal/app/skills`. Extend the existing Plan/Apply pipeline with one `marketplace_install` Plan kind that owns canonical write, manifest identity, multiple Binding creation, backup, rollback, rescan, and audit. Vue Query composes marketplace responses with installation mutations; marketplace UI reviews source and targets before creating and applying the Plan.

**Tech Stack:** Go standard library, existing Skill Plan/Apply and Harness registry, OpenAPI 3 code generation, Vue 3 Composition API with `<script setup lang="ts">`, TanStack Vue Query, Vitest, Go `httptest`, Playwright.

---

## Component Map

- `docs/requirements/skill-marketplace.md`: move reviewed installation into active V1 scope and replace obsolete `AC-SM-15`.
- `internal/domain/plan.go`: marketplace identity, multiple install targets, and `marketplace_install` Plan kind.
- `internal/store/manifest.go`: optional marketplace identity on managed Skills.
- `internal/app/marketplace/github.go`: materialize only the already validated Skill directory into controlled staging.
- `internal/app/marketplace/intents.go`: random, server-side, 15-minute install intents.
- `internal/app/marketplace/install.go`: fresh source revalidation, installed lookup, eligible targets, Plan bridge, and Apply validator.
- `internal/app/skills/marketplace_install.go`: construct a reviewable install Plan from staged content.
- `internal/app/skills/apply.go`: validate and atomically apply canonical content plus all requested Bindings.
- `internal/httpserver/marketplace.go`: install-intent and install-plan endpoints with precise error mapping.
- `api/openapi.yaml`: public installation, installed-state, and Plan contract.
- `frontend/src/features/marketplace/api.ts`: install-intent and Plan requests.
- `frontend/src/features/marketplace/queries.ts`: installed-state queries and mutation invalidation.
- `frontend/src/features/marketplace/components/MarketplaceInstallDialog.vue`: target selection, Plan review, and Apply.
- `frontend/src/features/marketplace/components/MarketplaceSkillDialog.vue`: install/open command and corrected links.
- `frontend/src/features/assets/pages/AssetsPage.vue` and `SkillWorkspace.vue`: route-driven local Skill detail opening.

### Task 1: Activate Installation Requirements

**Files:**
- Modify: `docs/requirements/skill-marketplace.md`

- [ ] **Step 1: Replace contradictory scope text**

Change the installation heading from `V1 / P2` to active `V1`. Remove `在 MVP 阶段实现商城安装、更新或卸载` from non-goals and retain update/uninstall as non-goals:

```markdown
- 商城内更新或卸载；安装后的管理继续进入本地 Skill 管理。
```

Replace `AC-SM-15` with:

```markdown
- AC-SM-15：V1 提供安装入口；安装必须创建短期服务端 Intent，并经过 Plan 审查后才可 Apply，禁止浏览器请求直接写入 Harness。
- AC-SM-16：商城默认按安装量降序，可切换 `skills.sh` 原始相关度顺序和名称排序；安装量统一使用 `K` / `M`。
- AC-SM-17：精确匹配已安装来源时显示“在 Skill 中打开”，并跳转本地 Skill 详情；禁止仅按名称判断已安装。
```

- [ ] **Step 2: Verify requirement consistency**

Run:

```bash
rg -n 'V1 / P2|MVP.*安装|AC-SM-15|AC-SM-16|AC-SM-17' docs/requirements/skill-marketplace.md
```

Expected: no obsolete `V1 / P2` or MVP install prohibition; exactly one each of `AC-SM-15` through `AC-SM-17`.

- [ ] **Step 3: Commit**

```bash
git add docs/requirements/skill-marketplace.md
git commit -m "docs(marketplace): activate Skill installation"
```

### Task 2: Add Marketplace Identity To Plans And Manifest

**Files:**
- Modify: `internal/domain/plan.go`
- Modify: `internal/domain/plan_test.go`
- Modify: `internal/store/manifest.go`
- Modify: `internal/store/manifest_test.go`

- [ ] **Step 1: Write failing domain and manifest tests**

Add tests proving Plan JSON/hash data and manifest round-trips preserve exact identity and ordered targets, while old manifests without identity still load:

```go
identity := domain.MarketplaceIdentity{
	CatalogSource: "skills.sh",
	CatalogItemID: "skillssh:acme/skills:reviewer",
	Repository:    "acme/skills",
	Revision:      strings.Repeat("a", 40),
	SourcePath:    "skills/reviewer",
	ContentHash:   "sha256:" + strings.Repeat("b", 64),
}
targets := []domain.SkillBindingTarget{
	{Harness: domain.HarnessCodex, Scope: domain.ScopeUser},
	{Harness: domain.HarnessClaudeCode, Scope: domain.ScopeUser},
}
```

Assert `ManagedSkill.Marketplace == &identity` after save/load. Assert duplicate target pairs and empty identity fields fail validation.

- [ ] **Step 2: Verify RED**

Run:

```bash
go test ./internal/domain ./internal/store -run 'Test.*Marketplace' -count=1
```

Expected: compile failure because `MarketplaceIdentity` and `SkillBindingTarget` do not exist.

- [ ] **Step 3: Add minimal domain types**

Add to `internal/domain/plan.go`:

```go
const PlanKindMarketplaceInstall PlanKind = "marketplace_install"

type MarketplaceIdentity struct {
	CatalogSource string `json:"catalogSource"`
	CatalogItemID string `json:"catalogItemId"`
	Repository    string `json:"repository"`
	Revision      string `json:"revision"`
	SourcePath    string `json:"sourcePath"`
	ContentHash   string `json:"contentHash"`
}

type SkillBindingTarget struct {
	Harness HarnessKind `json:"harness"`
	Scope   Scope       `json:"scope"`
}
```

Add optional fields to `domain.Plan`:

```go
Marketplace    *MarketplaceIdentity `json:"marketplace,omitempty"`
BindingTargets []SkillBindingTarget `json:"bindingTargets,omitempty"`
```

Add to `store.ManagedSkill`:

```go
Marketplace *domain.MarketplaceIdentity `json:"marketplace,omitempty"`
```

Validate all marketplace fields, `skills.sh` catalog source, immutable 40/64-character Git revision accepted by the resolver, `sha256:` content hash, and unique `(harness, scope)` targets. Keep `AssetManifestSchemaVersion = 1` because fields are optional and backward compatible.

- [ ] **Step 4: Verify GREEN**

Run:

```bash
go test ./internal/domain ./internal/store -count=1
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/domain/plan.go internal/domain/plan_test.go internal/store/manifest.go internal/store/manifest_test.go
git commit -m "feat(skills): persist marketplace identity"
```

### Task 3: Materialize Validated Source And Create Install Intents

**Files:**
- Create: `internal/app/marketplace/intents.go`
- Create: `internal/app/marketplace/intents_test.go`
- Modify: `internal/app/marketplace/github.go`
- Modify: `internal/app/marketplace/github_test.go`
- Modify: `internal/app/marketplace/models.go`

- [ ] **Step 1: Write failing intent tests**

Use a fixed clock and deterministic random reader. Cover create/load, 15-minute expiry, unknown ID, one-time invalidation after source mismatch, process-local storage, and concurrent access:

```go
store := NewIntentStore(IntentStoreOptions{
	Now: func() time.Time { return now },
	Random: bytes.NewReader(bytes.Repeat([]byte{0x42}, 64)),
})
intent, err := store.Create(domain.MarketplaceIdentity{
	CatalogSource: "skills.sh",
	CatalogItemID: "skillssh:acme/skills:reviewer",
	Repository: "acme/skills",
	Revision: strings.Repeat("a", 40),
	SourcePath: "skills/reviewer",
	ContentHash: "sha256:" + strings.Repeat("b", 64),
})
```

Assert `ExpiresAt == now.Add(15*time.Minute)` and `Load` returns `ErrInstallIntentExpired` at expiry.

- [ ] **Step 2: Write failing staging tests**

Extend GitHub fixtures to call:

```go
resolved, stagedPath, err := resolver.Stage(ctx, item, t.TempDir())
```

Assert staging contains only selected Skill files, preserves bytes, rejects symlink/special/path-escape members, and `hashStagedMarketplaceSkill(stagedPath) == resolved.ContentHash`. Do not write any unselected repository file. Marketplace identity keeps the `sha256:` catalog artifact hash; the existing Skill parser separately computes canonical inventory hash for `Plan.ExpectedContentHash`.

- [ ] **Step 3: Verify RED**

Run:

```bash
go test ./internal/app/marketplace -run 'Test(Intent|GitHub.*Stage)' -count=1
```

Expected: compile failure because intent and staging APIs do not exist.

- [ ] **Step 4: Implement intent store**

Define:

```go
var (
	ErrInstallIntentNotFound = errors.New("install intent not found")
	ErrInstallIntentExpired  = errors.New("install intent expired")
)

type InstallIntent struct {
	ID string `json:"id"`
	domain.MarketplaceIdentity
	ExpiresAt time.Time `json:"expiresAt"`
}

type IntentStore struct {
	mu sync.Mutex
	intents map[string]InstallIntent
	now func() time.Time
	random io.Reader
}
```

Generate 32 random bytes with `crypto/rand.Reader`, encode using `base64.RawURLEncoding`, never serialize the store, and delete expired entries during `Load`.

- [ ] **Step 5: Implement safe staging**

Factor archive resolution so `Resolve` and `Stage` share one validation pass. `Stage` creates a `0700` child directory under the supplied absolute root and writes each selected regular file with `0600` mode through `store.AtomicWriteFile`. On any error, remove that child directory.

Expose:

```go
type InstallSourceResolver interface {
	SourceResolver
	Stage(context.Context, CatalogItem, string) (ResolvedSkill, string, error)
}
```

- [ ] **Step 6: Verify GREEN**

Run:

```bash
go test ./internal/app/marketplace -run 'Test(Intent|GitHub)' -count=1
```

Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add internal/app/marketplace/intents.go internal/app/marketplace/intents_test.go internal/app/marketplace/github.go internal/app/marketplace/github_test.go internal/app/marketplace/models.go
git commit -m "feat(marketplace): stage immutable Skill intents"
```

### Task 4: Build Marketplace Installation Plans

**Files:**
- Create: `internal/app/skills/marketplace_install.go`
- Create: `internal/app/skills/marketplace_install_test.go`
- Modify: `internal/app/skills/service.go`
- Modify: `internal/app/skills/planner.go`

- [ ] **Step 1: Write failing planner tests**

Create a staged valid Skill and request two user targets:

```go
plan, err := CreateMarketplaceInstallPlan(PlanOptions{
	Paths: paths,
	Registry: harness.NewRegistry(),
	Manifest: manifest,
	PlanStore: store.NewPlanStore(paths.PlanDir),
	Now: fixedNow,
}, MarketplaceInstallPlanRequest{
	StagedPath: staged,
	Identity: identity,
	Targets: []domain.SkillBindingTarget{
		{Harness: domain.HarnessCodex, Scope: domain.ScopeUser},
		{Harness: domain.HarnessClaudeCode, Scope: domain.ScopeUser},
	},
})
```

Assert canonical target is `filepath.Join(paths.SharedSkillsDir, parsed.Name)`, Plan source stays inside `PlanDir`, action 0 copies canonical content, later actions create direct-root symlinks, Plan hash covers identity and target order, and `CanApply` is false for same-name/different-source, existing target, deferred Harness, duplicate target, or repo scope without project context. Exact installed identity returns `ErrMarketplaceSkillInstalled` with local Skill ID.

- [ ] **Step 2: Verify RED**

Run:

```bash
go test ./internal/app/skills -run 'TestCreateMarketplaceInstallPlan' -count=1
```

Expected: compile failure because marketplace planner is missing.

- [ ] **Step 3: Implement the planner boundary**

Define:

```go
type MarketplaceInstallPlanRequest struct {
	StagedPath string
	Identity domain.MarketplaceIdentity
	Targets []domain.SkillBindingTarget
	Project *platform.ProjectContext
	IntentExpiresAt time.Time
}

type MarketplaceInstalledError struct { SkillID string }

func (service *Service) CreateMarketplaceInstallPlan(request MarketplaceInstallPlanRequest) (domain.Plan, error)
```

The service method locks once, loads manifest, and calls the pure planner. The planner parses staged content, checks its canonical parser hash and name, independently verifies the staged marketplace hash against source identity, creates a random local Skill ID, derives only direct writable Harness roots, creates ordered `copy_directory` then `create_symlink`/`ensure_symlink` actions, and saves through the existing `PlanStore`. `Plan.ExpectedContentHash` uses canonical parser hash; `Plan.Marketplace.ContentHash` retains verified marketplace artifact hash. Set Plan `ExpiresAt` to the earlier of the normal Plan expiry and `IntentExpiresAt`; therefore a valid Plan can never outlive its authorizing Intent.

Do not route this request through `CreatePlan`, because no inventory candidate exists before installation.

- [ ] **Step 4: Include marketplace data in Plan hash**

Extend `calculatePlanHash` input with:

```go
Marketplace    *domain.MarketplaceIdentity
BindingTargets []domain.SkillBindingTarget
```

Preserve caller-provided target order in Plan review; reject duplicate pairs before hashing.

- [ ] **Step 5: Verify GREEN**

Run:

```bash
go test ./internal/app/skills -run 'Test(CreateMarketplaceInstallPlan|PlanHash)' -count=1
```

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/app/skills/marketplace_install.go internal/app/skills/marketplace_install_test.go internal/app/skills/service.go internal/app/skills/planner.go
git commit -m "feat(skills): plan marketplace installation"
```

### Task 5: Apply Canonical Content And Multiple Bindings Atomically

**Files:**
- Modify: `internal/app/skills/apply.go`
- Modify: `internal/app/skills/apply_test.go`

- [ ] **Step 1: Write failing Apply tests**

Cover successful canonical copy, manifest marketplace identity, Base snapshot, two Bindings, rescan, success audit, and staging cleanup. Add injected failures after canonical write and after first Binding; assert canonical directory, both Binding paths, manifest, and snapshot return to pre-Apply state and failure audit remains.

Add an Apply-time validator fake:

```go
type marketplacePlanValidatorFunc func(context.Context, domain.MarketplaceIdentity) error

options.MarketplaceValidator = marketplacePlanValidatorFunc(func(_ context.Context, got domain.MarketplaceIdentity) error {
	if got != identity { t.Fatalf("identity = %#v", got) }
	return nil
})
```

Cover expired Plan, validator source mismatch, changed staged hash, target appearing after Plan, and exact identity becoming installed before Apply.

- [ ] **Step 2: Verify RED**

Run:

```bash
go test ./internal/app/skills -run 'TestApplyMarketplaceInstall' -count=1
```

Expected: Apply rejects unsupported `marketplace_install` kind.

- [ ] **Step 3: Add Apply validator contract**

Add:

```go
type MarketplacePlanValidator interface {
	ValidateMarketplacePlan(context.Context, domain.MarketplaceIdentity) error
}

type ApplyOptions struct {
	// existing fields
	MarketplaceValidator MarketplacePlanValidator
}
```

Before acquiring the Apply lock, validate the persisted identity against current catalog mapping and immutable source. After acquiring the lock, reload Plan and repeat staged directory parsing/hash validation.

- [ ] **Step 4: Implement marketplace Apply mutation**

Add `case domain.PlanKindMarketplaceInstall`. Validate every action against derived canonical and Harness paths; never trust action paths alone. Build one `ManagedSkill`:

```go
managed := store.ManagedSkill{
	ID: plan.SkillID,
	Name: parsed.Name,
	CanonicalPath: filepath.Clean(plan.TargetPath),
	ContentHash: plan.ExpectedContentHash,
	Provenance: managedSkillProvenance(plan.Provenance),
	Marketplace: plan.Marketplace,
	UpstreamState: domain.SkillUpstreamTracked,
	CustomizationState: domain.SkillCustomizationClean,
	BaseContentHash: plan.ExpectedContentHash,
	UpstreamRevision: plan.Marketplace.Revision,
}
```

Back up canonical target, manifest, snapshot destination, and every Binding path before mutation. Copy staging to canonical atomically, save Base snapshot, create all symlinks, append manifest records, persist manifest, rescan, check canonical hash and each symlink, then audit success. Reuse existing failure finalization to restore all backed-up paths.

- [ ] **Step 5: Clean staging for terminal states**

Remove marketplace staging after success, failed consumed Plan, or expired Plan. Keep it only while a draft Plan remains retryable. Cleanup failure writes an audit event but does not change a successful installation into failed state.

- [ ] **Step 6: Verify GREEN**

Run:

```bash
go test ./internal/app/skills -run 'TestApplyMarketplaceInstall' -count=1
```

Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add internal/app/skills/apply.go internal/app/skills/apply_test.go
git commit -m "feat(skills): apply marketplace installation"
```

### Task 6: Compose Marketplace Service, HTTP, And OpenAPI

**Files:**
- Create: `internal/app/marketplace/install.go`
- Create: `internal/app/marketplace/install_test.go`
- Modify: `internal/app/marketplace/service.go`
- Modify: `internal/app/marketplace/service_test.go`
- Modify: `internal/httpserver/marketplace.go`
- Modify: `internal/httpserver/marketplace_test.go`
- Modify: `internal/cli/root.go`
- Modify: `api/openapi.yaml`
- Modify generated: `internal/httpserver/openapi/types.gen.go`
- Modify generated: `frontend/src/api/generated.ts`

- [ ] **Step 1: Write failing service tests**

Define a narrow bridge implemented by `*skills.Service`:

```go
type InstallPlanner interface {
	CreateMarketplaceInstallPlan(appskills.MarketplaceInstallPlanRequest) (domain.Plan, error)
	FindMarketplaceInstallation(domain.MarketplaceIdentity) (string, bool, error)
}
```

Tests cover intent creation from a fresh re-resolution, stale cached detail refusing authorization, eligible direct user targets only, Plan-time catalog/revision/path/hash revalidation, staging cleanup on planner error, exact identity lookup, old manifest fallback by repository plus sourcePath, and no name-only match.

- [ ] **Step 2: Write failing handler tests**

Cover:

```text
POST /api/marketplace/skills/items/{itemId}/install-intents
POST /api/marketplace/skill-install-intents/{intentId}/plans
```

Assert `201`, strict JSON, unknown/expired intent `404/410`, changed source `409`, invalid targets `422`, existing exact installation returns `200` with `localSkillId`, and upstream unavailable returns `503`.

- [ ] **Step 3: Verify RED**

Run:

```bash
go test ./internal/app/marketplace ./internal/httpserver -run 'Test.*(Install|Marketplace)' -count=1
```

Expected: compile failures for missing install service methods and routes.

- [ ] **Step 4: Implement orchestration**

Add:

```go
type InstallTarget struct {
	Harness domain.HarnessKind `json:"harness"`
	Scope domain.Scope `json:"scope"`
	Default bool `json:"default"`
}

type InstallIntentResponse struct {
	Intent InstallIntent `json:"intent"`
	Targets []InstallTarget `json:"targets"`
	LocalSkillID string `json:"localSkillId,omitempty"`
	Conflict *InstallConflict `json:"conflict,omitempty"`
}
```

`CreateInstallIntent` bypasses stale detail cache: call `catalog.FindItem`, `resolver.Resolve`, compare catalog and resolved repository, create intent, then compute exact installed state and targets. `CreateInstallPlan` loads intent, re-fetches catalog, calls `resolver.Stage` under `Paths.PlanDir`, compares every identity field, delegates to planner, and removes staging on any error.

Implement a standalone validator so startup can construct it before either application service:

```go
type InstallValidator struct {
	catalog CatalogAdapter
	resolver SourceResolver
}

func NewInstallValidator(catalog CatalogAdapter, resolver SourceResolver) *InstallValidator
func (validator *InstallValidator) ValidateMarketplacePlan(context.Context, domain.MarketplaceIdentity) error
```

Validation performs a fresh catalog lookup plus immutable resolver call and exact field comparison. Inject this object into `ApplyOptions`. `CreateInstallPlan` passes the stored `intent.ExpiresAt` into `MarketplaceInstallPlanRequest`.

- [ ] **Step 5: Add installed state to responses**

Extend summary/detail schemas and Go models:

```go
InstallationStatus string `json:"installationStatus"`
LocalSkillID       string `json:"localSkillId,omitempty"`
```

Use `installable` or `installed` for V1. List pages match only exact `catalogSource + catalogItemId`; detail may additionally use exact `repository + sourcePath` fallback for old manifests. Never compare names.

- [ ] **Step 6: Publish OpenAPI and generate types**

Add `MarketplaceInstallIntent`, `MarketplaceInstallTarget`, `MarketplaceInstallPlanRequest`, `MarketplaceInstallationStatus`, marketplace identity fields on `SkillPlan`, `marketplace_install` to `SkillPlanKind`, and the two routes. Run:

```bash
npm run api:generate
```

Expected: Go and TypeScript generated types change without generator errors.

- [ ] **Step 7: Wire dependencies without a package cycle**

In CLI startup, construct shared catalog/resolver/cache and `InstallValidator` first. Pass the validator into `newSkillService`; then construct marketplace service with the resulting `skillService` as planner/lookup. Keep test router helpers accepting `nil` marketplace service. Dependency direction stays `marketplace -> appskills` for request types only; `appskills` depends only on its own `MarketplacePlanValidator` interface and never imports marketplace.

- [ ] **Step 8: Verify GREEN**

Run:

```bash
go test ./api ./internal/app/marketplace ./internal/app/skills ./internal/httpserver ./internal/cli -count=1
```

Expected: PASS.

- [ ] **Step 9: Commit**

```bash
git add api/openapi.yaml internal/app/marketplace internal/app/skills internal/httpserver internal/cli/root.go frontend/src/api/generated.ts
git commit -m "feat(api): expose marketplace Skill install"
```

### Task 7: Add Marketplace Sorting And Installation Data Layer

**Files:**
- Modify: `frontend/src/api/queryKeys.ts`
- Modify: `frontend/src/features/marketplace/types.ts`
- Modify: `frontend/src/features/marketplace/api.ts`
- Modify: `frontend/src/features/marketplace/queries.ts`
- Modify: `frontend/src/features/marketplace/__tests__/queries.spec.ts`
- Modify: `frontend/src/features/marketplace/components/MarketplaceSkillsView.vue`
- Modify: `frontend/src/features/marketplace/components/MarketplaceSkillList.vue`
- Modify: `frontend/src/features/marketplace/components/__tests__/MarketplaceSkillsView.spec.ts`

- [ ] **Step 1: Write failing API and query tests**

Assert encoded POST paths and bodies:

```ts
await createMarketplaceInstallIntent("skillssh:acme/skills:reviewer");
await createMarketplaceInstallPlan("intent/id", {
  targets: [{ harness: "codex", scope: "user" }],
});
```

Assert Apply invalidates `queryKeys.marketplace.all`, Skill lists/details, overview, plans, and operations. Assert duplicate submit is blocked by mutation pending state.

- [ ] **Step 2: Write failing sorting/list tests**

Provide results with installs `4700`, `2500000`, and `270500`. Assert default order is descending installs, `relevance` preserves upstream array order, `name` uses `localeCompare`, counts display `4.7K`, `270.5K`, `2.5M` under both locales, and installed entries emit `open-local` instead of install/select.

- [ ] **Step 3: Verify RED**

Run:

```bash
npm run test:unit -- src/features/marketplace/__tests__/queries.spec.ts src/features/marketplace/components/__tests__/MarketplaceSkillsView.spec.ts
```

Expected: missing mutation functions; default sort is `relevance`; formatter varies by locale.

- [ ] **Step 4: Implement typed API and mutations**

Add generated-type aliases and:

```ts
export function createMarketplaceInstallIntent(itemId: string) {
  return fetchJson<MarketplaceInstallIntentDto>(
    `/marketplace/skills/items/${encodeURIComponent(itemId)}/install-intents`,
    { method: "POST" },
  );
}

export function createMarketplaceInstallPlan(intentId: string, request: MarketplaceInstallPlanRequestDto) {
  return fetchJson<SkillPlanDto>(
    `/marketplace/skill-install-intents/${encodeURIComponent(intentId)}/plans`,
    { method: "POST", body: JSON.stringify(request) },
  );
}
```

Use `useMutation` in `queries.ts`. Reuse `useApplyPlanMutation` for Apply, but extend its success invalidation with `queryKeys.marketplace.all`.

- [ ] **Step 5: Implement stable sorting and formatting**

Set:

```ts
const sort = shallowRef<MarketplaceSort>("popular");

export function formatMarketplaceInstalls(count: number): string {
  return new Intl.NumberFormat("en", {
    notation: "compact",
    maximumFractionDigits: 1,
  }).format(count);
}
```

Keep `relevance` as an untouched array copy. Installed card command emits `{ id, localSkillId }`; normal card selection still opens marketplace detail.

- [ ] **Step 6: Verify GREEN**

Run:

```bash
npm run test:unit -- src/features/marketplace/__tests__/queries.spec.ts src/features/marketplace/components/__tests__/MarketplaceSkillsView.spec.ts
```

Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add frontend/src/api/queryKeys.ts frontend/src/features/marketplace frontend/src/features/assets/skills/mutations.ts
git commit -m "feat(marketplace): track installed Skill state"
```

### Task 8: Build Installation Review UI And Local Detail Navigation

**Files:**
- Create: `frontend/src/features/marketplace/components/MarketplaceInstallDialog.vue`
- Create: `frontend/src/features/marketplace/components/__tests__/MarketplaceInstallDialog.spec.ts`
- Modify: `frontend/src/features/marketplace/components/MarketplaceSkillDialog.vue`
- Modify: `frontend/src/features/marketplace/components/MarketplaceSkillsView.vue`
- Modify: `frontend/src/features/marketplace/components/MarketplaceSkillList.vue`
- Modify: `frontend/src/features/marketplace/components/__tests__/MarketplaceSkillDialog.spec.ts`
- Modify: `frontend/src/features/marketplace/i18n.ts`
- Modify: `frontend/src/features/assets/pages/AssetsPage.vue`
- Modify: `frontend/src/features/assets/components/SkillWorkspace.vue`
- Modify: `frontend/src/features/assets/components/__tests__/SkillWorkspace.spec.ts`

- [ ] **Step 1: Write failing install dialog tests**

Cover source facts, supported Harness checkboxes, default user selections, no deferred targets, conflict disabling, `Review Plan`, Plan actions/risks/conflicts, Apply disabled when `canApply=false`, pending states, successful installed transition, and error retry without duplicate request.

- [ ] **Step 2: Write failing source-link and navigation tests**

Assert exact localized labels:

```text
GitHub 仓库
在 GitHub 查看 Skill
在 skills.sh 查看
```

Assert installed command routes to:

```ts
router.push({
  path: "/assets",
  query: { kind: "skills", state: "in-use", skillId: localSkillId },
});
```

Assert `SkillWorkspace` opens that ID after managed list availability, clears invalid/stale `skillId` without opening another Skill, and removes `skillId` from URL when detail closes.

- [ ] **Step 3: Verify RED**

Run:

```bash
npm run test:unit -- src/features/marketplace/components/__tests__/MarketplaceInstallDialog.spec.ts src/features/marketplace/components/__tests__/MarketplaceSkillDialog.spec.ts src/features/assets/components/__tests__/SkillWorkspace.spec.ts
```

Expected: missing install dialog, old link labels, and ignored `skillId` query.

- [ ] **Step 4: Implement detail commands and install review**

`MarketplaceSkillDialog` emits `install` or `open-local`; it does not apply directly. `MarketplaceSkillsView` opens `MarketplaceInstallDialog`, creates intent on entry, lets user select targets, creates Plan on `Review Plan`, renders ordered actions and conflicts, then calls existing Apply mutation. On success, close install review, invalidate queries, and retain marketplace detail showing `Open in Skills`.

Use checkboxes for Harness selection, `Download`/`PackageCheck`/`ExternalLink` lucide icons for commands, and existing dialog/button components. Keep stable dialog dimensions and mobile single-column layout.

- [ ] **Step 5: Implement route-driven local detail**

Pass `route.query.skillId` from `AssetsPage` as a prop:

```vue
<SkillWorkspace
  :state="state"
  :requested-skill-id="requestedSkillId"
  :import-requested="importRequested"
/>
```

Watch requested ID plus managed query completion. Open only an exact managed Skill ID. Emit `clear-requested-skill` on invalid ID or close; `AssetsPage` uses `router.replace` preserving `kind` and `state` while removing `skillId`.

- [ ] **Step 6: Verify GREEN**

Run:

```bash
npm run test:unit -- src/features/marketplace/components/__tests__/MarketplaceInstallDialog.spec.ts src/features/marketplace/components/__tests__/MarketplaceSkillDialog.spec.ts src/features/marketplace/components/__tests__/MarketplaceSkillsView.spec.ts src/features/assets/components/__tests__/SkillWorkspace.spec.ts
```

Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add frontend/src/features/marketplace frontend/src/features/assets/pages/AssetsPage.vue frontend/src/features/assets/components/SkillWorkspace.vue frontend/src/features/assets/components/__tests__/SkillWorkspace.spec.ts
git commit -m "feat(marketplace): review and install Skills"
```

### Task 9: Regression, Security, And Browser Verification

**Files:**
- Modify only feature files required by failures found during verification.

- [ ] **Step 1: Run focused backend verification**

Run:

```bash
go test ./internal/domain ./internal/store ./internal/app/marketplace ./internal/app/skills ./internal/httpserver ./internal/cli -count=1
```

Expected: PASS.

- [ ] **Step 2: Run race-sensitive intent and Apply tests**

Run:

```bash
go test -race ./internal/app/marketplace ./internal/app/skills -run 'Test.*(Intent|MarketplaceInstall)' -count=1
```

Expected: PASS with no race report.

- [ ] **Step 3: Run frontend verification**

From `frontend/` run:

```bash
npm run test:unit
npm run typecheck
npm run lint
npm run build
```

Expected: all commands PASS.

- [ ] **Step 4: Run full Go suite and classify unrelated failures**

Run:

```bash
go test ./... -count=1
```

Expected: no new failure caused by marketplace installation. Record existing unrelated dirty-worktree failures verbatim; do not modify unrelated files.

- [ ] **Step 5: Verify real browser flow**

Start the app and test desktop `1440x900` plus mobile `390x844`:

1. Search `ui ux`; confirm default popularity ordering and `K`/`M` counts.
2. Switch to relevance; confirm original API order.
3. Open one Skill; verify three exact link destinations and labels.
4. Start install; verify immutable facts and eligible Harness targets.
5. Review Plan; Apply; confirm installed badge and `Open in Skills`.
6. Open local Skill; confirm `/assets?kind=skills&state=in-use&skillId={localSkillId}` selects exact detail.
7. Refresh both routes; confirm state persists from manifest.
8. Confirm no overlap, clipped labels, console errors, or failed network requests.

- [ ] **Step 6: Verify filesystem postconditions**

Confirm canonical directory hash equals manifest `contentHash`, selected Harness paths are symlinks to canonical content, no staging directory remains after success, and audit contains one completed operation.

- [ ] **Step 7: Record verification result**

Run `git status --short` and `git diff --check`. If verification changed code, return to the owning task, add a focused failing regression test, implement the fix, rerun that task's checks, and commit only its exact files with `fix(marketplace): close install verification gap`. If no code changed, create no commit.
