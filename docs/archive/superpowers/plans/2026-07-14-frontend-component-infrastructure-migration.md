# Frontend Component Infrastructure Migration Implementation Plan

> **Status:** Completed on 2026-07-14.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the hand-written frontend UI foundation with TailwindCSS, shadcn-vue source components, reusable app-level composition components, and independently testable business components without changing the current visual result.

**Architecture:** Pages compose feature components; feature components compose app-level patterns and `components/ui` primitives. Reka UI remains behind the shadcn-vue layer. Dialogs share one fixed-header, scrolling-content, fixed-footer shell, while each feature owns its content and skeleton layout.

**Tech Stack:** Vue 3, TypeScript, Vite, TailwindCSS, shadcn-vue, Reka UI, Vitest, Vue Testing Library, ESLint, Playwright.

---

### Task 1: Add the build, test, and documentation foundation

**Files:**
- Modify: `frontend/package.json`
- Modify: `frontend/vite.config.ts`
- Modify: `frontend/tsconfig.json`
- Create: `frontend/components.json`
- Create: `frontend/vitest.config.ts`
- Create: `frontend/eslint.config.js`
- Create: `frontend/src/test/setup.ts`
- Create: `frontend/src/test/render.ts`

- [x] Install TailwindCSS, shadcn-vue runtime dependencies, Vitest, Vue Testing Library, ESLint, and Playwright test dependencies.
- [x] Add `lint`, `test:unit`, and `test:e2e` scripts.
- [x] Configure the TailwindCSS Vite plugin without removing the current stylesheet.
- [x] Configure Vitest with jsdom and the shared setup file.
- [x] Configure ESLint for Vue SFC and TypeScript.
- [x] Run `npm run typecheck` and `npm run build`; expect both to pass before component migration.

### Task 2: Build the UI primitive layer with tests first

**Files:**
- Create: `frontend/src/lib/utils.ts`
- Create: `frontend/src/components/ui/button/Button.vue`
- Create: `frontend/src/components/ui/button/index.ts`
- Create: `frontend/src/components/ui/input/Input.vue`
- Create: `frontend/src/components/ui/input/index.ts`
- Create: `frontend/src/components/ui/select/Select.vue`
- Create: `frontend/src/components/ui/select/index.ts`
- Create: `frontend/src/components/ui/checkbox/Checkbox.vue`
- Create: `frontend/src/components/ui/checkbox/index.ts`
- Create: `frontend/src/components/ui/badge/Badge.vue`
- Create: `frontend/src/components/ui/badge/index.ts`
- Create: `frontend/src/components/ui/skeleton/Skeleton.vue`
- Create: `frontend/src/components/ui/skeleton/index.ts`
- Test: `frontend/src/components/ui/__tests__/form-primitives.spec.ts`

- [x] Write tests for Button variants, disabled/loading behavior, Input/Select/Checkbox models, Badge variants, and Skeleton accessibility.
- [x] Run the tests and verify they fail because the components do not exist.
- [x] Implement the minimum typed components using shadcn-vue conventions and Tailwind classes mapped to the current visual tokens.
- [x] Run the focused tests and verify they pass.
- [x] Run typecheck and lint.

### Task 3: Build Dialog and AppDialog with tests first

**Files:**
- Create: `frontend/src/components/ui/dialog/*`
- Create: `frontend/src/components/ui/alert-dialog/*`
- Create: `frontend/src/components/app/AppDialog.vue`
- Create: `frontend/src/components/app/AppDialogContent.vue`
- Create: `frontend/src/components/app/AppFormField.vue`
- Test: `frontend/src/components/app/__tests__/AppDialog.spec.ts`

- [x] Write failing tests for open state, title/description wiring, Esc close, overlay close, fixed header/footer slots, and the scrolling content region.
- [x] Implement shadcn-vue Dialog primitives on Reka UI.
- [x] Implement AppDialog as a three-row grid using `auto minmax(0, 1fr) auto`.
- [x] Implement AlertDialog for destructive confirmation.
- [x] Verify focused tests, typecheck, and lint pass.

### Task 4: Split and migrate the Skill dialogs with tests first

**Files:**
- Create: `frontend/src/features/assets/components/SkillDetailSkeleton.vue`
- Create: `frontend/src/features/assets/components/SkillRemoveDialog.vue`
- Modify: `frontend/src/features/assets/components/SkillDetailDialog.vue`
- Modify: `frontend/src/features/assets/components/SkillDocumentPanel.vue`
- Modify: `frontend/src/features/assets/components/SkillHarnessPanel.vue`
- Modify: `frontend/src/features/assets/components/SkillLocationsPanel.vue`
- Delete: `frontend/src/features/assets/composables/useModalFocus.ts`
- Test: `frontend/src/features/assets/components/__tests__/SkillDetailDialog.spec.ts`

- [x] Write failing tests proving the business skeleton renders independently and the dialog switches between loading, detail, reading, and remove confirmation states.
- [x] Build `SkillDetailSkeleton` only from the base Skeleton component.
- [x] Replace the hand-written Teleport shell with AppDialog.
- [x] Move destructive confirmation to SkillRemoveDialog using AlertDialog.
- [x] Replace all buttons and badges in the Skill detail subtree with UI primitives.
- [x] Verify the current dimensions, scroll boundaries, and visual classes remain unchanged.
- [x] Run focused tests, typecheck, lint, and build.

### Task 5: Migrate remaining dialogs and controls

**Files:**
- Modify: `frontend/src/features/assets/components/ImportSkillDialog.vue`
- Modify: `frontend/src/features/marketplace/components/MarketplaceSkillDialog.vue`
- Modify: `frontend/src/features/assets/components/SkillWorkspaceControls.vue`
- Modify: `frontend/src/features/marketplace/components/MarketplaceControls.vue`
- Modify: `frontend/src/features/assets/pages/AssetsPage.vue`
- Modify: `frontend/src/features/marketplace/pages/MarketplacePage.vue`
- Modify: `frontend/src/shell/TopBar.vue`
- Modify: `frontend/src/shell/Sidebar.vue`
- Modify: remaining Vue files containing native interactive controls
- Test: `frontend/src/features/marketplace/components/__tests__/MarketplaceSkillDialog.spec.ts`

- [x] Write failing tests for Import stage changes and Marketplace detail/install state changes.
- [x] Move Import and Marketplace dialogs to AppDialog.
- [x] Replace native inputs, selects, checkboxes, and buttons in feature and page files.
- [x] Preserve current labels, spacing, dimensions, and responsive order.
- [x] Run tests and static checks.

### Task 6: Split theme styles and remove the old UI foundation

**Files:**
- Create: `frontend/src/styles/tokens.css`
- Create: `frontend/src/styles/themes.css`
- Modify: `frontend/src/styles/index.css`
- Modify: component-scoped styles that depend on `.btn`, `.icon-btn`, `.seg-button`, `.modal-*`, or `.skeleton-*`

- [x] Move semantic variables and theme overrides into dedicated files.
- [x] Remove old global button, modal, badge, segmented-control, input, and skeleton component styles after all consumers migrate.
- [x] Search feature and page files for forbidden native controls and old UI classes; expect no unapproved matches.
- [x] Run unit tests, typecheck, lint, and build.

### Task 7: Browser and visual regression verification

**Files:**
- Create: `frontend/e2e/component-infrastructure.spec.ts`
- Modify: `frontend/playwright.config.ts`

- [x] Add smoke coverage for Skill loading/detail/reading/remove, Import, Marketplace detail/install, theme switching, and mobile navigation.
- [x] Verify 1440 x 900, 1024 x 768, and 390 x 844 in both themes.
- [x] Assert no horizontal overflow and no browser console errors.
- [x] Assert the Dialog header/footer positions remain stable while content scrolls.
- [x] Compare screenshots to the pre-migration visual baseline and fix only migration regressions.
- [x] Run the complete verification suite and record zero failures.
