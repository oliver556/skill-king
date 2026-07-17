# Tailwind Utility-First Migration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace hand-written visual CSS with TailwindCSS utilities and Lucide icons without changing v10 visuals or behavior.

**Architecture:** Semantic theme variables remain in `tokens.css` and `themes.css`. Vue templates own ordinary visual styling through Tailwind utilities. CSS remains only where a utility cannot express the behavior clearly.

**Tech Stack:** Vue 3, TypeScript, TailwindCSS 4, shadcn-vue source components, Reka UI, Lucide, Vitest, Playwright.

---

### Task 1: Lock the baseline

- [x] Add visual snapshot coverage for core pages, themes, viewports, and dialogs.
- [x] Add a source policy test that rejects interface glyphs replaced by Lucide.
- [x] Run the policy test and verify it fails on current glyphs.

### Task 2: Replace interface glyphs

- [x] Replace Sidebar, Assets, Marketplace, and row-action glyphs with Lucide components.
- [x] Replace CSS-drawn navigation chevrons with Lucide components.
- [x] Run focused tests, typecheck, and browser checks.

### Task 3: Migrate Shell and shared page styles

- [x] Move AppShell, Sidebar, TopBar, shared page, Overview, and Settings styles into Tailwind utilities.
- [x] Remove migrated selectors from `styles/index.css`.
- [x] Verify desktop, compact sidebar, mobile drawer, Light, and Dark snapshots.

### Task 4: Migrate Assets

- [x] Move Assets page, workspace, controls, source groups, detail panels, dialogs, and skeleton styles into Tailwind utilities.
- [x] Keep only document scrollbar and non-trivial animation CSS.
- [x] Verify list/card, grouped/ungrouped, loading/detail/reading/remove, and mobile states.

### Task 5: Migrate Marketplace and App Dialog styles

- [x] Move Marketplace page, controls, cards, detail/install dialogs, AppDialog, and AppDialogContent styles into Tailwind utilities.
- [x] Verify Marketplace list/card/detail/install and responsive states.

### Task 6: Clean and verify

- [x] Remove empty style blocks and unused semantic visual selectors.
- [x] Record remaining CSS exceptions in the frontend standard.
- [x] Run Unit Test, E2E, Typecheck, ESLint, Build, Axe, forbidden-control scan, and visual snapshots.
- [x] Record final CSS line count and migration result.
