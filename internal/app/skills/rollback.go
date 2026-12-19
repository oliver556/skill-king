// REQ-016: 操作历史手动回滚 Plan/Apply 闭环与外部修改冲突阻止
package skills

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
)

const rollbackPlanTTL = 15 * time.Minute

var (
	ErrInvalidRollbackRequest       = errors.New("invalid rollback request")
	ErrRollbackBackupUnavailable    = errors.New("rollback backup is unavailable")
	ErrRollbackOperationNotEligible = errors.New("operation is not eligible for rollback")
	ErrOperationAlreadyRolledBack   = errors.New("operation has already been rolled back")
)

func (service *Service) CreateRollbackPlan(ctx context.Context, operationID string) (domain.Plan, error) {
	service.mu.Lock()
	defer service.mu.Unlock()

	if service.planStore == nil {
		return domain.Plan{}, ErrPlanServiceUnavailable
	}
	if service.auditStore == nil {
		return domain.Plan{}, ErrAuditStoreUnavailable
	}
	operationID = strings.TrimSpace(operationID)
	if operationID == "" || operationID == "." || operationID == ".." ||
		filepath.IsAbs(operationID) || strings.ContainsAny(operationID, `/\`) || strings.ContainsRune(operationID, 0) {
		return domain.Plan{}, fmt.Errorf("%w: invalid operation ID %q", ErrInvalidRollbackRequest, operationID)
	}

	targetOp, err := service.auditStore.GetOperation(ctx, operationID)
	if err != nil {
		return domain.Plan{}, err
	}
	if targetOp.Status == domain.OperationStatusRunning {
		return domain.Plan{}, fmt.Errorf("%w: operation %s is still running", ErrRollbackOperationNotEligible, targetOp.ID)
	}
	if targetOp.RolledBack {
		return domain.Plan{}, fmt.Errorf("%w: operation %s", ErrOperationAlreadyRolledBack, targetOp.ID)
	}

	origPlan, origPlanErr := service.planStore.Load(targetOp.PlanID)
	var project *platform.ProjectContext
	if origPlanErr == nil && origPlan.ProjectContext != nil {
		validated, err := platform.NewProjectContext(origPlan.ProjectContext.RepoRoot, origPlan.ProjectContext.CWD)
		if err == nil {
			project = &validated
		}
	}

	backupStore := service.backupStoreForProject(project)
	if backupStore == nil {
		return domain.Plan{}, fmt.Errorf("%w: backup store is not configured", ErrRollbackBackupUnavailable)
	}
	backupInfo, err := backupStore.Inspect(targetOp.ID)
	if errors.Is(err, store.ErrBackupNotFound) {
		return domain.Plan{}, fmt.Errorf("%w: operation %s has no backup snapshot", ErrRollbackBackupUnavailable, targetOp.ID)
	}
	if err != nil {
		return domain.Plan{}, fmt.Errorf("%w: %v", ErrRollbackBackupUnavailable, err)
	}
	if len(backupInfo.Entries) == 0 {
		return domain.Plan{}, fmt.Errorf("%w: operation %s backup contains no entries", ErrRollbackBackupUnavailable, targetOp.ID)
	}

	if service.current == nil || !sameProjectContext(service.project, project) {
		if _, err := service.scanLocked(project); err != nil {
			return domain.Plan{}, err
		}
	}
	snapshotID := "rollback-" + targetOp.ID
	if service.current != nil && service.current.ID != "" {
		snapshotID = service.current.ID
	}

	actions := make([]domain.PlanAction, 0, len(backupInfo.Entries))
	conflicts := make([]domain.PlanConflict, 0)
	fileChanges := make([]domain.SkillFileChange, 0, len(backupInfo.Entries))
	currentStates := make([]rollbackEntryState, 0, len(backupInfo.Entries))
	beforeStates := make([]rollbackEntryState, 0, len(backupInfo.Entries))
	metadataPath := filepath.Join(backupInfo.BackupDir, "metadata.json")

	for index, entry := range backupInfo.Entries {
		currentState, err := store.CaptureBackupPathState(entry.TargetPath)
		if err != nil {
			return domain.Plan{}, fmt.Errorf("inspect current state for %q: %w", entry.TargetPath, err)
		}
		beforeState := store.BackupPathState{Existed: false}
		if entry.BeforeState != nil {
			beforeState = *entry.BeforeState
		}

		currentStates = append(currentStates, rollbackEntryState{Path: entry.TargetPath, State: currentState})
		beforeStates = append(beforeStates, rollbackEntryState{Path: entry.TargetPath, State: beforeState})

		modified := false
		driftReason := ""
		if entry.PostState != nil {
			if !currentState.Equal(*entry.PostState) {
				modified = true
				driftReason = describeBackupStateDrift(*entry.PostState, currentState)
			}
		} else if origPlanErr == nil {
			modified, driftReason = detectLegacyExternalModification(origPlan, entry.TargetPath, currentState)
		}

		if modified {
			conflicts = append(conflicts, domain.PlanConflict{
				Code:    "external_modification",
				Message: fmt.Sprintf("Target path was modified after operation %s completed (%s)", targetOp.ID, driftReason),
				Path:    entry.TargetPath,
			})
		}

		actionKind := "restore_backup"
		actionDesc := fmt.Sprintf("Restore %s from backup snapshot of operation %s", filepath.Base(entry.TargetPath), targetOp.ID)
		actionSource := entry.SnapshotPath
		if !entry.Existed {
			actionKind = "remove_created_path"
			actionDesc = fmt.Sprintf("Remove %s created by operation %s", filepath.Base(entry.TargetPath), targetOp.ID)
			actionSource = metadataPath
		}
		actions = append(actions, domain.PlanAction{
			ID:                  fmt.Sprintf("rollback-%d", index),
			Order:               index,
			Kind:                actionKind,
			Description:         actionDesc,
			SourcePath:          actionSource,
			TargetPath:          entry.TargetPath,
			ExpectedContentHash: backupStateDigestToken(currentState),
		})

		changeKind := "modified"
		switch {
		case modified:
			changeKind = "conflict"
		case !entry.Existed:
			changeKind = "deleted"
		case !currentState.Existed:
			changeKind = "added"
		}
		fileChanges = append(fileChanges, domain.SkillFileChange{
			Path: entry.TargetPath,
			Kind: changeKind,
		})
	}

	risks := []string{
		fmt.Sprintf("Restoring backup from operation %s (%s) will revert %d affected path(s).", targetOp.ID, targetOp.Kind, len(backupInfo.Entries)),
		"Current filesystem state will be backed up before rollback is applied.",
	}
	if targetOp.Status == domain.OperationStatusFailed {
		risks = append(risks, "Target operation previously failed without completing automatic rollback; verify affected paths carefully before restoring.")
	}
	if len(conflicts) > 0 {
		risks = append(risks, "External modifications were detected after this operation completed. Rollback is blocked by default to avoid silently overwriting newer changes.")
	}

	expectedDigest, err := digestRollbackStates(currentStates)
	if err != nil {
		return domain.Plan{}, err
	}
	resultDigest, err := digestRollbackStates(beforeStates)
	if err != nil {
		return domain.Plan{}, err
	}

	planID, err := randomID()
	if err != nil {
		return domain.Plan{}, err
	}
	now := service.now().UTC()
	plan := domain.Plan{
		ID:                  planID,
		SkillID:             targetOp.SkillID,
		PluginID:            targetOp.PluginID,
		MCPServerID:         targetOp.MCPServerID,
		Kind:                domain.PlanKindRollback,
		Status:              domain.PlanStatusDraft,
		SnapshotID:          snapshotID,
		ProjectContext:      rollbackProjectContext(project),
		RollbackOperationID: targetOp.ID,
		SourcePath:          backupInfo.BackupDir,
		TargetPath:          backupInfo.Entries[0].TargetPath,
		ExpectedContentHash: expectedDigest,
		ResultContentHash:   resultDigest,
		FileChanges:         fileChanges,
		Risks:               risks,
		Conflicts:           conflicts,
		Actions:             actions,
		CanApply:            len(conflicts) == 0,
		CreatedAt:           now,
		ExpiresAt:           now.Add(rollbackPlanTTL),
	}
	plan.PlanHash, err = calculatePlanHash(plan)
	if err != nil {
		return domain.Plan{}, err
	}
	return savePlan(service.planStore, plan)
}

func (service *Service) enrichOperationRollbackInfo(operation *domain.Operation) {
	if operation == nil {
		return
	}
	backupStore := service.backupStoreForProject(nil)
	if backupStore == nil {
		return
	}
	if !backupStore.HasBackup(operation.ID) {
		return
	}
	if backupDir, err := backupStore.BackupDirForOperation(operation.ID); err == nil {
		operation.BackupPath = backupDir
	}
	if !operation.RolledBack && (operation.Status == domain.OperationStatusSucceeded || operation.Status == domain.OperationStatusFailed) {
		operation.CanRollback = true
	}
}

func (service *Service) backupStoreForProject(project *platform.ProjectContext) *store.BackupStore {
	if service.backupStore != nil {
		return service.backupStore
	}
	if service.paths.BackupDir == "" {
		return nil
	}
	return store.NewBackupStoreWithAllowedFiles(
		service.paths.BackupDir,
		backupAllowedRoots(service.paths, project),
		platform.MCPAllowedConfigFiles(service.paths.HomeDir),
	)
}

func rollbackProjectContext(project *platform.ProjectContext) *domain.ProjectContext {
	if project == nil {
		return nil
	}
	return &domain.ProjectContext{
		RepoRoot: project.RepoRoot,
		CWD:      project.CWD,
	}
}

func backupAllowedRoots(paths platform.Paths, project *platform.ProjectContext) []string {
	roots := make([]string, 0, 12)
	seen := make(map[string]struct{})
	addRoot := func(path string) {
		if strings.TrimSpace(path) == "" {
			return
		}
		cleaned := filepath.Clean(path)
		if _, exists := seen[cleaned]; exists {
			return
		}
		seen[cleaned] = struct{}{}
		roots = append(roots, cleaned)
	}
	addRoot(paths.SharedSkillsDir)
	if paths.SharedMCPDir != "" {
		addRoot(paths.SharedMCPDir)
	} else if paths.DataDir != "" {
		addRoot(filepath.Join(paths.DataDir, "shared", "mcp"))
	}
	addRoot(paths.ManifestDir)
	addRoot(paths.SkillSnapshotsDir)

	registry := harness.NewRegistry()
	for _, harnessKind := range registry.Harnesses() {
		declared, capability, ok := registry.SkillRoots(harnessKind, paths, project)
		if !ok || capability != harness.CapabilityAvailable {
			continue
		}
		for _, root := range declared {
			if root.Relation != domain.LocationRelationDirect ||
				(root.Scope != domain.ScopeUser && (project == nil || root.Scope != domain.ScopeRepo)) {
				continue
			}
			addRoot(root.Path)
		}
	}
	sort.Strings(roots)
	return roots
}

type rollbackEntryState struct {
	Path  string                `json:"path"`
	State store.BackupPathState `json:"state"`
}

func digestRollbackStates(states []rollbackEntryState) (string, error) {
	data, err := json.Marshal(states)
	if err != nil {
		return "", fmt.Errorf("encode rollback state digest: %w", err)
	}
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

func backupStateDigestToken(state store.BackupPathState) string {
	if !state.Existed {
		return "missing"
	}
	if state.ContentHash != "" {
		return state.ContentHash
	}
	return state.Kind
}

func describeBackupStateDrift(expected, actual store.BackupPathState) string {
	switch {
	case expected.Existed && !actual.Existed:
		return "path was removed externally"
	case !expected.Existed && actual.Existed:
		return "path was recreated externally"
	case expected.Kind != actual.Kind:
		return fmt.Sprintf("type changed from %s to %s", expected.Kind, actual.Kind)
	case expected.Kind == "symlink" && expected.SymlinkTarget != actual.SymlinkTarget:
		return "symlink target changed externally"
	default:
		return "content changed externally"
	}
}

func detectLegacyExternalModification(origPlan domain.Plan, targetPath string, currentState store.BackupPathState) (bool, string) {
	if filepath.Clean(targetPath) != filepath.Clean(origPlan.TargetPath) {
		return false, ""
	}
	switch origPlan.Kind {
	case domain.PlanKindEdit, domain.PlanKindUpdate:
		expectedHash := origPlan.ResultContentHash
		if origPlan.UpdateStrategy == domain.SkillUpdateKeepLocalDetach {
			expectedHash = origPlan.ExpectedContentHash
		}
		if expectedHash != "" && validateApplySourceHash(targetPath, expectedHash) != nil {
			return true, "content changed externally"
		}
	case domain.PlanKindAdopt, domain.PlanKindCopy, domain.PlanKindMarketplaceInstall:
		expectedHash := origPlan.ExpectedContentHash
		if origPlan.ResultContentHash != "" {
			expectedHash = origPlan.ResultContentHash
		}
		if expectedHash != "" && validateApplySourceHash(targetPath, expectedHash) != nil {
			return true, "content changed externally"
		}
	case domain.PlanKindDelete, domain.PlanKindUnbind:
		if currentState.Existed {
			return true, "path was recreated externally"
		}
	case domain.PlanKindBind:
		if !currentState.Existed || currentState.Kind != "symlink" ||
			filepath.Clean(currentState.SymlinkTarget) != filepath.Clean(origPlan.SourcePath) {
			return true, "binding symlink changed externally"
		}
	}
	return false, ""
}

func validateRollbackSourceFresh(ctx context.Context, options ApplyOptions, plan domain.Plan) error {
	if strings.TrimSpace(plan.RollbackOperationID) == "" {
		return fmt.Errorf("%w: rollbackOperationId is required", ErrUnsafeApplyPlan)
	}
	if options.AuditStore != nil {
		targetOp, err := options.AuditStore.GetOperation(ctx, plan.RollbackOperationID)
		if err != nil {
			if errors.Is(err, store.ErrOperationNotFound) {
				return ErrApplySourceStale
			}
			return err
		}
		if targetOp.RolledBack {
			return fmt.Errorf("%w: operation %s was already rolled back", ErrPlanCannotApply, targetOp.ID)
		}
	}
	backupInfo, err := options.BackupStore.Inspect(plan.RollbackOperationID)
	if err != nil {
		return ErrApplySourceStale
	}
	if len(backupInfo.Entries) == 0 || len(backupInfo.Entries) != len(plan.Actions) {
		return ErrApplySourceStale
	}
	currentStates := make([]rollbackEntryState, 0, len(backupInfo.Entries))
	for index, entry := range backupInfo.Entries {
		if filepath.Clean(plan.Actions[index].TargetPath) != filepath.Clean(entry.TargetPath) {
			return fmt.Errorf("%w: rollback action target mismatch", ErrUnsafeApplyPlan)
		}
		currentState, err := store.CaptureBackupPathState(entry.TargetPath)
		if err != nil {
			return ErrApplySourceStale
		}
		if entry.PostState != nil && !currentState.Equal(*entry.PostState) {
			return ErrApplySourceStale
		}
		currentStates = append(currentStates, rollbackEntryState{Path: entry.TargetPath, State: currentState})
	}
	digest, err := digestRollbackStates(currentStates)
	if err != nil || digest != plan.ExpectedContentHash {
		return ErrApplySourceStale
	}
	return nil
}

func validateRollbackPlan(options ApplyOptions, plan domain.Plan) (store.BackupInfo, error) {
	if strings.TrimSpace(plan.RollbackOperationID) == "" || len(plan.Actions) == 0 {
		return store.BackupInfo{}, fmt.Errorf("%w: invalid rollback plan", ErrUnsafeApplyPlan)
	}
	backupInfo, err := options.BackupStore.Inspect(plan.RollbackOperationID)
	if err != nil {
		return store.BackupInfo{}, fmt.Errorf("%w: inspect backup: %v", ErrUnsafeApplyPlan, err)
	}
	if filepath.Clean(backupInfo.BackupDir) != filepath.Clean(plan.SourcePath) {
		return store.BackupInfo{}, fmt.Errorf("%w: rollback backup directory mismatch", ErrUnsafeApplyPlan)
	}
	if len(backupInfo.Entries) != len(plan.Actions) {
		return store.BackupInfo{}, fmt.Errorf("%w: rollback action count mismatch", ErrUnsafeApplyPlan)
	}
	for index, entry := range backupInfo.Entries {
		action := plan.Actions[index]
		if action.Order != index || filepath.Clean(action.TargetPath) != filepath.Clean(entry.TargetPath) {
			return store.BackupInfo{}, fmt.Errorf("%w: rollback action %d mismatch", ErrUnsafeApplyPlan, index)
		}
		if entry.Existed && action.Kind != "restore_backup" {
			return store.BackupInfo{}, fmt.Errorf("%w: rollback action %d kind mismatch", ErrUnsafeApplyPlan, index)
		}
		if !entry.Existed && action.Kind != "remove_created_path" {
			return store.BackupInfo{}, fmt.Errorf("%w: rollback action %d kind mismatch", ErrUnsafeApplyPlan, index)
		}
	}
	return backupInfo, nil
}

func validateRollbackPostcondition(plan domain.Plan) error {
	if plan.ResultContentHash == "" {
		return nil
	}
	restoredStates := make([]rollbackEntryState, 0, len(plan.Actions))
	for _, action := range plan.Actions {
		state, err := store.CaptureBackupPathState(action.TargetPath)
		if err != nil {
			return fmt.Errorf("%w: inspect restored path %q: %v", ErrApplyPostcondition, action.TargetPath, err)
		}
		restoredStates = append(restoredStates, rollbackEntryState{Path: action.TargetPath, State: state})
	}
	digest, err := digestRollbackStates(restoredStates)
	if err != nil {
		return fmt.Errorf("%w: compute restored digest: %v", ErrApplyPostcondition, err)
	}
	if digest != plan.ResultContentHash {
		return fmt.Errorf("%w: restored state digest mismatch", ErrApplyPostcondition)
	}
	return nil
}

func markTargetOperationRolledBack(
	ctx context.Context,
	auditStore *store.AuditStore,
	targetOperationID string,
	rollbackOperationID string,
	now time.Time,
) error {
	if auditStore == nil || strings.TrimSpace(targetOperationID) == "" {
		return nil
	}
	targetOp, err := auditStore.GetOperation(ctx, targetOperationID)
	if err != nil {
		return err
	}
	targetOp.RolledBack = true
	if err := auditStore.CompleteOperation(ctx, targetOp); err != nil {
		return err
	}
	eventID, err := randomID()
	if err != nil {
		return err
	}
	return auditStore.AppendEvent(ctx, domain.OperationEvent{
		ID:          eventID,
		OperationID: targetOperationID,
		Kind:        "manual_rollback",
		Message:     fmt.Sprintf("manually rolled back by operation %s", rollbackOperationID),
		Succeeded:   true,
		OccurredAt:  now,
	})
}
