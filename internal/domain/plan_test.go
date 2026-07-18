package domain

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestPlanEnumWireValues(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "adopt kind", got: string(PlanKindAdopt), want: "adopt"},
		{name: "bind kind", got: string(PlanKindBind), want: "bind"},
		{name: "unbind kind", got: string(PlanKindUnbind), want: "unbind"},
		{name: "marketplace install kind", got: string(PlanKindMarketplaceInstall), want: "marketplace_install"},
		{name: "draft status", got: string(PlanStatusDraft), want: "draft"},
		{name: "applied status", got: string(PlanStatusApplied), want: "applied"},
		{name: "failed status", got: string(PlanStatusFailed), want: "failed"},
		{name: "expired status", got: string(PlanStatusExpired), want: "expired"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("wire value = %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestMarketplaceIdentityAndBindingTargetValidation(t *testing.T) {
	identity := MarketplaceIdentity{
		CatalogSource: "skills.sh",
		CatalogItemID: "skillssh:acme/skills:reviewer",
		Repository:    "acme/skills",
		Revision:      strings.Repeat("a", 40),
		SourcePath:    "skills/reviewer",
		ContentHash:   "sha256:" + strings.Repeat("b", 64),
	}
	if !identity.Valid() {
		t.Fatalf("MarketplaceIdentity.Valid() = false for %#v", identity)
	}

	invalidIdentities := []MarketplaceIdentity{
		{},
		func() MarketplaceIdentity { value := identity; value.CatalogSource = "other"; return value }(),
		func() MarketplaceIdentity { value := identity; value.Repository = "missing-slash"; return value }(),
		func() MarketplaceIdentity { value := identity; value.Revision = "main"; return value }(),
		func() MarketplaceIdentity { value := identity; value.SourcePath = "../escape"; return value }(),
		func() MarketplaceIdentity { value := identity; value.ContentHash = "sha256:short"; return value }(),
	}
	for _, invalid := range invalidIdentities {
		if invalid.Valid() {
			t.Errorf("MarketplaceIdentity.Valid() = true for %#v", invalid)
		}
	}

	if !(SkillBindingTarget{Harness: HarnessCodex, Scope: ScopeUser}).Valid() {
		t.Fatal("Codex user target should be valid")
	}
	if (SkillBindingTarget{Harness: HarnessCodex, Scope: ScopeRepo}).Valid() {
		t.Fatal("repo marketplace target should be invalid")
	}
	if (SkillBindingTarget{Harness: HarnessOpenClaw, Scope: ScopeAdmin}).Valid() {
		t.Fatal("admin target should be invalid")
	}
}

func TestPlanPersistsMarketplaceIdentityAndOrderedTargets(t *testing.T) {
	identity := MarketplaceIdentity{
		CatalogSource: "skills.sh",
		CatalogItemID: "skillssh:acme/skills:reviewer",
		Repository:    "acme/skills",
		Revision:      strings.Repeat("a", 40),
		SourcePath:    "skills/reviewer",
		ContentHash:   "sha256:" + strings.Repeat("b", 64),
	}
	targets := []SkillBindingTarget{
		{Harness: HarnessCodex, Scope: ScopeUser},
		{Harness: HarnessClaudeCode, Scope: ScopeUser},
	}
	plan := Plan{
		Kind: PlanKindMarketplaceInstall, Marketplace: &identity, BindingTargets: targets,
		OriginPluginID: "plugin-one",
	}

	data, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	var got Plan
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Marketplace, &identity) || !reflect.DeepEqual(got.BindingTargets, targets) || got.OriginPluginID != "plugin-one" {
		t.Fatalf("Plan marketplace data = %#v, %#v", got.Marketplace, got.BindingTargets)
	}
}

func TestPlanMatchesOpenAPIContract(t *testing.T) {
	createdAt := time.Date(2026, time.July, 15, 12, 0, 0, 0, time.UTC)
	expiresAt := createdAt.Add(15 * time.Minute)
	appliedAt := createdAt.Add(time.Minute)
	conflict := PlanConflict{
		Code:    "target_exists",
		Message: "target already exists",
		Path:    "/home/user/.agents/skills/example",
	}
	action := PlanAction{
		ID:                  "action-1",
		Order:               0,
		Kind:                "copy_directory",
		Description:         "Copy candidate into canonical inventory",
		SourcePath:          "/imports/example",
		TargetPath:          "/data/shared/skills/example",
		ExpectedContentHash: "sha256:source",
	}
	plan := Plan{
		ID:                  "plan-1",
		SkillID:             "skill-1",
		Kind:                PlanKindAdopt,
		Status:              PlanStatusDraft,
		SnapshotID:          "snapshot-1",
		PlanHash:            "sha256:plan",
		Harness:             HarnessCodex,
		Scope:               ScopeUser,
		SourcePath:          action.SourcePath,
		TargetPath:          action.TargetPath,
		ExpectedContentHash: action.ExpectedContentHash,
		Risks:               []string{"writes canonical inventory"},
		Conflicts:           []PlanConflict{conflict},
		Actions:             []PlanAction{action},
		CanApply:            false,
		CreatedAt:           createdAt,
		ExpiresAt:           expiresAt,
		AppliedAt:           &appliedAt,
	}

	if plan.Actions[0] != action || plan.Conflicts[0] != conflict {
		t.Fatal("Plan did not retain ordered actions and structured conflicts")
	}

	data, err := json.Marshal(plan)
	if err != nil {
		t.Fatalf("json.Marshal(Plan): %v", err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		t.Fatalf("json.Unmarshal(Plan): %v", err)
	}
	for _, key := range []string{
		"id", "skillId", "kind", "status", "snapshotId", "planHash", "harness", "scope",
		"sourcePath", "targetPath", "expectedContentHash", "risks",
		"conflicts", "actions", "canApply", "createdAt", "expiresAt", "appliedAt",
	} {
		if _, ok := object[key]; !ok {
			t.Errorf("Plan JSON missing %q", key)
		}
	}
	for _, obsolete := range []string{"assetId", "sourceHash", "destination"} {
		if _, ok := object[obsolete]; ok {
			t.Errorf("Plan JSON contains obsolete field %q", obsolete)
		}
	}
}

func TestPlanPersistsOptionalProjectContext(t *testing.T) {
	planType := reflect.TypeOf(Plan{})
	field, ok := planType.FieldByName("ProjectContext")
	if !ok {
		t.Fatal("Plan.ProjectContext field is missing")
	}
	if field.Tag.Get("json") != "projectContext,omitempty" {
		t.Fatalf("Plan.ProjectContext JSON tag = %q", field.Tag.Get("json"))
	}

	var plan Plan
	if err := json.Unmarshal([]byte(`{"projectContext":{"repoRoot":"/repo","cwd":"/repo/app"}}`), &plan); err != nil {
		t.Fatalf("json.Unmarshal(Plan): %v", err)
	}
	data, err := json.Marshal(plan)
	if err != nil {
		t.Fatalf("json.Marshal(Plan): %v", err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		t.Fatalf("json.Unmarshal(marshaled Plan): %v", err)
	}
	if string(object["projectContext"]) != `{"repoRoot":"/repo","cwd":"/repo/app"}` {
		t.Fatalf("Plan projectContext = %s", object["projectContext"])
	}
}

func TestPlanPersistsProvenance(t *testing.T) {
	want := SkillProvenance{
		Kind:         ProvenanceKindGitHub,
		RepositoryID: "github:acme/skills",
		Revision:     "main",
		SourcePath:   "skills/reviewer",
		EvidenceKind: SourceEvidenceManagerMetadata,
	}
	plan := Plan{Provenance: want}

	data, err := json.Marshal(plan)
	if err != nil {
		t.Fatalf("json.Marshal(Plan): %v", err)
	}
	var got Plan
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("json.Unmarshal(Plan): %v", err)
	}
	if !reflect.DeepEqual(got.Provenance, want) {
		t.Fatalf("Plan.Provenance = %#v, want %#v", got.Provenance, want)
	}
}

func TestPlanOmitsZeroProvenanceForLegacyJSONCompatibility(t *testing.T) {
	data, err := json.Marshal(Plan{})
	if err != nil {
		t.Fatalf("json.Marshal(Plan): %v", err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		t.Fatalf("json.Unmarshal(Plan): %v", err)
	}
	if _, ok := object["provenance"]; ok {
		t.Fatalf("zero Plan JSON contains provenance: %s", data)
	}
}
