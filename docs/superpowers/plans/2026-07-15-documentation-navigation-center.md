# Documentation Navigation Center Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Create one categorized Markdown navigation center linking to every project Markdown document without changing source documents.

**Architecture:** Add a hand-maintained `DOCS.md` at repository root. Use relative Markdown links and page-local category anchors; keep generated test documentation in a separate category.

**Tech Stack:** Markdown, shell verification

---

### Task 1: Create and verify the navigation center

**Files:**
- Create: `DOCS.md`
- Verify: every project `.md` file except `DOCS.md`

- [x] **Step 1: Capture the expected document set**

Run:

```bash
rg --files -g '*.md' -g '!node_modules/**' -g '!dist/**' -g '!build/**' | sort
```

Expected: every current project Markdown path, including this plan, the approved design, and generated test Markdown.

- [x] **Step 2: Create the categorized navigation**

Create `DOCS.md` with:

- A short purpose and maintenance note.
- A page-local table of contents.
- Categories for project entry points, product and requirements, architecture, development standards, references, API, designs, implementation plans, and test artifacts.
- One relative link, path, and concise description for every expected Markdown document.
- No copied source-document body content.

- [x] **Step 3: Verify completeness and uniqueness**

Compare the expected Markdown paths with the sorted link targets in `DOCS.md`:

```bash
diff -u \
  <(rg --files -g '*.md' -g '!node_modules/**' -g '!dist/**' -g '!build/**' | rg -v '^DOCS\.md$' | sort) \
  <(rg -o '\]\([^#][^)]*\.md\)' DOCS.md | sed -E 's/^\]\((.*)\)$/\1/' | sort)
```

Expected: no output and exit status 0.

- [x] **Step 4: Verify every linked source exists**

```bash
rg -o '\]\([^#][^)]*\.md\)' DOCS.md \
  | sed -E 's/^\]\((.*)\)$/\1/' \
  | while IFS= read -r file; do
      [ -f "$file" ] || printf 'missing\t%s\n' "$file"
    done
```

Expected: no output.

- [x] **Step 5: Confirm source documents remain untouched**

```bash
git status --short
```

Expected: this work adds only `DOCS.md` and this implementation plan; pre-existing user changes remain unchanged.
