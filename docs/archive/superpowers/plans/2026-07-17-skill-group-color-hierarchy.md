# Skill Group Color Hierarchy Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Apply approved cold-blue group header, deep content slot, and raised Skill row colors to the V12 prototype in both themes.

**Architecture:** Keep the existing HTML and interaction model intact. Add semantic color tokens to the existing dark and light theme blocks, then route the four source-group surfaces and their borders through those tokens.

**Tech Stack:** Static HTML/CSS/JavaScript, Node.js built-in test runner, Playwright visual verification.

---

### Task 1: Lock the color contract

**Files:**
- Create: `output/designs/skill-manager-sidebar-v12.test.mjs`
- Test: `output/designs/skill-manager-sidebar-v12.test.mjs`

- [ ] **Step 1: Write the failing CSS contract test**

```js
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

const html = readFileSync(
  new URL("./skill-manager-sidebar-v12.html", import.meta.url),
  "utf8",
);

test("V12 source groups use approved hierarchy tokens", () => {
  const required = [
    "--skill-group: #0f1721;",
    "--skill-group-head: #172535;",
    "--skill-group-items: #0a111a;",
    "--skill-row: #111a24;",
    "--skill-group: #e7edf4;",
    "--skill-group-head: #dce7f1;",
    "--skill-group-items: #edf3f8;",
    "--skill-row: #fbfcfe;",
    "background: var(--skill-group-head);",
    "background: var(--skill-group-items);",
    "background: var(--skill-row);",
  ];

  for (const value of required) {
    assert.match(html, new RegExp(value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")));
  }
});
```

- [ ] **Step 2: Run test and verify RED**

Run: `node --test output/designs/skill-manager-sidebar-v12.test.mjs`

Expected: FAIL because `--skill-group` and related tokens do not exist.

### Task 2: Apply scheme A to V12

**Files:**
- Modify: `output/designs/skill-manager-sidebar-v12.html:8-75`
- Modify: `output/designs/skill-manager-sidebar-v12.html:2228-2295`
- Test: `output/designs/skill-manager-sidebar-v12.test.mjs`

- [ ] **Step 1: Add dark and light semantic tokens**

Add to `:root`:

```css
--skill-group: #0f1721;
--skill-group-head: #172535;
--skill-group-items: #0a111a;
--skill-row: #111a24;
--skill-group-line: rgba(116, 151, 181, .25);
--skill-group-divider: rgba(137, 224, 183, .18);
--skill-row-line: rgba(223, 233, 245, .10);
```

Override inside `html[data-theme="light"]`:

```css
--skill-group: #e7edf4;
--skill-group-head: #dce7f1;
--skill-group-items: #edf3f8;
--skill-row: #fbfcfe;
--skill-group-line: rgba(23, 33, 49, .16);
--skill-group-divider: rgba(20, 122, 83, .18);
--skill-row-line: rgba(23, 33, 49, .10);
```

- [ ] **Step 2: Route group surfaces through tokens**

```css
.local-source-group {
  border-color: var(--skill-group-line);
  background: var(--skill-group);
}
.local-source-head {
  border-bottom-color: var(--skill-group-divider);
  background: var(--skill-group-head);
}
.local-source-items { background: var(--skill-group-items); }
.local-skill-item {
  border-color: var(--skill-row-line);
  background: var(--skill-row);
}
```

- [ ] **Step 3: Run test and verify GREEN**

Run: `node --test output/designs/skill-manager-sidebar-v12.test.mjs`

Expected: PASS, 1 test and 0 failures.

### Task 3: Verify visuals and interaction

**Files:**
- Create: `output/playwright/v12-group-hierarchy-desktop-dark.png`
- Create: `output/playwright/v12-group-hierarchy-desktop-light.png`
- Create: `output/playwright/v12-group-hierarchy-mobile-dark.png`

- [ ] **Step 1: Open the V12 prototype and navigate to 本地 Skill**

Open `output/designs/skill-manager-sidebar-v12.html`, activate the local Skill page, and keep source grouping enabled.

- [ ] **Step 2: Verify desktop dark and light themes**

At desktop width, capture both themes. Confirm group header, content slot, and Skill rows read as three distinct layers; collapse and expand one group; confirm no layout shift.

- [ ] **Step 3: Verify mobile dark theme**

At mobile width, capture the same page. Confirm no horizontal overflow, clipped labels, or overlapping actions.

- [ ] **Step 4: Run final checks**

Run:

```bash
node --test output/designs/skill-manager-sidebar-v12.test.mjs
git diff --check -- output/designs/skill-manager-sidebar-v12.html output/designs/skill-manager-sidebar-v12.test.mjs
```

Expected: test PASS and `git diff --check` exits 0 with no output.
