# Global Refresh Skill Rescan Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make the global Refresh button discover filesystem Skill changes.

**Architecture:** Reuse the existing Vue Query scan mutation in `Sidebar.vue`. Its success invalidation refreshes managed and review queries without changing backend list semantics.

**Tech Stack:** Vue 3, TypeScript, TanStack Vue Query, Vitest, Testing Library.

---

### Task 1: Wire global Refresh to Skill scan

**Files:**
- Create: `frontend/src/shell/__tests__/Sidebar.spec.ts`
- Modify: `frontend/src/shell/Sidebar.vue`

- [x] Write a component test that clicks Refresh and expects `mutateAsync(undefined)` once.
- [x] Write a component test that renders the scan mutation pending and expects Refresh disabled.
- [x] Run the focused test and confirm it fails because Refresh has no handler.
- [x] Import and instantiate `useScanSkillsMutation` in Sidebar.
- [x] Bind Refresh click to a guarded async handler and bind pending state to disabled/spinning UI.
- [x] Run focused tests, frontend lint, and existing Skill API/query tests.
- [x] Verify in a real browser that a manually copied canonical Skill appears in Needs review after Refresh.
