# Skill Marketplace Installation Design

## Goal

Extend the read-only Skill marketplace into a secure installation flow while keeping `skills.sh` as the catalog and immutable public GitHub content as the artifact source.

The user must be able to install a resolved Skill into the Skill King canonical store, bind it to selected Harnesses, see its installed state in marketplace results, and open the installed Skill in Skill King.

## Decisions

1. Search still uses the `skills.sh` search API. Skill King does not invent a new relevance algorithm.
2. Search defaults to install-count order (`popular`). The user can switch to the untouched `skills.sh` response order (`relevance`) or name order.
3. Install counts use stable `K`/`M` compact units in every UI language.
4. Marketplace installation uses Plan and Apply. It never copies directly from the browser request into a Harness directory.
5. Installation writes the validated Skill to the Skill King canonical store before creating Harness Bindings.
6. Installed marketplace entries open the local Skill detail in Skill King.
7. Link labels describe their actual destinations:
   - `GitHub repository`
   - `View Skill on GitHub`
   - `View on skills.sh`

## Alternatives Considered

### Direct Install Like skill-manager

skill-manager resolves a `skills.sh` reference, writes the Skill into its shared store, records it in `manifest.json`, and optionally syncs it to a preset or Agent. It does not place `skills.sh` installs into a separate pending-review inventory.

This gives a short flow but bypasses Skill King's existing Plan review, Backup, Audit, and Apply model. Skill King will match its user experience after success, not its direct-write implementation.

### Download Then Adopt From Assets

The marketplace could download into a review inventory and send the user to Assets to adopt it. This reuses existing adoption behavior but splits one install across two product areas and leaves the marketplace state unclear.

### Native Marketplace Install Plan

Selected. The marketplace creates a short-lived install intent from a resolved source, then creates and applies an installation Plan through the existing operation model.

## Search And Sorting

The adapter continues to call:

```text
GET skills.sh/api/search?q=<query>&limit=<limit>
```

The result set remains the one returned by `skills.sh`. Skill King only applies the explicitly selected presentation sort:

- `popular`: install count descending; default for searches and popular browsing.
- `relevance`: original upstream order, unchanged.
- `name`: locale-aware name order.

This will not always produce the same result set as skill-manager. skill-manager filters its cached leaderboard locally; Skill King retains topic matches returned by the official search endpoint. The default order will still be stable and comparable by popularity.

Counts use `Intl.NumberFormat("en", { notation: "compact" })` so examples render as `270.5K` and `2.5M` in both English and Chinese UI.

## Install Identity

Every installation retains its marketplace identity:

```text
catalogSource = skills.sh
catalogItemId = skillssh:<owner/repo>:<skillId>
repository    = owner/repo
revision      = immutable Git object ID
sourcePath    = repository-relative Skill directory
contentHash   = validated Skill directory hash
```

The managed Skill manifest gains optional marketplace-origin fields. New marketplace installs always write them.

Installed-state matching uses:

1. Exact `catalogSource + catalogItemId` match.
2. For older records without marketplace identity, exact `repository + sourcePath` match.

Name-only matching is forbidden. Two Skills with the same name but different repositories or paths remain distinct.

## Install Intent

Opening a detail already resolves and validates immutable GitHub content. Starting installation creates a short-lived server-side intent:

```text
InstallIntent
  id
  catalogSource
  catalogItemId
  repository
  revision
  sourcePath
  contentHash
  expiresAt
```

Rules:

- ID is cryptographically random.
- Intent data stays server-side.
- Default lifetime is 15 minutes.
- Process restart invalidates all intents.
- An intent cannot authorize a different item, revision, path, or hash.
- Creating a Plan revalidates the catalog mapping and immutable source.
- Applying a Plan rechecks the staged content hash.

## API Flow

### Create Intent

```text
POST /api/marketplace/skills/items/{itemId}/install-intents
```

Returns the resolved identity, expiry, eligible Harness targets, and any collision that blocks installation.

### Create Plan

```text
POST /api/marketplace/skill-install-intents/{intentId}/plans
```

Request:

```json
{
  "targets": [
    { "harness": "codex", "scope": "user" }
  ]
}
```

The Plan records:

- canonical destination;
- source identity and content hash;
- files to write;
- Harness Bindings to create;
- conflicts, risks, and validation evidence.

### Apply Plan

The existing Plan Apply endpoint executes the reviewed Plan:

```text
POST /api/plans/{planId}/apply
```

On success it returns the installed local Skill ID. The frontend invalidates marketplace pages, Skill inventory, detail, overview, Plan, and operation queries.

## Apply Behavior

Apply performs these steps in order:

1. Confirm Plan and intent have not expired.
2. Revalidate catalog item mapping.
3. Fetch or read the validated immutable GitHub artifact into controlled staging.
4. Revalidate path bounds, file types, file limits, `SKILL.md`, revision, and content hash.
5. Detect canonical-name and Binding conflicts.
6. Back up any affected managed state.
7. Atomically write the Skill into the canonical store.
8. Persist manifest provenance and marketplace identity.
9. Create selected Harness Bindings.
10. Rescan inventory and verify canonical content plus Bindings.
11. Write success or failure audit records.
12. Remove staging content.

Any failure rolls back newly written canonical content and Bindings. A pre-existing Skill is never overwritten silently.

## UI Flow

### Marketplace List

The marketplace composes catalog queries with managed Skill inventory.

- Not installed: normal result card.
- Installed: `Installed` badge plus `Open in Skills` command.
- Installing: stable pending state; duplicate submission disabled.

### Marketplace Detail

The detail footer shows one primary command:

- `Install` when no exact local match exists.
- `Open in Skills` when installed.

The source-link labels become `GitHub repository`, `View Skill on GitHub`, and `View on skills.sh`.

### Install Dialog

The dialog contains:

- immutable repository, revision, source path, and content hash;
- canonical destination;
- eligible Harness targets with user scope selected by default only when supported;
- conflicts and risks;
- `Review Plan` command.

After Plan creation, the existing Plan review surface shows actions before Apply. No one-click background write occurs.

### Open Installed Skill

`Open in Skills` navigates to:

```text
/assets?kind=skills&state=in-use&skillId=<localSkillId>
```

The Skill workspace reads `skillId`, selects the matching managed Skill, and opens its local detail. Invalid or stale IDs leave the normal Assets list open.

## Error Handling

- Catalog mapping changed: expire intent and require detail refresh.
- Revision or hash changed: block Plan/Apply and require a new intent.
- Unsupported Harness target: reject Plan creation.
- Same name with different source: show a conflict; never merge automatically.
- Existing exact installation: return its local Skill ID; do not duplicate it.
- Partial filesystem failure: rollback and retain an audit record.
- Upstream unavailable before Plan: show retry; stale catalog cache cannot authorize installation.

## Component Boundaries

- Marketplace service: creates and validates intents; resolves installation identity.
- Skill Plan service: builds marketplace-install Plans and applies canonical writes plus Bindings.
- Managed manifest: stores optional marketplace identity.
- Marketplace Vue queries: catalog, detail, intent, Plan, and installed-state invalidation.
- `MarketplaceSkillsView`: search, sort, layout, and selected item orchestration.
- `MarketplaceSkillList`: catalog presentation plus installed/open command.
- `MarketplaceSkillDialog`: source evidence and install/open command.
- Skill Assets route: opens local detail from `skillId`.

## Testing

Backend tests cover:

- random expiring intents;
- catalog/revision/path/hash revalidation;
- exact installed identity and idempotency;
- same-name/different-source conflicts;
- staging bounds and rollback;
- canonical manifest persistence;
- Harness Binding creation;
- audit success and failure;
- unsupported target and stale-intent errors.

Frontend tests cover:

- default popularity ordering and upstream relevance order;
- stable `K`/`M` formatting;
- installed badge and `Open in Skills`;
- install target selection and Plan creation;
- query invalidation after Apply;
- exact link text and destinations;
- route-driven local Skill detail opening;
- absence of false installed matches for same-name Skills.

Browser verification covers desktop and mobile search, install review, Apply progress, installed-state transition, local-detail navigation, source links, and console errors.

## Requirement Changes

Implementation supersedes the read-only MVP limitation in `AC-SM-15`. The requirement document must move secure marketplace installation into the active version scope while keeping direct unreviewed installation prohibited.
