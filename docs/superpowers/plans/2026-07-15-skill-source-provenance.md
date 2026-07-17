# Skill Source Provenance Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (- [ ]) syntax for tracking.

**Goal:** Resolve trustworthy Skill repository provenance, group Skills by repository, distinguish external availability from Skill King ownership, persist provenance on adoption, and replace placeholder/local-path source UI with real repository links.

**Architecture:** Add a read-only provenance resolver chain under internal/app/skills, normalize evidence into domain types, and attach the result before merge grouping. Persist normalized provenance in Skill King manifests and adopt Plans. Expose provenance through OpenAPI, then render repository links and external Harness state without duplicating local paths.

**Tech Stack:** Go 1.24, database/sql with existing modernc.org/sqlite, YAML frontmatter, OpenAPI/oapi-codegen, Vue 3 Composition API, TypeScript, Vitest, Testing Library, Playwright.

**Execution rule:** Repository instructions prohibit automatic commits unless the user explicitly requests them. Each task ends with a diff/test checkpoint instead of a commit.

---

## File Map

- Domain/parser: internal/domain/skill.go, internal/app/skills/parser.go, and tests.
- Resolver: new internal/app/skills/provenance*.go files for intrinsic, Git, Plugin, Skill Manager, and CC Switch evidence.
- Scan/persistence: merge.go, manifest, Plan, planner, apply, and tests.
- API: api/openapi.yaml, generated Go/TypeScript, HTTP mapper/tests.
- UI: Skill models, view mappers, source group, detail, Harness panel, workspace, i18n, and tests.
- E2E: frontend/e2e/skill-source-provenance.spec.ts.

---

### Task 1: Define Provenance Domain and Parse Intrinsic Metadata

**Files:**
- Modify: internal/domain/skill.go
- Modify: internal/domain/skill_test.go
- Modify: internal/app/skills/parser.go
- Modify: internal/app/skills/parser_test.go

- [ ] **Step 1: Write failing tests**

~~~go
func TestParseSkillDirectoryReadsIntrinsicSourceMetadata(t *testing.T) {
    root := t.TempDir()
    writeTestFile(t, filepath.Join(root, "SKILL.md"), `---
name: grill-me
source_kind: github
source_locator: github:mattpocock/skills/grill-me
repository: https://github.com/mattpocock/skills
---
`)
    parsed := ParseSkillDirectory(root)
    if parsed.SourceKind != "github" || parsed.SourceLocator != "github:mattpocock/skills/grill-me" {
        t.Fatalf("source metadata = %#v", parsed)
    }
    if parsed.RepositoryURL != "https://github.com/mattpocock/skills" {
        t.Fatalf("repository URL = %q", parsed.RepositoryURL)
    }
}

func TestSkillProvenanceKnownRepository(t *testing.T) {
    provenance := SkillProvenance{
        Kind: ProvenanceKindGitHub,
        RepositoryID: "github:mattpocock/skills",
        RepositoryURL: "https://github.com/mattpocock/skills",
    }
    if !provenance.KnownRepository() {
        t.Fatal("expected repository-backed provenance")
    }
}
~~~

- [ ] **Step 2: Verify RED**

~~~bash
go test ./internal/domain ./internal/app/skills -run 'TestSkillProvenanceKnownRepository|TestParseSkillDirectoryReadsIntrinsicSourceMetadata' -count=1
~~~

Expected: compile failure for missing provenance and parser fields.

- [ ] **Step 3: Add domain types**

~~~go
type ProvenanceKind string

const (
    ProvenanceKindGitHub ProvenanceKind = "github"
    ProvenanceKindGit ProvenanceKind = "git"
    ProvenanceKindPlugin ProvenanceKind = "plugin"
    ProvenanceKindLocalUnknown ProvenanceKind = "local_unknown"
)

type SourceEvidenceKind string

const (
    SourceEvidenceSkillMetadata SourceEvidenceKind = "skill_metadata"
    SourceEvidenceGitRemote SourceEvidenceKind = "git_remote"
    SourceEvidencePluginManifest SourceEvidenceKind = "plugin_manifest"
    SourceEvidenceManagerMetadata SourceEvidenceKind = "manager_metadata"
    SourceEvidenceSkillKingManifest SourceEvidenceKind = "skill_king_manifest"
)

type SkillProvenance struct {
    Kind ProvenanceKind `json:"kind,omitempty"`
    RepositoryID string `json:"repositoryId,omitempty"`
    RepositoryLabel string `json:"repositoryLabel,omitempty"`
    RepositoryURL string `json:"repositoryUrl,omitempty"`
    Revision string `json:"revision,omitempty"`
    SourcePath string `json:"sourcePath,omitempty"`
    SourceURL string `json:"sourceUrl,omitempty"`
    EvidenceKind SourceEvidenceKind `json:"evidenceKind,omitempty"`
}
~~~

Add Provenance to SkillAsset. Extend ParsedSkill and YAML frontmatter with source_kind, source_locator, repository, and github. Prefer repository; use github only when repository is empty.

- [ ] **Step 4: Verify GREEN and inspect diff**

~~~bash
go test ./internal/domain ./internal/app/skills -run 'TestSkillProvenanceKnownRepository|TestParseSkillDirectoryReadsIntrinsicSourceMetadata' -count=1
git diff -- internal/domain/skill.go internal/app/skills/parser.go
~~~

Expected: PASS; no content-hash behavior changes.

---

### Task 2: Implement Resolver Chain and Git Evidence

**Files:**
- Create: internal/app/skills/provenance.go
- Create: internal/app/skills/provenance_git.go
- Create: internal/app/skills/provenance_plugin.go
- Create: internal/app/skills/provenance_test.go

- [ ] **Step 1: Write failing resolver tests**

Cover intrinsic metadata winning over Git-derived data, GitHub SSH/HTTPS normalization, exact tree URL generation, and unknown fallback.

~~~go
func TestResolveProvenancePrefersIntrinsicMetadata(t *testing.T) {
    parsed := ParsedSkill{Name: "grill-me", SourceKind: "github", SourceLocator: "github:mattpocock/skills/grill-me"}
    got, diagnostics := ResolveSkillProvenance(ProvenanceOptions{}, "/tmp/grill-me", parsed)
    if len(diagnostics) != 0 {
        t.Fatalf("diagnostics = %#v", diagnostics)
    }
    if got.RepositoryID != "github:mattpocock/skills" ||
        got.EvidenceKind != domain.SourceEvidenceSkillMetadata {
        t.Fatalf("provenance = %#v", got)
    }
}
~~~

Create a temporary Git fixture containing .git/config, .git/HEAD, and skills/engineering/grill-with-docs/SKILL.md. Assert remote, revision, relative path, and source URL. Create a Plugin fixture with an ancestor .claude-plugin/plugin.json containing repository metadata and assert Plugin evidence resolves when no intrinsic/Git evidence exists.

Add a conflict test where intrinsic metadata and Plugin metadata point to different repositories. Expect a source_evidence_conflict diagnostic and no repository-backed provenance.

- [ ] **Step 2: Verify RED**

~~~bash
go test ./internal/app/skills -run 'TestResolveProvenance|TestGitProvenance' -count=1
~~~

Expected: missing resolver symbols.

- [ ] **Step 3: Implement resolver contract**

~~~go
type ProvenanceOptions struct {
    HomeDir string
}

type provenanceAdapter interface {
    Resolve(root string, parsed ParsedSkill) (domain.SkillProvenance, bool, []domain.SkillDiagnostic)
}

func ResolveSkillProvenance(
    options ProvenanceOptions,
    root string,
    parsed ParsedSkill,
) (domain.SkillProvenance, []domain.SkillDiagnostic)
~~~

Order: intrinsic metadata, Git, Plugin manifest, Skill Manager, CC Switch, unknown fallback. Collect authoritative matches before choosing. Matching repository IDs may enrich missing revision/path fields; conflicting repository IDs return source_evidence_conflict and unknown provenance. Normalize repository URLs and escape revision/path segments.

- [ ] **Step 4: Implement Git evidence**

Walk ancestors for .git; support directory and worktree pointer file. Read origin from config and revision from HEAD. Cache repository roots during one scan; do not start one git process per Skill.

~~~go
type gitRepository struct {
    root string
    gitDir string
    remote string
    revision string
}
~~~

Implement Plugin evidence by walking ancestors only until the discovered package boundary, reading known repository/homepage fields from .claude-plugin/plugin.json, .claude-plugin/marketplace.json, and .codex-plugin/plugin.json. Accept only absolute HTTPS GitHub repository URLs; malformed fields produce a recoverable diagnostic.

- [ ] **Step 5: Verify GREEN and inspect diff**

~~~bash
go test ./internal/app/skills -run 'TestResolveProvenance|TestGitProvenance|TestPluginProvenance|TestProvenanceConflict' -count=1
git diff -- internal/app/skills/provenance.go internal/app/skills/provenance_git.go internal/app/skills/provenance_plugin.go internal/app/skills/provenance_test.go
~~~

Expected: PASS; unknown sources receive no fabricated repository.

---

### Task 3: Add Skill Manager and CC Switch Evidence Adapters

**Files:**
- Create: internal/app/skills/provenance_skill_manager.go
- Create: internal/app/skills/provenance_ccswitch.go
- Create: internal/app/skills/provenance_external_test.go

- [ ] **Step 1: Write failing Skill Manager fixture test**

Create app-data/manifest.json and app-data/shared/{grill-me,grill-with-docs}. Use packageDir, sourceKind, sourceLocator, sourceRef, sourcePath. Assert one repository ID and two exact source URLs.

- [ ] **Step 2: Write failing CC Switch SQLite fixture test**

Create the real skills table and insert:

~~~sql
INSERT INTO skills (
  id,name,directory,repo_owner,repo_name,repo_branch,readme_url,
  enabled_claude,enabled_codex,enabled_gemini,enabled_opencode,
  enabled_hermes,installed_at,updated_at
) VALUES (
  'mattpocock/skills/grill-me','grill-me','grill-me','mattpocock','skills','main',
  'https://github.com/mattpocock/skills/blob/main/skills/productivity/grill-me/SKILL.md',
  1,0,0,0,0,1,0
);
~~~

Assert no DB match for a path outside the configured CC Switch skills root.

- [ ] **Step 3: Verify RED**

~~~bash
go test ./internal/app/skills -run 'TestSkillManagerProvenance|TestCCSwitchProvenance' -count=1
~~~

Expected: missing adapters.

- [ ] **Step 4: Implement Skill Manager adapter**

Only match a direct child of a shared directory whose sibling manifest contains matching packageDir.

~~~go
type skillManagerManifestEntry struct {
    PackageDir string `json:"packageDir"`
    SourceKind string `json:"sourceKind"`
    SourceLocator string `json:"sourceLocator"`
    SourceRef string `json:"sourceRef"`
    SourcePath string `json:"sourcePath"`
}
~~~

Malformed evidence returns recoverable source_evidence_unreadable or source_evidence_conflict diagnostics.

- [ ] **Step 5: Implement CC Switch adapter**

Resolve ~/.cc-switch/skills plus skillStorageLocation from settings. Open SQLite read-only and query by directory. Build repository identity from repo_owner/repo_name. Convert same-repository /blob/<ref>/<path>/SKILL.md to /tree/<ref>/<path>.

- [ ] **Step 6: Verify GREEN and inspect diff**

~~~bash
go test ./internal/app/skills -run 'TestSkillManagerProvenance|TestCCSwitchProvenance' -count=1
git diff -- internal/app/skills/provenance_skill_manager.go internal/app/skills/provenance_ccswitch.go internal/app/skills/provenance_external_test.go
~~~

Expected: PASS; adapters are read-only and path-gated.

---

### Task 4: Integrate Grouping and External Availability

**Files:**
- Modify: internal/app/skills/merge.go
- Modify: internal/app/skills/merge_test.go
- Modify: internal/app/skills/scanner_test.go

- [ ] **Step 1: Write failing repository grouping test**

Scan two candidate symlinks backed by the same repository evidence.

~~~go
if len(snapshot.SourceGroups) != 1 {
    t.Fatalf("groups = %d", len(snapshot.SourceGroups))
}
group := snapshot.SourceGroups[0]
if group.Source.RepositoryID != "github:mattpocock/skills" || len(group.Skills) != 2 {
    t.Fatalf("group = %#v", group)
}
~~~

- [ ] **Step 2: Write failing Binding test**

Candidate observed through Codex must have availability=direct and bindingState=disabled because Skill King has no ownership claim.

- [ ] **Step 3: Verify RED**

~~~bash
go test ./internal/app/skills -run 'TestScanGroupsCandidatesByRepository|TestCandidateExternalSymlinkIsAvailableButNotEnabled' -count=1
~~~

Expected: two groups and/or direct_enabled.

- [ ] **Step 4: Resolve provenance before addAsset**

Add provenance to assetIdentity. Add RepositoryID, RepositoryLabel, and RepositoryURL to domain.SkillSource. Repository-backed sources use repository ID as grouping ID and label as source name; unknown sources retain per-real-path identity. Set asset.Provenance.

~~~go
func externalSource(realPath, name string, provenance domain.SkillProvenance) domain.SkillSource {
    if provenance.KnownRepository() {
        return domain.SkillSource{
            ID: provenance.RepositoryID,
            Kind: domain.SkillSourceKindExternal,
            Name: provenance.RepositoryLabel,
            Path: realPath,
            RepositoryID: provenance.RepositoryID,
            RepositoryLabel: provenance.RepositoryLabel,
            RepositoryURL: provenance.RepositoryURL,
        }
    }
    return domain.SkillSource{
        ID: hashID(realPath),
        Kind: domain.SkillSourceKindExternal,
        Name: name,
        Path: realPath,
    }
}
~~~

- [ ] **Step 5: Require ownership for green Binding**

~~~go
if canonicalPath(targetRealPath) == canonicalPath(asset.PhysicalLocations[0].RealPath) {
    if claimedBinding || asset.ManagementState == domain.ManagementStatePluginComponent {
        return domain.BindingStateDirectEnabled
    }
    return domain.BindingStateDisabled
}
~~~

Preserve observations so candidate availability remains direct/indirect.

- [ ] **Step 6: Verify GREEN and inspect diff**

~~~bash
go test ./internal/app/skills -run 'TestScanGroupsCandidatesByRepository|TestCandidateExternalSymlinkIsAvailableButNotEnabled' -count=1
go test ./internal/app/skills -count=1
git diff -- internal/app/skills/merge.go internal/app/skills/merge_test.go internal/app/skills/scanner_test.go
~~~

Expected: PASS; managed and Plugin behavior unchanged.

---

### Task 5: Pin and Persist Provenance Through Adopt

**Files:**
- Modify: internal/store/manifest.go and manifest_test.go
- Modify: internal/domain/plan.go and plan_test.go
- Modify: internal/app/skills/planner.go and planner_test.go
- Modify: internal/app/skills/apply.go and apply_test.go

- [ ] **Step 1: Write failing compatibility tests**

Load schema version 1 without provenance. Save/reload ManagedSkill with provenance. Keep schema version 1 because the new field is optional.

- [ ] **Step 2: Write failing Plan/apply tests**

Assert adopt Plan copies asset.Provenance, apply persists it, and changed authoritative evidence between Plan/apply returns ErrApplySourceStale.

- [ ] **Step 3: Verify RED**

~~~bash
go test ./internal/store ./internal/domain ./internal/app/skills -run 'Provenance|SourceEvidence' -count=1
~~~

Expected: fields absent and persistence assertions fail.

- [ ] **Step 4: Add fields**

~~~go
type ManagedSkill struct {
    ID string `json:"id"`
    Name string `json:"name"`
    CanonicalPath string `json:"canonicalPath"`
    ContentHash string `json:"contentHash"`
    Provenance domain.SkillProvenance `json:"provenance,omitempty"`
}
~~~

Add Provenance SkillProvenance to domain.Plan. Plan hashing already serializes it.

- [ ] **Step 5: Re-resolve during apply**

Resolve plan.SourcePath again. Compare repository ID, revision, and source path with pinned provenance. Authoritative changes expire apply. Write plan provenance to manifest. Managed scans use manifest provenance with evidenceKind=skill_king_manifest and do not depend on external adapters.

- [ ] **Step 6: Verify GREEN and inspect diff**

~~~bash
go test ./internal/store ./internal/domain ./internal/app/skills -run 'Provenance|SourceEvidence' -count=1
go test ./internal/app/skills -count=1
git diff -- internal/store/manifest.go internal/domain/plan.go internal/app/skills/planner.go internal/app/skills/apply.go
~~~

Expected: PASS; no external manager file mutations.

---

### Task 6: Extend OpenAPI and Frontend Models

**Files:**
- Modify: api/openapi.yaml
- Regenerate: internal/httpserver/openapi/types.gen.go
- Modify: internal/httpserver/skills.go and skills_test.go
- Regenerate: frontend/src/api/generated.ts
- Modify: frontend/src/features/assets/skills/types.ts
- Modify: frontend/src/features/assets/skills/mappers.ts and tests

- [ ] **Step 1: Write failing HTTP contract test**

Assert source exposes repositoryId/repositoryLabel/repositoryUrl and Skill exposes provenance revision/sourcePath/sourceUrl/evidenceKind.

- [ ] **Step 2: Verify RED**

~~~bash
go test ./internal/httpserver -run TestSkillResponsesExposeRepositoryProvenance -count=1
~~~

Expected: fields absent.

- [ ] **Step 3: Add OpenAPI schemas**

Add optional repository fields to SkillSource. Define SkillProvenance. Add optional provenance to SkillSummary/SkillDetail. Keep local paths in PhysicalLocation and Binding only.

- [ ] **Step 4: Regenerate types**

~~~bash
go generate ./internal/httpserver/openapi
cd frontend
npm run api:generate
~~~

Expected: generated types include new fields.

- [ ] **Step 5: Map DTOs**

Add mapSkillProvenance and repository source fields. Preserve undefined when provenance is absent.

- [ ] **Step 6: Verify GREEN and inspect diff**

~~~bash
go test ./internal/httpserver -run TestSkillResponsesExposeRepositoryProvenance -count=1
cd frontend
npm run test:unit -- src/features/assets/skills/__tests__/mappers.spec.ts
git diff -- ../api/openapi.yaml ../internal/httpserver/skills.go src/features/assets/skills
~~~

Expected: PASS; no handwritten duplicate API schema.

---

### Task 7: Render Repository Links and External Harness State

**Files:**
- Modify: frontend/src/features/assets/types.ts
- Modify: frontend/src/features/assets/skills/viewMappers.ts and tests
- Modify: SkillSourceGroup.vue, SkillDetailDialog.vue, SkillHarnessPanel.vue, SkillWorkspace.vue
- Modify: frontend/src/features/assets/i18n.ts
- Modify: related component tests

- [ ] **Step 1: Write failing view tests**

~~~ts
expect(skillBindingCoverage(candidate)).toEqual({ enabled: 0, actionable: 1 });
expect(candidate.harnesses).toEqual([]);
expect(source).toMatchObject({
  name: "mattpocock/skills",
  action: "repository",
  repositoryUrl: "https://github.com/mattpocock/skills",
});
~~~

- [ ] **Step 2: Write failing component tests**

Assert repository and source URL anchors, no local absolute path in main list, candidate Codex data-state=external with 0/5, and managed Codex data-state=enabled with 1/5.

- [ ] **Step 3: Verify RED**

~~~bash
cd frontend
npm run test:unit --   src/features/assets/skills/__tests__/viewMappers.spec.ts   src/features/assets/components/__tests__/SkillSourceGroup.spec.ts   src/features/assets/components/__tests__/SkillDetailDialog.spec.ts   src/features/assets/components/__tests__/SkillHarnessPanel.spec.ts
~~~

Expected: placeholder buttons, repeated paths, or green candidate state fail.

- [ ] **Step 4: Add visual-state helper**

~~~ts
export function bindingVisualState(skill: SkillRecord, binding?: SkillBinding) {
  if (skill.managementState === "candidate" && binding?.availabilityState !== "none") return "external";
  if (binding && isBindingEnabled(binding)) return "enabled";
  if (binding?.availabilityState !== "none") return "available";
  return "unavailable";
}
~~~

Coverage counts only isBindingEnabled. Candidate external availability does not count.

- [ ] **Step 5: Render real links**

Use Button as="a", target="_blank", rel="noreferrer noopener". Group links to repositoryUrl. Detail independently renders repositoryUrl and sourceUrl; missing sourceUrl hides the second link.

- [ ] **Step 6: Remove duplicate paths**

Delete source-header path and Skill-row path. Keep physical and binding paths in SkillLocationsPanel and Plan review.

- [ ] **Step 7: Render yellow external state**

Set data-state on Harness markers. External uses warning styling and localized “Externally available/外部可用”. No enable/disable action before adoption.

- [ ] **Step 8: Remove placeholder Toast flow**

Delete repository/folder fake handling in SkillWorkspace. Keep Plugin routing. Remove dead copy only after confirming no caller.

- [ ] **Step 9: Verify GREEN and inspect diff**

~~~bash
cd frontend
npm run test:unit --   src/features/assets/skills/__tests__/viewMappers.spec.ts   src/features/assets/components/__tests__/SkillSourceGroup.spec.ts   src/features/assets/components/__tests__/SkillDetailDialog.spec.ts   src/features/assets/components/__tests__/SkillHarnessPanel.spec.ts
git diff -- src/features/assets
~~~

Expected: PASS; paths remain only in diagnostic/Plan surfaces.

---

### Task 8: Real Fixtures, Browser Verification, and Full Regression

**Files:**
- Create: frontend/e2e/skill-source-provenance.spec.ts
- Modify only if required: existing test fixture helpers

- [ ] **Step 1: Add isolated E2E**

Seed two Skill Manager entries from mattpocock/skills and Harness symlinks. Assert one group, two Skills, repository href, exact tree href, yellow external state, and two 0/5 values. Adopt grill-me, rescan, and assert Codex becomes enabled/green.

- [ ] **Step 2: Run E2E**

~~~bash
cd frontend
npm run test:e2e -- e2e/skill-source-provenance.spec.ts
~~~

Expected: PASS against isolated real API fixtures.

- [ ] **Step 3: Verify actual local page**

Open http://127.0.0.1:5173/assets?kind=skills&state=review, search grill-, and verify:

- One mattpocock/skills group.
- Two Skills.
- No repeated local paths.
- Candidate Codex markers yellow and 0/5.
- Repository and exact Skill links open expected GitHub targets.

- [ ] **Step 4: Run full regression**

~~~bash
go test ./...
cd frontend
npm run test:unit
npm run lint
npm run typecheck
npm run build
~~~

Expected: every command exits 0. Existing dependency/chunk warnings may remain; changed files add no warnings.

- [ ] **Step 5: Final audit**

~~~bash
git status --short
git diff --check
~~~

Confirm no external manager data, generated browser state, or unrelated files enter the patch.

---

## Completion Evidence

- grill-me and grill-with-docs group under mattpocock/skills.
- Repository and tree URLs come from evidence, not name guessing.
- Candidate external Harness state is yellow and excluded from enabled coverage.
- Green enabled state requires Skill King Binding ownership.
- Main list contains no repeated local absolute paths.
- Adopt Plan pins provenance and manifest persists it.
- Removing external evidence does not erase adopted provenance.
- Go tests, frontend tests, lint, typecheck, build, and provenance E2E pass.
