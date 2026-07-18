# Codex Plugin Management Design

## Goal

Replace the Plugin management mocks with a real Codex user-scope vertical slice. Users can inspect installed Codex Plugins, distinguish managed, adoptable, and system-owned packages, fully adopt an eligible existing Plugin into Skill King, inspect its components and Installation, check for updates, and uninstall it through Codex's official Plugin commands.

## Scope

Included:

- Codex user-scope Plugin discovery and detail.
- Skill King canonical Plugin Package storage.
- A Skill King local Codex Marketplace.
- Full takeover of eligible existing Codex Plugins.
- Managed Plugin update checks and safe reinstall-based updates when supported.
- Managed Plugin uninstall.
- Components, source, Installation, diagnostics, restart state, and operation history in the existing Plugin UI.

Excluded:

- Claude Code, Cursor, or other Harness mutation.
- Plugin Marketplace browsing and remote discovery.
- Arbitrary folder import.
- Independent mutation of Plugin Components.
- Direct writes to Codex private cache.
- Plugin hardlinks.
- Independent enable/disable controls until Codex exposes a stable official command or documented configuration contract.
- Taking over Codex bundled, system, or otherwise immutable Plugins.

## Decisions

1. Skill King owns the canonical Plugin Package; Codex owns its runtime installation record and cache copy.
2. Codex receives managed Plugins through a Skill King local Marketplace and official `codex plugin` commands.
3. The first implementation supports Codex user scope only because the current Codex Plugin CLI does not expose a scope option.
4. Installed cache content is evidence and a possible takeover source, not the canonical store.
5. Every mutation uses Plan, Apply, Backup, Operation, and post-apply rescan.
6. Hardlinks are forbidden. Symlinks are not used for Codex because Codex installs and loads a cache copy.
7. Unsupported lifecycle actions remain absent from the UI. The product does not simulate enable/disable by deleting paths or editing undocumented keys.
8. Current Plugin page layout and detail panels remain. Mock data and mock success toasts are removed.

## Alternatives Considered

### Link Skill King Packages Into Codex Cache

Rejected. Codex owns the cache layout and may rebuild it. A link would bypass Codex installation metadata and could disappear during Codex updates.

### Copy Directly Into Codex Cache

Rejected. Files alone do not create a valid Codex Plugin installation. This also couples Skill King to private cache details.

### Local Marketplace Plus Official Codex Commands

Selected. Skill King controls the source package while Codex creates and removes its own installation through supported commands.

## Ownership Model

```text
Skill King canonical package
  <SK_DATA>/plugins/packages/<plugin-id>/<version>/
        |
        v
Skill King local Codex Marketplace
  <SK_DATA>/plugins/.agents/plugins/marketplace.json
        |
        v
codex plugin add <plugin>@skill-king
        |
        v
Codex installation record and runtime cache
  <CODEX_HOME>/plugins/cache/skill-king/<plugin>/<runtime-version>/
```

The canonical version directory is immutable. A managed update creates another version directory and changes the local Marketplace entry before the target Installation is switched.

The Codex cache path returned by discovery is stored as `runtimePath`. It is never presented as the Skill King package path.

## Management States

Each Plugin list item has one management state:

- `managed`: canonical Package and Skill King Installation manifest both exist, and Codex reports the Skill King selector installed.
- `adoptable`: Codex reports an installed non-system Plugin with a complete resolvable package and restorable source.
- `system`: bundled, system-owned, immutable, or otherwise ineligible for takeover; read-only.
- `incomplete`: evidence exists but identity, package, or installation state is insufficient; requires review.

Operational status is separate:

- `healthy`
- `update_available`
- `permission_review`
- `restart_required`
- `drifted`
- `operation_failed`

Component conflicts remain a separate diagnostic and do not change Package ownership.

## Identity

Observed Codex identity is source-qualified:

```text
codex:<marketplace>:<plugin-name>
```

Two Plugins with the same name from different Marketplaces remain different observed records. Takeover creates a stable Skill King Package ID while retaining the original Marketplace, selector, version, and content hash as provenance. Name-only matching is forbidden.

## Codex Adapter

Create a dedicated Codex Plugin Adapter behind an interface. Production uses the existing sanitized runtime command runner. Tests use a fake runner.

Read operations:

```text
codex plugin marketplace list --json
codex plugin list --available --json
```

Mutation operations:

```text
codex plugin marketplace add <SK_DATA>/plugins
codex plugin add <plugin>@skill-king --json
codex plugin remove <plugin>@<marketplace> --json
```

Rules:

- Commands use executable plus argument arrays, never shell strings.
- Plugin and Marketplace selectors come from parsed Codex output or validated Skill King manifests, never raw request text.
- JSON is parsed into internal types; raw CLI output is not an API contract.
- A missing Codex executable, unsupported command, malformed JSON, timeout, or failing Marketplace is returned as a diagnostic.
- One broken configured Marketplace must not be converted into an empty successful Plugin list.
- Command output passes through existing redaction and bounded-output handling.

The adapter exposes capabilities. For the current CLI they are:

```text
discover       true
install        true
remove         true
update         reinstall
enableDisable  false
hotReload      false
scope          user
```

## Discovery

Discovery combines three evidence classes:

1. Official Codex CLI JSON: installed selector, Marketplace, version, and installation state.
2. Marketplace metadata: source root, package manifest, category, and mutability.
3. Filesystem evidence: cache path, manifest, components, and content hash.

CLI evidence determines installed state. A cache directory alone remains `cached`, never `managed` or installed.

The scanner parses `.codex-plugin/plugin.json` and only declared component paths. Every component path must remain inside its Package root. Skills found inside a Plugin stay Plugin Components and do not become standalone Skill candidates.

Takeover eligibility is conservative:

- The installed selector and source Marketplace must be known.
- A complete package with a valid manifest must be resolvable.
- The original Installation must have a restorable selector or a temporary rollback Marketplace can be generated from the captured package.
- Bundled, system, ambiguous, malformed, or conflicting sources are not eligible.
- Unknown eligibility defaults to read-only.

## Local Marketplace

Skill King owns one Codex local Marketplace rooted at:

```text
<SK_DATA>/plugins/
```

Its catalog is:

```text
<SK_DATA>/plugins/.agents/plugins/marketplace.json
```

Package entries use bounded relative paths:

```text
./packages/<plugin-id>/<version>
```

The catalog name is stable: `skill-king`. Updates are atomic and preserve unrelated managed Plugin entries. The adapter registers the Marketplace idempotently before the first install.

## Data Model

### Plugin Package

```text
id
name
version
format
source
sourceMarketplace
sourceSelector
canonicalPath
manifestPath
contentHash
permissions
components
managementState
createdAt
```

### Plugin Installation

```text
id
pluginId
harness              codex
scope                user
installedVersion
distributionAdapter  codex_plugin_cli
deploymentMode       official_marketplace
marketplaceId         skill-king
installationRef      <plugin>@skill-king
runtimePath
ownershipManifest
healthStatus
requiresRestart
installedAt
updatedAt
```

### Takeover Evidence

Stored inside the Plan and completed Operation:

```text
originalMarketplace
originalSelector
originalVersion
originalRuntimePath
originalContentHash
originalPackageBackupRef
```

## API

Add schema-first Plugin endpoints:

```text
GET  /api/plugins
POST /api/plugins/scan
GET  /api/plugins/{pluginId}
POST /api/plugins/{pluginId}/takeover-plans
POST /api/plugins/{pluginId}/update-plans
POST /api/plugins/{pluginId}/uninstall-plans
```

The existing Plan Apply endpoint executes approved mutations:

```text
POST /api/plans/{planId}/apply
```

List response contains summary counts plus real Plugin rows. Detail returns Package, components, Codex Installation, source evidence, diagnostics, available operations, and recent operations.

Mutation requests do not accept arbitrary paths, commands, Marketplace names, or Plugin selectors. They identify a server-side discovered Plugin and include its expected content hash to reject stale state.

## Takeover Flow

Plan creation:

1. Rescan the selected Codex Plugin.
2. Confirm `adoptable` state and expected identity.
3. Resolve and stage the complete installed package.
4. Validate manifest, component paths, file types, bounds, and content hash.
5. Capture original selector, Marketplace, version, scope, runtime path, and package backup.
6. Build canonical destination, local Marketplace change, official Codex actions, verification actions, and rollback actions.

Apply:

1. Lock the Plugin identity and recheck expected state.
2. Write the immutable canonical Package atomically.
3. Update the Skill King local Marketplace atomically.
4. Ensure Codex has the Skill King Marketplace registered.
5. Transfer the Installation through official Codex commands.
6. Rescan Codex and require `<plugin>@skill-king` to be installed from the expected package.
7. Persist the Skill King Installation and ownership manifest.
8. Record the completed Operation and mark restart required.

The implementation must first test Codex behavior in an isolated `CODEX_HOME` to determine whether the Skill King selector can be installed before the original selector is removed.

- If Codex allows add-before-remove, install and verify the Skill King selector first, then remove the original selector.
- If Codex requires remove-before-add, create a temporary rollback Marketplace from the captured original package. On failure, remove the incomplete Skill King selector and reinstall the original selector through the official CLI.

At no point does rollback restore a Plugin by manually copying files into Codex cache.

## Managed Update

Update check compares the managed Package source against a resolvable incoming version. The first slice supports only sources that provide a stable version and complete package. Unknown or mutable-only sources show `Update unavailable` rather than guessing.

Apply creates a new immutable Package version, changes the local Marketplace entry, then switches the Codex Installation through supported official commands. Because the current Codex CLI exposes no standalone Plugin update command, the adapter uses a remove/add reinstall transaction with rollback. The old canonical version remains until the new Installation verifies successfully.

The operation ends with `requiresRestart=true` because hot reload is not guaranteed.

## Uninstall

Uninstall removes one Codex Installation, not the Package unconditionally:

1. Create a Plan from the current managed Installation.
2. Run `codex plugin remove <plugin>@skill-king --json`.
3. Rescan and confirm the selector is absent.
4. Remove the Skill King Installation manifest.
5. Remove the local Marketplace entry only when no Codex Installation uses it.
6. Keep canonical Package versions for rollback/history by default. Package cleanup is a separate future action.

An uninstall failure keeps the Installation record and marks it `operation_failed`; it must not report success from missing cache evidence alone.

## UI

### Plugin List

Keep the current dense list layout. Replace mocks with query data.

Header summaries:

- Managed Plugin count.
- Takeover-eligible count.
- Requires-attention count, excluding healthy system Plugins.
- Total component count.

Views:

- `Managed`: Skill King managed Packages and Codex Installations.
- `Detected`: adoptable, system, incomplete, drifted, permission, and failed Codex Plugins.

Row content:

- Plugin name and true source Marketplace.
- Management badge: `Managed`, `Can take over`, or `System managed`.
- Package version and Codex user-scope Installation.
- Component type counts.
- Operational status.

Row actions:

- Managed: `Manage`; `Check updates` when supported.
- Adoptable: `View`; `Take over`.
- System: `View` only.
- Failed/drifted: `Review`.

Remove the fake `skill-king/plugins/packages/...` path from unmanaged rows. Show a canonical path only after takeover. Do not expose private cache paths in the main list.

The current `Import folder` command is out of scope and hidden. `Browse Plugin Marketplace` remains hidden until the Plugin Marketplace has real data.

### Plugin Detail

Reuse existing panels with real data:

- Overview: source, ownership, version, hash, health.
- Components: only components owned by this Package.
- Target: Codex, user scope, Installation selector, runtime state, restart requirement.
- Permissions/configuration: parsed manifest data; read-only unless an official mutation exists.
- Versions: current managed version and verified incoming version.
- Operations: takeover, update, uninstall, scan, success, failure, and rollback events.

Primary actions follow server-provided capabilities. Frontend code does not infer action availability from badges.

### Interaction

Takeover, update, and uninstall open review dialogs backed by real Plan data. Confirming applies the Plan, shows the real pending/result state, invalidates Plugin and Skill queries, and navigates back to refreshed real state. Mock timers and success-only toasts are removed.

## Error Handling

- Codex missing or too old: read-only diagnostic with required capability.
- Broken Marketplace configuration: show the exact affected Marketplace; do not erase known state.
- Malformed CLI JSON: preserve last valid snapshot and mark scan failed.
- Stale Plugin/hash: reject Plan or Apply and require rescan.
- Package path escape, symlink, or special file: reject takeover.
- Original source cannot be restored: block takeover before mutation.
- Official command timeout/failure: run rollback actions and retain an Operation record.
- Verification mismatch: rollback even when the Codex command exited successfully.
- Restart required: operation succeeds but UI shows pending restart.

## Component Boundaries

- `internal/domain`: Plugin Package, Component, Installation, capability, status, and Plan action types.
- `internal/pluginadapter`: Codex CLI contract, JSON parsing, capability detection, and command construction.
- `internal/app/plugins`: discovery composition, takeover/update/uninstall planning, apply orchestration, and verification.
- `internal/store`: canonical Package writes, local Marketplace catalog, Installation manifests, backups, and operation persistence.
- `internal/httpserver`: thin schema-generated Plugin handlers.
- `frontend/src/features/plugins`: API, queries, real view models, list/detail orchestration, and operation dialogs.
- Existing Skill scanner: consumes Plugin ownership snapshot so Plugin Skills remain components.

## Testing

Backend unit and integration tests cover:

- Codex CLI JSON parsing and command argument construction.
- Installed versus cached evidence.
- Managed, adoptable, system, and incomplete classification.
- Bundled/system takeover refusal.
- Package manifest and component path bounds.
- Atomic canonical Package and local Marketplace writes.
- Marketplace registration idempotency.
- Takeover add-before-remove and remove-before-add behaviors using isolated `CODEX_HOME` fixtures.
- Original Installation restoration after injected failures.
- Managed reinstall update and rollback.
- Uninstall verification and retained Package versions.
- Plugin Component ownership in the Skill scanner.
- API contracts, stale hashes, and error envelopes.

Frontend tests cover:

- Real query loading, error, empty, managed, review, and restart states.
- Correct row actions by server capability.
- No fake canonical path for unmanaged/system rows.
- Takeover, update, and uninstall Plan dialogs.
- Detail panels with real Package, components, Installation, and operation data.
- Query invalidation after Apply.

Browser verification covers desktop and mobile Plugin list, detail, takeover review, failed rollback, update, uninstall, empty state, no horizontal overflow, and no console errors.

## Acceptance Criteria

1. `/plugins` contains no `buildPluginMocks` data path.
2. Codex installed Plugins come from official CLI state; cache-only entries are not called installed.
3. Eligible existing Plugin can be adopted into Skill King and reinstalled as `<plugin>@skill-king` through official Codex commands.
4. After takeover, Skill King canonical Package and Codex runtime path are distinct and correctly displayed.
5. Bundled/system Plugins are read-only and never show fake Skill King ownership.
6. Plugin Components remain owned by their Plugin and do not become standalone managed Skills.
7. Managed update creates a new canonical version and either verifies the new Codex Installation or restores the old one.
8. Managed uninstall uses `codex plugin remove`, verifies absence, and retains canonical Package history.
9. Any failed mutation leaves a visible Operation and restores the previous working Installation when mutation began.
10. Unsupported enable/disable and folder import actions do not appear.
11. Current Codex processes are not claimed to hot reload; changed Installations show restart required.
12. Desktop and mobile Plugin list/detail flows pass component, API, and browser verification.
