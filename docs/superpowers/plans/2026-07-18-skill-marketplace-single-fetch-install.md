# Skill Marketplace Single-Fetch Install Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make one Marketplace installation acquire GitHub content once, then reuse the same validated staging directory through Intent, Plan, and Apply.

**Architecture:** Move staging from Plan creation to Intent creation and keep its path private in the server-side intent record. Resolve only the exact skills.sh detail, then acquire GitHub content through a shallow repository cache: clone on first use, shallow fetch afterward. Plan creation consumes that staged artifact without another catalog or GitHub request. Apply validates immutable identity and the staged content hash before and after its lock.

**Tech Stack:** Go, existing GitHub resolver, filesystem staging, Go tests.

---

### Task 1: Record Single-Fetch Contract

**Files:**
- Modify: `docs/requirements/skill-marketplace.md`

- [x] Specify one remote acquisition per install transaction.
- [x] Specify server-only staging ownership and local Plan / Apply revalidation.
- [x] Add AC-SM-21; Task 5 later extends the approved design with a shallow persistent repository cache.

### Task 2: Transfer Staging Ownership Through Intent

**Files:**
- Modify: `internal/app/marketplace/intents.go`
- Modify: `internal/app/marketplace/install.go`
- Test: `internal/app/marketplace/install_test.go`

- [x] Add a failing test requiring `Stage` exactly once across Intent and Plan creation.
- [x] Add a failing test requiring expired or invalidated intents to remove their staging directory.
- [x] Store the staged path as private server state on `InstallIntent`.
- [x] Stage during `CreateInstallIntent`; make `CreateInstallPlan` reuse and consume that path.
- [x] Remove all catalog and resolver calls from Plan creation.

### Task 3: Keep Apply Validation Local

**Files:**
- Modify: `internal/app/skills/apply.go`
- Modify: `internal/app/skills/apply_test.go`
- Modify: `internal/app/marketplace/install.go`
- Modify: `internal/cli/root.go`

- [x] Add a failing Apply test proving Marketplace installation succeeds without a remote validator while hash checks still run before and after the lock.
- [x] Remove the remote Marketplace validator dependency.
- [x] Keep immutable identity validation, staging path containment, and content-hash validation mandatory.
- [x] Remove obsolete CLI wiring and remote install validator code.

### Task 4: Verify Behavior And Performance Boundary

**Files:**
- Test: `internal/app/marketplace/install_test.go`
- Test: `internal/app/skills/apply_test.go`

- [x] Run focused Marketplace and Apply tests, including race detection.
- [x] Run `go test ./... -count=1`.
- [x] Run frontend tests, typecheck, lint, and build because the installation contract is user-facing.
- [x] Run `git diff --check` and inspect the final scoped diff.

### Task 5: Remove Remaining Install Latency

**Files:**
- Modify: `internal/app/marketplace/skills_sh.go`
- Modify: `internal/app/marketplace/service.go`
- Modify: `internal/app/marketplace/github.go`
- Modify: `internal/cli/root.go`
- Test: `internal/app/marketplace/skills_sh_test.go`
- Test: `internal/app/marketplace/install_test.go`
- Test: `internal/app/marketplace/github_test.go`

- [x] Prove `FindItem` requests only the exact detail and never invokes search or bulk description hydration.
- [x] Cache exact catalog item metadata, including the server-only source-path hint.
- [x] Replace install-time GitHub metadata + commit + tarball requests with one shallow Git clone.
- [x] Add repository cache refresh through `git fetch --depth 1` and local materialization.
- [x] Preserve exact-path selection, immutable revision, file limits, special-file rejection, and deterministic content hash.
- [x] Verify real isolated `azure-ai` Intent timing: first `6.55s`, warm `2.42s` and `2.34s`.
