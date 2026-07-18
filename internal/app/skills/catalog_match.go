package skills

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/oliver556/skill-king/internal/domain"
)

type CatalogMatchInput struct {
	ID          string
	Name        string
	Description string
	ContentHash string
	RootPath    string
	DocumentRaw string
}

type CatalogMatch struct {
	RepositoryID    string
	RepositoryLabel string
	RepositoryURL   string
	Revision        string
	SourcePath      string
	SourceURL       string
}

type CatalogMatcher interface {
	Match(context.Context, []CatalogMatchInput) (map[string]CatalogMatch, error)
}

func catalogMatchInputs(snapshot ScanSnapshot) []CatalogMatchInput {
	inputs := []CatalogMatchInput{}
	for _, group := range snapshot.SourceGroups {
		for _, skill := range group.Skills {
			if skill.Provenance.Kind != domain.ProvenanceKindLocalUnknown || skill.ManagementState != domain.ManagementStateCandidate {
				continue
			}
			rootPath := ""
			if len(skill.PhysicalLocations) != 0 {
				rootPath = skill.PhysicalLocations[0].RealPath
				if rootPath == "" {
					rootPath = skill.PhysicalLocations[0].Path
				}
			}
			inputs = append(inputs, CatalogMatchInput{
				ID: skill.ID, Name: skill.Name, Description: skill.Description, ContentHash: skill.ContentHash,
				RootPath: rootPath, DocumentRaw: skill.Document.Raw,
			})
		}
	}
	sort.Slice(inputs, func(i, j int) bool { return inputs[i].ID < inputs[j].ID })
	return inputs
}

func applyCatalogMatches(snapshot ScanSnapshot, matches map[string]CatalogMatch) ScanSnapshot {
	if len(matches) == 0 {
		return snapshot
	}
	groups := map[string]*SourceGroup{}
	for _, previousGroup := range snapshot.SourceGroups {
		for _, skill := range previousGroup.Skills {
			match, ok := matches[skill.ID]
			if ok && match.RepositoryID != "" && match.RepositoryLabel != "" && match.RepositoryURL != "" &&
				skill.Provenance.Kind == domain.ProvenanceKindLocalUnknown {
				skill.Provenance = domain.SkillProvenance{
					Kind: domain.ProvenanceKindGitHub, RepositoryID: match.RepositoryID,
					RepositoryLabel: match.RepositoryLabel, RepositoryURL: match.RepositoryURL,
					EvidenceKind: domain.SourceEvidenceCatalogMatch,
					Revision:     match.Revision, SourcePath: match.SourcePath, SourceURL: match.SourceURL,
				}
				realPath := ""
				if len(skill.PhysicalLocations) != 0 {
					realPath = skill.PhysicalLocations[0].RealPath
				}
				skill.Source = externalSource(realPath, skill.Name, skill.Provenance)
			}
			key := sourceGroupKey(skill.Source)
			group := groups[key]
			if group == nil {
				source := skill.Source
				if source.RepositoryID != "" {
					source.RepositoryID = canonicalRepositoryID(source.RepositoryID)
					source.ID = source.RepositoryID
				}
				group = &SourceGroup{Source: source, Skills: []domain.SkillAsset{}}
				groups[key] = group
			}
			group.Skills = append(group.Skills, skill)
		}
	}
	snapshot.SourceGroups = make([]SourceGroup, 0, len(groups))
	for _, group := range groups {
		sort.Slice(group.Skills, func(i, j int) bool { return group.Skills[i].ID < group.Skills[j].ID })
		snapshot.SourceGroups = append(snapshot.SourceGroups, *group)
	}
	sort.Slice(snapshot.SourceGroups, func(i, j int) bool {
		return snapshot.SourceGroups[i].Source.ID < snapshot.SourceGroups[j].Source.ID
	})
	payload, _ := json.Marshal(struct {
		SourceGroups []SourceGroup
		Diagnostics  []domain.SkillDiagnostic
	}{SourceGroups: snapshot.SourceGroups, Diagnostics: snapshot.Diagnostics})
	snapshot.ID = hashID(string(payload))
	return snapshot
}
