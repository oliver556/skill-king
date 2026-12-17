package skills

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/store"
)

type observationInput struct {
	harness  domain.HarnessKind
	scope    domain.Scope
	relation domain.LocationRelation
}

type mergeBuilder struct {
	options     ScanOptions
	assets      map[string]*domain.SkillAsset
	diagnostics []domain.SkillDiagnostic
	provenance  *SkillProvenanceResolver
}

func newMergeBuilder(options ScanOptions) *mergeBuilder {
	return &mergeBuilder{
		options:     options,
		assets:      map[string]*domain.SkillAsset{},
		diagnostics: append([]domain.SkillDiagnostic{}, options.Ownership.Diagnostics...),
		provenance:  NewSkillProvenanceResolver(ProvenanceOptions{HomeDir: options.Paths.HomeDir}),
	}
}

func (builder *mergeBuilder) addCandidate(
	path string,
	realPath string,
	entryType domain.EntryType,
	observations []observationInput,
) {
	parsed := ParseSkillDirectory(realPath)
	provenance, provenanceDiagnostics := builder.provenance.Resolve(realPath, parsed)
	if parsed.Name != "" && parsed.ContentHash != "" && len(parsed.Diagnostics) == 0 {
		managed, conflict := builder.managedAssetForCandidate(
			realPath,
			parsed.Name,
			parsed.ContentHash,
			provenance,
		)
		if managed != nil {
			builder.addAssetObservations(managed, path, realPath, entryType, observations)
			return
		}
		if conflict {
			provenanceDiagnostics = append(provenanceDiagnostics, domain.SkillDiagnostic{
				Code:        "managed_identity_conflict",
				Severity:    domain.DiagnosticSeverityWarning,
				Message:     "multiple managed skills match content but candidate identity is not unique",
				Recoverable: true,
				Path:        cleanEntryPath(path),
			})
		}
	}
	builder.addAsset(path, realPath, entryType, observations, assetIdentity{
		id:                    builder.uniqueCandidateID(realPath),
		workflowState:         domain.WorkflowStateNeedsReview,
		managementState:       domain.ManagementStateCandidate,
		provenance:            provenance,
		provenanceDiagnostics: provenanceDiagnostics,
	})
}

func (builder *mergeBuilder) uniqueCandidateID(realPath string) string {
	id := hashID(realPath)
	for _, asset := range builder.assets {
		if asset.ID == id && asset.ManagementState == domain.ManagementStateManaged {
			return hashID("candidate\x00" + realPath)
		}
	}
	return id
}

func (builder *mergeBuilder) addPlugin(
	path string,
	realPath string,
	entryType domain.EntryType,
	owner PluginComponent,
) {
	sourceID := owner.InstallationID
	if sourceID == "" {
		sourceID = owner.PluginID
	}
	builder.addAsset(path, realPath, entryType, []observationInput{
		{
			harness:  owner.Harness,
			scope:    owner.Scope,
			relation: domain.LocationRelationPluginOwned,
		},
		{
			harness:  owner.Harness,
			scope:    owner.Scope,
			relation: domain.LocationRelationDirect,
		},
	}, assetIdentity{
		id:              owner.InstallationID + ":" + filepath.ToSlash(owner.Path),
		workflowState:   domain.WorkflowStateInUse,
		managementState: domain.ManagementStatePluginComponent,
		originPluginID:  owner.PluginID,
		source: domain.SkillSource{
			ID:       sourceID,
			Kind:     domain.SkillSourceKindPlugin,
			Name:     owner.PluginID,
			Path:     owner.PackageRoot,
			PluginID: owner.PluginID,
		},
	})
}

func (builder *mergeBuilder) addManaged(
	path string,
	realPath string,
	entryType domain.EntryType,
	canonicalRoot string,
	managed store.ManagedSkill,
) {
	provenance := domain.SkillProvenance{
		Kind:         domain.ProvenanceKindLocalUnknown,
		EvidenceKind: domain.SourceEvidenceSkillKingManifest,
	}
	provenanceDiagnostics := []domain.SkillDiagnostic{}
	if managed.Provenance != nil {
		provenance = *managed.Provenance
		if provenance.EvidenceKind != domain.SourceEvidenceUserBound {
			provenance.EvidenceKind = domain.SourceEvidenceSkillKingManifest
		}
	}
	builder.addAsset(path, realPath, entryType, []observationInput{{
		scope:    domain.ScopeUser,
		relation: domain.LocationRelationCanonical,
	}}, assetIdentity{
		id:              managed.ID,
		workflowState:   domain.WorkflowStateInUse,
		managementState: domain.ManagementStateManaged,
		source: domain.SkillSource{
			ID:   "canonical:" + canonicalPath(canonicalRoot),
			Kind: domain.SkillSourceKindCanonical,
			Name: "Skill King",
			Path: canonicalRoot,
		},
		provenance:            provenance,
		provenanceDiagnostics: provenanceDiagnostics,
		upstreamState:         managedUpstreamState(managed, provenance),
		customizationState:    managedCustomizationState(managed),
		baseContentHash:       managed.BaseContentHash,
		upstreamRevision:      managed.UpstreamRevision,
		marketplace:           managed.Marketplace,
		originPluginID:        managed.OriginPluginID,
		customGroup:           managed.CustomGroup,
	})
}

func managedUpstreamState(managed store.ManagedSkill, provenance domain.SkillProvenance) domain.SkillUpstreamState {
	if managed.UpstreamState.Valid() {
		return managed.UpstreamState
	}
	if provenance.EvidenceKind == domain.SourceEvidenceCatalogMatch {
		return domain.SkillUpstreamDetached
	}
	if provenance.KnownRepository() {
		return domain.SkillUpstreamTracked
	}
	return domain.SkillUpstreamDetached
}

func managedCustomizationState(managed store.ManagedSkill) domain.SkillCustomizationState {
	if managed.CustomizationState.Valid() {
		return managed.CustomizationState
	}
	return domain.SkillCustomizationClean
}

func (builder *mergeBuilder) addCanonicalOrphan(
	path string,
	realPath string,
	entryType domain.EntryType,
	canonicalRoot string,
) {
	id := hashID(realPath)
	builder.addAsset(path, realPath, entryType, []observationInput{{
		scope:    domain.ScopeUser,
		relation: domain.LocationRelationCanonical,
	}}, assetIdentity{
		id:              id,
		workflowState:   domain.WorkflowStateNeedsReview,
		managementState: domain.ManagementStateCandidate,
		source: domain.SkillSource{
			ID:   "canonical:" + canonicalPath(canonicalRoot),
			Kind: domain.SkillSourceKindCanonical,
			Name: "Skill King",
			Path: canonicalRoot,
		},
	})

	asset := builder.assets[realPath]
	locationID := ensurePhysicalLocation(asset, path, realPath, entryType)
	diagnostic := domain.SkillDiagnostic{
		Code:               "canonical_skill_unregistered",
		Severity:           domain.DiagnosticSeverityWarning,
		Message:            "canonical skill is not registered in asset manifest",
		Recoverable:        true,
		Path:               cleanEntryPath(path),
		PhysicalLocationID: locationID,
		SkillID:            asset.ID,
	}
	asset.Diagnostics = append(asset.Diagnostics, diagnostic)
	builder.diagnostics = append(builder.diagnostics, diagnostic)
}

type assetIdentity struct {
	id                    string
	workflowState         domain.WorkflowState
	managementState       domain.ManagementState
	source                domain.SkillSource
	provenance            domain.SkillProvenance
	provenanceDiagnostics []domain.SkillDiagnostic
	upstreamState         domain.SkillUpstreamState
	customizationState    domain.SkillCustomizationState
	baseContentHash       string
	upstreamRevision      string
	marketplace           *domain.MarketplaceIdentity
	originPluginID        string
	customGroup           string
}

func (builder *mergeBuilder) addPendingMarketplace(
	path string,
	realPath string,
	entryType domain.EntryType,
	pending store.PendingMarketplaceSkill,
) {
	identity := pending.Marketplace
	builder.addAsset(path, realPath, entryType, nil, assetIdentity{
		id:              pending.ID,
		workflowState:   domain.WorkflowStateNeedsReview,
		managementState: domain.ManagementStateCandidate,
		provenance:      pending.Provenance,
		marketplace:     &identity,
	})
}

func (builder *mergeBuilder) addAsset(
	path string,
	realPath string,
	entryType domain.EntryType,
	observations []observationInput,
	identity assetIdentity,
) {
	asset, exists := builder.assets[realPath]
	if !exists {
		parsed := ParseSkillDirectory(realPath)
		if !parsed.Document.Parsed {
			for _, diagnostic := range parsed.Diagnostics {
				builder.addDiagnostic(diagnostic)
			}
			return
		}
		id := identity.id
		locationID := physicalLocationID(path, realPath)
		name := parsed.Name
		source := identity.source
		if source.ID == "" {
			source = externalSource(realPath, name, identity.provenance)
		}
		diagnostics := append([]domain.SkillDiagnostic{}, parsed.Diagnostics...)
		diagnostics = append(diagnostics, identity.provenanceDiagnostics...)
		asset = &domain.SkillAsset{
			ID:                 id,
			Name:               name,
			Description:        parsed.Description,
			Version:            parsed.Version,
			WorkflowState:      identity.workflowState,
			ManagementState:    identity.managementState,
			AvailabilityState:  domain.AvailabilityStateNone,
			ContentHash:        parsed.ContentHash,
			UpstreamState:      identity.upstreamState,
			CustomizationState: identity.customizationState,
			BaseContentHash:    identity.baseContentHash,
			UpstreamRevision:   identity.upstreamRevision,
			Source:             source,
			Provenance:         identity.provenance,
			Document:           parsed.Document,
			PhysicalLocations: []domain.PhysicalLocation{{
				ID:          locationID,
				Path:        path,
				RealPath:    realPath,
				EntryType:   entryType,
				ContentHash: parsed.ContentHash,
			}},
			DiscoveryObservations: []domain.DiscoveryObservation{},
			Diagnostics:           diagnostics,
			Bindings:              []domain.SkillBinding{},
			Marketplace:           identity.marketplace,
			OriginPluginID:        identity.originPluginID,
			CustomGroup:           identity.customGroup,
		}
		for index := range asset.Diagnostics {
			asset.Diagnostics[index].SkillID = id
			asset.Diagnostics[index].PhysicalLocationID = locationID
		}
		builder.diagnostics = append(builder.diagnostics, asset.Diagnostics...)
		builder.assets[realPath] = asset
	}
	builder.addAssetObservations(asset, path, realPath, entryType, observations)
}

func externalSource(realPath, name string, provenance domain.SkillProvenance) domain.SkillSource {
	if provenance.KnownRepository() {
		return domain.SkillSource{
			ID:              provenance.RepositoryID,
			Kind:            domain.SkillSourceKindExternal,
			Name:            provenance.RepositoryLabel,
			RepositoryID:    provenance.RepositoryID,
			RepositoryLabel: provenance.RepositoryLabel,
			RepositoryURL:   provenance.RepositoryURL,
		}
	}
	return domain.SkillSource{
		ID:   hashID(realPath),
		Kind: domain.SkillSourceKindExternal,
		Name: name,
		Path: realPath,
	}
}

func (builder *mergeBuilder) managedAssetForCandidate(
	realPath string,
	name string,
	contentHash string,
	provenance domain.SkillProvenance,
) (*domain.SkillAsset, bool) {
	if exact := builder.assets[realPath]; exact != nil &&
		exact.ManagementState == domain.ManagementStateManaged &&
		exact.Name == name && exact.ContentHash == contentHash {
		return exact, false
	}

	matches := []*domain.SkillAsset{}
	for _, asset := range builder.assets {
		if asset.ManagementState == domain.ManagementStateManaged &&
			asset.Name == name && asset.ContentHash == contentHash {
			matches = append(matches, asset)
		}
	}
	identityMatches := []*domain.SkillAsset{}
	for _, asset := range matches {
		if sameProvenanceIdentity(asset.Provenance, provenance) {
			identityMatches = append(identityMatches, asset)
		}
	}
	if len(identityMatches) == 1 {
		return identityMatches[0], false
	}
	if len(matches) > 1 {
		return nil, true
	}
	return nil, false
}

func sameProvenanceIdentity(first, second domain.SkillProvenance) bool {
	return first.KnownRepository() && second.KnownRepository() &&
		canonicalRepositoryID(first.RepositoryID) == canonicalRepositoryID(second.RepositoryID) &&
		first.Revision == second.Revision && first.SourcePath == second.SourcePath
}

func canonicalRepositoryID(repositoryID string) string {
	repositoryID = strings.TrimSpace(repositoryID)
	if strings.HasPrefix(strings.ToLower(repositoryID), "github:") {
		return strings.ToLower(repositoryID)
	}
	return repositoryID
}

func (builder *mergeBuilder) addAssetObservations(
	asset *domain.SkillAsset,
	path string,
	realPath string,
	entryType domain.EntryType,
	observations []observationInput,
) {
	locationID := ensurePhysicalLocation(asset, path, realPath, entryType)
	for _, observation := range observations {
		id := hashID(
			"observation\x00" + locationID + "\x00" + string(observation.harness) + "\x00" +
				string(observation.scope) + "\x00" + string(observation.relation),
		)
		if hasObservation(*asset, id) {
			continue
		}
		asset.DiscoveryObservations = append(asset.DiscoveryObservations, domain.DiscoveryObservation{
			ID:                 id,
			PhysicalLocationID: locationID,
			Harness:            observation.harness,
			Scope:              observation.scope,
			Relation:           observation.relation,
		})
	}
}

func hasObservation(asset domain.SkillAsset, id string) bool {
	for _, observation := range asset.DiscoveryObservations {
		if observation.ID == id {
			return true
		}
	}
	return false
}

func (builder *mergeBuilder) addDiagnostic(diagnostic domain.SkillDiagnostic) {
	builder.diagnostics = append(builder.diagnostics, diagnostic)
}

func (builder *mergeBuilder) snapshot(scannedAt time.Time) ScanSnapshot {
	assets := make([]domain.SkillAsset, 0, len(builder.assets))
	for _, asset := range builder.assets {
		asset.AvailabilityState = domain.ReduceAvailabilityState(asset.DiscoveryObservations...)
		asset.Bindings = buildBindings(builder.options, *asset)
		sort.Slice(asset.PhysicalLocations, func(i, j int) bool {
			return asset.PhysicalLocations[i].Path < asset.PhysicalLocations[j].Path
		})
		sortObservations(asset.DiscoveryObservations)
		assets = append(assets, *asset)
	}
	sort.Slice(assets, func(i, j int) bool { return assets[i].ID < assets[j].ID })

	groupsBySource := map[string]*SourceGroup{}
	for _, asset := range assets {
		key := sourceGroupKey(asset.Source)
		group, ok := groupsBySource[key]
		if !ok {
			source := asset.Source
			if source.RepositoryID != "" {
				source.RepositoryID = canonicalRepositoryID(source.RepositoryID)
				source.ID = source.RepositoryID
			}
			group = &SourceGroup{Source: source, Skills: []domain.SkillAsset{}}
			groupsBySource[key] = group
		}
		group.Skills = append(group.Skills, asset)
	}
	groups := make([]SourceGroup, 0, len(groupsBySource))
	for _, group := range groupsBySource {
		sort.Slice(group.Skills, func(i, j int) bool { return group.Skills[i].ID < group.Skills[j].ID })
		groups = append(groups, *group)
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].Source.ID < groups[j].Source.ID })
	sortDiagnostics(builder.diagnostics)

	payload, _ := json.Marshal(struct {
		SourceGroups []SourceGroup
		Diagnostics  []domain.SkillDiagnostic
	}{SourceGroups: groups, Diagnostics: builder.diagnostics})
	return ScanSnapshot{
		ID:           hashID(string(payload)),
		ScannedAt:    scannedAt,
		SourceGroups: groups,
		Diagnostics:  append([]domain.SkillDiagnostic{}, builder.diagnostics...),
	}
}

func sourceGroupKey(source domain.SkillSource) string {
	if source.RepositoryID != "" {
		return "repository\x00" + canonicalRepositoryID(source.RepositoryID)
	}
	return "source\x00" + source.ID
}

func ensurePhysicalLocation(
	asset *domain.SkillAsset,
	path string,
	realPath string,
	entryType domain.EntryType,
) string {
	cleanPath := cleanEntryPath(path)
	for _, location := range asset.PhysicalLocations {
		if cleanEntryPath(location.Path) == cleanPath {
			return location.ID
		}
	}
	id := physicalLocationID(cleanPath, realPath)
	asset.PhysicalLocations = append(asset.PhysicalLocations, domain.PhysicalLocation{
		ID:          id,
		Path:        cleanPath,
		RealPath:    realPath,
		EntryType:   entryType,
		ContentHash: asset.ContentHash,
	})
	return id
}

func physicalLocationID(path, realPath string) string {
	return hashID("location\x00" + cleanEntryPath(path) + "\x00" + realPath)
}

func cleanEntryPath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	return filepath.Clean(abs)
}

func buildBindings(options ScanOptions, asset domain.SkillAsset) []domain.SkillBinding {
	registry := harness.NewRegistry()
	harnesses := registry.Harnesses()
	bindings := []domain.SkillBinding{}
	for _, harnessKind := range harnesses {
		roots, capability, _ := registry.SkillRoots(harnessKind, options.Paths, options.Project)
		userTarget := ""
		if root, ok := directRootForScope(roots, domain.ScopeUser); ok {
			userTarget = filepath.Join(root.Path, bindingEntryName(asset))
		}
		bindings = append(bindings, buildBinding(
			options,
			asset,
			harnessKind,
			domain.ScopeUser,
			userTarget,
			capability,
		))
		for _, root := range roots {
			if root.Scope != domain.ScopeRepo || root.Relation != domain.LocationRelationDirect {
				continue
			}
			bindings = append(bindings, buildBinding(
				options,
				asset,
				harnessKind,
				domain.ScopeRepo,
				filepath.Join(root.Path, bindingEntryName(asset)),
				capability,
			))
		}
	}
	return bindings
}

func buildBinding(
	options ScanOptions,
	asset domain.SkillAsset,
	harnessKind domain.HarnessKind,
	scope domain.Scope,
	targetPath string,
	capability harness.Capability,
) domain.SkillBinding {
	observations := observationsForHarnessScope(asset.DiscoveryObservations, harnessKind, scope)
	state := domain.BindingStateDisabled
	if capability == harness.CapabilityDeferred {
		state = domain.BindingStateDeferred
	} else if targetPath != "" {
		binding, claimedBinding := managedBindingFor(options, asset, harnessKind, scope, targetPath)
		if claimedBinding {
			targetPath = binding.Path
		}
		state = inspectBindingState(targetPath, asset, claimedBinding)
	}
	pluginOwnsBinding := capability != harness.CapabilityDeferred &&
		asset.ManagementState == domain.ManagementStatePluginComponent &&
		hasPluginOwnerObservation(asset, harnessKind, scope)
	if pluginOwnsBinding {
		state = domain.ReduceBindingState(state, domain.BindingStatePluginProvided)
	}
	return domain.SkillBinding{
		Harness:           harnessKind,
		Scope:             scope,
		AvailabilityState: domain.ReduceAvailabilityState(observations...),
		BindingState:      state,
		TargetPath:        targetPath,
		ObservationIDs:    observationIDs(observations),
	}
}

func hasPluginOwnerObservation(
	asset domain.SkillAsset,
	harnessKind domain.HarnessKind,
	scope domain.Scope,
) bool {
	for _, observation := range asset.DiscoveryObservations {
		if observation.Harness == harnessKind &&
			observation.Scope == scope &&
			observation.Relation == domain.LocationRelationPluginOwned {
			return true
		}
	}
	return false
}

func directRootForScope(roots []harness.Root, scope domain.Scope) (harness.Root, bool) {
	for _, root := range roots {
		if root.Scope == scope && root.Relation == domain.LocationRelationDirect {
			return root, true
		}
	}
	return harness.Root{}, false
}

func bindingEntryName(asset domain.SkillAsset) string {
	if len(asset.PhysicalLocations) != 0 {
		return filepath.Base(asset.PhysicalLocations[0].Path)
	}
	return asset.Name
}

func managedBindingFor(
	options ScanOptions,
	asset domain.SkillAsset,
	harnessKind domain.HarnessKind,
	scope domain.Scope,
	targetPath string,
) (store.ManagedBinding, bool) {
	if asset.ManagementState != domain.ManagementStateManaged || len(asset.PhysicalLocations) == 0 {
		return store.ManagedBinding{}, false
	}
	realPath := canonicalPath(asset.PhysicalLocations[0].RealPath)
	matches := []store.ManagedBinding{}
	for _, binding := range options.Manifest.Bindings {
		if binding.Harness != harnessKind || binding.Scope != scope {
			continue
		}
		if canonicalPath(binding.SourcePath) == realPath {
			if cleanEntryPath(binding.Path) == cleanEntryPath(targetPath) {
				return binding, true
			}
			matches = append(matches, binding)
		}
	}
	if scope == domain.ScopeUser && len(matches) == 1 {
		return matches[0], true
	}
	return store.ManagedBinding{}, false
}

func inspectBindingState(
	targetPath string,
	asset domain.SkillAsset,
	claimedBinding bool,
) domain.BindingState {
	info, err := os.Lstat(targetPath)
	if os.IsNotExist(err) {
		return domain.BindingStateDisabled
	}
	if err != nil || len(asset.PhysicalLocations) == 0 {
		return domain.BindingStateConflict
	}
	if info.Mode()&os.ModeSymlink == 0 {
		ownedPluginDirectory := asset.ManagementState == domain.ManagementStatePluginComponent &&
			canonicalPath(targetPath) == canonicalPath(asset.PhysicalLocations[0].RealPath)
		if ownedPluginDirectory {
			return domain.BindingStateDirectEnabled
		}
		return domain.BindingStateConflict
	}
	targetRealPath, err := filepath.EvalSymlinks(targetPath)
	if err != nil {
		if claimedBinding {
			return domain.BindingStateDrifted
		}
		return domain.BindingStateConflict
	}
	if canonicalPath(targetRealPath) == canonicalPath(asset.PhysicalLocations[0].RealPath) {
		if claimedBinding || asset.ManagementState == domain.ManagementStatePluginComponent {
			return domain.BindingStateDirectEnabled
		}
		return domain.BindingStateDisabled
	}
	if claimedBinding {
		return domain.BindingStateDrifted
	}
	return domain.BindingStateConflict
}

func observationsForHarnessScope(
	observations []domain.DiscoveryObservation,
	harnessKind domain.HarnessKind,
	scope domain.Scope,
) []domain.DiscoveryObservation {
	result := []domain.DiscoveryObservation{}
	for _, observation := range observations {
		if observation.Harness == harnessKind && observation.Scope == scope {
			result = append(result, observation)
		}
	}
	return result
}

func observationIDs(observations []domain.DiscoveryObservation) []string {
	ids := make([]string, 0, len(observations))
	for _, observation := range observations {
		ids = append(ids, observation.ID)
	}
	sort.Strings(ids)
	return ids
}

func sortObservations(observations []domain.DiscoveryObservation) {
	sort.Slice(observations, func(i, j int) bool { return observations[i].ID < observations[j].ID })
}

func sortDiagnostics(diagnostics []domain.SkillDiagnostic) {
	sort.Slice(diagnostics, func(i, j int) bool {
		if diagnostics[i].Path != diagnostics[j].Path {
			return diagnostics[i].Path < diagnostics[j].Path
		}
		if diagnostics[i].Code != diagnostics[j].Code {
			return diagnostics[i].Code < diagnostics[j].Code
		}
		return diagnostics[i].Message < diagnostics[j].Message
	})
}

func hashID(value string) string {
	hash := sha256.Sum256([]byte(value))
	return hex.EncodeToString(hash[:])
}
