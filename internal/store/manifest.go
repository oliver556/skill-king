package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/oliver556/skill-king/internal/domain"
)

const AssetManifestSchemaVersion = 1

type ManagedSkill struct {
	ID                 string                         `json:"id"`
	Name               string                         `json:"name"`
	CanonicalPath      string                         `json:"canonicalPath"`
	ContentHash        string                         `json:"contentHash"`
	Provenance         *domain.SkillProvenance        `json:"provenance,omitempty"`
	UpstreamState      domain.SkillUpstreamState      `json:"upstreamState,omitempty"`
	CustomizationState domain.SkillCustomizationState `json:"customizationState,omitempty"`
	BaseContentHash    string                         `json:"baseContentHash,omitempty"`
	UpstreamRevision   string                         `json:"upstreamRevision,omitempty"`
	Marketplace        *domain.MarketplaceIdentity    `json:"marketplace,omitempty"`
	OriginPluginID     string                         `json:"originPluginId,omitempty"`
	CustomGroup        string                         `json:"customGroup,omitempty"`
}

type ManagedBinding struct {
	Harness    domain.HarnessKind `json:"harness"`
	Scope      domain.Scope       `json:"scope"`
	Path       string             `json:"path"`
	SourcePath string             `json:"sourcePath"`
}

type PendingMarketplaceSkill struct {
	ID          string                     `json:"id"`
	Name        string                     `json:"name"`
	Path        string                     `json:"path"`
	ContentHash string                     `json:"contentHash"`
	Provenance  domain.SkillProvenance     `json:"provenance"`
	Marketplace domain.MarketplaceIdentity `json:"marketplace"`
}

type AssetManifest struct {
	SchemaVersion            int                       `json:"schemaVersion"`
	Skills                   []ManagedSkill            `json:"skills"`
	Bindings                 []ManagedBinding          `json:"bindings"`
	PendingMarketplaceSkills []PendingMarketplaceSkill `json:"pendingMarketplaceSkills,omitempty"`
}

type ManifestPolicy struct {
	SharedSkillsRoot    string
	AllowedBindingRoots []string
}

func LoadAssetManifest(path string) (AssetManifest, error) {
	return loadAssetManifest(path, nil)
}

func LoadAssetManifestWithPolicy(path string, policy ManifestPolicy) (AssetManifest, error) {
	return loadAssetManifest(path, &policy)
}

func loadAssetManifest(path string, policy *ManifestPolicy) (AssetManifest, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		manifest := emptyAssetManifest()
		if policy != nil {
			if err := validateAssetManifestPolicy(manifest, *policy); err != nil {
				return AssetManifest{}, err
			}
		}
		return manifest, nil
	}
	if err != nil {
		return AssetManifest{}, fmt.Errorf("read asset manifest: %w", err)
	}

	var manifest AssetManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return AssetManifest{}, fmt.Errorf("decode asset manifest: %w", err)
	}
	normalizeAssetManifest(&manifest)
	if err := validateAssetManifest(manifest); err != nil {
		return AssetManifest{}, err
	}
	if policy != nil {
		if err := validateAssetManifestPolicy(manifest, *policy); err != nil {
			return AssetManifest{}, err
		}
	}
	return manifest, nil
}

func SaveAssetManifest(path string, manifest AssetManifest) error {
	return saveAssetManifest(path, manifest, nil)
}

func SaveAssetManifestWithPolicy(path string, manifest AssetManifest, policy ManifestPolicy) error {
	return saveAssetManifest(path, manifest, &policy)
}

func saveAssetManifest(path string, manifest AssetManifest, policy *ManifestPolicy) error {
	normalizeAssetManifest(&manifest)
	if manifest.SchemaVersion == 0 {
		manifest.SchemaVersion = AssetManifestSchemaVersion
	}
	if err := validateAssetManifest(manifest); err != nil {
		return err
	}
	if policy != nil {
		if err := validateAssetManifestPolicy(manifest, *policy); err != nil {
			return err
		}
	}

	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("encode asset manifest: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create asset manifest directory: %w", err)
	}
	if err := AtomicWriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("save asset manifest: %w", err)
	}
	return nil
}

func emptyAssetManifest() AssetManifest {
	return AssetManifest{
		SchemaVersion: AssetManifestSchemaVersion,
		Skills:        []ManagedSkill{},
		Bindings:      []ManagedBinding{},
	}
}

func normalizeAssetManifest(manifest *AssetManifest) {
	if manifest.Skills == nil {
		manifest.Skills = []ManagedSkill{}
	}
	for index := range manifest.Skills {
		if manifest.Skills[index].Provenance != nil &&
			*manifest.Skills[index].Provenance == (domain.SkillProvenance{}) {
			manifest.Skills[index].Provenance = nil
		}
		manifest.Skills[index].CustomGroup = strings.TrimSpace(manifest.Skills[index].CustomGroup)
		if manifest.Skills[index].Marketplace != nil &&
			*manifest.Skills[index].Marketplace == (domain.MarketplaceIdentity{}) {
			manifest.Skills[index].Marketplace = nil
		}
	}
	if manifest.Bindings == nil {
		manifest.Bindings = []ManagedBinding{}
	}
}

func validateAssetManifest(manifest AssetManifest) error {
	if manifest.SchemaVersion != AssetManifestSchemaVersion {
		return fmt.Errorf("unsupported asset manifest schema version %d", manifest.SchemaVersion)
	}

	ids := make(map[string]struct{}, len(manifest.Skills))
	canonicalPaths := make(map[string]struct{}, len(manifest.Skills))
	for index, skill := range manifest.Skills {
		if strings.TrimSpace(skill.ID) == "" {
			return fmt.Errorf("skill ID must not be empty at index %d", index)
		}
		if strings.TrimSpace(skill.Name) == "" {
			return fmt.Errorf("skill name must not be empty at index %d", index)
		}
		if strings.TrimSpace(skill.ContentHash) == "" {
			return fmt.Errorf("skill content hash must not be empty at index %d", index)
		}
		if !filepath.IsAbs(skill.CanonicalPath) {
			return fmt.Errorf("skill canonical path must be absolute at index %d: %q", index, skill.CanonicalPath)
		}
		if skill.UpstreamState != "" && !skill.UpstreamState.Valid() {
			return fmt.Errorf("invalid skill upstream state at index %d: %q", index, skill.UpstreamState)
		}
		if skill.CustomizationState != "" && !skill.CustomizationState.Valid() {
			return fmt.Errorf("invalid skill customization state at index %d: %q", index, skill.CustomizationState)
		}
		if skill.Marketplace != nil && !skill.Marketplace.Valid() {
			return fmt.Errorf("invalid marketplace identity at index %d", index)
		}
		if _, exists := ids[skill.ID]; exists {
			return fmt.Errorf("duplicate skill ID %q", skill.ID)
		}
		ids[skill.ID] = struct{}{}

		if _, exists := canonicalPaths[skill.CanonicalPath]; exists {
			return fmt.Errorf("duplicate canonical path %q", skill.CanonicalPath)
		}
		canonicalPaths[skill.CanonicalPath] = struct{}{}
	}
	for index, pending := range manifest.PendingMarketplaceSkills {
		if strings.TrimSpace(pending.ID) == "" || strings.TrimSpace(pending.Name) == "" || strings.TrimSpace(pending.ContentHash) == "" {
			return fmt.Errorf("pending marketplace Skill fields must not be empty at index %d", index)
		}
		if !filepath.IsAbs(pending.Path) {
			return fmt.Errorf("pending marketplace Skill path must be absolute at index %d: %q", index, pending.Path)
		}
		if !pending.Provenance.KnownRepository() || !pending.Marketplace.Valid() {
			return fmt.Errorf("invalid pending marketplace identity at index %d", index)
		}
		if _, exists := ids[pending.ID]; exists {
			return fmt.Errorf("duplicate skill ID %q", pending.ID)
		}
		ids[pending.ID] = struct{}{}
		if _, exists := canonicalPaths[pending.Path]; exists {
			return fmt.Errorf("duplicate canonical path %q", pending.Path)
		}
		canonicalPaths[pending.Path] = struct{}{}
	}

	type bindingKey struct {
		harness domain.HarnessKind
		scope   domain.Scope
		path    string
	}
	bindings := make(map[bindingKey]struct{}, len(manifest.Bindings))
	for index, binding := range manifest.Bindings {
		if !validHarness(binding.Harness) {
			return fmt.Errorf("invalid binding harness at index %d: %q", index, binding.Harness)
		}
		if !validScope(binding.Scope) {
			return fmt.Errorf("invalid binding scope at index %d: %q", index, binding.Scope)
		}
		if !filepath.IsAbs(binding.Path) {
			return fmt.Errorf("binding path must be absolute at index %d: %q", index, binding.Path)
		}
		if !filepath.IsAbs(binding.SourcePath) {
			return fmt.Errorf("binding source path must be absolute at index %d: %q", index, binding.SourcePath)
		}
		if _, exists := canonicalPaths[binding.SourcePath]; !exists {
			return fmt.Errorf(
				"binding source path does not match a canonical path at index %d: %q",
				index,
				binding.SourcePath,
			)
		}

		key := bindingKey{
			harness: binding.Harness,
			scope:   binding.Scope,
			path:    filepath.Clean(binding.Path),
		}
		if _, exists := bindings[key]; exists {
			return fmt.Errorf(
				"duplicate binding for harness %q, scope %q, path %q",
				binding.Harness,
				binding.Scope,
				binding.Path,
			)
		}
		bindings[key] = struct{}{}
	}
	return nil
}

func validHarness(harness domain.HarnessKind) bool {
	switch harness {
	case domain.HarnessCodex,
		domain.HarnessClaudeCode,
		domain.HarnessCursor,
		domain.HarnessOpenCode,
		domain.HarnessOpenClaw,
		domain.HarnessAntigravity:
		return true
	default:
		return false
	}
}

func validScope(scope domain.Scope) bool {
	switch scope {
	case domain.ScopeUser, domain.ScopeRepo, domain.ScopeAdmin, domain.ScopeSystem:
		return true
	default:
		return false
	}
}

func validateAssetManifestPolicy(manifest AssetManifest, policy ManifestPolicy) error {
	sharedRoot, err := resolvePolicyRoot("shared skills root", policy.SharedSkillsRoot)
	if err != nil {
		return err
	}
	allowedRoots := make([]string, 0, len(policy.AllowedBindingRoots))
	for index, root := range policy.AllowedBindingRoots {
		resolved, err := resolvePolicyRoot("allowed binding root", root)
		if err != nil {
			return fmt.Errorf("allowed binding root at index %d: %w", index, err)
		}
		allowedRoots = append(allowedRoots, resolved)
	}

	for index, skill := range manifest.Skills {
		realPath, err := resolvePathFromExistingAncestor(skill.CanonicalPath)
		if err != nil {
			return fmt.Errorf("resolve canonical path at index %d %q: %w", index, skill.CanonicalPath, err)
		}
		if !isStrictPathChild(sharedRoot, realPath) {
			return fmt.Errorf(
				"canonical path must be a child of shared skills root at index %d: %q",
				index,
				skill.CanonicalPath,
			)
		}
	}
	for index, pending := range manifest.PendingMarketplaceSkills {
		realPath, err := resolvePathFromExistingAncestor(pending.Path)
		if err != nil {
			return fmt.Errorf("resolve pending marketplace path at index %d %q: %w", index, pending.Path, err)
		}
		if !isStrictPathChild(sharedRoot, realPath) {
			return fmt.Errorf("pending marketplace path must be a child of shared skills root at index %d: %q", index, pending.Path)
		}
	}

	for index, binding := range manifest.Bindings {
		resolvedTarget, err := resolveBindingTarget(binding.Path)
		if err != nil {
			return fmt.Errorf("resolve binding path at index %d %q: %w", index, binding.Path, err)
		}
		allowed := false
		for _, root := range allowedRoots {
			if isStrictPathChild(root, resolvedTarget) {
				allowed = true
				break
			}
		}
		if !allowed {
			return fmt.Errorf(
				"binding path must be a child of an allowed binding root at index %d: %q",
				index,
				binding.Path,
			)
		}
	}
	return nil
}

func resolvePolicyRoot(name, path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("%s must be absolute: %q", name, path)
	}
	if filepath.Clean(path) != path {
		return "", fmt.Errorf("%s must be clean: %q", name, path)
	}

	rootExists := false
	if _, err := os.Lstat(path); err == nil {
		rootExists = true
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("inspect %s %q: %w", name, path, err)
	}

	resolved, err := resolvePathFromExistingAncestor(path)
	if err != nil {
		return "", fmt.Errorf("resolve %s %q: %w", name, path, err)
	}
	if rootExists {
		info, err := os.Stat(resolved)
		if err != nil {
			return "", fmt.Errorf("stat %s %q: %w", name, path, err)
		}
		if !info.IsDir() {
			return "", fmt.Errorf("%s must be a directory: %q", name, path)
		}
	}
	return resolved, nil
}

func resolveBindingTarget(path string) (string, error) {
	cleaned := filepath.Clean(path)
	if cleaned != path {
		return "", fmt.Errorf("binding path must be clean: %q", path)
	}
	resolvedParent, err := resolvePathFromExistingAncestor(filepath.Dir(cleaned))
	if err != nil {
		return "", err
	}
	return filepath.Join(resolvedParent, filepath.Base(cleaned)), nil
}

func resolvePathFromExistingAncestor(path string) (string, error) {
	ancestor := path
	suffix := []string{}
	for {
		if _, err := os.Lstat(ancestor); err == nil {
			resolved, err := filepath.EvalSymlinks(ancestor)
			if err != nil {
				return "", err
			}
			for index := len(suffix) - 1; index >= 0; index-- {
				resolved = filepath.Join(resolved, suffix[index])
			}
			return filepath.Clean(resolved), nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}

		parent := filepath.Dir(ancestor)
		if parent == ancestor {
			return "", fmt.Errorf("no existing parent directory")
		}
		suffix = append(suffix, filepath.Base(ancestor))
		ancestor = parent
	}
}

func isStrictPathChild(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil || relative == "." || filepath.IsAbs(relative) {
		return false
	}
	return relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
