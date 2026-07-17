package tools

import (
	"context"
	"testing"

	"github.com/oliver556/skill-king/internal/aitool"
	appskills "github.com/oliver556/skill-king/internal/app/skills"
	"github.com/oliver556/skill-king/internal/domain"
)

type fakeSkillLister struct {
	snapshot appskills.ScanSnapshot
	err      error
}

func (f fakeSkillLister) List(appskills.ListView) (appskills.ScanSnapshot, error) {
	return f.snapshot, f.err
}

func TestAssetCountsProviderCountsEachSkillOncePerTool(t *testing.T) {
	provider := NewSkillAssetCountsProvider(fakeSkillLister{snapshot: appskills.ScanSnapshot{
		SourceGroups: []appskills.SourceGroup{{Skills: []domain.SkillAsset{
			{
				ID: "shared-skill",
				Bindings: []domain.SkillBinding{
					{Harness: domain.HarnessCodex, Scope: domain.ScopeUser, AvailabilityState: domain.AvailabilityStateDirect},
					{Harness: domain.HarnessCodex, Scope: domain.ScopeRepo, BindingState: domain.BindingStateDirectEnabled},
					{Harness: domain.HarnessClaudeCode, Scope: domain.ScopeUser, BindingState: domain.BindingStatePluginProvided},
				},
			},
			{
				ID: "cursor-skill",
				Bindings: []domain.SkillBinding{
					{Harness: domain.HarnessCursor, Scope: domain.ScopeUser, AvailabilityState: domain.AvailabilityStateIndirect},
					{Harness: domain.HarnessClaudeCode, Scope: domain.ScopeUser, BindingState: domain.BindingStateDisabled},
				},
			},
		}}},
	}})

	counts, err := provider.AssetCounts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if counts[domain.ToolCodex].Skills != 1 || counts[domain.ToolClaudeCode].Skills != 1 || counts[domain.ToolCursor].Skills != 1 {
		t.Fatalf("counts = %#v", counts)
	}
	if counts[domain.ToolCodex].MCPServers != 0 || counts[domain.ToolCodex].SlashCommands != 0 || counts[domain.ToolCodex].Plugins != 0 {
		t.Fatalf("unsupported asset counts must remain zero: %#v", counts[domain.ToolCodex])
	}
}

type fakeAssetCountsProvider map[domain.ToolID]domain.ToolAssetCounts

func (f fakeAssetCountsProvider) AssetCounts(context.Context) (map[domain.ToolID]domain.ToolAssetCounts, error) {
	return f, nil
}

func TestServiceAddsAssetCountsToToolSnapshots(t *testing.T) {
	definition := domain.ToolDefinition{ID: domain.ToolCodex}
	adapter := &fakeAdapter{
		definition: definition,
		snapshot:   domain.ToolSnapshot{Definition: definition, InstallState: domain.ToolInstallInstalled},
	}
	service := NewService(aitool.NewRegistryWithAdapters(adapter), fakeRunner{})
	service.SetAssetCountsProvider(fakeAssetCountsProvider{
		domain.ToolCodex: {Skills: 7},
	})

	list, err := service.Scan(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if got := list.Tools[0].AssetCounts.Skills; got != 7 {
		t.Fatalf("skills = %d, want 7", got)
	}
}
