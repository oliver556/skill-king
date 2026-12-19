// REQ-012: MCP Plan 规划器（采纳 / 新增编辑 / 绑定 / 解绑 / 漂移同步 / 断链修复 / 删除）
package mcp

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/store"
)

const mcpPlanTTL = 15 * time.Minute

type stagedUpsertPayload struct {
	ServerID string           `json:"serverId"`
	Def      ServerDefinition `json:"def"`
	Targets  map[string]bool  `json:"targets"`
}

func (s *Service) CreateAdoptPlan(ctx context.Context, serverID string, req AdoptPlanRequest) (domain.Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.planStore == nil {
		return domain.Plan{}, ErrPlanUnavailable
	}
	serverID = strings.TrimSpace(serverID)
	if err := ValidateServerID(serverID); err != nil {
		return domain.Plan{}, err
	}

	state, err := s.collectStateLocked()
	if err != nil {
		return domain.Plan{}, err
	}
	agg, exists := state.byName[serverID]
	if !exists || len(agg.rawByHarness) == 0 {
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrServerNotFound, serverID)
	}
	if agg.verdict.Readonly {
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrExternalReadonly, agg.verdict.Reason)
	}

	activeHarnesses := agg.activeHarnesses()
	if len(activeHarnesses) == 0 {
		// Fall back to any harness where entry exists (e.g. disabled entry)
		for h := range agg.rawByHarness {
			activeHarnesses = append(activeHarnesses, h)
		}
		sort.Strings(activeHarnesses)
	}

	sourceHarness := strings.TrimSpace(req.SourceHarness)
	if sourceHarness != "" {
		if !IsValidHarness(sourceHarness) {
			return domain.Plan{}, fmt.Errorf("%w: unsupported sourceHarness %q", ErrInvalidRequest, sourceHarness)
		}
		if _, ok := agg.rawByHarness[sourceHarness]; !ok {
			return domain.Plan{}, fmt.Errorf("%w: server %q is not present in harness %q", ErrInvalidRequest, serverID, sourceHarness)
		}
	} else {
		// Detect conflict across multiple harnesses with different fingerprints.
		fingerprints := map[string]struct{}{}
		for _, h := range activeHarnesses {
			fp := ComputeCanonicalFingerprint(agg.rawByHarness[h].Definition())
			fingerprints[fp] = struct{}{}
		}
		if len(fingerprints) > 1 {
			return domain.Plan{}, fmt.Errorf("%w: %s differs across harnesses (%s); specify sourceHarness", ErrAdoptConflict, serverID, strings.Join(activeHarnesses, ", "))
		}
		sourceHarness = activeHarnesses[0]
	}

	bindTargets, err := normalizeHarnessList(req.BindTargets)
	if err != nil {
		return domain.Plan{}, err
	}

	sourceDef := agg.rawByHarness[sourceHarness].Definition()
	sourceFP := ComputeCanonicalFingerprint(sourceDef)

	nextReg := cloneRegistry(state.registry)
	now := s.now().UTC()
	bindings := map[string]bool{}
	for _, h := range activeHarnesses {
		bindings[h] = true
	}
	for _, h := range bindTargets {
		bindings[h] = true
	}
	upsertCanonicalInRegistry(&nextReg, CanonicalServer{
		ID:            serverID,
		Name:          serverID,
		Transport:     sourceDef.Transport,
		Command:       sourceDef.Command,
		Args:          cloneStrings(sourceDef.Args),
		URL:           sourceDef.URL,
		Headers:       cloneStringMap(sourceDef.Headers),
		Env:           cloneStringMap(sourceDef.Env),
		Cwd:           sourceDef.Cwd,
		TimeoutMs:     sourceDef.TimeoutMs,
		OriginHarness: sourceHarness,
		Bindings:      bindings,
		ContentHash:   sourceFP,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, now)

	// Host mutations: bindTargets + optionally align other conflicting harnesses.
	harnessTargets := map[string]bool{}
	for _, h := range bindTargets {
		harnessTargets[h] = true
	}
	if req.AlignOtherHarnesses {
		for _, h := range activeHarnesses {
			if h == sourceHarness {
				continue
			}
			if ComputeCanonicalFingerprint(agg.rawByHarness[h].Definition()) != sourceFP {
				harnessTargets[h] = true
			}
		}
	}

	var mutations []fileMutation
	affected := make([]string, 0, len(harnessTargets))
	for _, h := range AllHarnesses {
		if !harnessTargets[h] {
			continue
		}
		affected = append(affected, h)
		mutations = append(mutations, renderHarnessMutation(s.homeDir, h, serverID, &sourceDef))
	}

	return s.buildAndSavePlanLocked(planBuildSpec{
		Kind:                domain.PlanKindMCPAdopt,
		ServerID:            serverID,
		SourceHarness:       sourceHarness,
		AlignOtherHarnesses: req.AlignOtherHarnesses,
		BindTargets:         bindTargets,
		AffectedHarnesses:   affected,
		BeforeReg:           state.registry,
		BeforeRegHash:       state.registryHash,
		AfterReg:            &nextReg,
		Mutations:           mutations,
		ExtraConflicts:      s.validateSecretRefsLocked(sourceDef),
		ExtraRisks:          s.codexLiveRisks(affected),
	})
}

func (s *Service) CreateUpsertPlan(ctx context.Context, req UpsertServerRequest) (domain.Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.planStore == nil {
		return domain.Plan{}, ErrPlanUnavailable
	}
	serverID := strings.TrimSpace(req.Name)
	if err := ValidateServerID(serverID); err != nil {
		return domain.Plan{}, err
	}
	transport := normalizeTransport(req.Transport, req.Command, req.URL)
	if transport == "http" {
		if strings.TrimSpace(req.URL) == "" {
			return domain.Plan{}, fmt.Errorf("%w: url is required for http MCP server", ErrInvalidRequest)
		}
	} else {
		if strings.TrimSpace(req.Command) == "" {
			return domain.Plan{}, fmt.Errorf("%w: command is required for stdio MCP server", ErrInvalidRequest)
		}
	}
	for h := range req.Targets {
		if !IsValidHarness(h) {
			return domain.Plan{}, fmt.Errorf("%w: unsupported target harness %q", ErrInvalidRequest, h)
		}
	}

	state, err := s.collectStateLocked()
	if err != nil {
		return domain.Plan{}, err
	}
	if agg, exists := state.byName[serverID]; exists && agg.verdict.Readonly {
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrExternalReadonly, agg.verdict.Reason)
	}

	def := ServerDefinition{
		Transport: transport,
		Command:   strings.TrimSpace(req.Command),
		Args:      cloneStrings(req.Args),
		URL:       strings.TrimSpace(req.URL),
		Headers:   cloneStringMap(req.Headers),
		Env:       cloneStringMap(req.Env),
		Cwd:       strings.TrimSpace(req.Cwd),
		TimeoutMs: req.TimeoutMs,
	}

	now := s.now().UTC()
	nextReg := cloneRegistry(state.registry)
	bindings := map[string]bool{}
	if existing, ok := findCanonicalInRegistry(state.registry, serverID); ok {
		bindings = cloneBoolMap(existing.Bindings)
	}
	for h, enabled := range req.Targets {
		bindings[h] = enabled
	}

	upsertCanonicalInRegistry(&nextReg, CanonicalServer{
		ID:          serverID,
		Name:        serverID,
		Transport:   def.Transport,
		Command:     def.Command,
		Args:        cloneStrings(def.Args),
		URL:         def.URL,
		Headers:     cloneStringMap(def.Headers),
		Env:         cloneStringMap(def.Env),
		Cwd:         def.Cwd,
		TimeoutMs:   def.TimeoutMs,
		Bindings:    bindings,
		ContentHash: ComputeCanonicalFingerprint(def),
		CreatedAt:   now,
		UpdatedAt:   now,
	}, now)

	var mutations []fileMutation
	affected := make([]string, 0, len(req.Targets))
	for _, h := range AllHarnesses {
		enabled, specified := req.Targets[h]
		if !specified {
			continue
		}
		if enabled {
			affected = append(affected, h)
			mutations = append(mutations, renderHarnessMutation(s.homeDir, h, serverID, &def))
		} else {
			// Only emit removal mutation if server currently exists on this harness.
			if agg, ok := state.byName[serverID]; ok {
				if _, present := agg.rawByHarness[h]; present {
					affected = append(affected, h)
					mutations = append(mutations, renderHarnessMutation(s.homeDir, h, serverID, nil))
				}
			}
		}
	}

	plan, err := s.buildAndSavePlanLocked(planBuildSpec{
		Kind:              domain.PlanKindMCPUpsert,
		ServerID:          serverID,
		AffectedHarnesses: affected,
		BeforeReg:         state.registry,
		BeforeRegHash:     state.registryHash,
		AfterReg:          &nextReg,
		Mutations:         mutations,
		ExtraConflicts:    s.validateSecretRefsLocked(def),
		ExtraRisks:        s.codexLiveRisks(affected),
	})
	if err != nil {
		return domain.Plan{}, err
	}
	if err := s.saveStagedUpsertPayload(plan.ID, stagedUpsertPayload{
		ServerID: serverID,
		Def:      def,
		Targets:  cloneBoolMap(req.Targets),
	}); err != nil {
		return domain.Plan{}, err
	}
	return plan, nil
}

func (s *Service) CreateBindPlan(ctx context.Context, serverID string, req BindPlanRequest) (domain.Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.planStore == nil {
		return domain.Plan{}, ErrPlanUnavailable
	}
	serverID = strings.TrimSpace(serverID)
	if err := ValidateServerID(serverID); err != nil {
		return domain.Plan{}, err
	}
	harnesses, err := normalizeHarnessList(req.Harnesses)
	if err != nil {
		return domain.Plan{}, err
	}
	if len(harnesses) == 0 {
		return domain.Plan{}, fmt.Errorf("%w: at least one target harness is required", ErrInvalidRequest)
	}

	state, err := s.collectStateLocked()
	if err != nil {
		return domain.Plan{}, err
	}
	agg, exists := state.byName[serverID]
	if !exists {
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrServerNotFound, serverID)
	}
	if agg.verdict.Readonly {
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrExternalReadonly, agg.verdict.Reason)
	}
	canonical, managed := findCanonicalInRegistry(state.registry, serverID)
	if !managed {
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrNotManaged, serverID)
	}

	nextReg := cloneRegistry(state.registry)
	now := s.now().UTC()
	nextCanonical := canonical
	nextCanonical.Bindings = cloneBoolMap(canonical.Bindings)
	for _, h := range harnesses {
		nextCanonical.Bindings[h] = true
	}
	upsertCanonicalInRegistry(&nextReg, nextCanonical, now)

	def := canonical.Definition()
	mutations := make([]fileMutation, 0, len(harnesses))
	for _, h := range harnesses {
		mutations = append(mutations, renderHarnessMutation(s.homeDir, h, serverID, &def))
	}

	return s.buildAndSavePlanLocked(planBuildSpec{
		Kind:              domain.PlanKindMCPBind,
		ServerID:          serverID,
		AffectedHarnesses: harnesses,
		BeforeReg:         state.registry,
		BeforeRegHash:     state.registryHash,
		AfterReg:          &nextReg,
		Mutations:         mutations,
		ExtraConflicts:    s.validateSecretRefsLocked(def),
		ExtraRisks:        s.codexLiveRisks(harnesses),
	})
}

func (s *Service) CreateUnbindPlan(ctx context.Context, serverID string, req UnbindPlanRequest) (domain.Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.planStore == nil {
		return domain.Plan{}, ErrPlanUnavailable
	}
	serverID = strings.TrimSpace(serverID)
	if err := ValidateServerID(serverID); err != nil {
		return domain.Plan{}, err
	}
	harnesses, err := normalizeHarnessList(req.Harnesses)
	if err != nil {
		return domain.Plan{}, err
	}
	if len(harnesses) == 0 {
		return domain.Plan{}, fmt.Errorf("%w: at least one target harness is required", ErrInvalidRequest)
	}

	state, err := s.collectStateLocked()
	if err != nil {
		return domain.Plan{}, err
	}
	agg, exists := state.byName[serverID]
	if !exists {
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrServerNotFound, serverID)
	}
	if agg.verdict.Readonly {
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrExternalReadonly, agg.verdict.Reason)
	}

	var afterReg *RegistryFile
	if canonical, managed := findCanonicalInRegistry(state.registry, serverID); managed {
		nextReg := cloneRegistry(state.registry)
		nextCanonical := canonical
		nextCanonical.Bindings = cloneBoolMap(canonical.Bindings)
		for _, h := range harnesses {
			nextCanonical.Bindings[h] = false
		}
		upsertCanonicalInRegistry(&nextReg, nextCanonical, s.now().UTC())
		afterReg = &nextReg
	}

	mutations := make([]fileMutation, 0, len(harnesses))
	for _, h := range harnesses {
		mutations = append(mutations, renderHarnessMutation(s.homeDir, h, serverID, nil))
	}

	return s.buildAndSavePlanLocked(planBuildSpec{
		Kind:              domain.PlanKindMCPUnbind,
		ServerID:          serverID,
		AffectedHarnesses: harnesses,
		BeforeReg:         state.registry,
		BeforeRegHash:     state.registryHash,
		AfterReg:          afterReg,
		Mutations:         mutations,
		ExtraRisks:        s.codexLiveRisks(harnesses),
	})
}

func (s *Service) CreateSyncPlan(ctx context.Context, serverID string, req SyncPlanRequest) (domain.Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.planStore == nil {
		return domain.Plan{}, ErrPlanUnavailable
	}
	serverID = strings.TrimSpace(serverID)
	if err := ValidateServerID(serverID); err != nil {
		return domain.Plan{}, err
	}
	direction := strings.TrimSpace(req.Direction)
	if direction != "push_canonical" && direction != "pull_harness" {
		return domain.Plan{}, fmt.Errorf("%w: direction must be push_canonical or pull_harness", ErrInvalidRequest)
	}

	state, err := s.collectStateLocked()
	if err != nil {
		return domain.Plan{}, err
	}
	agg, exists := state.byName[serverID]
	if !exists {
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrServerNotFound, serverID)
	}
	if agg.verdict.Readonly {
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrExternalReadonly, agg.verdict.Reason)
	}

	canonical, managed := findCanonicalInRegistry(state.registry, serverID)
	if !managed {
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrNotManaged, serverID)
	}

	targetHarnesses, err := normalizeHarnessList(req.TargetHarnesses)
	if err != nil {
		return domain.Plan{}, err
	}

	if direction == "push_canonical" {
		if len(targetHarnesses) == 0 {
			for _, h := range AllHarnesses {
				if canonical.Bindings[h] {
					targetHarnesses = append(targetHarnesses, h)
				}
			}
		}
		if len(targetHarnesses) == 0 {
			return domain.Plan{}, fmt.Errorf("%w: no target harnesses to sync for %s", ErrInvalidRequest, serverID)
		}
		def := canonical.Definition()
		mutations := make([]fileMutation, 0, len(targetHarnesses))
		for _, h := range targetHarnesses {
			mutations = append(mutations, renderHarnessMutation(s.homeDir, h, serverID, &def))
		}
		return s.buildAndSavePlanLocked(planBuildSpec{
			Kind:              domain.PlanKindMCPSync,
			ServerID:          serverID,
			Direction:         direction,
			AffectedHarnesses: targetHarnesses,
			BeforeReg:         state.registry,
			BeforeRegHash:     state.registryHash,
			AfterReg:          nil,
			Mutations:         mutations,
			ExtraConflicts:    s.validateSecretRefsLocked(def),
			ExtraRisks:        s.codexLiveRisks(targetHarnesses),
		})
	}

	// pull_harness
	sourceHarness := strings.TrimSpace(req.SourceHarness)
	if !IsValidHarness(sourceHarness) {
		return domain.Plan{}, fmt.Errorf("%w: valid sourceHarness is required for pull_harness", ErrInvalidRequest)
	}
	srcEntry, ok := agg.rawByHarness[sourceHarness]
	if !ok {
		return domain.Plan{}, fmt.Errorf("%w: server %q not present in harness %q", ErrInvalidRequest, serverID, sourceHarness)
	}

	newDef := srcEntry.Definition()
	nextReg := cloneRegistry(state.registry)
	nextCanonical := canonical
	nextCanonical.Transport = newDef.Transport
	nextCanonical.Command = newDef.Command
	nextCanonical.Args = cloneStrings(newDef.Args)
	nextCanonical.URL = newDef.URL
	nextCanonical.Headers = cloneStringMap(newDef.Headers)
	nextCanonical.Env = cloneStringMap(newDef.Env)
	nextCanonical.Cwd = newDef.Cwd
	nextCanonical.TimeoutMs = newDef.TimeoutMs
	nextCanonical.ContentHash = ComputeCanonicalFingerprint(newDef)
	upsertCanonicalInRegistry(&nextReg, nextCanonical, s.now().UTC())

	var mutations []fileMutation
	affected := make([]string, 0, len(targetHarnesses))
	for _, h := range targetHarnesses {
		if h == sourceHarness {
			continue
		}
		affected = append(affected, h)
		mutations = append(mutations, renderHarnessMutation(s.homeDir, h, serverID, &newDef))
	}

	return s.buildAndSavePlanLocked(planBuildSpec{
		Kind:              domain.PlanKindMCPSync,
		ServerID:          serverID,
		SourceHarness:     sourceHarness,
		Direction:         direction,
		AffectedHarnesses: affected,
		BeforeReg:         state.registry,
		BeforeRegHash:     state.registryHash,
		AfterReg:          &nextReg,
		Mutations:         mutations,
		ExtraConflicts:    s.validateSecretRefsLocked(newDef),
		ExtraRisks:        s.codexLiveRisks(affected),
	})
}

func (s *Service) CreateFixPlan(ctx context.Context, serverID string, req FixPlanRequest) (domain.Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.planStore == nil {
		return domain.Plan{}, ErrPlanUnavailable
	}
	serverID = strings.TrimSpace(serverID)
	if err := ValidateServerID(serverID); err != nil {
		return domain.Plan{}, err
	}
	filterHarness := strings.TrimSpace(req.Harness)
	if filterHarness != "" && !IsValidHarness(filterHarness) {
		return domain.Plan{}, fmt.Errorf("%w: unsupported harness %q", ErrInvalidRequest, filterHarness)
	}

	state, err := s.collectStateLocked()
	if err != nil {
		return domain.Plan{}, err
	}
	agg, exists := state.byName[serverID]
	if !exists {
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrServerNotFound, serverID)
	}
	if agg.verdict.Readonly {
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrExternalReadonly, agg.verdict.Reason)
	}

	var mutations []fileMutation
	var affected []string
	var fixedCommand string

	for _, h := range AllHarnesses {
		if filterHarness != "" && h != filterHarness {
			continue
		}
		entry, ok := agg.rawByHarness[h]
		if !ok {
			continue
		}
		issue := s.checkEntryHealth(entry)
		if issue == nil || issue.SuggestedCommand == "" {
			continue
		}
		def := entry.Definition()
		def.Command = issue.SuggestedCommand
		fixedCommand = issue.SuggestedCommand
		affected = append(affected, h)
		mutations = append(mutations, renderHarnessMutation(s.homeDir, h, serverID, &def))
	}
	if len(affected) == 0 {
		return domain.Plan{}, fmt.Errorf("%w: no automatically fixable broken_path issue found for %s", ErrInvalidRequest, serverID)
	}

	var afterReg *RegistryFile
	if canonical, managed := findCanonicalInRegistry(state.registry, serverID); managed && fixedCommand != "" {
		nextReg := cloneRegistry(state.registry)
		nextCanonical := canonical
		nextCanonical.Command = fixedCommand
		nextCanonical.ContentHash = ComputeCanonicalFingerprint(nextCanonical.Definition())
		upsertCanonicalInRegistry(&nextReg, nextCanonical, s.now().UTC())
		afterReg = &nextReg
	}

	return s.buildAndSavePlanLocked(planBuildSpec{
		Kind:              domain.PlanKindMCPFix,
		ServerID:          serverID,
		SourceHarness:     filterHarness,
		AffectedHarnesses: affected,
		BeforeReg:         state.registry,
		BeforeRegHash:     state.registryHash,
		AfterReg:          afterReg,
		Mutations:         mutations,
		ExtraRisks:        s.codexLiveRisks(affected),
	})
}

func (s *Service) CreateDeletePlan(ctx context.Context, serverID string, req DeletePlanRequest) (domain.Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.planStore == nil {
		return domain.Plan{}, ErrPlanUnavailable
	}
	serverID = strings.TrimSpace(serverID)
	if err := ValidateServerID(serverID); err != nil {
		return domain.Plan{}, err
	}
	scope := strings.TrimSpace(req.Scope)
	if scope == "" {
		scope = "all"
	}
	if scope != "all" && scope != "bindings_only" {
		return domain.Plan{}, fmt.Errorf("%w: scope must be all or bindings_only", ErrInvalidRequest)
	}
	filterHarnesses, err := normalizeHarnessList(req.Harnesses)
	if err != nil {
		return domain.Plan{}, err
	}

	state, err := s.collectStateLocked()
	if err != nil {
		return domain.Plan{}, err
	}
	agg, exists := state.byName[serverID]
	if !exists {
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrServerNotFound, serverID)
	}
	if agg.verdict.Readonly {
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrExternalReadonly, agg.verdict.Reason)
	}

	targetSet := map[string]bool{}
	if len(filterHarnesses) > 0 {
		for _, h := range filterHarnesses {
			targetSet[h] = true
		}
	} else {
		for h := range agg.rawByHarness {
			targetSet[h] = true
		}
	}

	var mutations []fileMutation
	affected := make([]string, 0, len(targetSet))
	for _, h := range AllHarnesses {
		if !targetSet[h] {
			continue
		}
		if _, present := agg.rawByHarness[h]; !present {
			continue
		}
		affected = append(affected, h)
		mutations = append(mutations, renderHarnessMutation(s.homeDir, h, serverID, nil))
	}

	var afterReg *RegistryFile
	if canonical, managed := findCanonicalInRegistry(state.registry, serverID); managed {
		nextReg := cloneRegistry(state.registry)
		if scope == "all" {
			removeCanonicalFromRegistry(&nextReg, serverID, s.now().UTC())
		} else {
			nextCanonical := canonical
			nextCanonical.Bindings = cloneBoolMap(canonical.Bindings)
			for _, h := range affected {
				nextCanonical.Bindings[h] = false
			}
			upsertCanonicalInRegistry(&nextReg, nextCanonical, s.now().UTC())
		}
		afterReg = &nextReg
	}

	if len(affected) == 0 && afterReg == nil {
		return domain.Plan{}, fmt.Errorf("%w: mcp server %q not found in any editable client config", ErrServerNotFound, serverID)
	}

	return s.buildAndSavePlanLocked(planBuildSpec{
		Kind:              domain.PlanKindMCPDelete,
		ServerID:          serverID,
		Scope:             scope,
		AffectedHarnesses: affected,
		BeforeReg:         state.registry,
		BeforeRegHash:     state.registryHash,
		AfterReg:          afterReg,
		Mutations:         mutations,
		ExtraRisks:        s.codexLiveRisks(affected),
	})
}

type planBuildSpec struct {
	Kind                domain.PlanKind
	ServerID            string
	SourceHarness       string
	Direction           string
	Scope               string
	AlignOtherHarnesses bool
	BindTargets         []string
	AffectedHarnesses   []string
	BeforeReg           RegistryFile
	BeforeRegHash       string
	AfterReg            *RegistryFile
	Mutations           []fileMutation
	ExtraConflicts      []domain.PlanConflict
	ExtraRisks          []string
}

func (s *Service) buildAndSavePlanLocked(spec planBuildSpec) (domain.Plan, error) {
	planID, err := randomMCPID()
	if err != nil {
		return domain.Plan{}, err
	}

	registryPath := s.registryFilePath()
	fileDiffs := make([]domain.MCPFileDiff, 0, len(spec.Mutations)+1)
	expectedHashes := map[string]string{}
	actions := make([]domain.PlanAction, 0, len(spec.Mutations)+1)
	conflicts := make([]domain.PlanConflict, 0, len(spec.ExtraConflicts))
	conflicts = append(conflicts, spec.ExtraConflicts...)
	fileChanges := make([]domain.SkillFileChange, 0, len(spec.Mutations)+1)

	order := 0
	if spec.AfterReg != nil {
		beforeBytes, err := MarshalRegistry(spec.BeforeReg)
		if err != nil {
			return domain.Plan{}, err
		}
		if spec.BeforeRegHash == "missing" {
			beforeBytes = nil
		}
		afterBytes, err := MarshalRegistry(*spec.AfterReg)
		if err != nil {
			return domain.Plan{}, err
		}
		kind := "modified"
		if spec.BeforeRegHash == "missing" {
			kind = "created"
		} else if bytes.Equal(beforeBytes, afterBytes) {
			kind = "unchanged"
		}
		if kind != "unchanged" {
			fileDiffs = append(fileDiffs, domain.MCPFileDiff{
				Harness:     "canonical",
				Path:        registryPath,
				Kind:        kind,
				UnifiedDiff: BuildRedactedUnifiedDiff(registryPath, string(beforeBytes), string(afterBytes)),
			})
			actions = append(actions, domain.PlanAction{
				ID:                  fmt.Sprintf("mcp-%d", order),
				Order:               order,
				Kind:                "update_mcp_registry",
				Description:         fmt.Sprintf("Update canonical MCP registry for %s", spec.ServerID),
				SourcePath:          registryPath,
				TargetPath:          registryPath,
				ExpectedContentHash: spec.BeforeRegHash,
			})
			fileChanges = append(fileChanges, domain.SkillFileChange{Path: registryPath, Kind: kind})
			order++
		}
	}

	for _, m := range spec.Mutations {
		if m.Conflict != nil {
			conflicts = append(conflicts, *m.Conflict)
		}
		if m.Path != "" && m.ExpectedHash != "" {
			expectedHashes[m.Path] = m.ExpectedHash
		}
		if m.Kind == "unchanged" && m.Conflict == nil {
			continue
		}
		fileDiffs = append(fileDiffs, domain.MCPFileDiff{
			Harness:     m.Harness,
			Path:        m.Path,
			Kind:        m.Kind,
			UnifiedDiff: m.UnifiedDiff,
		})
		actionKind := "project_mcp_config"
		actionDesc := fmt.Sprintf("Project MCP server %s to %s (%s)", spec.ServerID, m.Harness, filepath.Base(m.Path))
		if spec.Kind == domain.PlanKindMCPUnbind || spec.Kind == domain.PlanKindMCPDelete {
			actionKind = "remove_mcp_config"
			actionDesc = fmt.Sprintf("Remove MCP server %s from %s (%s)", spec.ServerID, m.Harness, filepath.Base(m.Path))
		}
		actions = append(actions, domain.PlanAction{
			ID:                  fmt.Sprintf("mcp-%d", order),
			Order:               order,
			Kind:                actionKind,
			Description:         actionDesc,
			SourcePath:          registryPath,
			TargetPath:          m.Path,
			ExpectedContentHash: m.ExpectedHash,
		})
		fileChanges = append(fileChanges, domain.SkillFileChange{Path: m.Path, Kind: m.Kind})
		order++
	}

	risks := []string{
		fmt.Sprintf("执行前将自动备份全部 %d 个受影响配置文件至 BackupStore，支持在操作日志页（F-11）一键手动回滚。", len(actions)),
		"仅做结构化局部投影，不整文件软链或覆盖同文件内其他无关配置与注释。",
	}
	risks = append(risks, spec.ExtraRisks...)

	targetPath := registryPath
	for _, m := range spec.Mutations {
		if m.Path != "" {
			targetPath = m.Path
			break
		}
	}

	now := s.now().UTC()
	affected := spec.AffectedHarnesses
	if affected == nil {
		affected = []string{}
	}
	plan := domain.Plan{
		ID:          planID,
		MCPServerID: spec.ServerID,
		Kind:        spec.Kind,
		Status:      domain.PlanStatusDraft,
		SnapshotID:  "mcp-" + now.Format("20060102T150405Z"),
		MCP: &domain.MCPPlanContext{
			ServerID:             spec.ServerID,
			SourceHarness:        spec.SourceHarness,
			Direction:            spec.Direction,
			Scope:                spec.Scope,
			AlignOtherHarnesses:  spec.AlignOtherHarnesses,
			AffectedHarnesses:    affected,
			BindTargets:          spec.BindTargets,
			FileDiffs:            fileDiffs,
			ExpectedFileHashes:   expectedHashes,
			ExpectedRegistryHash: spec.BeforeRegHash,
		},
		SourcePath:          registryPath,
		TargetPath:          targetPath,
		ExpectedContentHash: spec.BeforeRegHash,
		FileChanges:         fileChanges,
		Risks:               risks,
		Conflicts:           conflicts,
		Actions:             actions,
		CanApply:            len(conflicts) == 0,
		CreatedAt:           now,
		ExpiresAt:           now.Add(mcpPlanTTL),
	}
	plan.PlanHash, err = calculateMCPPlanHash(plan)
	if err != nil {
		return domain.Plan{}, err
	}
	if err := s.planStore.Save(plan); err != nil {
		return domain.Plan{}, err
	}
	return plan, nil
}

func (s *Service) validateSecretRefsLocked(def ServerDefinition) []domain.PlanConflict {
	refs := ExtractSecretRefs(def)
	if len(refs) == 0 {
		return nil
	}
	vaultPath := s.secretVaultPath()
	vault, _, err := LoadSecretVault(vaultPath)
	if err != nil {
		return []domain.PlanConflict{{
			Code:    "secret_vault_insecure_permissions",
			Message: err.Error(),
			Path:    vaultPath,
		}}
	}
	_, missing := ResolveServerDefinitionSecrets(def, vault)
	if len(missing) == 0 {
		return nil
	}
	conflicts := make([]domain.PlanConflict, 0, len(missing))
	for _, key := range missing {
		conflicts = append(conflicts, domain.PlanConflict{
			Code:    "missing_secret_ref",
			Message: fmt.Sprintf("引用的 Secret ${secret:%s} 不存在于本机保险库中，请先在 Secret 保险库创建", key),
			Path:    vaultPath,
		})
	}
	return conflicts
}

func (s *Service) codexLiveRisks(harnesses []string) []string {
	for _, h := range harnesses {
		if h != HarnessCodex {
			continue
		}
		ipcSock := filepath.Join(s.homeDir, ".codex", "ipc", "ipc.sock")
		if _, err := os.Stat(ipcSock); err == nil {
			return []string{"检测到 Codex Desktop 正在运行（~/.codex/ipc/ipc.sock 活跃），修改 ~/.codex/config.toml 后建议重启 Codex 使新 MCP 生效。"}
		}
	}
	return nil
}

func (s *Service) stagedUpsertPath(planID string) string {
	return filepath.Join(s.dataDir, "shared", "mcp", ".staged", planID+".json")
}

func (s *Service) saveStagedUpsertPayload(planID string, payload stagedUpsertPayload) error {
	path := s.stagedUpsertPath(planID)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create mcp staging dir: %w", err)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return store.AtomicWriteFile(path, raw, 0o600)
}

func (s *Service) loadStagedUpsertPayload(planID string) (stagedUpsertPayload, error) {
	raw, err := os.ReadFile(s.stagedUpsertPath(planID))
	if err != nil {
		return stagedUpsertPayload{}, err
	}
	var payload stagedUpsertPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return stagedUpsertPayload{}, err
	}
	return payload, nil
}

func (s *Service) removeStagedUpsertPayload(planID string) {
	_ = os.Remove(s.stagedUpsertPath(planID))
}

func calculateMCPPlanHash(plan domain.Plan) (string, error) {
	canonical := plan
	canonical.PlanHash = ""
	canonical.Status = domain.PlanStatusDraft
	canonical.AppliedAt = nil
	data, err := json.Marshal(canonical)
	if err != nil {
		return "", fmt.Errorf("encode mcp plan for hash: %w", err)
	}
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

func randomMCPID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate random id: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

func normalizeHarnessList(in []string) ([]string, error) {
	if len(in) == 0 {
		return nil, nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, raw := range in {
		h := strings.TrimSpace(raw)
		if !IsValidHarness(h) {
			return nil, fmt.Errorf("%w: unsupported harness %q", ErrInvalidRequest, raw)
		}
		if !seen[h] {
			seen[h] = true
			out = append(out, h)
		}
	}
	return out, nil
}

func cloneRegistry(reg RegistryFile) RegistryFile {
	out := RegistryFile{
		SchemaVersion: reg.SchemaVersion,
		UpdatedAt:     reg.UpdatedAt,
		Servers:       make([]CanonicalServer, len(reg.Servers)),
	}
	for i, srv := range reg.Servers {
		srv.Args = cloneStrings(srv.Args)
		srv.Headers = cloneStringMap(srv.Headers)
		srv.Env = cloneStringMap(srv.Env)
		srv.Bindings = cloneBoolMap(srv.Bindings)
		out.Servers[i] = srv
	}
	return out
}

func findCanonicalInRegistry(reg RegistryFile, id string) (CanonicalServer, bool) {
	for _, srv := range reg.Servers {
		if srv.ID == id {
			return srv, true
		}
	}
	return CanonicalServer{}, false
}

func upsertCanonicalInRegistry(reg *RegistryFile, server CanonicalServer, now time.Time) {
	reg.UpdatedAt = now
	server.UpdatedAt = now
	for i := range reg.Servers {
		if reg.Servers[i].ID == server.ID {
			if !reg.Servers[i].CreatedAt.IsZero() {
				server.CreatedAt = reg.Servers[i].CreatedAt
			}
			if server.OriginHarness == "" {
				server.OriginHarness = reg.Servers[i].OriginHarness
			}
			reg.Servers[i] = server
			return
		}
	}
	if server.CreatedAt.IsZero() {
		server.CreatedAt = now
	}
	reg.Servers = append(reg.Servers, server)
}

func removeCanonicalFromRegistry(reg *RegistryFile, id string, now time.Time) {
	reg.UpdatedAt = now
	filtered := make([]CanonicalServer, 0, len(reg.Servers))
	for _, srv := range reg.Servers {
		if srv.ID != id {
			filtered = append(filtered, srv)
		}
	}
	reg.Servers = filtered
}
