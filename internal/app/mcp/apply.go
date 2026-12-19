// REQ-012, REQ-010, REQ-016: MCP Plan 安全执行器（跨进程锁 / 哈希复核 / 强制备份 / 原子写 / 失败自动回滚 / SQLite 审计）
package mcp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/store"
)

func (s *Service) GetPlan(planID string) (domain.Plan, error) {
	if s.planStore == nil {
		return domain.Plan{}, ErrPlanUnavailable
	}
	return s.planStore.Load(planID)
}

func (s *Service) ApplyPlan(ctx context.Context, planID string) (ApplyResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.planStore == nil || s.backupStore == nil || s.applyLock == nil {
		return ApplyResult{}, ErrPlanUnavailable
	}

	plan, err := s.planStore.Load(planID)
	if err != nil {
		return ApplyResult{}, err
	}
	if !plan.Kind.MCP() || plan.MCP == nil {
		return ApplyResult{}, fmt.Errorf("%w: plan %s is not an MCP plan", ErrPlanCannotApply, planID)
	}

	now := s.now().UTC()
	operationID, err := randomMCPID()
	if err != nil {
		return ApplyResult{}, err
	}
	operation := domain.Operation{
		ID:          operationID,
		PlanID:      plan.ID,
		MCPServerID: plan.MCPServerID,
		Kind:        plan.Kind,
		Status:      domain.OperationStatusRunning,
		StartedAt:   now,
		Events:      []domain.OperationEvent{},
	}

	if s.auditStore != nil {
		if err := s.auditStore.StartOperation(ctx, operation); err != nil {
			return ApplyResult{}, err
		}
	}

	var releaseLock func() error
	backupDone := false
	currentPlanStatus := plan.Status

	finalizeFail := func(cause error, consumePlan bool) (ApplyResult, error) {
		defer s.removeStagedUpsertPayload(plan.ID)
		var cleanupErr error
		if backupDone {
			s.appendEvent(ctx, &operation, "rollback_started", "Restoring backed up MCP configuration files", false, plan.TargetPath)
			if restoreErr := s.backupStore.Restore(operation.ID); restoreErr != nil {
				s.appendEvent(ctx, &operation, "rollback_failed", restoreErr.Error(), false, plan.TargetPath)
				cleanupErr = errors.Join(cleanupErr, restoreErr)
			} else {
				operation.RolledBack = true
				s.appendEvent(ctx, &operation, "rollback_succeeded", "Restored MCP configuration files from backup", true, plan.TargetPath)
			}
		}
		if consumePlan && currentPlanStatus == domain.PlanStatusDraft {
			plan.Status = domain.PlanStatusFailed
			_ = s.planStore.Update(plan, domain.PlanStatusDraft)
			currentPlanStatus = domain.PlanStatusFailed
		}
		vaultForScrub, _, _ := LoadSecretVault(s.secretVaultPath())
		completedAt := s.now().UTC()
		operation.Status = domain.OperationStatusFailed
		operation.CompletedAt = &completedAt
		operation.Failure = &domain.OperationFailure{
			Error: domain.OperationError{
				Code:    mcpApplyFailureCode(cause),
				Message: "MCP Plan execution failed",
				Detail:  scrubSecretValues(cause.Error(), vaultForScrub),
			},
		}
		if s.auditStore != nil {
			cleanupErr = errors.Join(cleanupErr, s.auditStore.CompleteOperation(ctx, operation))
		}
		if releaseLock != nil {
			cleanupErr = errors.Join(cleanupErr, releaseLock())
			releaseLock = nil
		}
		return ApplyResult{Operation: operation}, errors.Join(cause, cleanupErr)
	}

	releaseLock, err = s.applyLock.Acquire(operation.ID)
	if err != nil {
		return finalizeFail(err, false)
	}
	s.appendEvent(ctx, &operation, "lock", "apply lock acquired", true, "")

	// Re-load plan under cross-process lock.
	plan, err = s.planStore.Load(planID)
	if err != nil {
		return finalizeFail(err, false)
	}
	currentPlanStatus = plan.Status
	if plan.Status != domain.PlanStatusDraft {
		return finalizeFail(fmt.Errorf("%w: status=%s", ErrPlanNotPending, plan.Status), false)
	}
	if !plan.CanApply || len(plan.Conflicts) > 0 {
		return finalizeFail(ErrPlanCannotApply, true)
	}
	if s.now().UTC().After(plan.ExpiresAt) {
		plan.Status = domain.PlanStatusExpired
		_ = s.planStore.Update(plan, domain.PlanStatusDraft)
		currentPlanStatus = domain.PlanStatusExpired
		return finalizeFail(ErrPlanExpired, false)
	}
	computedHash, err := calculateMCPPlanHash(plan)
	if err != nil || computedHash != plan.PlanHash {
		return finalizeFail(ErrPlanHashMismatch, true)
	}

	// Verify live filesystem hashes match Plan preconditions (no silent overwrite of concurrent edits).
	if err := s.verifyMCPPlanPreconditionsLocked(plan); err != nil {
		if errors.Is(err, ErrStaleConfig) {
			plan.Status = domain.PlanStatusExpired
			_ = s.planStore.Update(plan, domain.PlanStatusDraft)
			currentPlanStatus = domain.PlanStatusExpired
			return finalizeFail(err, false)
		}
		return finalizeFail(err, true)
	}

	// Compute deterministic writes under lock using verified live state (and staged 0600 upsert payload if applicable).
	writePlan, err := s.materializeWritesLocked(plan)
	if err != nil {
		return finalizeFail(err, true)
	}

	// Collect unique backup target paths (registry + every target host config file).
	backupPaths := make([]string, 0, len(writePlan.hostWrites)+1)
	if writePlan.nextRegistry != nil {
		backupPaths = append(backupPaths, s.registryFilePath())
	}
	for _, hw := range writePlan.hostWrites {
		backupPaths = append(backupPaths, hw.Path)
	}
	if len(backupPaths) == 0 {
		backupPaths = append(backupPaths, s.registryFilePath())
	}

	// Mandatory pre-write backup via BackupStore.
	if err := s.backupStore.Backup(operation.ID, backupPaths); err != nil {
		return finalizeFail(fmt.Errorf("backup MCP targets: %w", err), true)
	}
	backupDone = true
	s.appendEvent(ctx, &operation, "backup", fmt.Sprintf("backed up %d MCP target file(s)", len(backupPaths)), true, plan.TargetPath)

	// Apply registry write atomically.
	if writePlan.nextRegistry != nil {
		if err := SaveRegistry(s.registryFilePath(), *writePlan.nextRegistry); err != nil {
			return finalizeFail(fmt.Errorf("save mcp registry: %w", err), true)
		}
		s.appendEvent(ctx, &operation, "write_registry", "updated canonical MCP registry", true, s.registryFilePath())
	}

	// Apply each host config write atomically.
	for _, hw := range writePlan.hostWrites {
		if hw.Kind == "unchanged" {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(hw.Path), 0o755); err != nil {
			return finalizeFail(fmt.Errorf("create dir for %s: %w", hw.Path, err), true)
		}
		mode := os.FileMode(0o600)
		if info, statErr := os.Stat(hw.Path); statErr == nil {
			mode = info.Mode().Perm()
		}
		if err := store.AtomicWriteFile(hw.Path, hw.AfterBytes, mode); err != nil {
			return finalizeFail(fmt.Errorf("write %s (%s): %w", hw.Harness, hw.Path, err), true)
		}
		s.appendEvent(ctx, &operation, "write_host_config", fmt.Sprintf("projected %s to %s", plan.MCPServerID, hw.Harness), true, hw.Path)
	}

	// Post-write verification: re-parse every modified file and ensure validity.
	if err := s.verifyWrittenFilesLocked(writePlan, plan.MCPServerID); err != nil {
		return finalizeFail(fmt.Errorf("post-write verification failed: %w", err), true)
	}
	s.appendEvent(ctx, &operation, "verify", "post-write MCP configuration parse verification succeeded", true, "")

	// Record post-state snapshot for F-11 manual rollback external-modification detection.
	if err := s.backupStore.RecordPostState(operation.ID); err != nil {
		return finalizeFail(fmt.Errorf("record backup post-state: %w", err), true)
	}

	s.removeStagedUpsertPayload(plan.ID)

	completedAt := s.now().UTC()
	plan.Status = domain.PlanStatusApplied
	plan.AppliedAt = &completedAt
	if err := s.planStore.Update(plan, domain.PlanStatusDraft); err != nil {
		return finalizeFail(err, false)
	}
	currentPlanStatus = domain.PlanStatusApplied

	operation.Status = domain.OperationStatusSucceeded
	operation.CompletedAt = &completedAt
	if s.auditStore != nil {
		if err := s.auditStore.CompleteOperation(ctx, operation); err != nil {
			return finalizeFail(err, false)
		}
	}

	if err := releaseLock(); err != nil {
		return ApplyResult{Operation: operation}, err
	}
	releaseLock = nil

	snapshot, err := s.listLocked()
	return ApplyResult{Operation: operation, Snapshot: snapshot}, err
}

type materializedMCPWrites struct {
	nextRegistry *RegistryFile
	hostWrites   []fileMutation
	expectPresent map[string]bool // harness -> expected present after write
}

func (s *Service) verifyMCPPlanPreconditionsLocked(plan domain.Plan) error {
	ctx := plan.MCP
	_, currentRegHash, err := LoadRegistry(s.registryFilePath())
	if err != nil {
		return fmt.Errorf("%w: %v", ErrStaleConfig, err)
	}
	if ctx.ExpectedRegistryHash != "" && currentRegHash != ctx.ExpectedRegistryHash {
		return fmt.Errorf("%w: canonical registry changed since plan creation", ErrStaleConfig)
	}

	paths := make([]string, 0, len(ctx.ExpectedFileHashes))
	for p := range ctx.ExpectedFileHashes {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		expected := ctx.ExpectedFileHashes[p]
		_, _, actual, err := fileBytesHash(p)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrStaleConfig, err)
		}
		if actual != expected {
			return fmt.Errorf("%w: %s was modified externally", ErrStaleConfig, p)
		}
	}
	return nil
}

func (s *Service) materializeWritesLocked(plan domain.Plan) (materializedMCPWrites, error) {
	state, err := s.collectStateLocked()
	if err != nil {
		return materializedMCPWrites{}, err
	}
	ctx := plan.MCP
	serverID := ctx.ServerID
	now := s.now().UTC()
	res := materializedMCPWrites{expectPresent: map[string]bool{}}

	switch plan.Kind {
	case domain.PlanKindMCPAdopt:
		agg, ok := state.byName[serverID]
		if !ok {
			return res, fmt.Errorf("%w: %s", ErrServerNotFound, serverID)
		}
		if agg.verdict.Readonly {
			return res, fmt.Errorf("%w: %s", ErrExternalReadonly, agg.verdict.Reason)
		}
		srcEntry, ok := agg.rawByHarness[ctx.SourceHarness]
		if !ok {
			return res, fmt.Errorf("%w: source harness %q entry missing", ErrStaleConfig, ctx.SourceHarness)
		}
		sourceDef := srcEntry.Definition()
		nextReg := cloneRegistry(state.registry)
		bindings := map[string]bool{}
		for _, h := range agg.activeHarnesses() {
			bindings[h] = true
		}
		for _, h := range ctx.BindTargets {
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
			OriginHarness: ctx.SourceHarness,
			Bindings:      bindings,
			ContentHash:   ComputeCanonicalFingerprint(sourceDef),
			CreatedAt:     now,
			UpdatedAt:     now,
		}, now)
		res.nextRegistry = &nextReg
		projDef, err := s.resolveForProjectionLocked(sourceDef)
		if err != nil {
			return res, err
		}
		for _, h := range ctx.AffectedHarnesses {
			m := renderHarnessMutation(s.homeDir, h, serverID, &projDef)
			if m.Conflict != nil {
				return res, fmt.Errorf("%w: %s", ErrPlanCannotApply, m.Conflict.Message)
			}
			res.hostWrites = append(res.hostWrites, m)
			res.expectPresent[h] = true
		}

	case domain.PlanKindMCPUpsert:
		staged, err := s.loadStagedUpsertPayload(plan.ID)
		if err != nil {
			return res, fmt.Errorf("%w: staged upsert payload missing: %v", ErrStaleConfig, err)
		}
		if agg, ok := state.byName[serverID]; ok && agg.verdict.Readonly {
			return res, fmt.Errorf("%w: %s", ErrExternalReadonly, agg.verdict.Reason)
		}
		nextReg := cloneRegistry(state.registry)
		bindings := map[string]bool{}
		if existing, ok := findCanonicalInRegistry(state.registry, serverID); ok {
			bindings = cloneBoolMap(existing.Bindings)
		}
		for h, enabled := range staged.Targets {
			bindings[h] = enabled
		}
		upsertCanonicalInRegistry(&nextReg, CanonicalServer{
			ID:          serverID,
			Name:        serverID,
			Transport:   staged.Def.Transport,
			Command:     staged.Def.Command,
			Args:        cloneStrings(staged.Def.Args),
			URL:         staged.Def.URL,
			Headers:     cloneStringMap(staged.Def.Headers),
			Env:         cloneStringMap(staged.Def.Env),
			Cwd:         staged.Def.Cwd,
			TimeoutMs:   staged.Def.TimeoutMs,
			Bindings:    bindings,
			ContentHash: ComputeCanonicalFingerprint(staged.Def),
			CreatedAt:   now,
			UpdatedAt:   now,
		}, now)
		res.nextRegistry = &nextReg
		projDef, err := s.resolveForProjectionLocked(staged.Def)
		if err != nil {
			return res, err
		}
		for _, h := range ctx.AffectedHarnesses {
			var defPtr *ServerDefinition
			if staged.Targets[h] {
				defCopy := projDef
				defPtr = &defCopy
				res.expectPresent[h] = true
			} else {
				res.expectPresent[h] = false
			}
			m := renderHarnessMutation(s.homeDir, h, serverID, defPtr)
			if m.Conflict != nil {
				return res, fmt.Errorf("%w: %s", ErrPlanCannotApply, m.Conflict.Message)
			}
			res.hostWrites = append(res.hostWrites, m)
		}

	case domain.PlanKindMCPBind:
		canonical, ok := findCanonicalInRegistry(state.registry, serverID)
		if !ok {
			return res, fmt.Errorf("%w: %s", ErrNotManaged, serverID)
		}
		nextReg := cloneRegistry(state.registry)
		nextCanonical := canonical
		nextCanonical.Bindings = cloneBoolMap(canonical.Bindings)
		for _, h := range ctx.AffectedHarnesses {
			nextCanonical.Bindings[h] = true
		}
		upsertCanonicalInRegistry(&nextReg, nextCanonical, now)
		res.nextRegistry = &nextReg
		def, err := s.resolveForProjectionLocked(canonical.Definition())
		if err != nil {
			return res, err
		}
		for _, h := range ctx.AffectedHarnesses {
			m := renderHarnessMutation(s.homeDir, h, serverID, &def)
			if m.Conflict != nil {
				return res, fmt.Errorf("%w: %s", ErrPlanCannotApply, m.Conflict.Message)
			}
			res.hostWrites = append(res.hostWrites, m)
			res.expectPresent[h] = true
		}

	case domain.PlanKindMCPUnbind:
		if canonical, ok := findCanonicalInRegistry(state.registry, serverID); ok {
			nextReg := cloneRegistry(state.registry)
			nextCanonical := canonical
			nextCanonical.Bindings = cloneBoolMap(canonical.Bindings)
			for _, h := range ctx.AffectedHarnesses {
				nextCanonical.Bindings[h] = false
			}
			upsertCanonicalInRegistry(&nextReg, nextCanonical, now)
			res.nextRegistry = &nextReg
		}
		for _, h := range ctx.AffectedHarnesses {
			m := renderHarnessMutation(s.homeDir, h, serverID, nil)
			if m.Conflict != nil {
				return res, fmt.Errorf("%w: %s", ErrPlanCannotApply, m.Conflict.Message)
			}
			res.hostWrites = append(res.hostWrites, m)
			res.expectPresent[h] = false
		}

	case domain.PlanKindMCPSync:
		canonical, ok := findCanonicalInRegistry(state.registry, serverID)
		if !ok {
			return res, fmt.Errorf("%w: %s", ErrNotManaged, serverID)
		}
		if ctx.Direction == "push_canonical" {
			def, err := s.resolveForProjectionLocked(canonical.Definition())
			if err != nil {
				return res, err
			}
			for _, h := range ctx.AffectedHarnesses {
				m := renderHarnessMutation(s.homeDir, h, serverID, &def)
				if m.Conflict != nil {
					return res, fmt.Errorf("%w: %s", ErrPlanCannotApply, m.Conflict.Message)
				}
				res.hostWrites = append(res.hostWrites, m)
				res.expectPresent[h] = true
			}
		} else {
			agg, exists := state.byName[serverID]
			if !exists {
				return res, fmt.Errorf("%w: %s", ErrServerNotFound, serverID)
			}
			srcEntry, exists := agg.rawByHarness[ctx.SourceHarness]
			if !exists {
				return res, fmt.Errorf("%w: source harness %q missing", ErrStaleConfig, ctx.SourceHarness)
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
			upsertCanonicalInRegistry(&nextReg, nextCanonical, now)
			res.nextRegistry = &nextReg
			projDef, err := s.resolveForProjectionLocked(newDef)
			if err != nil {
				return res, err
			}
			for _, h := range ctx.AffectedHarnesses {
				m := renderHarnessMutation(s.homeDir, h, serverID, &projDef)
				if m.Conflict != nil {
					return res, fmt.Errorf("%w: %s", ErrPlanCannotApply, m.Conflict.Message)
				}
				res.hostWrites = append(res.hostWrites, m)
				res.expectPresent[h] = true
			}
		}

	case domain.PlanKindMCPFix:
		agg, exists := state.byName[serverID]
		if !exists {
			return res, fmt.Errorf("%w: %s", ErrServerNotFound, serverID)
		}
		var fixedCmd string
		for _, h := range ctx.AffectedHarnesses {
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
			fixedCmd = issue.SuggestedCommand
			m := renderHarnessMutation(s.homeDir, h, serverID, &def)
			if m.Conflict != nil {
				return res, fmt.Errorf("%w: %s", ErrPlanCannotApply, m.Conflict.Message)
			}
			res.hostWrites = append(res.hostWrites, m)
			res.expectPresent[h] = true
		}
		if canonical, managed := findCanonicalInRegistry(state.registry, serverID); managed && fixedCmd != "" {
			nextReg := cloneRegistry(state.registry)
			nextCanonical := canonical
			nextCanonical.Command = fixedCmd
			nextCanonical.ContentHash = ComputeCanonicalFingerprint(nextCanonical.Definition())
			upsertCanonicalInRegistry(&nextReg, nextCanonical, now)
			res.nextRegistry = &nextReg
		}

	case domain.PlanKindMCPDelete:
		if canonical, managed := findCanonicalInRegistry(state.registry, serverID); managed {
			nextReg := cloneRegistry(state.registry)
			if ctx.Scope == "bindings_only" {
				nextCanonical := canonical
				nextCanonical.Bindings = cloneBoolMap(canonical.Bindings)
				for _, h := range ctx.AffectedHarnesses {
					nextCanonical.Bindings[h] = false
				}
				upsertCanonicalInRegistry(&nextReg, nextCanonical, now)
			} else {
				removeCanonicalFromRegistry(&nextReg, serverID, now)
			}
			res.nextRegistry = &nextReg
		}
		for _, h := range ctx.AffectedHarnesses {
			m := renderHarnessMutation(s.homeDir, h, serverID, nil)
			if m.Conflict != nil {
				return res, fmt.Errorf("%w: %s", ErrPlanCannotApply, m.Conflict.Message)
			}
			res.hostWrites = append(res.hostWrites, m)
			res.expectPresent[h] = false
		}
	default:
		return res, fmt.Errorf("%w: unsupported MCP plan kind %q", ErrPlanCannotApply, plan.Kind)
	}

	return res, nil
}

func (s *Service) resolveForProjectionLocked(def ServerDefinition) (ServerDefinition, error) {
	if len(ExtractSecretRefs(def)) == 0 {
		return def, nil
	}
	vault, _, err := LoadSecretVault(s.secretVaultPath())
	if err != nil {
		return ServerDefinition{}, fmt.Errorf("%w: %v", ErrPlanCannotApply, err)
	}
	resolved, missing := ResolveServerDefinitionSecrets(def, vault)
	if len(missing) > 0 {
		return ServerDefinition{}, fmt.Errorf("%w: %s", ErrMissingSecret, strings.Join(missing, ", "))
	}
	return resolved, nil
}

func (s *Service) verifyWrittenFilesLocked(wp materializedMCPWrites, serverID string) error {
	if wp.nextRegistry != nil {
		if _, _, err := LoadRegistry(s.registryFilePath()); err != nil {
			return fmt.Errorf("reload mcp registry: %w", err)
		}
	}
	for _, hw := range wp.hostWrites {
		if hw.Kind == "unchanged" {
			continue
		}
		var (
			entries []rawEntry
			err     error
		)
		if hw.Harness == HarnessCodex {
			entries, err = readCodexTOML(hw.Path)
		} else {
			entries, err = readJSONHarness(s.homeDir, hw.Harness)
		}
		if err != nil {
			return fmt.Errorf("re-parse %s (%s): %w", hw.Harness, hw.Path, err)
		}
		found := false
		for _, e := range entries {
			if e.Name == serverID {
				found = true
				break
			}
		}
		if expect, hasExpect := wp.expectPresent[hw.Harness]; hasExpect && found != expect {
			return fmt.Errorf("post-write state mismatch in %s for %s: found=%v want=%v", hw.Harness, serverID, found, expect)
		}
	}
	return nil
}

func (s *Service) appendEvent(ctx context.Context, op *domain.Operation, kind, message string, succeeded bool, path string) {
	eventID, err := randomMCPID()
	if err != nil {
		eventID = fmt.Sprintf("evt-%d", time.Now().UnixNano())
	}
	ev := domain.OperationEvent{
		ID:          eventID,
		OperationID: op.ID,
		Kind:        kind,
		Message:     message,
		Succeeded:   succeeded,
		OccurredAt:  s.now().UTC(),
		Path:        path,
	}
	op.Events = append(op.Events, ev)
	if s.auditStore != nil {
		_ = s.auditStore.AppendEvent(ctx, ev)
	}
}

func mcpApplyFailureCode(err error) string {
	switch {
	case errors.Is(err, store.ErrApplyLocked):
		return "operation_locked"
	case errors.Is(err, ErrPlanExpired):
		return "plan_expired"
	case errors.Is(err, ErrStaleConfig):
		return "stale_content"
	case errors.Is(err, ErrExternalReadonly):
		return "mcp_external_readonly"
	case errors.Is(err, ErrNotManaged):
		return "mcp_not_adopted"
	case errors.Is(err, ErrMissingSecret):
		return "missing_secret"
	case errors.Is(err, ErrOpenCodeJSONC):
		return "opencode_jsonc_migration_required"
	case errors.Is(err, ErrPlanCannotApply), errors.Is(err, ErrPlanNotPending), errors.Is(err, ErrPlanHashMismatch):
		return "plan_conflict"
	default:
		return "mcp_apply_failed"
	}
}

func formatApplyFailureReason(err error) string {
	if err == nil {
		return ""
	}
	return strings.TrimSpace(err.Error())
}
