# Codex Plugin Lifecycle Management Design

## Goal

Skill King acts as a control plane for Plugins already installed in Codex. It discovers host-owned Plugin state and manages supported lifecycle operations: enable, disable, update, uninstall, inspect, and rescan.

Skill King does not take ownership of ordinary Plugin Packages. Codex remains responsible for Marketplace registration, installation records, versioned cache copies, runtime loading, and host-specific behavior.

## Scope

Included:

- Codex user-scope Plugin discovery and detail.
- Installed Plugin inventory from Codex.
- Enable and disable through Codex's published Plugin configuration node.
- Update through Marketplace refresh plus official reinstall when supported.
- Uninstall through the official Codex Plugin CLI.
- Marketplace source, installed path, version, enabled state, components, diagnostics, and operation history.
- Plugin Component ownership so bundled Skills, MCP servers, and Apps are not treated as independent installations.

Excluded:

- Copying an installed Plugin into a Skill King canonical Package store.
- A Skill King Plugin Marketplace.
- Discovering or installing new Plugins.
- An available-Plugin catalog, store, or installation entry point.
- Plugin takeover, selector migration, or replacing the original Marketplace.
- Direct writes, deletions, or symlinks inside Codex's Plugin cache.
- Editing Plugin files or Plugin Components in place.
- Offline preservation, version freezing, or Plugin forking.
- Claude Code, Cursor, or other Harness mutation in this Codex slice.

Offline preservation, local development, and forking may become a separate advanced workflow later. They are not normal Plugin management actions.

## Decisions

1. Codex owns installed Plugin Packages and runtime cache copies.
2. Skill King owns only its inventory snapshot, operation records, diagnostics, and optional UI preferences.
3. Marketplace name does not decide whether a Plugin can be managed. Official, bundled, runtime, curated, and third-party sources use the same capability-driven lifecycle model.
4. Update and uninstall use official Codex commands. Skill King never simulates these operations by changing cache files.
5. Enable and disable modify only the published `[plugins."<selector>"].enabled` configuration value. Package files, Marketplace registration, and cache copies remain installed.
6. The installed cache path is inspected as runtime evidence. It is not copied into Skill King and is not presented as Skill King ownership.
7. Unsupported operations are hidden or disabled with a concrete reason returned by the adapter.
8. Every mutation uses Plan, Apply, Operation, and post-apply rescan. Configuration writes also create an atomic backup.

## Alternatives Considered

### Full Package Takeover

Rejected for ordinary Plugin management. It duplicates Packages, creates a second Marketplace, migrates selectors, complicates updates and rollback, and competes with the host's native lifecycle.

### Direct Cache Management

Rejected. Codex owns the cache layout and may rebuild it. Cache files alone do not define a valid installation or enabled state.

### Host Lifecycle Control

Selected. Skill King orchestrates the native Codex lifecycle while preserving the original Marketplace and installation identity.

## Host Model

```text
Marketplace source or snapshot
        |
        v  codex plugin add
Codex installation registration
        |
        +-- enabled state in ~/.codex/config.toml
        |
        v
Codex versioned cache copy
        |
        v
Plugin Components loaded by Codex
```

Skill King reads and controls this chain. It does not insert a canonical Package layer between Marketplace and Codex.

## State Model

State is orthogonal. One field must not mix installation, enabled state, update state, and health.

```text
installationState: installed | uninstalling
enabledState:      enabled | disabled | unknown
updateState:       current | update_available | auto_managed | unknown
healthState:       healthy | drifted | broken | operation_failed
```

Source ownership is descriptive metadata:

```text
sourceKind: bundled | primary_runtime | curated | marketplace | local
```

`sourceKind` does not grant or deny lifecycle operations. Adapter capabilities and the actual Codex result decide whether an operation is available.

The UI must not use `managed`, `adoptable`, `system`, or `takeover available` as normal Plugin lifecycle states.

## Identity

Observed Codex identity is source-qualified:

```text
codex:<marketplace>:<plugin-name>
```

The operational selector remains `<plugin>@<marketplace>`. Two Plugins with the same name from different Marketplaces remain different records. Name-only matching is forbidden.

## Codex Adapter

Read operations:

```text
codex plugin marketplace list --json
codex plugin list --json
```

Mutation operations used for management:

```text
codex plugin remove <plugin>@<marketplace> --json
codex plugin marketplace upgrade [marketplace] --json
```

`codex plugin add` may be used internally only as the reinstall step of an approved update. It is not exposed as a new-Plugin installation action.

Enable and disable use the published Codex Plugin configuration node:

```toml
[plugins."<plugin>@<marketplace>"]
enabled = true | false
```

Configuration writes must parse TOML structurally, acquire the Codex configuration lock, preserve unrelated content, create a backup, write atomically, rescan, and verify the requested state. A lock or parse failure aborts without writing.

Codex Desktop keeps Plugin state in its running app-server and can later overwrite direct file changes with its in-memory value. Skill King therefore rejects Plugin mutations while `<CODEX_HOME>/ipc/ipc.sock` is active. The user must quit Codex Desktop, apply the operation in Skill King, then restart Codex. Skill King must never report a mutation as successful while a running Codex Desktop can overwrite it.

Commands use executable plus argument arrays, never shell strings. Selectors come from server-side discovery, not arbitrary request text.

## Discovery

Discovery combines:

1. Official Codex CLI JSON for installed state, selector, Marketplace, version, enabled state, and policy metadata.
2. Marketplace metadata for source grouping and update evidence for an installed Plugin.
3. Filesystem evidence from the installed cache for manifest, declared components, and content hash.
4. Codex configuration for the explicit enabled value and user-scope location.

CLI evidence determines whether a Plugin is installed. A cache directory alone never becomes an installed record.

For an installed Plugin, manifest and component inspection use the versioned cache copy Codex loads. Marketplace content is source/update evidence only.

Skills, MCP servers, Apps, Commands, Hooks, and Agents declared by a Plugin remain Plugin Components. They do not become standalone managed assets.

## New Plugin Installation

Out of scope. Skill King does not provide a Plugin catalog, an available-Plugin view, or a user-facing install action. New Plugin installation remains the responsibility of Codex and its configured Marketplaces.

## Enable And Disable

Enable and disable do not install or uninstall anything. They change only the Plugin's `enabled` value.

Both operations retain Marketplace registration, Plugin installation, versioned cache copy, operation history, and component inventory. A fresh Codex scan verifies the result. The UI shows that a new Codex session or restart may be required.

Enable and disable are accepted only while Codex Desktop is stopped. Inventory reads remain available while Codex is running.

## Update

An update is available only when Codex or Marketplace evidence identifies a newer installable version.

1. Refresh the applicable Marketplace when supported.
2. Rescan and compare installed and available versions.
3. Create a reinstall Plan using the original selector.
4. Preserve the current enabled state.
5. Remove and add through official Codex commands when no dedicated update command exists.
6. Verify the new version and restore the enabled state.
7. On failure, attempt official restoration and record the actual result.

Current Codex CLI cannot pin `codex plugin add` to the previously installed version. Restoration therefore retries only through the original Selector. `rolledBack` is `true` only when fresh discovery proves the original version and enabled state; otherwise the operation records `rollback_failed` and leaves `rolledBack=false`. Skill King never copies the old cache directory to simulate recovery.

For bundled or runtime Plugins updated automatically by Codex, show `auto_managed` and do not invent a manual update action without a supported adapter path.

## Uninstall

1. Create an uninstall Plan from the current discovered selector.
2. Run `codex plugin remove <selector> --json`.
3. Rescan and confirm the selector is absent.
4. Record the Operation.

Skill King does not delete Marketplace snapshots or cache directories directly. If Codex automatically restores a Plugin, verification fails and the inventory continues to show it as installed.

## Data Model

### Plugin Record

```text
id
selector
name
description
marketplaceName
sourceKind
sourcePath
runtimePath
installedVersion
availableVersion
installationState
enabledState
updateState
healthState
components
capabilities
diagnostics
```

### Plugin Operation

```text
id
pluginId
selector
kind                 enable | disable | update | uninstall | scan
status
planId
failure
rolledBack
startedAt
completedAt
events
```

No canonical Plugin Package or Skill King Plugin Installation ownership manifest is created for ordinary host-managed Plugins.

## API

```text
GET  /api/plugins
POST /api/plugins/scan
GET  /api/plugins/{pluginId}
POST /api/plugins/{pluginId}/plans/enable
POST /api/plugins/{pluginId}/plans/disable
POST /api/plugins/{pluginId}/plans/update
POST /api/plugins/{pluginId}/plans/uninstall
POST /api/plans/{planId}/apply
GET  /api/plugin-operations
```

Mutation requests identify a server-side discovered Plugin and include expected state/hash data. They do not accept arbitrary paths, commands, Marketplace names, or selectors.

## UI

### Plugin List

Group installed Plugins by Marketplace. Each row shows Plugin name, description, installed version, available update version when known, enabled state, component counts, health/update state, and capability-driven actions.

Actions:

- Installed and enabled: `Disable`, `Update` when available, `Uninstall`, `View`.
- Installed and disabled: `Enable`, `Update` when available, `Uninstall`, `View`.
- Broken: `Review`, plus only safe adapter operations.

Remove `Take over`, `Managed`, `Can take over`, and fake Skill King ownership labels.

### Plugin Detail

Overview shows the host lifecycle chain:

```text
Marketplace Plugin directory
  -> Codex installed copy
  -> active selector and enabled state
```

No Skill King canonical Package step appears. Tabs retain components and operation history. Mutations open Plan-backed review dialogs.

## Error Handling

- Codex missing or too old: read-only diagnostic.
- Broken Marketplace: show the affected Marketplace and preserve the last valid snapshot.
- Missing installed cache: mark `broken`; do not call it uninstalled.
- Invalid TOML or configuration lock failure: abort enable/disable without writing.
- Official command failure: record the exact action and sanitized stderr.
- Verification mismatch: operation fails even when the command exits successfully.
- Auto-restored Plugin after uninstall: report installed state and failed verification.
- Restart required: operation may succeed, but the UI keeps the restart/new-session notice.

## Testing

Backend tests cover CLI parsing/arguments, installed versus cache-only evidence, enabled-state TOML mutation, locking and atomic writes, enable/disable verification, update reinstall behavior, uninstall verification, auto-restored Plugins, component ownership, stale-state rejection, and error envelopes.

Frontend tests cover Marketplace grouping; installed, enabled, disabled, update, broken, loading, empty, and error states; capability-driven actions; all supported mutation dialogs; detail lifecycle chain; and query invalidation.

Browser verification covers desktop and mobile list/detail flows, every mutation review state, failed operations, no horizontal overflow, accessibility, and no console errors.

## Acceptance Criteria

1. Plugin inventory comes from real Codex CLI/configuration state; no mock data path remains.
2. Marketplace name never hard-codes takeover or lifecycle eligibility.
3. No normal Plugin row or detail contains takeover or Skill King Package ownership.
4. No Plugin Marketplace, available-Plugin view, or new-Plugin install action appears in Skill King.
5. Enable and disable only change the Plugin's published `enabled` value and preserve installation/cache.
6. Update preserves the original selector and enabled state and uses only supported Marketplace/CLI operations.
7. Uninstall uses `codex plugin remove` and verifies absence.
8. Skill King never directly writes, deletes, or symlinks Codex Plugin cache contents.
9. Plugin Components remain owned by their Plugin and do not become standalone installations.
10. Official, bundled, runtime, curated, local, and third-party sources share the same capability-driven state model.
11. Unsupported actions show a concrete reason rather than a fabricated success state.
12. Desktop and mobile Plugin list/detail flows pass component, API, and browser verification.

## Completion Status

Completed on 2026-07-21:

1. Enable, disable, update, and uninstall are verified against a temporary isolated `CODEX_HOME`; the integration test also verifies the user's real Codex config digest is unchanged.
2. Failed reinstall recovery uses official Codex operations and sets `rolledBack` only after the original version and enabled state are rediscovered; current Codex version-pinning limits are recorded explicitly.
3. Operation history records action start/success/failure events, rollback outcome, and concrete backend error details.
4. Plugin Marketplace, Available/Install UI, install API route, install Plan kind, and related transitional tests/copy are removed.
