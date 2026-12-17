package skills

import (
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/store"
)

var (
	ErrSkillSourceNotManaged = errors.New("skill must be managed before updating source")
	ErrInvalidSkillSource    = errors.New("invalid skill source update request")
)

type SkillSourceUpdateMode string

const (
	SkillSourceUpdateModeGitHub      SkillSourceUpdateMode = "github"
	SkillSourceUpdateModeLocalCustom SkillSourceUpdateMode = "local_custom"
	SkillSourceUpdateModeGroupOnly   SkillSourceUpdateMode = "group_only"
)

type SkillSourceUpdateRequest struct {
	Mode          SkillSourceUpdateMode
	RepositoryURL string
	SourcePath    string
	CustomGroup   *string
}

const maxCustomGroupLength = 64

func (service *Service) UpdateSkillSource(
	skillID string,
	request SkillSourceUpdateRequest,
) (domain.SkillAsset, error) {
	service.mu.Lock()
	defer service.mu.Unlock()

	if strings.TrimSpace(skillID) == "" {
		return domain.SkillAsset{}, fmt.Errorf("%w: skill ID is required", ErrInvalidSkillSource)
	}

	var normalizedGroup *string
	if request.CustomGroup != nil {
		group, err := normalizeCustomGroup(*request.CustomGroup)
		if err != nil {
			return domain.SkillAsset{}, err
		}
		normalizedGroup = &group
	}

	var parsedGitHub domain.SkillProvenance
	switch request.Mode {
	case SkillSourceUpdateModeGitHub:
		prov, err := parseUserGitHubSource(request.RepositoryURL, request.SourcePath)
		if err != nil {
			return domain.SkillAsset{}, err
		}
		parsedGitHub = prov
	case SkillSourceUpdateModeLocalCustom:
		// Valid; clears external repo tracking and marks as native local custom.
	case SkillSourceUpdateModeGroupOnly:
		if normalizedGroup == nil {
			empty := ""
			normalizedGroup = &empty
		}
	default:
		return domain.SkillAsset{}, fmt.Errorf("%w: unsupported mode %q", ErrInvalidSkillSource, request.Mode)
	}

	manifestPath := filepath.Join(service.paths.ManifestDir, "assets.json")
	manifest, err := store.LoadAssetManifest(manifestPath)
	if err != nil {
		return domain.SkillAsset{}, err
	}

	targetIndex := -1
	for i := range manifest.Skills {
		if manifest.Skills[i].ID == skillID {
			targetIndex = i
			break
		}
	}
	if targetIndex < 0 {
		// Check if the skill exists as an unmanaged candidate to return a clear 409 vs 404.
		if service.current != nil {
			if _, ok := findSkillInSnapshot(*service.current, skillID); ok {
				return domain.SkillAsset{}, ErrSkillSourceNotManaged
			}
		}
		return domain.SkillAsset{}, ErrSkillNotFound
	}

	managed := &manifest.Skills[targetIndex]
	switch request.Mode {
	case SkillSourceUpdateModeGitHub:
		prov := parsedGitHub
		managed.Provenance = &prov
		managed.UpstreamState = domain.SkillUpstreamTracked
		managed.UpstreamRevision = prov.Revision
		if normalizedGroup != nil {
			managed.CustomGroup = *normalizedGroup
		}
	case SkillSourceUpdateModeLocalCustom:
		managed.Provenance = &domain.SkillProvenance{
			Kind:         domain.ProvenanceKindLocalCustom,
			EvidenceKind: domain.SourceEvidenceUserBound,
		}
		managed.UpstreamState = domain.SkillUpstreamNative
		managed.UpstreamRevision = ""
		if normalizedGroup != nil {
			managed.CustomGroup = *normalizedGroup
		}
	case SkillSourceUpdateModeGroupOnly:
		managed.CustomGroup = *normalizedGroup
	}

	if err := store.SaveAssetManifest(manifestPath, manifest); err != nil {
		return domain.SkillAsset{}, err
	}

	snapshot, err := service.scanLocked(service.project)
	if err != nil {
		return domain.SkillAsset{}, err
	}
	asset, ok := findSkillInSnapshot(snapshot, skillID)
	if !ok {
		return domain.SkillAsset{}, ErrSkillNotFound
	}
	return asset, nil
}

func normalizeCustomGroup(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if len([]rune(trimmed)) > maxCustomGroupLength {
		return "", fmt.Errorf("%w: customGroup exceeds %d characters", ErrInvalidSkillSource, maxCustomGroupLength)
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) {
			return "", fmt.Errorf("%w: customGroup contains control characters", ErrInvalidSkillSource)
		}
	}
	return trimmed, nil
}

// parseUserGitHubSource accepts:
//   - "owner/repo"
//   - "https://github.com/owner/repo" (with optional .git)
//   - "https://github.com/owner/repo/tree/<ref>/<subpath...>"
//   - "https://github.com/owner/repo/blob/<ref>/<subpath...>/SKILL.md"
func parseUserGitHubSource(rawRepo, explicitSourcePath string) (domain.SkillProvenance, error) {
	raw := strings.TrimSpace(rawRepo)
	if raw == "" {
		return domain.SkillProvenance{}, fmt.Errorf("%w: repositoryUrl is required", ErrInvalidSkillSource)
	}

	// Normalize shorthand "owner/repo" or "github.com/owner/repo"
	candidate := raw
	if !strings.Contains(candidate, "://") && !strings.HasPrefix(candidate, "git@") {
		trimmedHost := strings.TrimPrefix(strings.TrimPrefix(candidate, "www."), "github.com/")
		candidate = "https://github.com/" + strings.TrimPrefix(trimmedHost, "/")
	}

	var revision string
	var extractedPath string

	if parsedURL, err := url.Parse(candidate); err == nil &&
		(strings.EqualFold(parsedURL.Host, "github.com") || strings.EqualFold(parsedURL.Host, "www.github.com")) {
		segments := splitRepositoryPath(parsedURL.Path)
		if len(segments) >= 2 {
			repoBase := "https://github.com/" + segments[0] + "/" + strings.TrimSuffix(segments[1], ".git")
			if len(segments) >= 4 && (segments[2] == "tree" || segments[2] == "blob") {
				revision = segments[3]
				subParts := segments[4:]
				if segments[2] == "blob" && len(subParts) > 0 && strings.EqualFold(subParts[len(subParts)-1], "SKILL.md") {
					subParts = subParts[:len(subParts)-1]
				}
				extractedPath = strings.Join(subParts, "/")
			}
			candidate = repoBase
		}
	}

	provenance, ok := provenanceFromGitHubReference(
		candidate,
		domain.ProvenanceKindGitHub,
		domain.SourceEvidenceUserBound,
	)
	if !ok {
		return domain.SkillProvenance{}, fmt.Errorf("%w: invalid GitHub repository URL %q", ErrInvalidSkillSource, raw)
	}

	sourcePath := strings.TrimSpace(explicitSourcePath)
	if sourcePath == "" {
		sourcePath = extractedPath
	}
	sourcePath = strings.Trim(strings.ReplaceAll(sourcePath, `\`, "/"), "/")
	if !validProvenanceSourcePath(sourcePath) {
		return domain.SkillProvenance{}, fmt.Errorf("%w: invalid sourcePath %q", ErrInvalidSkillSource, sourcePath)
	}

	provenance.Revision = revision
	provenance.SourcePath = sourcePath
	provenance.SourceURL = buildGitHubSourceURL(provenance.RepositoryURL, provenance.Revision, provenance.SourcePath)
	return provenance, nil
}

func findSkillInSnapshot(snapshot ScanSnapshot, skillID string) (domain.SkillAsset, bool) {
	for _, group := range snapshot.SourceGroups {
		for _, skill := range group.Skills {
			if skill.ID == skillID {
				return skill, true
			}
		}
	}
	return domain.SkillAsset{}, false
}
