package skills

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/oliver556/skill-king/internal/domain"
)

const maxSkillManagerManifestSize int64 = 1 << 20

type skillManagerProvenanceAdapter struct {
	appDataRoots []string
}

type skillManagerManifest struct {
	Entries []skillManagerManifestEntry `json:"entries"`
}

type skillManagerManifestEntry struct {
	PackageDir    string `json:"packageDir"`
	SourceKind    string `json:"sourceKind"`
	SourceLocator string `json:"sourceLocator"`
	SourceRef     string `json:"sourceRef"`
	SourcePath    string `json:"sourcePath"`
}

func newSkillManagerProvenanceAdapter(homeDir string) *skillManagerProvenanceAdapter {
	return &skillManagerProvenanceAdapter{appDataRoots: []string{
		filepath.Join(homeDir, "Library", "Application Support", "skill-manager"),
		filepath.Join(homeDir, ".local", "share", "skill-manager"),
	}}
}

func (adapter *skillManagerProvenanceAdapter) Resolve(
	root string,
	_ ParsedSkill,
) (domain.SkillProvenance, bool, []domain.SkillDiagnostic) {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return domain.SkillProvenance{}, false, nil
	}
	realRoot, err = filepath.Abs(realRoot)
	if err != nil {
		return domain.SkillProvenance{}, false, nil
	}

	for _, appDataRoot := range adapter.appDataRoots {
		provenance, matched, diagnostics := resolveSkillManagerAppData(appDataRoot, realRoot)
		if matched || len(diagnostics) > 0 {
			return provenance, matched, diagnostics
		}
	}
	return domain.SkillProvenance{}, false, nil
}

func resolveSkillManagerAppData(
	appDataRoot string,
	realSkillRoot string,
) (domain.SkillProvenance, bool, []domain.SkillDiagnostic) {
	realSharedRoot, err := filepath.EvalSymlinks(filepath.Join(appDataRoot, "shared"))
	if err != nil {
		return domain.SkillProvenance{}, false, nil
	}
	realSharedRoot, err = filepath.Abs(realSharedRoot)
	if err != nil || filepath.Dir(realSkillRoot) != realSharedRoot {
		return domain.SkillProvenance{}, false, nil
	}

	manifestPath := filepath.Join(appDataRoot, "manifest.json")
	raw, err := readBoundedRegularFile(manifestPath, maxSkillManagerManifestSize, appDataRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return domain.SkillProvenance{}, false, nil
		}
		return domain.SkillProvenance{}, false, []domain.SkillDiagnostic{provenanceDiagnostic(
			"source_evidence_unreadable",
			manifestPath,
			err,
		)}
	}

	var manifest skillManagerManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return domain.SkillProvenance{}, false, []domain.SkillDiagnostic{provenanceDiagnostic(
			"source_evidence_unreadable",
			manifestPath,
			err,
		)}
	}
	if manifest.Entries == nil {
		return domain.SkillProvenance{}, false, []domain.SkillDiagnostic{provenanceDiagnostic(
			"source_evidence_unreadable",
			manifestPath,
			fmt.Errorf("Skill Manager manifest entries are missing"),
		)}
	}

	packageDir := filepath.Base(realSkillRoot)
	var candidates []domain.SkillProvenance
	var diagnostics []domain.SkillDiagnostic
	for _, entry := range manifest.Entries {
		if entry.PackageDir != packageDir {
			continue
		}
		candidate, ok := skillManagerEntryProvenance(entry)
		if !ok {
			diagnostics = append(diagnostics, provenanceDiagnostic(
				"source_evidence_unreadable",
				manifestPath,
				fmt.Errorf("Skill Manager source metadata is invalid"),
			))
			continue
		}
		candidates = append(candidates, candidate)
	}
	if len(diagnostics) > 0 {
		return domain.SkillProvenance{}, false, diagnostics
	}

	return combineAdapterEvidence(realSkillRoot, candidates, diagnostics)
}

func skillManagerEntryProvenance(entry skillManagerManifestEntry) (domain.SkillProvenance, bool) {
	if !strings.EqualFold(strings.TrimSpace(entry.SourceKind), "github") {
		return domain.SkillProvenance{}, false
	}
	candidate, ok := provenanceFromGitHubLocator(entry.SourceLocator)
	if !ok {
		return domain.SkillProvenance{}, false
	}
	candidate.Kind = domain.ProvenanceKindGitHub
	candidate.EvidenceKind = domain.SourceEvidenceManagerMetadata
	candidate.Revision = strings.TrimSpace(entry.SourceRef)
	candidate.SourcePath = strings.TrimSpace(entry.SourcePath)
	return candidate, true
}
