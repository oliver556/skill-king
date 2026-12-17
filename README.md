<h1 align="center">Skill King</h1>

[中文说明](README.zh-CN.md) · [文档导航中心](DOCS.md) · [PRD](docs/01-prd.md)

<p align="center">
  <strong>Local-first control plane for AI coding agent assets — One Go Core, Dual Shells (Vue Web UI + macOS SwiftUI).</strong><br />
  Manage Skills, Rules, Hooks, MCP Servers, Slash Commands, Codex Plugins, and local AI CLI tools with Plan/Apply preview, mandatory backups, and one-click rollback.
</p>

<p align="center">
  <a href="https://www.gnu.org/licenses/agpl-3.0.html">
    <img src="https://img.shields.io/badge/license-AGPL--3.0-111827?style=flat-square" alt="License: AGPL-3.0" />
  </a>
</p>

## Why Skill King exists

AI coding extensions and configurations are scattered across Codex, Claude Code, Cursor, OpenCode, OpenClaw, and Antigravity. Skill King unifies them on your local machine with zero telemetry and strict filesystem safety boundaries:

- **One Core, Dual Shells**: A single Go binary (`cmd/skill-king`) owns all scanning, planning, locking, backup, apply, and rollback logic; Vue 3 Web UI (`frontend/`) and native macOS 26 SwiftUI app (`macos/`) stay thin shells consuming `api/openapi.yaml`.
- **Safe Write Pipeline**: Preview impact paths before writing (`Plan`), enforce cross-process locks and content-hash freshness checks, take mandatory backups, auto-rollback on failure, and support manual rollback from operation history.
- **Zero Telemetry & Local Privacy**: Runs on `127.0.0.1` by default (plus 32-byte stdin Bearer Token in Sidecar mode), masks sensitive MCP env values, sanitizes `$HOME` in Doctor reports, and never uploads local configs.

## Current Capabilities (v0.1.0 Baseline)

- **Overview & Doctor**: Unified cross-asset counts, pending review queues with per-module fault isolation, and environment/path/permission diagnostics (`skill-king doctor` / `/api/doctor`).
- **Skills Lifecycle**: Read-only scan across 6 Harnesses, multi-manager provenance attribution, canonical adoption & per-harness symlink toggles, managed Skill editing, three-way upstream merge, and `skills.sh` + immutable GitHub revision installation.
- **Cross-Tool Governance**:
  - **Rules**: Five-tool scan, unmanaged block adoption/deduplication, ordering, Diff preview, and `SKILL_KING_MANAGED_START/END` managed-block sync.
  - **Hooks**: Five-source hook audit, zombie hook detection, and backup-protected cleanup with read-only plugin hook protection.
  - **MCP Servers**: Five-tool scan, `maskedEnv` secret redaction, and one-click `broken_path` repair.
  - **Slash Commands**: Five-tool `.md` command drift detection and backup-protected sync/delete.
- **Codex Plugins & AI Tools**: Codex Plugin discovery, source grouping, registration-chain takeover, and lifecycle Plan/Apply; 12-item AI tool registry (6 managed CLIs + 6 read-only desktop apps) with configurable npm registry mirror and fallback.
- **Unified Logs, Rollback & Settings**: Streaming application logs (SSE), aggregated Skill/Plugin/Tool operations, history manual Rollback Plan/Apply, and full-screen Settings workspace (`Cmd+,` on macOS).

## Quick Start (Local Build & Dev)

```sh
# 1. Build Go CLI binary
go build -o skill-king ./cmd/skill-king

# 2. Check local environment & paths
./skill-king doctor

# 3. Start local web UI (or run full dev stack)
npm run dev

# 4. Build local macOS SwiftUI dev app (macOS 26+)
bash packaging/macos/build-dev-app.sh
```

## Verification & Governance

All automated tests and smoke checks run in isolated temporary sandboxes and never touch your real `$HOME`:

```sh
# Isolated full smoke test (Go + Vue + Swift + sandbox HTTP smoke)
bash scripts/smoke-test.sh

# Engineering consistency check (PRD / traceability / tests / commits / OpenAPI / DOCS.md)
bash scripts/check.sh
```

See [DOCS.md](DOCS.md) for the complete documentation index and [AGENTS.md](AGENTS.md) for engineering & CR rules.
