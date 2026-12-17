# Plugin Source-Grouped Inventory Implementation Plan

> Partially superseded: Marketplace grouping remains valid, but takeover/managed-state controls are replaced by install, enabled, update, health, and uninstall lifecycle states.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the flat Plugin inventory with a compact Marketplace-grouped management view matching the approved V13 prototype.

**Architecture:** Keep `PluginsPage.vue` responsible for API orchestration and operation dialogs. Make `PluginEntityList.vue` own local search/filter derivation, while `PluginSourceGroup.vue` and `PluginEntityRow.vue` render one source and one Plugin respectively through typed props and emitted operations.

**Tech Stack:** Vue 3, `<script setup lang="ts">`, Vue Testing Library, Vitest, Tailwind utility classes, lucide-vue-next.

---

### Task 1: Specify grouped inventory behavior

**Files:**
- Modify: `frontend/src/features/plugins/components/__tests__/PluginEntityList.spec.ts`

- [ ] Add tests using Plugins from `openai-bundled`, `openai-primary-runtime`, and `openai-curated`.
- [ ] Assert each Marketplace renders once as a group heading and repeated row-level source badges are absent.
- [ ] Assert descriptions use the compact truncation contract.
- [ ] Assert search matches Plugin name, description, Marketplace, and component name.
- [ ] Assert management-state filtering updates visible groups and result count.
- [ ] Assert a Marketplace group can collapse and expand.
- [ ] Run `npm run test:unit --prefix frontend -- PluginEntityList.spec.ts` and verify failures describe missing controls/grouping.

### Task 2: Implement the grouped inventory components

**Files:**
- Create: `frontend/src/features/plugins/components/PluginEntityRow.vue`
- Create: `frontend/src/features/plugins/components/PluginSourceGroup.vue`
- Modify: `frontend/src/features/plugins/components/PluginEntityList.vue`
- Modify: `frontend/src/features/plugins/i18n.ts`
- Modify: `frontend/src/features/plugins/pages/PluginsPage.vue`

- [ ] Add localized search, state-filter, result-count, source-kind, collapse, expand, and no-match copy.
- [ ] Build `PluginEntityRow.vue` with one-line desktop description, two-line mobile description, version, component counts, and existing takeover/update/view events.
- [ ] Build `PluginSourceGroup.vue` with Marketplace identity, source classification, item count, and accessible collapse state.
- [ ] In `PluginEntityList.vue`, store only `query` and `managementState` as local state; derive grouped visible records with `computed`.
- [ ] Update `PluginsPage.vue` description and summary badges to emphasize installed count, takeover count, and source count.
- [ ] Run the focused test and verify it passes.

### Task 3: Verify the real page

**Files:**
- Modify if required by findings: `frontend/e2e/plugin-workflows.spec.ts`

- [ ] Run `npm run test:unit --prefix frontend`.
- [ ] Run `npm run typecheck --prefix frontend`.
- [ ] Run `npm run lint --prefix frontend`.
- [ ] Run `npm run build --prefix frontend`.
- [ ] Run the Plugin Playwright workflow against the local app.
- [ ] Capture desktop and 390px mobile screenshots; verify no horizontal overflow, overlap, or clipped controls.
- [ ] Run `git diff --check`.

No commit step: current worktree contains the user's uncommitted Plugin implementation, and this request did not authorize committing it.
