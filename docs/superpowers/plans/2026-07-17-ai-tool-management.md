# AI Tool Management Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace static AI tools data with real Codex CLI, Claude Code CLI, and Cursor detection, then deliver one-click install/update/repair, confirmed uninstall, platform authorization, recovery, and real overview counts.

**Architecture:** Add an independent AI Tool bounded context instead of changing existing Skill Plan/Operation schemas. Tool adapters own detection and verified channel command construction; app/tools owns snapshots, plans, queueing, execution, verification, and recovery. HTTP exposes generated OpenAPI DTOs; Vue consumes them through TanStack Vue Query.

**Tech Stack:** Go 1.24, net/http, os/exec, SQLite, OpenAPI 3.1, Vue 3, TypeScript, TanStack Vue Query, Vitest, Playwright, shadcn-vue/Reka UI.

**Design:** [AI 工具管理技术设计](../specs/2026-07-17-ai-tool-management-design.md)

---

## Milestone 1: Real Detection And Frontend Data

### Task 1: Record Verified Official Installation Channels

**Files:**
- Create: docs/reference/ai-tool-official-install-channels.md
- Modify: DOCS.md

- [ ] **Step 1: Verify official sources**

Use repository web-access workflow. Restrict sources to official OpenAI/Codex, Anthropic/Claude Code, npm, and Homebrew pages. For Codex CLI and Claude Code CLI capture official URL, date, package ID, platforms, ownership query, latest query, exact-version support, install/update/repair/uninstall argv, and elevation behavior. No community commands.

- [ ] **Step 2: Write the reference**

Use this schema:

~~~markdown
| Tool | Channel | Package ID | Ownership query | Latest query | Install | Update | Repair | Uninstall | Elevation | Verified at | Official source |
|---|---|---|---|---|---|---|---|---|---|---|---|
~~~

A channel enters supportedChannels only when every field is official, verified, and argv-safe.

- [ ] **Step 3: Add DOCS navigation and verify**

~~~bash
rg -n 'TBD|TODO|待定|community|stackoverflow' docs/reference/ai-tool-official-install-channels.md
~~~

Expected: no matches.

- [ ] **Step 4: Commit**

~~~bash
git add DOCS.md docs/reference/ai-tool-official-install-channels.md
git commit -m "docs(tools): record official install channels"
~~~

### Task 2: Define Tool Domain Types

**Files:**
- Create: internal/domain/tool.go
- Create: internal/domain/tool_test.go
- Create: internal/domain/tool_operation.go
- Create: internal/domain/tool_operation_test.go

- [ ] **Step 1: Write failing tests**

~~~go
func TestToolDefinitionSupportedActions(t *testing.T) {
	managed := ToolDefinition{ID: ToolCodex, ManagementMode: ToolManagementFull}
	readonly := ToolDefinition{ID: ToolCursor, ManagementMode: ToolManagementDetectOnly}
	want := []ToolAction{ToolActionInstall, ToolActionUpdate, ToolActionRepair, ToolActionUninstall}
	if got := managed.SupportedActions(); !reflect.DeepEqual(got, want) {
		t.Fatalf("managed actions = %v, want %v", got, want)
	}
	if got := readonly.SupportedActions(); len(got) != 0 {
		t.Fatalf("readonly actions = %v, want none", got)
	}
}
~~~

Add Valid table tests for all new enums.

- [ ] **Step 2: Verify red**

~~~bash
go test ./internal/domain -run 'TestTool' -v
~~~

Expected: compile failure because Tool types do not exist.

- [ ] **Step 3: Implement snapshot model**

Define ToolID values codex, claude_code, cursor. Define ToolKind, ToolManagementMode, ToolInstallState, ToolHealthState, ToolUpdateState, ToolInstallChannel, ToolInstallScope, ToolAction, ToolDiagnostic, ToolAssetCounts, ToolDefinition, ToolSnapshot, ToolVersionResult exactly from design.

- [ ] **Step 4: Implement Plan/Operation model**

Define ToolPlanStatus, ToolOperationStatus, ToolCommandSpec, ToolPlan, ToolOperation, ToolOperationEvent, ToolOperationFailure. ToolCommandSpec stores Executable string and Args []string separately. Do not reuse Skill PlanKind, OperationStatus, or SkillID.

- [ ] **Step 5: Verify and commit**

~~~bash
gofmt -w internal/domain/tool*.go
go test ./internal/domain -run 'TestTool' -v
git add internal/domain/tool*.go
git commit -m "feat(tools): define tool domain model"
~~~

Expected: tests pass.

### Task 3: Add Safe Command Execution

**Files:**
- Create: internal/runtime/command.go
- Create: internal/runtime/command_test.go
- Create: internal/runtime/process_group_unix.go
- Create: internal/runtime/process_group_other.go
- Create: internal/runtime/redact.go
- Create: internal/runtime/redact_test.go

- [ ] **Step 1: Write failing tests**

Temporary helper prints each argv. Pass $(touch forbidden) as a literal argument; assert no forbidden file. Cover timeout, cancellation, non-zero exit, removed env keys, 64 KiB output caps. Redact TOKEN, KEY, SECRET, PASSWORD, AUTH, COOKIE values.

- [ ] **Step 2: Verify red**

~~~bash
go test ./internal/runtime -run 'Test(Command|Redact)' -v
~~~

Expected: compile failure.

- [ ] **Step 3: Implement Runner**

~~~go
type CommandResult struct {
	Stdout string
	Stderr string
	ExitCode int
	Duration time.Duration
}

type Runner interface {
	Run(context.Context, domain.ToolCommandSpec) (CommandResult, error)
}
~~~

Use exec.CommandContext(spec.Executable, spec.Args...). Sanitize env, use fixed workdir, cap output, terminate the Unix process group. Add a non-Unix implementation so cross-compilation still succeeds. Never invoke a shell.

- [ ] **Step 4: Verify and commit**

~~~bash
gofmt -w internal/runtime/command*.go internal/runtime/process_group_*.go internal/runtime/redact*.go
go test ./internal/runtime -run 'Test(Command|Redact)' -v
git add internal/runtime/command*.go internal/runtime/process_group_*.go internal/runtime/redact*.go
git commit -m "feat(runtime): add safe command runner"
~~~

### Task 4: Define Adapter Registry

**Files:**
- Create: internal/aitool/adapter.go
- Create: internal/aitool/channel.go
- Create: internal/aitool/registry.go
- Create: internal/aitool/registry_test.go

- [ ] **Step 1: Write failing tests**

Assert registry order codex, claude_code, cursor; duplicate IDs fail; detect-only adapters cannot expose write channels.

- [ ] **Step 2: Define interface**

~~~go
type Adapter interface {
	Definition() domain.ToolDefinition
	Detect(context.Context) (domain.ToolSnapshot, error)
	ResolveLatest(context.Context, domain.ToolSnapshot) (domain.ToolVersionResult, error)
	BuildPlan(context.Context, domain.ToolAction, ActionRequest, domain.ToolSnapshot) (domain.ToolPlan, error)
	Verify(context.Context, domain.ToolPlan) (domain.ToolSnapshot, error)
}

type ActionRequest struct {
	Version string
	Channel domain.ToolInstallChannel
}
~~~

ChannelDefinition contains channel, source URL, verified date, package ID, exact-version support, and all action builders. Valid rejects missing facts/builders.

- [ ] **Step 3: Implement Registry and verify**

~~~bash
gofmt -w internal/aitool/*.go
go test ./internal/aitool -v
git add internal/aitool
git commit -m "feat(tools): add adapter registry"
~~~

### Task 5: Implement Codex, Claude, Cursor Detection

**Files:**
- Create: internal/aitool/detect.go
- Create: internal/aitool/detect_test.go
- Create: internal/aitool/codex/adapter.go
- Create: internal/aitool/codex/adapter_test.go
- Create: internal/aitool/claude/adapter.go
- Create: internal/aitool/claude/adapter_test.go
- Create: internal/aitool/cursor/adapter.go
- Create: internal/aitool/cursor/adapter_test.go

- [ ] **Step 1: Add injectable dependencies**

ExecutableFinder, FileInspector, VersionCommandRunner. Production uses LookPath/Lstat/EvalSymlinks/safe Runner; tests use fakes only.

- [ ] **Step 2: Write tests**

Each CLI: missing -> not_installed; healthy -> installed/healthy; broken link -> path_invalid; version failure -> version_unreadable; no ownership proof -> channel_unknown. Cursor covers macOS App metadata/Linux executable and has detect_only mode.

- [ ] **Step 3: Implement**

Return complete snapshots, empty asset counts, updateState=unknown, no fake latest version. Missing executable is data, not error.

- [ ] **Step 4: Verify and commit**

~~~bash
gofmt -w internal/aitool
go test ./internal/aitool/... -v
git add internal/aitool
git commit -m "feat(tools): detect local AI tools"
~~~

Expected: no real tools/package managers/network used.

### Task 6: Add Read-Only Tool Service

**Files:**
- Create: internal/app/tools/service.go
- Create: internal/app/tools/service_test.go
- Create: internal/app/tools/asset_counts.go
- Create: internal/app/tools/asset_counts_test.go

- [ ] **Step 1: Write partial-success/count tests**

Three fake adapters; Claude fails but Codex/Cursor remain ordered. Skill count is once per Tool, not per physical location.

- [ ] **Step 2: Implement API**

~~~go
func (s *Service) List(ctx context.Context) (ToolList, error)
func (s *Service) Get(ctx context.Context, id domain.ToolID) (domain.ToolSnapshot, error)
func (s *Service) Scan(ctx context.Context, refreshVersions bool) (ToolList, error)
~~~

Scan concurrently, preserve order, recover adapter panic into diagnostic.

- [ ] **Step 3: Add AssetCountsProvider**

Back it with Skill Service. Return real Skills and zero MCP/Slash/Plugin until those backends exist. No mock values.

- [ ] **Step 4: Verify and commit**

~~~bash
gofmt -w internal/app/tools
go test ./internal/app/tools -run 'Test(Service|Asset)' -v
git add internal/app/tools
git commit -m "feat(tools): add detection service"
~~~

### Task 7: Add Read-Only API

**Files:**
- Modify: api/openapi.yaml
- Modify: api/contract_test.go
- Create: internal/httpserver/tools.go
- Create: internal/httpserver/tools_test.go
- Modify: internal/httpserver/server.go
- Modify: internal/httpserver/server_test.go
- Modify: internal/cli/root.go
- Modify: internal/cli/root_test.go
- Regenerate: internal/httpserver/openapi/types.gen.go
- Regenerate: frontend/src/api/generated.ts

- [ ] **Step 1: Write HTTP tests**

GET /api/tools, GET /api/tools/codex, unknown 404, POST scan refreshVersions, nil service 503.

- [ ] **Step 2: Add OpenAPI**

Add Tool enums/snapshots/list/scan and operation IDs listTools, getTool, scanTools. Add each enum to TestOpenAPIEnumsMatchDomain.

- [ ] **Step 3: Wire services**

Extend Config with ToolService. Add NewRouterWithServices(frontendDist, skills, tools). Keep both NewRouter and NewRouterWithService as compatibility wrappers. Refactor CLI construction into newServices(paths), returning Skill service, Tool service, and one close function for the shared DB; keep newSkillService only where existing focused tests still need it.

- [ ] **Step 4: Generate, verify, commit**

~~~bash
npm run api:generate
gofmt -w internal/httpserver/tools*.go internal/httpserver/server*.go internal/cli/root*.go api/contract_test.go
go test ./api ./internal/httpserver ./internal/cli -v
git add api internal/httpserver internal/cli frontend/src/api/generated.ts
git commit -m "feat(api): expose AI tool detection"
~~~

### Task 8: Add Frontend Data Layer

**Files:**
- Create: frontend/src/features/tools/types.ts
- Create: frontend/src/features/tools/api.ts
- Create: frontend/src/features/tools/queries.ts
- Create: frontend/src/features/tools/mappers.ts
- Create: frontend/src/features/tools/__tests__/api.spec.ts
- Create: frontend/src/features/tools/__tests__/mappers.spec.ts
- Create: frontend/src/features/tools/__tests__/queries.spec.ts
- Modify: frontend/src/api/queryKeys.ts

- [ ] **Step 1: Write tests**

Assert exact list/detail/scan requests. Mapper cases: missing -> install; available -> update; up-to-date -> manage; path invalid -> repair; Cursor no writes; check_failed never “up to date”.

- [ ] **Step 2: Implement generated types/query keys**

Use paths/components from generated.ts. Add tools all/lists/detail keys. Add useToolsQuery, useToolDetailQuery, useScanToolsMutation. Scan invalidates tools and overview.

- [ ] **Step 3: Verify and commit**

~~~bash
npm run test:unit --prefix frontend -- src/features/tools
npm run typecheck --prefix frontend
git add frontend/src/api/queryKeys.ts frontend/src/features/tools
git commit -m "feat(web): add AI tool queries"
~~~

### Task 9: Replace Static Tools Page

**Files:**
- Create: frontend/src/features/tools/components/ToolPageHeader.vue
- Create: frontend/src/features/tools/components/ToolSearchField.vue
- Create: frontend/src/features/tools/components/ToolEntityList.vue
- Create: frontend/src/features/tools/components/ToolEntityRow.vue
- Create: frontend/src/features/tools/components/ToolManageDialog.vue
- Create: frontend/src/features/tools/components/ToolListSkeleton.vue
- Create: frontend/src/features/tools/components/__tests__/ToolEntityList.spec.ts
- Create: frontend/src/features/tools/components/__tests__/ToolManageDialog.spec.ts
- Create: frontend/src/features/tools/pages/__tests__/ToolsPage.spec.ts
- Modify: frontend/src/features/tools/pages/ToolsPage.vue
- Modify: frontend/src/features/tools/i18n.ts

- [ ] **Step 1: Write tests**

Real version/path/channel/counts, typed actions, skeleton, retry, partial error, search, no mock fallback.

- [ ] **Step 2: Implement boundaries**

Page owns query/search/selection. Rows only render ToolRowView and emit. AppDialog shows read-only details. Cursor has no lifecycle writes.

- [ ] **Step 3: Remove fixed records and verify**

~~~bash
rg -n '0\.42\.0|1\.0\.33|1\.0\.35|Gemini CLI|Qwen Code' frontend/src/features/tools
npm run test:unit --prefix frontend -- src/features/tools
npm run lint --prefix frontend
npm run build --prefix frontend
~~~

Expected: rg no production matches; all checks pass.

- [ ] **Step 4: Commit and gate**

~~~bash
git add frontend/src/features/tools
git commit -m "feat(web): connect AI tools page"
go test ./...
npm run test:unit --prefix frontend
npm run typecheck --prefix frontend
~~~

## Milestone 2: One-Click Install And Update

### Task 10: Persist Tool State

**Files:**
- Create: internal/store/tool_schema.go
- Create: internal/store/tool_snapshot_store.go
- Create: internal/store/tool_snapshot_store_test.go
- Create: internal/store/tool_plan_store.go
- Create: internal/store/tool_plan_store_test.go
- Create: internal/store/tool_operation_store.go
- Create: internal/store/tool_operation_store_test.go
- Create: internal/store/tool_receipt_store.go
- Create: internal/store/tool_receipt_store_test.go

- [ ] **Step 1: Write round-trip tests**

Temporary SQLite: snapshot upsert, receipt active/inactive, Plan lifecycle, Operation/event/list, idempotency, close/reopen.

- [ ] **Step 2: Create independent tables**

tool_snapshots, tool_install_receipts, tool_plans, tool_operations, tool_operation_events, tool_idempotency_keys. Versioned JSON snapshots. Unique idempotency key. No Skill table changes.

- [ ] **Step 3: Implement stores and verify**

~~~bash
gofmt -w internal/store/tool_*.go
go test ./internal/store -run 'TestTool' -v
git add internal/store/tool_*.go
git commit -m "feat(tools): persist tool operations"
~~~

### Task 11: Resolve Ownership And Versions

**Files:**
- Create: internal/aitool/npm/client.go
- Create: internal/aitool/npm/client_test.go
- Create: internal/aitool/homebrew/client.go
- Create: internal/aitool/homebrew/client_test.go
- Create: internal/aitool/version.go
- Create: internal/aitool/version_test.go
- Create: internal/app/tools/version_cache.go
- Create: internal/app/tools/version_cache_test.go
- Modify: internal/aitool/codex/adapter.go
- Modify: internal/aitool/codex/adapter_test.go
- Modify: internal/aitool/claude/adapter.go
- Modify: internal/aitool/claude/adapter_test.go

- [ ] **Step 1: Write fake-runner tests**

Only exact package-manager ownership confirms channel. Path alone stays unknown. Test JSON parsing, semver, 15-minute cache, refresh bypass, stale metadata with check_failed.

- [ ] **Step 2: Implement**

Build all commands from Task 1 facts as ToolCommandSpec. Evidence order: receipt -> manager ownership -> verified link ownership -> unknown.

- [ ] **Step 3: Verify and commit**

~~~bash
gofmt -w internal/aitool internal/app/tools
go test ./internal/aitool/... ./internal/app/tools -run 'Test(Version|Cache|NPM|Homebrew|Channel)' -v
git add internal/aitool internal/app/tools/version_cache*.go
git commit -m "feat(tools): resolve channels and versions"
~~~

### Task 12: Build Validated Plans

**Files:**
- Create: internal/app/tools/planner.go
- Create: internal/app/tools/planner_test.go
- Modify: internal/aitool/codex/adapter.go
- Modify: internal/aitool/codex/adapter_test.go
- Modify: internal/aitool/claude/adapter.go
- Modify: internal/aitool/claude/adapter_test.go

- [ ] **Step 1: Write Plan tests**

Stable install, exact version, malformed version, original-channel update, no-op up-to-date update, repair, confirmed-channel uninstall, Cursor rejection, expiry, no shell/frontend command injection.

- [ ] **Step 2: Implement**

Use aitool.ActionRequest from Task 4; do not define a second request type in app/tools. Stable or strict semver. Fresh detect, ten-minute expiry, immutable commands, before snapshot, version/channel/scope/elevation/risks. Validate again before apply.

- [ ] **Step 3: Verify and commit**

~~~bash
gofmt -w internal/app/tools/planner*.go internal/aitool/codex internal/aitool/claude
go test ./internal/app/tools ./internal/aitool/codex ./internal/aitool/claude -run 'Test.*Plan' -v
git add internal/app/tools/planner*.go internal/aitool/codex internal/aitool/claude
git commit -m "feat(tools): plan tool lifecycle actions"
~~~

### Task 13: Add Queue, Locks, Idempotency, Executor

**Files:**
- Create: internal/app/tools/queue.go
- Create: internal/app/tools/queue_test.go
- Create: internal/app/tools/executor.go
- Create: internal/app/tools/executor_test.go
- Create: internal/app/tools/locks.go
- Create: internal/app/tools/locks_test.go
- Modify: internal/app/tools/service.go
- Modify: internal/app/tools/service_test.go

- [ ] **Step 1: Write tests**

Max two different channels; same channel serial; same Tool conflict; queue full; shutdown; same key returns same Operation; changed intent conflicts; all terminal paths final-detect.

- [ ] **Step 2: Implement**

Bounded queue. File locks runtime/tool-locks/tool-{id}.lock and channel-{channel}.lock via ApplyLock. Persist Plan/queued Operation before enqueue. State: queued -> running -> verifying -> succeeded/failed. Redacted events. Persist receipt after verification.

- [ ] **Step 3: Verify race and commit**

~~~bash
gofmt -w internal/app/tools
go test -race ./internal/app/tools
git add internal/app/tools
git commit -m "feat(tools): execute lifecycle operations"
~~~

### Task 14: Expose Action APIs

**Files:**
- Modify: api/openapi.yaml
- Modify: api/contract_test.go
- Modify: internal/httpserver/tools.go
- Modify: internal/httpserver/tools_test.go
- Regenerate: Go/TypeScript API types

- [ ] **Step 1: Write handler tests**

All four actions return 202, require one Idempotency-Key, reject version/channel/unknown fields, map conflicts, reject Cursor.

- [ ] **Step 2: Add routes/schemas**

Install/update/repair/uninstall; tool-operations list/detail; ToolActionRequest/Accepted, ToolPlan, ToolOperation/events/status.

- [ ] **Step 3: Decode/map strictly**

Reject executable/args/env/workdir/elevation fields. Status: 404 missing, 409 conflict/queue/idempotency, 422 channel/version/precondition, 503 service, 202 accepted.

- [ ] **Step 4: Generate, verify, commit**

~~~bash
npm run api:generate
gofmt -w internal/httpserver/tools*.go api/contract_test.go
go test ./api ./internal/httpserver -run 'TestTool' -v
npm run typecheck --prefix frontend
git add api internal/httpserver/tools*.go internal/httpserver/openapi/types.gen.go frontend/src/api/generated.ts
git commit -m "feat(api): expose tool lifecycle actions"
~~~

### Task 15: Connect One-Click Actions

**Files:**
- Modify: frontend/src/features/tools/api.ts
- Modify: frontend/src/features/tools/queries.ts
- Create: frontend/src/features/tools/mutations.ts
- Create: frontend/src/features/tools/__tests__/mutations.spec.ts
- Create: frontend/src/features/tools/components/ToolOperationStatus.vue
- Create: frontend/src/features/tools/components/__tests__/ToolOperationStatus.spec.ts
- Modify: frontend/src/features/tools/components/ToolEntityRow.vue
- Modify: frontend/src/features/tools/pages/ToolsPage.vue
- Modify: frontend/src/features/tools/i18n.ts
- Modify: frontend/src/api/queryKeys.ts

- [ ] **Step 1: Write tests**

Idempotency header; body only version/channel. Poll active status; terminal invalidation. One click = one mutation and no dialog.

- [ ] **Step 2: Implement**

Poll one second active, five seconds when hidden, stop terminal. Install/update/repair start immediately. Stable row dimensions; disable writes while active.

- [ ] **Step 3: Verify and commit**

~~~bash
npm run test:unit --prefix frontend -- src/features/tools
npm run lint --prefix frontend
npm run build --prefix frontend
git add frontend/src/features/tools frontend/src/api/queryKeys.ts
git commit -m "feat(web): add one-click tool updates"
~~~

Milestone 2 gate:

~~~bash
go test -race ./internal/app/tools ./internal/aitool/...
npm run test:unit --prefix frontend -- src/features/tools
~~~

## Milestone 3: Uninstall, Elevation, Recovery

### Task 16: Add Confirmed Uninstall UI

**Files:**
- Create: frontend/src/features/tools/components/ToolUninstallDialog.vue
- Create: frontend/src/features/tools/components/__tests__/ToolUninstallDialog.spec.ts
- Modify: frontend/src/features/tools/components/ToolManageDialog.vue
- Modify: frontend/src/features/tools/components/__tests__/ToolManageDialog.spec.ts
- Modify: frontend/src/features/tools/mutations.ts
- Modify: frontend/src/features/tools/__tests__/mutations.spec.ts
- Modify: frontend/src/features/tools/pages/ToolsPage.vue
- Modify: frontend/src/features/tools/i18n.ts

- [ ] **Step 1: Write tests**

alertdialog role; copy says program removed but assets/config/data retained; cancel no action; destructive confirm once.

- [ ] **Step 2: Implement**

Use existing AlertDialog. No CLI commands or terminal instruction. Add exact-version, repair, docs, assets, operations, uninstall to Manage. Hide Cursor writes and unknown-channel update/uninstall.

- [ ] **Step 3: Verify and commit**

~~~bash
npm run test:unit --prefix frontend -- src/features/tools
npm run typecheck --prefix frontend
git add frontend/src/features/tools
git commit -m "feat(web): confirm AI tool uninstall"
~~~

### Task 17: Implement Platform Elevation

**Files:**
- Create: internal/runtime/elevation.go
- Create: internal/runtime/elevation_test.go
- Create: internal/runtime/elevation_darwin.go
- Create: internal/runtime/elevation_linux.go
- Create: internal/runtime/elevation_unsupported.go
- Create: internal/cli/tool_helper.go
- Create: internal/cli/tool_helper_test.go
- Modify: internal/cli/root.go
- Modify: internal/app/tools/executor.go
- Modify: internal/app/tools/executor_test.go

- [ ] **Step 1: Write broker/state tests**

Accepted, cancelled, unavailable, helper failed; running -> awaiting_authorization -> running -> verifying.

- [ ] **Step 2: Add hidden helper**

Accept only plan-id/data-dir. Reload Plan, reject expired/modified/unsupported, rebuild expected command from compiled Adapter, compare, exec argv. Never accept executable/args/package/shell/env/workdir.

- [ ] **Step 3: Implement brokers**

macOS: absolute osascript only as auth bootstrap to fixed helper args; helper executes actual argv. Linux: absolute pkexec. Missing PolicyKit -> authorization_unavailable. No sudo/terminal fallback. Other OS unsupported.

- [ ] **Step 4: Verify without real prompt and commit**

~~~bash
gofmt -w internal/runtime/elevation*.go internal/cli/tool_helper*.go internal/cli/root.go internal/app/tools/executor*.go
go test ./internal/runtime ./internal/cli ./internal/app/tools -run 'Test.*(Elevation|ToolHelper|Authorization)' -v
git add internal/runtime/elevation*.go internal/cli internal/app/tools/executor*.go
git commit -m "feat(tools): add system authorization"
~~~

### Task 18: Add Compensation And Recovery

**Files:**
- Create: internal/app/tools/recovery.go
- Create: internal/app/tools/recovery_test.go
- Modify: internal/app/tools/executor.go
- Modify: internal/app/tools/executor_test.go
- Modify: internal/app/tools/service.go
- Modify: internal/cli/root.go
- Modify: internal/cli/root_test.go

- [ ] **Step 1: Write tests**

Failed update restores exact old version only when supported; otherwise no rollback claim. Seed active Operations; restart marks interrupted and rescans; no replay. Graceful shutdown cancels/releases locks.

- [ ] **Step 2: Implement**

Compensation uses same whitelist and verifies old version. RecoverInterruptedOperations runs before accepting actions. Every terminal path rescans.

- [ ] **Step 3: Verify and commit**

~~~bash
gofmt -w internal/app/tools/recovery*.go internal/app/tools/executor*.go internal/app/tools/service.go internal/cli/root*.go
go test -race ./internal/app/tools ./internal/cli -run 'Test.*(Compensation|Recovery|Shutdown)' -v
git add internal/app/tools internal/cli/root*.go
git commit -m "feat(tools): recover interrupted operations"
~~~

Milestone 3 gate:

~~~bash
go test -race ./...
npm run test:unit --prefix frontend -- src/features/tools
~~~

## Milestone 4: Overview, E2E, QA, Docs

### Task 19: Use Tool Facts In Overview

**Files:**
- Modify: internal/httpserver/server.go
- Modify: internal/httpserver/server_test.go
- Modify: api/openapi.yaml
- Modify: frontend/src/features/overview/api.ts
- Modify: frontend/src/features/overview/pages/OverviewPage.vue
- Create: frontend/src/features/overview/__tests__/api.spec.ts
- Create: frontend/src/features/overview/pages/__tests__/OverviewPage.spec.ts
- Regenerate: API types

- [ ] **Step 1: Write tests**

Codex installed, Claude update, Cursor missing fixture. Overview must match /tools; remove fixed detection/root assumptions.

- [ ] **Step 2: Implement and verify**

overviewHandler receives Skill and Tool services. Preserve Skill queues. Update schema/frontend.

~~~bash
npm run api:generate
gofmt -w internal/httpserver/server*.go
go test ./internal/httpserver -run TestOverview -v
npm run test:unit --prefix frontend -- src/features/overview
git add api internal/httpserver frontend/src/api/generated.ts frontend/src/features/overview
git commit -m "feat(overview): use real AI tool status"
~~~

### Task 20: Add Isolated Lifecycle E2E

**Files:**
- Create: frontend/e2e/fixtures/toolchain.mjs
- Create: frontend/e2e/ai-tool-management.spec.ts
- Modify: frontend/playwright.config.ts
- Modify: scripts/dev.mjs

- [ ] **Step 1: Build fake toolchain**

Temp HOME/data, fake npm/Homebrew/Codex/Claude, package state, argv audit. Test hooks require SKILL_KING_E2E=1.

- [ ] **Step 2: Test lifecycle**

Backend detection; one-click install/update; progress reload; retry idempotency; repair; uninstall cancel/confirm; retained config/assets.

- [ ] **Step 3: Test UI quality**

1440x900, 1024x768, 390x844, Light/Dark: no overflow, serious Axe issue, dialog clipping, row shift, console/page error.

- [ ] **Step 4: Verify and commit**

~~~bash
npm run test:e2e --prefix frontend -- ai-tool-management.spec.ts
git add frontend/e2e frontend/playwright.config.ts scripts/dev.mjs
git commit -m "test(tools): cover AI tool lifecycle"
~~~

Expected: only fake package managers run.

### Task 21: Release Verification And Documentation

**Files:**
- Modify: PRD.md
- Modify: DOCS.md
- Modify: README.md
- Modify: README.zh-CN.md
- Modify: docs/architecture/project-structure.md
- Modify: docs/superpowers/plans/2026-07-17-ai-tool-management.md

- [ ] **Step 1: Run all checks**

~~~bash
go test -race ./...
npm run api:generate
git diff --exit-code -- internal/httpserver/openapi/types.gen.go frontend/src/api/generated.ts
npm run typecheck --prefix frontend
npm run lint --prefix frontend
npm run test:unit --prefix frontend
npm run build --prefix frontend
npm run test:e2e --prefix frontend
~~~

Expected: all pass.

- [ ] **Step 2: Run security scans**

~~~bash
rg -n 'exec\.Command(Context)?\([^,]+,\s*"-c"|sh -c|bash -c|zsh -c' internal/aitool internal/app/tools internal/runtime internal/cli
rg -n '0\.42\.0|1\.0\.33|1\.0\.35|/opt/homebrew/bin/codex' frontend/src/features/tools internal/httpserver/server.go
~~~

Expected: no matches. osascript bootstrap allowed; Tool commands never use shell -c.

- [ ] **Step 3: Platform authorization QA**

Disposable macOS user: password/Touch ID accept/cancel. Linux PolicyKit: accept/cancel/missing. Record date, OS/arch, action, result, evidence; no secrets.

- [ ] **Step 4: Update docs and Final Verification**

Document channel/platform matrix, one-click behavior, retention, authorization, recovery. Windows/background auto-update remain unsupported. Record exact commands, pass counts, QA matrix, limitations.

- [ ] **Step 5: Commit**

~~~bash
git add PRD.md DOCS.md README.md README.zh-CN.md docs/architecture/project-structure.md docs/superpowers/plans/2026-07-17-ai-tool-management.md
git commit -m "docs(tools): document lifecycle support"
~~~

## Spec Coverage Map

- AC-F16-01/02: Tasks 2-9.
- AC-F16-03/04: Tasks 10-15.
- AC-F16-05: Tasks 13, 15, 17, 20.
- AC-F16-06/07: Tasks 12-16, 20.
- AC-F16-08: Tasks 2, 5, 9, 12, 16.
- AC-F16-09: Tasks 5, 11, 12, 16.
- AC-F16-10: Tasks 13, 17, 18.
- AC-F16-11: Tasks 3, 4, 12, 14, 17, 21.
- AC-F16-12: Tasks 10, 13-15, 18.
- AC-F16-13: Task 19.
- AC-F16-14: Task 20.

## Final Success Criteria

- /tools has no static records or fixed versions.
- Codex/Claude have real detection, latest lookup, one-click install/update/repair, confirmed uninstall.
- Cursor remains detect-only.
- Install/update/repair use one click and no app confirmation.
- Uninstall uses AlertDialog, then backend execution.
- Elevation triggers system authorization and awaiting_authorization.
- Frontend cannot provide arbitrary command fields.
- Every terminal Operation performs final detection and redacted audit.
- Failed update claims recovery only after verified old version.
- Restart never replays writes.
- Overview and Tools share backend facts.
- Go, Vue, OpenAPI, Playwright, Axe, responsive, theme, and platform authorization verification pass.
