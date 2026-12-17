package skills

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
)

var (
	ErrStaleExpectedContentHash  = errors.New("stale expected content hash")
	ErrUnsafeSkillName           = errors.New("unsafe skill name")
	ErrSkillNotCandidate         = errors.New("skill is not a candidate")
	ErrSkillNotManaged           = errors.New("skill is not managed")
	ErrPluginAdoptionForbidden   = errors.New("plugin component cannot be adopted")
	ErrUnsupportedPlanKind       = errors.New("unsupported plan kind")
	ErrInvalidBindingRequest     = errors.New("invalid binding request")
	ErrInvalidSkillDocument      = errors.New("invalid Skill document")
	ErrUpstreamUnavailable       = errors.New("upstream unavailable")
	ErrInvalidUpstreamTransition = errors.New("invalid upstream transition")
)

type PlanOptions struct {
	Snapshot        ScanSnapshot
	Paths           platform.Paths
	Project         *platform.ProjectContext
	Registry        harness.Registry
	Manifest        store.AssetManifest
	PlanStore       *store.PlanStore
	Now             func() time.Time
	UpstreamFetcher UpstreamFetcher
}

type PlanRequest struct {
	Kind                domain.PlanKind
	SkillID             string
	Harness             domain.HarnessKind
	Scope               domain.Scope
	Project             *platform.ProjectContext
	ExpectedContentHash string
	DocumentRaw         string
	UpdateStrategy      domain.SkillUpdateStrategy
	provenance          domain.SkillProvenance
	originPluginID      string
}

func CreatePlan(options PlanOptions, request PlanRequest) (domain.Plan, error) {
	asset, ok := skillByID(options.Snapshot, request.SkillID)
	if !ok {
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrSkillNotFound, request.SkillID)
	}
	switch request.Kind {
	case domain.PlanKindAdopt:
		return createAdoptPlan(options, request, asset)
	case domain.PlanKindBind:
		return createBindPlan(options, request, asset)
	case domain.PlanKindUnbind:
		return createUnbindPlan(options, request, asset)
	case domain.PlanKindDelete:
		return createDeletePlan(options, request, asset)
	case domain.PlanKindEdit:
		return createEditPlan(options, request, asset)
	case domain.PlanKindCopy:
		return createCopyPlan(options, request, asset)
	case domain.PlanKindUpdate:
		return createUpdatePlan(options, request, asset)
	default:
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrUnsupportedPlanKind, request.Kind)
	}
}

func createDeletePlan(options PlanOptions, request PlanRequest, asset domain.SkillAsset) (domain.Plan, error) {
	if asset.ManagementState == domain.ManagementStateCandidate {
		return createCandidateDeletePlan(options, request, asset)
	}
	if asset.ManagementState != domain.ManagementStateManaged {
		return domain.Plan{}, ErrSkillNotManaged
	}
	if err := validateExpectedHash(asset, request.ExpectedContentHash); err != nil {
		return domain.Plan{}, err
	}
	managed, ok := managedSkillByID(options.Manifest, asset.ID)
	if !ok {
		return domain.Plan{}, fmt.Errorf("%w: manifest has no skill %q", ErrSkillNotManaged, asset.ID)
	}

	canonicalPath := filepath.Clean(managed.CanonicalPath)
	actions := make([]domain.PlanAction, 0, len(options.Manifest.Bindings)+1)
	conflicts := []domain.PlanConflict{}
	for _, binding := range options.Manifest.Bindings {
		if filepath.Clean(binding.SourcePath) != canonicalPath {
			continue
		}
		conflicts = append(conflicts, inspectUnbindTarget(canonicalPath, binding.Path)...)
		action, err := newPlanAction(
			len(actions),
			"remove_symlink",
			"Remove owned harness symlink",
			canonicalPath,
			filepath.Clean(binding.Path),
			request.ExpectedContentHash,
		)
		if err != nil {
			return domain.Plan{}, err
		}
		actions = append(actions, action)
	}
	deleteAction, err := newPlanAction(
		len(actions),
		"delete_directory",
		"Delete canonical Skill directory",
		canonicalPath,
		canonicalPath,
		request.ExpectedContentHash,
	)
	if err != nil {
		return domain.Plan{}, err
	}
	actions = append(actions, deleteAction)

	plan, err := newDraftPlan(
		options,
		request,
		canonicalPath,
		canonicalPath,
		[]string{fmt.Sprintf("removes %d managed harness bindings and deletes the canonical Skill", len(actions)-1)},
		conflicts,
		actions,
	)
	if err != nil {
		return domain.Plan{}, err
	}
	return savePlan(options.PlanStore, plan)
}

func createCandidateDeletePlan(options PlanOptions, request PlanRequest, asset domain.SkillAsset) (domain.Plan, error) {
	if err := validateExpectedHash(asset, request.ExpectedContentHash); err != nil {
		return domain.Plan{}, err
	}
	seen := map[string]struct{}{}
	targets := make([]string, 0, len(asset.PhysicalLocations))
	for _, loc := range asset.PhysicalLocations {
		cleaned := filepath.Clean(loc.Path)
		if !filepath.IsAbs(cleaned) {
			continue
		}
		if _, ok := seen[cleaned]; ok {
			continue
		}
		seen[cleaned] = struct{}{}
		targets = append(targets, cleaned)
	}
	if len(targets) == 0 {
		return domain.Plan{}, fmt.Errorf("%w: candidate Skill has no physical locations", ErrSkillNotFound)
	}
	primary := targets[0]
	actions := make([]domain.PlanAction, 0, len(targets))
	for idx, target := range targets {
		action, err := newPlanAction(
			idx,
			"delete_candidate",
			"Delete discovered external Skill path",
			primary,
			target,
			request.ExpectedContentHash,
		)
		if err != nil {
			return domain.Plan{}, err
		}
		actions = append(actions, action)
	}
	plan, err := newDraftPlan(
		options,
		request,
		primary,
		primary,
		[]string{fmt.Sprintf("deletes %d discovered external Skill path(s)", len(actions))},
		nil,
		actions,
	)
	if err != nil {
		return domain.Plan{}, err
	}
	return savePlan(options.PlanStore, plan)
}

func createUpdatePlan(options PlanOptions, request PlanRequest, asset domain.SkillAsset) (domain.Plan, error) {
	if asset.ManagementState != domain.ManagementStateManaged {
		return domain.Plan{}, ErrSkillNotManaged
	}
	if err := validateExpectedHash(asset, request.ExpectedContentHash); err != nil {
		return domain.Plan{}, err
	}
	managed, ok := managedSkillByID(options.Manifest, asset.ID)
	if !ok {
		return domain.Plan{}, fmt.Errorf("%w: manifest has no skill %q", ErrSkillNotManaged, asset.ID)
	}
	provenance := asset.Provenance
	if managed.Provenance != nil {
		provenance = *managed.Provenance
	}
	strategy := request.UpdateStrategy
	if strategy == "" {
		strategy = domain.SkillUpdateMerge
	}
	request.UpdateStrategy = strategy
	request.provenance = provenance
	upstreamState := asset.UpstreamState
	if !upstreamState.Valid() {
		upstreamState = managedUpstreamState(managed, provenance)
	}
	if err := validateUpdateTransition(upstreamState, strategy); err != nil {
		return domain.Plan{}, err
	}

	if strategy == domain.SkillUpdateKeepLocalDetach {
		action, actionErr := newPlanAction(0, "detach_upstream", "Keep Local and stop tracking upstream", managed.CanonicalPath, managed.CanonicalPath, request.ExpectedContentHash)
		if actionErr != nil {
			return domain.Plan{}, actionErr
		}
		plan, planErr := newDraftPlan(options, request, managed.CanonicalPath, managed.CanonicalPath, []string{"stops future upstream update checks"}, nil, []domain.PlanAction{action})
		if planErr != nil {
			return domain.Plan{}, planErr
		}
		plan.UpdateStrategy = strategy
		plan.ResultContentHash = request.ExpectedContentHash
		plan.PlanHash, planErr = calculatePlanHash(plan)
		if planErr != nil {
			return domain.Plan{}, planErr
		}
		return savePlan(options.PlanStore, plan)
	}

	if !provenance.KnownRepository() {
		return domain.Plan{}, errorsNewUpstream("managed Skill has no repository provenance")
	}
	fetcher := options.UpstreamFetcher
	if fetcher == nil {
		fetcher = GitUpstreamFetcher{}
	}
	incoming, err := fetcher.Fetch(provenance, options.Paths.PlanDir)
	if err != nil {
		return domain.Plan{}, err
	}
	incomingParsed := ParseSkillDirectory(incoming.Directory)
	if incomingParsed.Name != managed.Name || incomingParsed.ContentHash != incoming.ContentHash {
		return domain.Plan{}, errorsNewUpstream("incoming Skill identity does not match managed Skill")
	}
	baseHash := managed.BaseContentHash
	if err := os.MkdirAll(options.Paths.PlanDir, 0o700); err != nil {
		return domain.Plan{}, err
	}
	stagingPath, err := os.MkdirTemp(options.Paths.PlanDir, ".update-")
	if err != nil {
		return domain.Plan{}, err
	}
	changes := []SkillFileChange{}
	conflicts := []domain.PlanConflict{}
	if overwriteUpstreamStrategy(strategy) {
		result, mergeErr := MergeSkillDirectories(context.Background(), managed.CanonicalPath, managed.CanonicalPath, incoming.Directory, stagingPath)
		if mergeErr != nil {
			_ = os.RemoveAll(stagingPath)
			return domain.Plan{}, mergeErr
		}
		changes = result.Changes
	} else if strategy == domain.SkillUpdateMerge {
		if baseHash == "" {
			baseHash = request.ExpectedContentHash
			if _, err := store.NewSkillSnapshotStore(options.Paths.SkillSnapshotsDir).Save(managed.CanonicalPath, baseHash); err != nil {
				_ = os.RemoveAll(stagingPath)
				return domain.Plan{}, err
			}
		}
		basePath, pathErr := store.NewSkillSnapshotStore(options.Paths.SkillSnapshotsDir).Path(baseHash)
		if pathErr != nil {
			_ = os.RemoveAll(stagingPath)
			return domain.Plan{}, pathErr
		}
		result, mergeErr := MergeSkillDirectories(context.Background(), basePath, managed.CanonicalPath, incoming.Directory, stagingPath)
		if mergeErr != nil {
			_ = os.RemoveAll(stagingPath)
			return domain.Plan{}, mergeErr
		}
		changes = result.Changes
		for _, conflict := range result.Conflicts {
			conflicts = append(conflicts, domain.PlanConflict{Code: "update_conflict", Message: "Local and upstream changed the same file", Path: filepath.Join(managed.CanonicalPath, filepath.FromSlash(conflict.Path))})
		}
	} else {
		_ = os.RemoveAll(stagingPath)
		return domain.Plan{}, fmt.Errorf("unsupported update strategy %q", strategy)
	}
	resultParsed := ParseSkillDirectory(stagingPath)
	if resultParsed.ContentHash == "" || len(resultParsed.Diagnostics) != 0 || resultParsed.Name != managed.Name {
		_ = os.RemoveAll(stagingPath)
		return domain.Plan{}, errors.New("merged Skill is invalid")
	}
	action, err := newPlanAction(0, "replace_directory", "Replace canonical Skill with reviewed upstream merge", stagingPath, managed.CanonicalPath, request.ExpectedContentHash)
	if err != nil {
		_ = os.RemoveAll(stagingPath)
		return domain.Plan{}, err
	}
	risks := []string{"updates the canonical Skill while preserving active bindings"}
	if overwriteUpstreamStrategy(strategy) {
		risks = []string{"replaces local Skill content with the latest upstream version", "preserves active Harness bindings"}
	}
	plan, err := newDraftPlan(options, request, stagingPath, managed.CanonicalPath, risks, conflicts, []domain.PlanAction{action})
	if err != nil {
		_ = os.RemoveAll(stagingPath)
		return domain.Plan{}, err
	}
	plan.ResultContentHash = resultParsed.ContentHash
	plan.BaseContentHash = baseHash
	plan.IncomingContentHash = incoming.ContentHash
	plan.IncomingPath = incoming.Directory
	plan.TargetRevision = incoming.Revision
	plan.UpdateStrategy = strategy
	for _, change := range changes {
		plan.FileChanges = append(plan.FileChanges, domain.SkillFileChange{Path: change.Path, Kind: string(change.Kind)})
	}
	if plan.ResultContentHash == plan.ExpectedContentHash && strategy != domain.SkillUpdateReconnect {
		plan.FileChanges = []domain.SkillFileChange{}
		plan.CanApply = false
	}
	plan.PlanHash, err = calculatePlanHash(plan)
	if err != nil {
		return domain.Plan{}, err
	}
	return savePlan(options.PlanStore, plan)
}

func overwriteUpstreamStrategy(strategy domain.SkillUpdateStrategy) bool {
	switch strategy {
	case domain.SkillUpdateAcceptUpstream, domain.SkillUpdateRestoreUpstream, domain.SkillUpdateReconnect:
		return true
	default:
		return false
	}
}

func validateUpdateTransition(state domain.SkillUpstreamState, strategy domain.SkillUpdateStrategy) error {
	valid := false
	switch strategy {
	case domain.SkillUpdateMerge, domain.SkillUpdateAcceptUpstream, domain.SkillUpdateRestoreUpstream, domain.SkillUpdateKeepLocalDetach:
		valid = state == domain.SkillUpstreamTracked
	case domain.SkillUpdateReconnect:
		valid = state == domain.SkillUpstreamDetached
	}
	if !valid {
		return fmt.Errorf("%w: cannot %q while upstream is %q", ErrInvalidUpstreamTransition, strategy, state)
	}
	return nil
}

func createEditPlan(options PlanOptions, request PlanRequest, asset domain.SkillAsset) (domain.Plan, error) {
	if asset.ManagementState != domain.ManagementStateManaged {
		return domain.Plan{}, ErrSkillNotManaged
	}
	if err := validateExpectedHash(asset, request.ExpectedContentHash); err != nil {
		return domain.Plan{}, err
	}
	managed, ok := managedSkillByID(options.Manifest, asset.ID)
	if !ok || filepath.Clean(managed.CanonicalPath) != filepath.Clean(assetSourcePathOrEmpty(asset)) {
		return domain.Plan{}, fmt.Errorf("%w: manifest has no canonical skill %q", ErrSkillNotManaged, asset.ID)
	}
	stagingPath, parsed, err := stageEditedSkill(options.Paths.PlanDir, managed.CanonicalPath, request.DocumentRaw)
	if err != nil {
		return domain.Plan{}, err
	}
	if parsed.Name != managed.Name {
		_ = os.RemoveAll(stagingPath)
		return domain.Plan{}, fmt.Errorf("%w: edited name %q does not match %q", ErrUnsafeSkillName, parsed.Name, managed.Name)
	}
	action, err := newPlanAction(0, "replace_directory", "Replace canonical Skill with reviewed edit", stagingPath, managed.CanonicalPath, request.ExpectedContentHash)
	if err != nil {
		_ = os.RemoveAll(stagingPath)
		return domain.Plan{}, err
	}
	plan, err := newDraftPlan(options, request, stagingPath, managed.CanonicalPath, []string{"updates the canonical Skill used by every active binding"}, nil, []domain.PlanAction{action})
	if err != nil {
		_ = os.RemoveAll(stagingPath)
		return domain.Plan{}, err
	}
	plan.ResultContentHash = parsed.ContentHash
	plan.PlanHash, err = calculatePlanHash(plan)
	if err != nil {
		_ = os.RemoveAll(stagingPath)
		return domain.Plan{}, err
	}
	return savePlan(options.PlanStore, plan)
}

func stageEditedSkill(planDir, canonicalPath, raw string) (string, ParsedSkill, error) {
	if strings.TrimSpace(raw) == "" {
		return "", ParsedSkill{}, fmt.Errorf("%w: SKILL.md must not be empty", ErrInvalidSkillDocument)
	}
	if !filepath.IsAbs(planDir) {
		return "", ParsedSkill{}, fmt.Errorf("plan directory must be absolute: %q", planDir)
	}
	if err := os.MkdirAll(planDir, 0o700); err != nil {
		return "", ParsedSkill{}, err
	}
	stagingPath, err := os.MkdirTemp(planDir, ".edit-")
	if err != nil {
		return "", ParsedSkill{}, err
	}
	if err := copyApplyDirectoryContents(canonicalPath, stagingPath); err != nil {
		_ = os.RemoveAll(stagingPath)
		return "", ParsedSkill{}, err
	}
	if err := store.AtomicWriteFile(filepath.Join(stagingPath, "SKILL.md"), []byte(raw), 0o644); err != nil {
		_ = os.RemoveAll(stagingPath)
		return "", ParsedSkill{}, err
	}
	parsed := ParseSkillDirectory(stagingPath)
	if parsed.ContentHash == "" || len(parsed.Diagnostics) != 0 {
		_ = os.RemoveAll(stagingPath)
		return "", ParsedSkill{}, fmt.Errorf("%w: frontmatter or content is invalid", ErrInvalidSkillDocument)
	}
	return stagingPath, parsed, nil
}

func createCopyPlan(options PlanOptions, request PlanRequest, asset domain.SkillAsset) (domain.Plan, error) {
	if asset.ManagementState != domain.ManagementStatePluginComponent || asset.Source.Kind != domain.SkillSourceKindPlugin {
		return domain.Plan{}, errors.New("only Plugin Components can be copied as independent Skills")
	}
	if err := validateExpectedHash(asset, request.ExpectedContentHash); err != nil {
		return domain.Plan{}, err
	}
	if err := validateSkillName(asset.Name); err != nil {
		return domain.Plan{}, err
	}
	sourcePath, err := assetSourcePath(asset)
	if err != nil {
		return domain.Plan{}, err
	}
	targetPath := filepath.Join(options.Paths.SharedSkillsDir, asset.Name)
	conflicts := inspectCanonicalTarget(targetPath)
	action, err := newPlanAction(0, "copy_directory", "Copy Plugin Component into canonical inventory", sourcePath, targetPath, request.ExpectedContentHash)
	if err != nil {
		return domain.Plan{}, err
	}
	request.provenance = asset.Provenance
	request.originPluginID = asset.Source.PluginID
	plan, err := newDraftPlan(options, request, sourcePath, targetPath, []string{"creates an independently managed copy of a Plugin Component"}, conflicts, []domain.PlanAction{action})
	if err != nil {
		return domain.Plan{}, err
	}
	plan.ResultContentHash = asset.ContentHash
	plan.PlanHash, err = calculatePlanHash(plan)
	if err != nil {
		return domain.Plan{}, err
	}
	return savePlan(options.PlanStore, plan)
}

func inspectCanonicalTarget(targetPath string) []domain.PlanConflict {
	if _, err := os.Lstat(targetPath); err == nil {
		return []domain.PlanConflict{{Code: "target_exists", Message: "canonical target path already exists", Path: targetPath}}
	} else if !errors.Is(err, os.ErrNotExist) {
		return []domain.PlanConflict{{Code: "target_inspection_failed", Message: err.Error(), Path: targetPath}}
	}
	return []domain.PlanConflict{}
}

func assetSourcePathOrEmpty(asset domain.SkillAsset) string {
	path, _ := assetSourcePath(asset)
	return path
}

func createAdoptPlan(options PlanOptions, request PlanRequest, asset domain.SkillAsset) (domain.Plan, error) {
	if asset.ManagementState == domain.ManagementStatePluginComponent || asset.Source.Kind == domain.SkillSourceKindPlugin {
		return domain.Plan{}, ErrPluginAdoptionForbidden
	}
	if asset.ManagementState != domain.ManagementStateCandidate {
		return domain.Plan{}, ErrSkillNotCandidate
	}
	if err := validateExpectedHash(asset, request.ExpectedContentHash); err != nil {
		return domain.Plan{}, err
	}
	if err := validateSkillName(asset.Name); err != nil {
		return domain.Plan{}, err
	}
	request.provenance = asset.Provenance
	sourcePath, err := assetSourcePath(asset)
	if err != nil {
		return domain.Plan{}, err
	}
	if !filepath.IsAbs(options.Paths.SharedSkillsDir) {
		return domain.Plan{}, fmt.Errorf("shared skills directory must be absolute: %q", options.Paths.SharedSkillsDir)
	}
	targetPath := filepath.Join(options.Paths.SharedSkillsDir, asset.Name)
	if asset.Marketplace != nil && canonicalPath(sourcePath) == canonicalPath(targetPath) {
		action, err := newPlanAction(
			0,
			"register_marketplace_candidate",
			"Register reviewed marketplace Skill in managed inventory",
			sourcePath,
			targetPath,
			request.ExpectedContentHash,
		)
		if err != nil {
			return domain.Plan{}, err
		}
		plan, err := newDraftPlan(
			options,
			request,
			sourcePath,
			targetPath,
			[]string{"registers the reviewed marketplace Skill without enabling a Harness"},
			[]domain.PlanConflict{},
			[]domain.PlanAction{action},
		)
		if err != nil {
			return domain.Plan{}, err
		}
		identity := *asset.Marketplace
		plan.Marketplace = &identity
		plan.PlanHash, err = calculatePlanHash(plan)
		if err != nil {
			return domain.Plan{}, err
		}
		return savePlan(options.PlanStore, plan)
	}
	if canonicalPath(sourcePath) == canonicalPath(targetPath) {
		action, err := newPlanAction(
			0,
			"register_canonical_candidate",
			"Register canonical Skill in managed inventory",
			sourcePath,
			targetPath,
			request.ExpectedContentHash,
		)
		if err != nil {
			return domain.Plan{}, err
		}
		plan, err := newDraftPlan(
			options,
			request,
			sourcePath,
			targetPath,
			[]string{"registers an existing canonical Skill directory without enabling a Harness"},
			[]domain.PlanConflict{},
			[]domain.PlanAction{action},
		)
		if err != nil {
			return domain.Plan{}, err
		}
		return savePlan(options.PlanStore, plan)
	}
	conflicts := []domain.PlanConflict{}
	if _, err := os.Lstat(targetPath); err == nil {
		conflicts = append(conflicts, domain.PlanConflict{
			Code:    "target_exists",
			Message: "canonical target path already exists",
			Path:    targetPath,
		})
	} else if !errors.Is(err, os.ErrNotExist) {
		conflicts = append(conflicts, domain.PlanConflict{
			Code:    "target_inspection_failed",
			Message: err.Error(),
			Path:    targetPath,
		})
	}
	action, err := newPlanAction(
		0,
		"copy_directory",
		"Copy candidate into canonical inventory",
		sourcePath,
		targetPath,
		request.ExpectedContentHash,
	)
	if err != nil {
		return domain.Plan{}, err
	}
	actions := []domain.PlanAction{action}
	risks := []string{"writes a new canonical skill directory"}
	if takeover, ok := userHarnessTakeover(options, asset, sourcePath); ok {
		if takeover.removeLegacyPath != "" {
			bindAction, err := newPlanAction(
				1,
				"create_symlink",
				"Create managed Harness symlink for adopted Skill",
				targetPath,
				takeover.targetPath,
				request.ExpectedContentHash,
			)
			if err != nil {
				return domain.Plan{}, err
			}
			cleanupAction, err := newPlanAction(
				2,
				"remove_legacy_directory",
				"Remove legacy discovered Skill directory after migration",
				takeover.removeLegacyPath,
				takeover.removeLegacyPath,
				request.ExpectedContentHash,
			)
			if err != nil {
				return domain.Plan{}, err
			}
			request.Harness = takeover.harness
			request.Scope = domain.ScopeUser
			actions = append(actions, bindAction, cleanupAction)
			risks = append(risks, "creates a harness symlink", "removes the legacy discovered Skill directory after migrating to managed symlink")
		} else {
			replaceAction, err := newPlanAction(
				1,
				"replace_directory_with_symlink",
				"Replace discovered user Skill directory with managed symlink",
				targetPath,
				takeover.targetPath,
				request.ExpectedContentHash,
			)
			if err != nil {
				return domain.Plan{}, err
			}
			request.Harness = takeover.harness
			request.Scope = domain.ScopeUser
			actions = append(actions, replaceAction)
			risks = append(risks, "replaces the discovered user Skill directory with a managed symlink")
		}
	}
	plan, err := newDraftPlan(options, request, sourcePath, targetPath, risks, conflicts, actions)
	if err != nil {
		return domain.Plan{}, err
	}
	return savePlan(options.PlanStore, plan)
}

type adoptTakeover struct {
	harness          domain.HarnessKind
	targetPath       string
	removeLegacyPath string
}

func userHarnessTakeover(options PlanOptions, asset domain.SkillAsset, sourcePath string) (adoptTakeover, bool) {
	locations := make(map[string]domain.PhysicalLocation, len(asset.PhysicalLocations))
	for _, location := range asset.PhysicalLocations {
		locations[location.ID] = location
	}
	registry := options.Registry
	if len(registry.Harnesses()) == 0 {
		registry = harness.NewRegistry()
	}
	// Pass 1: exact match on a Harness primary direct user root (e.g. ~/.agents/skills/<name>, ~/.claude/skills/<name>).
	for _, observation := range asset.DiscoveryObservations {
		if observation.Scope != domain.ScopeUser || observation.Relation != domain.LocationRelationDirect {
			continue
		}
		location, ok := locations[observation.PhysicalLocationID]
		if !ok || (location.EntryType != domain.EntryTypeDirectory && location.EntryType != domain.EntryTypeSymlink) ||
			!filepath.IsAbs(location.Path) {
			continue
		}
		locationSource := location.Path
		if location.RealPath != "" {
			locationSource = location.RealPath
		}
		if filepath.Clean(locationSource) != filepath.Clean(sourcePath) {
			continue
		}
		roots, capability, known := registry.SkillRoots(observation.Harness, options.Paths, nil)
		if !known || capability != harness.CapabilityAvailable {
			continue
		}
		root, ok := selectedDirectRoot(roots, domain.ScopeUser)
		if !ok {
			continue
		}
		wantTarget := filepath.Join(root.Path, asset.Name)
		if filepath.Clean(location.Path) != filepath.Clean(wantTarget) {
			continue
		}
		return adoptTakeover{harness: observation.Harness, targetPath: filepath.Clean(location.Path)}, true
	}

	// Pass 2: compatible/legacy user root migration (e.g. ~/.codex/skills/<name> -> ~/.agents/skills/<name> symlink + cleanup legacy dir).
	for _, observation := range asset.DiscoveryObservations {
		if observation.Scope != domain.ScopeUser || observation.Relation != domain.LocationRelationCompatible {
			continue
		}
		location, ok := locations[observation.PhysicalLocationID]
		if !ok || (location.EntryType != domain.EntryTypeDirectory && location.EntryType != domain.EntryTypeSymlink) ||
			!filepath.IsAbs(location.Path) {
			continue
		}
		locationSource := location.Path
		if location.RealPath != "" {
			locationSource = location.RealPath
		}
		if filepath.Clean(locationSource) != filepath.Clean(sourcePath) {
			continue
		}
		roots, capability, known := registry.SkillRoots(observation.Harness, options.Paths, nil)
		if !known || capability != harness.CapabilityAvailable {
			continue
		}
		root, ok := selectedDirectRoot(roots, domain.ScopeUser)
		if !ok {
			continue
		}
		wantTarget := filepath.Clean(filepath.Join(root.Path, asset.Name))
		legacyPath := filepath.Clean(location.Path)
		if legacyPath == wantTarget {
			continue
		}
		if _, err := os.Lstat(wantTarget); !errors.Is(err, os.ErrNotExist) {
			continue
		}
		return adoptTakeover{
			harness:          observation.Harness,
			targetPath:       wantTarget,
			removeLegacyPath: legacyPath,
		}, true
	}
	return adoptTakeover{}, false
}

func createBindPlan(options PlanOptions, request PlanRequest, asset domain.SkillAsset) (domain.Plan, error) {
	context, err := resolveBindingPlanContext(options, request, asset)
	if err != nil {
		return domain.Plan{}, err
	}
	actionKind := "create_symlink"
	risks := []string{"harness binding support is deferred"}
	conflicts := []domain.PlanConflict{{
		Code:    "harness_deferred",
		Message: "binding support for this harness is deferred",
		Path:    context.sourcePath,
	}}
	if !context.deferred {
		actionKind, risks, conflicts = inspectBindTarget(context.sourcePath, context.targetPath)
	}
	action, err := newPlanAction(
		0,
		actionKind,
		"Ensure harness binding points to canonical skill",
		context.sourcePath,
		context.targetPath,
		request.ExpectedContentHash,
	)
	if err != nil {
		return domain.Plan{}, err
	}
	plan, err := newDraftPlan(
		options,
		request,
		context.sourcePath,
		context.targetPath,
		risks,
		conflicts,
		[]domain.PlanAction{action},
	)
	if err != nil {
		return domain.Plan{}, err
	}
	return savePlan(options.PlanStore, plan)
}

func createUnbindPlan(options PlanOptions, request PlanRequest, asset domain.SkillAsset) (domain.Plan, error) {
	context, err := resolveBindingPlanContext(options, request, asset)
	if err != nil {
		return domain.Plan{}, err
	}
	risks := []string{"removes only the managed harness symlink"}
	conflicts := []domain.PlanConflict{}
	if context.deferred {
		risks = []string{"harness unbinding support is deferred"}
		conflicts = append(conflicts, domain.PlanConflict{
			Code:    "harness_deferred",
			Message: "unbinding support for this harness is deferred",
			Path:    context.sourcePath,
		})
	} else if targetPath, owned := ownedUnbindTarget(
		options.Manifest,
		request,
		context.sourcePath,
		context.targetPath,
	); !owned {
		conflicts = append(conflicts, domain.PlanConflict{
			Code:    "binding_not_managed",
			Message: "asset manifest does not own this exact binding",
			Path:    context.targetPath,
		})
	} else {
		context.targetPath = targetPath
		conflicts = append(conflicts, inspectUnbindTarget(context.sourcePath, context.targetPath)...)
	}
	action, err := newPlanAction(
		0,
		"remove_symlink",
		"Remove owned harness symlink without deleting canonical skill",
		context.sourcePath,
		context.targetPath,
		request.ExpectedContentHash,
	)
	if err != nil {
		return domain.Plan{}, err
	}
	plan, err := newDraftPlan(
		options,
		request,
		context.sourcePath,
		context.targetPath,
		risks,
		conflicts,
		[]domain.PlanAction{action},
	)
	if err != nil {
		return domain.Plan{}, err
	}
	return savePlan(options.PlanStore, plan)
}

type bindingPlanContext struct {
	sourcePath string
	targetPath string
	deferred   bool
}

func resolveBindingPlanContext(
	options PlanOptions,
	request PlanRequest,
	asset domain.SkillAsset,
) (bindingPlanContext, error) {
	if asset.ManagementState != domain.ManagementStateManaged {
		return bindingPlanContext{}, ErrSkillNotManaged
	}
	if err := validateExpectedHash(asset, request.ExpectedContentHash); err != nil {
		return bindingPlanContext{}, err
	}
	managed, ok := managedSkillByID(options.Manifest, asset.ID)
	if !ok {
		return bindingPlanContext{}, fmt.Errorf("%w: manifest has no skill %q", ErrSkillNotManaged, asset.ID)
	}
	if err := validateSkillName(managed.Name); err != nil {
		return bindingPlanContext{}, err
	}
	context := bindingPlanContext{sourcePath: filepath.Clean(managed.CanonicalPath)}
	if request.Scope == domain.ScopeRepo {
		if request.Kind != domain.PlanKindUnbind {
			return bindingPlanContext{}, fmt.Errorf(
				"%w: new repo bindings are disabled",
				ErrInvalidBindingRequest,
			)
		}
		targetPath, ok := legacyRepoUnbindTarget(options.Manifest, request, context.sourcePath)
		if !ok {
			return bindingPlanContext{}, fmt.Errorf(
				"%w: legacy repo binding is missing or ambiguous",
				ErrInvalidBindingRequest,
			)
		}
		context.targetPath = targetPath
		return context, nil
	}
	if request.Scope != domain.ScopeUser {
		return bindingPlanContext{}, fmt.Errorf("%w: unsupported scope %q", ErrInvalidBindingRequest, request.Scope)
	}
	registry := options.Registry
	if len(registry.Harnesses()) == 0 {
		registry = harness.NewRegistry()
	}
	roots, capability, known := registry.SkillRoots(request.Harness, options.Paths, nil)
	if !known {
		return bindingPlanContext{}, fmt.Errorf("%w: unknown harness %q", ErrInvalidBindingRequest, request.Harness)
	}
	context.deferred = capability == harness.CapabilityDeferred
	if context.deferred {
		return context, nil
	}
	root, ok := selectedDirectRoot(roots, request.Scope)
	if !ok {
		return bindingPlanContext{}, fmt.Errorf(
			"%w: no direct root for %s/%s",
			ErrInvalidBindingRequest,
			request.Harness,
			request.Scope,
		)
	}
	context.targetPath = filepath.Join(root.Path, managed.Name)
	return context, nil
}

func legacyRepoUnbindTarget(
	manifest store.AssetManifest,
	request PlanRequest,
	sourcePath string,
) (string, bool) {
	matches := []store.ManagedBinding{}
	for _, binding := range manifest.Bindings {
		if binding.Harness != request.Harness || binding.Scope != domain.ScopeRepo ||
			canonicalPath(binding.SourcePath) != canonicalPath(sourcePath) {
			continue
		}
		matches = append(matches, binding)
	}
	if len(matches) != 1 {
		return "", false
	}
	return filepath.Clean(matches[0].Path), true
}

func managedSkillByID(manifest store.AssetManifest, skillID string) (store.ManagedSkill, bool) {
	for _, skill := range manifest.Skills {
		if skill.ID == skillID {
			return skill, true
		}
	}
	return store.ManagedSkill{}, false
}

func bindingProject(options PlanOptions, request PlanRequest) (*platform.ProjectContext, error) {
	if request.Scope != domain.ScopeRepo {
		return nil, nil
	}
	project := request.Project
	if project == nil {
		project = options.Project
	}
	if project == nil {
		return nil, fmt.Errorf("%w: repo scope requires project context", ErrInvalidBindingRequest)
	}
	validated, err := platform.NewProjectContext(project.RepoRoot, project.CWD)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidBindingRequest, err)
	}
	return &validated, nil
}

func selectedDirectRoot(roots []harness.Root, scope domain.Scope) (harness.Root, bool) {
	selected := harness.Root{}
	found := false
	for _, root := range roots {
		if root.Scope != scope || root.Relation != domain.LocationRelationDirect || !root.Writable {
			continue
		}
		selected = root
		found = true
		if scope == domain.ScopeUser {
			break
		}
	}
	return selected, found
}

func inspectBindTarget(sourcePath, targetPath string) (string, []string, []domain.PlanConflict) {
	info, err := os.Lstat(targetPath)
	if errors.Is(err, os.ErrNotExist) {
		return "create_symlink", []string{"creates a harness symlink"}, []domain.PlanConflict{}
	}
	if err != nil {
		return "create_symlink", []string{"target state could not be verified"}, []domain.PlanConflict{{
			Code:    "target_inspection_failed",
			Message: err.Error(),
			Path:    targetPath,
		}}
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return "create_symlink", []string{"existing target is preserved"}, []domain.PlanConflict{{
			Code:    "target_not_symlink",
			Message: "binding target exists and is not a symlink",
			Path:    targetPath,
		}}
	}
	resolved, err := filepath.EvalSymlinks(targetPath)
	if err != nil {
		return "create_symlink", []string{"broken target is preserved"}, []domain.PlanConflict{{
			Code:    "target_symlink_broken",
			Message: "binding target is a broken symlink",
			Path:    targetPath,
		}}
	}
	if canonicalPath(resolved) != canonicalPath(sourcePath) {
		return "create_symlink", []string{"foreign target is preserved"}, []domain.PlanConflict{{
			Code:    "target_points_elsewhere",
			Message: "binding target points to a different source",
			Path:    targetPath,
		}}
	}
	return "ensure_symlink", []string{"low risk: binding already points to the canonical skill"}, []domain.PlanConflict{}
}

func ownedUnbindTarget(
	manifest store.AssetManifest,
	request PlanRequest,
	sourcePath string,
	targetPath string,
) (string, bool) {
	matches := []store.ManagedBinding{}
	for _, binding := range manifest.Bindings {
		if binding.Harness == request.Harness &&
			binding.Scope == request.Scope &&
			canonicalPath(binding.SourcePath) == canonicalPath(sourcePath) {
			matches = append(matches, binding)
		}
	}
	if request.Scope == domain.ScopeUser && len(matches) == 1 {
		return filepath.Clean(matches[0].Path), true
	}
	for _, binding := range matches {
		if cleanEntryPath(binding.Path) == cleanEntryPath(targetPath) {
			return filepath.Clean(binding.Path), true
		}
	}
	return targetPath, false
}

func inspectUnbindTarget(sourcePath, targetPath string) []domain.PlanConflict {
	info, err := os.Lstat(targetPath)
	if errors.Is(err, os.ErrNotExist) {
		return []domain.PlanConflict{{
			Code:    "binding_missing",
			Message: "managed binding no longer exists",
			Path:    targetPath,
		}}
	}
	if err != nil {
		return []domain.PlanConflict{{
			Code:    "binding_inspection_failed",
			Message: err.Error(),
			Path:    targetPath,
		}}
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return []domain.PlanConflict{{
			Code:    "binding_not_symlink",
			Message: "managed binding path is no longer a symlink",
			Path:    targetPath,
		}}
	}
	resolved, err := filepath.EvalSymlinks(targetPath)
	if err != nil {
		return []domain.PlanConflict{{
			Code:    "binding_symlink_broken",
			Message: "managed binding is a broken symlink",
			Path:    targetPath,
		}}
	}
	if canonicalPath(resolved) != canonicalPath(sourcePath) {
		return []domain.PlanConflict{{
			Code:    "binding_points_elsewhere",
			Message: "managed binding now points to a different source",
			Path:    targetPath,
		}}
	}
	return []domain.PlanConflict{}
}

func skillByID(snapshot ScanSnapshot, skillID string) (domain.SkillAsset, bool) {
	for _, group := range snapshot.SourceGroups {
		for _, asset := range group.Skills {
			if asset.ID == skillID {
				return asset, true
			}
		}
	}
	return domain.SkillAsset{}, false
}

func validateExpectedHash(asset domain.SkillAsset, expected string) error {
	if expected == "" || expected != asset.ContentHash {
		return fmt.Errorf("%w: skill %q", ErrStaleExpectedContentHash, asset.ID)
	}
	return nil
}

func validateSkillName(name string) error {
	trimmed := strings.TrimSpace(name)
	unsafe := trimmed == "" || trimmed != name || trimmed == "." || trimmed == ".." ||
		filepath.IsAbs(name) || filepath.Base(name) != name || strings.ContainsAny(name, `/\`) ||
		strings.ContainsRune(name, 0)
	if unsafe {
		return fmt.Errorf("%w: %q", ErrUnsafeSkillName, name)
	}
	return nil
}

func assetSourcePath(asset domain.SkillAsset) (string, error) {
	for _, location := range asset.PhysicalLocations {
		path := location.RealPath
		if path == "" {
			path = location.Path
		}
		if filepath.IsAbs(path) {
			return filepath.Clean(path), nil
		}
	}
	return "", fmt.Errorf("skill %q has no absolute physical location", asset.ID)
}

func newPlanAction(
	order int,
	kind string,
	description string,
	sourcePath string,
	targetPath string,
	expectedHash string,
) (domain.PlanAction, error) {
	id, err := randomID()
	if err != nil {
		return domain.PlanAction{}, err
	}
	return domain.PlanAction{
		ID:                  id,
		Order:               order,
		Kind:                kind,
		Description:         description,
		SourcePath:          sourcePath,
		TargetPath:          targetPath,
		ExpectedContentHash: expectedHash,
	}, nil
}

func newDraftPlan(
	options PlanOptions,
	request PlanRequest,
	sourcePath string,
	targetPath string,
	risks []string,
	conflicts []domain.PlanConflict,
	actions []domain.PlanAction,
) (domain.Plan, error) {
	id, err := randomID()
	if err != nil {
		return domain.Plan{}, err
	}
	projectContext, err := planProjectContext(options, request)
	if err != nil {
		return domain.Plan{}, err
	}
	now := time.Now
	if options.Now != nil {
		now = options.Now
	}
	createdAt := now()
	plan := domain.Plan{
		ID:                  id,
		SkillID:             request.SkillID,
		Kind:                request.Kind,
		Status:              domain.PlanStatusDraft,
		SnapshotID:          options.Snapshot.ID,
		Harness:             request.Harness,
		Scope:               request.Scope,
		ProjectContext:      projectContext,
		Provenance:          request.provenance,
		OriginPluginID:      request.originPluginID,
		SourcePath:          sourcePath,
		TargetPath:          targetPath,
		ExpectedContentHash: request.ExpectedContentHash,
		Risks:               append([]string{}, risks...),
		Conflicts:           append([]domain.PlanConflict{}, conflicts...),
		Actions:             append([]domain.PlanAction{}, actions...),
		CanApply:            len(conflicts) == 0,
		CreatedAt:           createdAt,
		ExpiresAt:           createdAt.Add(15 * time.Minute),
	}
	plan.PlanHash, err = calculatePlanHash(plan)
	if err != nil {
		return domain.Plan{}, err
	}
	return plan, nil
}

func planProjectContext(options PlanOptions, request PlanRequest) (*domain.ProjectContext, error) {
	if request.Kind == domain.PlanKindUnbind && request.Scope == domain.ScopeRepo {
		return nil, nil
	}
	project, err := bindingProject(options, request)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return nil, nil
	}
	return &domain.ProjectContext{
		RepoRoot: project.RepoRoot,
		CWD:      project.CWD,
	}, nil
}

func calculatePlanHash(plan domain.Plan) (string, error) {
	plan.PlanHash = ""
	data, err := json.Marshal(plan)
	if err != nil {
		return "", fmt.Errorf("encode stable plan content: %w", err)
	}
	hash := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(hash[:]), nil
}

func randomID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("generate plan ID: %w", err)
	}
	return hex.EncodeToString(bytes), nil
}

func savePlan(planStore *store.PlanStore, plan domain.Plan) (domain.Plan, error) {
	if planStore == nil {
		return domain.Plan{}, errors.New("plan store is required")
	}
	if err := planStore.Save(plan); err != nil {
		return domain.Plan{}, err
	}
	return plan, nil
}
