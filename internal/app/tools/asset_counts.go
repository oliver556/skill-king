package tools

import (
	"context"

	appskills "github.com/oliver556/skill-king/internal/app/skills"
	"github.com/oliver556/skill-king/internal/domain"
)

type AssetCountsProvider interface {
	AssetCounts(context.Context) (map[domain.ToolID]domain.ToolAssetCounts, error)
}

type skillLister interface {
	List(appskills.ListView) (appskills.ScanSnapshot, error)
}

type SkillAssetCountsProvider struct {
	skills skillLister
}

func NewSkillAssetCountsProvider(skills skillLister) SkillAssetCountsProvider {
	return SkillAssetCountsProvider{skills: skills}
}

func (p SkillAssetCountsProvider) AssetCounts(_ context.Context) (map[domain.ToolID]domain.ToolAssetCounts, error) {
	snapshot, err := p.skills.List(appskills.ListViewManaged)
	if err != nil {
		return nil, err
	}

	boundSkills := map[domain.ToolID]map[string]struct{}{
		domain.ToolCodex:       {},
		domain.ToolClaudeCode:  {},
		domain.ToolCursor:      {},
		domain.ToolAntigravity: {},
		domain.ToolOpenCode:    {},
		domain.ToolOpenClaw:    {},
	}
	for _, group := range snapshot.SourceGroups {
		for _, skill := range group.Skills {
			for _, binding := range skill.Bindings {
				toolID, ok := toolIDForHarness(binding.Harness)
				if !ok || !bindingCountsAsAccessible(binding) {
					continue
				}
				boundSkills[toolID][skill.ID] = struct{}{}
			}
		}
	}

	counts := make(map[domain.ToolID]domain.ToolAssetCounts, len(boundSkills))
	for toolID, skills := range boundSkills {
		counts[toolID] = domain.ToolAssetCounts{Skills: len(skills)}
	}
	return counts, nil
}

func toolIDForHarness(harness domain.HarnessKind) (domain.ToolID, bool) {
	switch harness {
	case domain.HarnessCodex:
		return domain.ToolCodex, true
	case domain.HarnessClaudeCode:
		return domain.ToolClaudeCode, true
	case domain.HarnessCursor:
		return domain.ToolCursor, true
	case domain.HarnessAntigravity:
		return domain.ToolAntigravity, true
	case domain.HarnessOpenCode:
		return domain.ToolOpenCode, true
	case domain.HarnessOpenClaw:
		return domain.ToolOpenClaw, true
	default:
		return "", false
	}
}

func bindingCountsAsAccessible(binding domain.SkillBinding) bool {
	if binding.AvailabilityState == domain.AvailabilityStateDirect || binding.AvailabilityState == domain.AvailabilityStateIndirect {
		return true
	}
	return binding.BindingState != domain.BindingStateDisabled && binding.BindingState != domain.BindingStateDeferred
}
