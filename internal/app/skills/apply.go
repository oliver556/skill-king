// REQ-007, REQ-009, REQ-010: Skill Plan/Apply 安全写入管线、绑定启停与受管删除
package skills

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
)

var (
	ErrPlanNotPending       = errors.New("plan is not pending")
	ErrPlanExpired          = errors.New("plan expired")
	ErrPlanCannotApply      = errors.New("plan cannot apply")
	ErrPlanHashMismatch     = errors.New("plan hash mismatch")
	ErrApplySourceStale     = errors.New("apply source hash changed")
	ErrApplyTargetConflict  = errors.New("apply target conflict")
	ErrApplyBindingNotOwned = errors.New("apply binding is not owned")
	ErrApplyPostcondition   = errors.New("apply postcondition failed")
	ErrUnsafeApplyPlan      = errors.New("unsafe apply plan")
)

const applyFinalizationTimeout = 5 * time.Second

type skipBackupContextKey struct{}

// WithSkipBackup marks an apply context to skip creating a backup snapshot (honored for delete plans).
func WithSkipBackup(ctx context.Context, skip bool) context.Context {
	return context.WithValue(ctx, skipBackupContextKey{}, skip)
}

func shouldSkipBackup(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	skip, _ := ctx.Value(skipBackupContextKey{}).(bool)
	return skip
}

type ApplyOptions struct {
	Paths                platform.Paths
	Project              *platform.ProjectContext
	Registry             harness.Registry
	PlanStore            *store.PlanStore
	BackupStore          *store.BackupStore
	AuditStore           *store.AuditStore
	Lock                 *store.ApplyLock
	Rescan               func(context.Context) (ScanSnapshot, error)
	CopyAdoptDirectory   func(sourcePath, targetPath string) error
	CreateBindingSymlink func(sourcePath, targetPath string) error
	Now                  func() time.Time
}

type PlanApplyResult struct {
	Operation domain.Operation `json:"operation"`
	Snapshot  ScanSnapshot     `json:"snapshot"`
}

type ApplyExecutor struct {
	options ApplyOptions
}

func NewApplyExecutor(options ApplyOptions) *ApplyExecutor {
	return &ApplyExecutor{options: options}
}

func (executor *ApplyExecutor) Apply(ctx context.Context, planID string) (PlanApplyResult, error) {
	return ApplyPlan(ctx, executor.options, planID)
}

func ApplyPlan(ctx context.Context, options ApplyOptions, planID string) (PlanApplyResult, error) {
	if options.PlanStore == nil || options.BackupStore == nil || options.AuditStore == nil ||
		options.Lock == nil || options.Rescan == nil {
		return PlanApplyResult{}, errors.New("apply dependencies are required")
	}
	now := time.Now
	if options.Now != nil {
		now = options.Now
	}

	plan, err := options.PlanStore.Load(planID)
	if err != nil {
		return PlanApplyResult{}, err
	}
	if err := validatePendingPlan(plan, now()); err != nil {
		if errors.Is(err, ErrPlanExpired) {
			cleanupMarketplaceStaging(options.Paths, plan)
			return PlanApplyResult{}, errors.Join(err, expirePlan(options.PlanStore, plan))
		}
		return PlanApplyResult{}, err
	}
	if err := validateMarketplacePlan(options, plan); err != nil {
		if errors.Is(err, ErrApplySourceStale) {
			cleanupMarketplaceStaging(options.Paths, plan)
			return PlanApplyResult{}, errors.Join(err, expirePlan(options.PlanStore, plan))
		}
		return PlanApplyResult{}, err
	}
	if err := validateApplySourceFresh(options, plan); err != nil {
		if errors.Is(err, ErrApplySourceStale) {
			cleanupMarketplaceStaging(options.Paths, plan)
			return PlanApplyResult{}, errors.Join(err, expirePlan(options.PlanStore, plan))
		}
		return PlanApplyResult{}, err
	}

	operationID, err := randomID()
	if err != nil {
		return PlanApplyResult{}, err
	}
	operation := domain.Operation{
		ID:          operationID,
		PlanID:      plan.ID,
		SkillID:     plan.SkillID,
		PluginID:    plan.PluginID,
		MCPServerID: plan.MCPServerID,
		Kind:        plan.Kind,
		Status:    domain.OperationStatusRunning,
		StartedAt: now(),
		Events:    []domain.OperationEvent{},
	}
	if err := options.AuditStore.StartOperation(ctx, operation); err != nil {
		return PlanApplyResult{}, err
	}
	backupDone := false
	currentPlanStatus := domain.PlanStatusDraft
	var release func() error
	releaseLock := func() error {
		if release == nil {
			return nil
		}
		releaseErr := release()
		release = nil
		if releaseErr == nil {
			return nil
		}
		auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), applyFinalizationTimeout)
		defer cancel()
		auditErr := appendApplyEvent(
			auditCtx,
			options.AuditStore,
			&operation,
			now(),
			"unlock",
			applyResultMessage("apply lock release", releaseErr),
			false,
			"",
		)
		return errors.Join(releaseErr, auditErr)
	}
	fail := func(cause error, consumePlan bool) (PlanApplyResult, error) {
		cleanupErr := finalizeApplyFailure(
			ctx,
			options,
			&operation,
			&plan,
			currentPlanStatus,
			backupDone,
			consumePlan,
			now,
			cause,
		)
		cleanupErr = errors.Join(cleanupErr, releaseLock())
		return PlanApplyResult{Operation: operation}, errors.Join(cause, cleanupErr)
	}

	release, err = options.Lock.Acquire(operation.ID)
	if err != nil {
		return fail(err, false)
	}
	if err := appendApplyEvent(ctx, options.AuditStore, &operation, now(), "lock", "apply lock acquired", true, ""); err != nil {
		return fail(err, false)
	}

	plan, err = options.PlanStore.Load(planID)
	if err != nil {
		return fail(err, false)
	}
	if err := validatePendingPlan(plan, now()); err != nil {
		return fail(err, true)
	}
	if err := validateMarketplacePlan(options, plan); err != nil {
		if errors.Is(err, ErrApplySourceStale) {
			expireErr := expirePlan(options.PlanStore, plan)
			if expireErr == nil {
				currentPlanStatus = domain.PlanStatusExpired
			}
			result, failErr := fail(err, false)
			return result, errors.Join(failErr, expireErr)
		}
		return fail(err, true)
	}
	if err := validateApplySourceFresh(options, plan); err != nil {
		if errors.Is(err, ErrApplySourceStale) {
			expireErr := expirePlan(options.PlanStore, plan)
			if expireErr == nil {
				currentPlanStatus = domain.PlanStatusExpired
			}
			result, failErr := fail(err, false)
			return result, errors.Join(failErr, expireErr)
		}
		return fail(err, true)
	}
	policy := manifestPolicy(options.Paths, options.Project)
	manifestPath := filepath.Join(options.Paths.ManifestDir, "assets.json")
	manifest, err := store.LoadAssetManifestWithPolicy(manifestPath, policy)
	if err != nil {
		return fail(err, true)
	}
	mutationKind := ""
	mutationMessage := ""
	manifestChanged := true
	manifestBeforeMutation := false
	backupPaths := []string{plan.TargetPath, manifestPath}
	var mutate func() error
	switch plan.Kind {
	case domain.PlanKindAdopt:
		managedSkill, takeoverBinding, err := validateAdoptPlan(options, manifest, plan)
		if err != nil {
			return fail(err, true)
		}
		if takeoverBinding != nil {
			backupPaths = append(backupPaths, takeoverBinding.Path)
		}
		var removeLegacyPath string
		if len(plan.Actions) == 3 && plan.Actions[2].Kind == "remove_legacy_directory" {
			removeLegacyPath = filepath.Clean(plan.Actions[2].TargetPath)
			backupPaths = append(backupPaths, removeLegacyPath)
		}
		mutationKind = "adopt"
		mutationMessage = "canonical skill activated"
		registerMarketplaceCandidate := len(plan.Actions) == 1 && plan.Actions[0].Kind == "register_marketplace_candidate"
		registerCanonicalCandidate := len(plan.Actions) == 1 && plan.Actions[0].Kind == "register_canonical_candidate"
		mutate = func() error {
			if registerMarketplaceCandidate {
				manifest.Skills = append(manifest.Skills, managedSkill)
				manifest.PendingMarketplaceSkills = removePendingMarketplaceSkill(manifest.PendingMarketplaceSkills, plan.SkillID)
				_, err := store.NewSkillSnapshotStore(options.Paths.SkillSnapshotsDir).Save(plan.TargetPath, plan.ExpectedContentHash)
				return err
			}
			if registerCanonicalCandidate {
				manifest.Skills = append(manifest.Skills, managedSkill)
				if managedSkill.BaseContentHash != "" {
					_, err := store.NewSkillSnapshotStore(options.Paths.SkillSnapshotsDir).Save(plan.TargetPath, managedSkill.BaseContentHash)
					return err
				}
				return nil
			}
			if err := activateAdoptDirectory(
				plan.SourcePath,
				plan.TargetPath,
				plan.ExpectedContentHash,
				options.CopyAdoptDirectory,
			); err != nil {
				return err
			}
			manifest.Skills = append(manifest.Skills, managedSkill)
			if managedSkill.BaseContentHash != "" {
				if _, err := store.NewSkillSnapshotStore(options.Paths.SkillSnapshotsDir).Save(plan.TargetPath, managedSkill.BaseContentHash); err != nil {
					return err
				}
			}
			if takeoverBinding != nil {
				if removeLegacyPath != "" {
					createSymlink := options.CreateBindingSymlink
					if createSymlink == nil {
						createSymlink = createBindingSymlink
					}
					if err := createSymlink(
						takeoverBinding.SourcePath,
						takeoverBinding.Path,
					); err != nil {
						return err
					}
					if info, statErr := os.Lstat(removeLegacyPath); statErr == nil {
						if info.Mode()&os.ModeSymlink != 0 {
							if err := os.Remove(removeLegacyPath); err != nil {
								return err
							}
						} else if err := os.RemoveAll(removeLegacyPath); err != nil {
							return err
						}
					}
				} else {
					if err := replaceDirectoryWithSymlink(
						takeoverBinding.SourcePath,
						takeoverBinding.Path,
						plan.SourcePath,
						plan.ExpectedContentHash,
					); err != nil {
						return err
					}
				}
				manifest.Bindings = append(manifest.Bindings, *takeoverBinding)
			}
			return nil
		}
	case domain.PlanKindCopy:
		managedSkill, takeoverBinding, err := validateAdoptPlan(options, manifest, plan)
		if err != nil {
			return fail(err, true)
		}
		if takeoverBinding != nil {
			return fail(fmt.Errorf("%w: copy Plan cannot take over a binding", ErrUnsafeApplyPlan), true)
		}
		mutationKind = "copy"
		mutationMessage = "Plugin Component copied as an independent Skill"
		mutate = func() error {
			if err := activateAdoptDirectory(plan.SourcePath, plan.TargetPath, plan.ExpectedContentHash, options.CopyAdoptDirectory); err != nil {
				return err
			}
			manifest.Skills = append(manifest.Skills, managedSkill)
			if managedSkill.BaseContentHash != "" {
				_, err := store.NewSkillSnapshotStore(options.Paths.SkillSnapshotsDir).Save(plan.TargetPath, managedSkill.BaseContentHash)
				return err
			}
			return nil
		}
	case domain.PlanKindMarketplaceInstall:
		managedSkill, err := validateMarketplaceInstallPlan(options, manifest, plan)
		if err != nil {
			return fail(err, true)
		}
		snapshotPath, err := store.NewSkillSnapshotStore(options.Paths.SkillSnapshotsDir).Path(plan.ExpectedContentHash)
		if err != nil {
			return fail(err, true)
		}
		backupPaths = append(backupPaths, snapshotPath)
		mutationKind = "marketplace_install"
		mutationMessage = "marketplace Skill installed"
		mutate = func() error {
			if err := activateAdoptDirectory(plan.SourcePath, plan.TargetPath, plan.ExpectedContentHash, options.CopyAdoptDirectory); err != nil {
				return err
			}
			if _, err := store.NewSkillSnapshotStore(options.Paths.SkillSnapshotsDir).Save(plan.TargetPath, plan.ExpectedContentHash); err != nil {
				return err
			}
			manifest.Skills = append(manifest.Skills, managedSkill)
			return nil
		}
	case domain.PlanKindEdit:
		skillIndex, err := validateReplacePlan(options, manifest, plan)
		if err != nil {
			return fail(err, true)
		}
		mutationKind = "edit"
		mutationMessage = "canonical Skill document updated"
		mutate = func() error {
			if err := replaceCanonicalDirectory(plan.SourcePath, plan.TargetPath, plan.ResultContentHash); err != nil {
				return err
			}
			managed := &manifest.Skills[skillIndex]
			managed.ContentHash = plan.ResultContentHash
			managed.CustomizationState = domain.SkillCustomizationModified
			if managed.BaseContentHash != "" && managed.BaseContentHash == managed.ContentHash {
				managed.CustomizationState = domain.SkillCustomizationClean
			}
			return nil
		}
	case domain.PlanKindUpdate:
		skillIndex, detachOnly, err := validateUpdatePlan(options, manifest, plan)
		if err != nil {
			return fail(err, true)
		}
		mutationKind = "update"
		mutationMessage = "canonical Skill upstream state updated"
		if detachOnly {
			mutate = func() error {
				managed := &manifest.Skills[skillIndex]
				managed.UpstreamState = domain.SkillUpstreamDetached
				if !managed.CustomizationState.Valid() {
					managed.CustomizationState = domain.SkillCustomizationModified
					if managed.BaseContentHash != "" && managed.BaseContentHash == managed.ContentHash {
						managed.CustomizationState = domain.SkillCustomizationClean
					}
				}
				return nil
			}
		} else {
			mutate = func() error {
				if err := replaceCanonicalDirectory(plan.SourcePath, plan.TargetPath, plan.ResultContentHash); err != nil {
					return err
				}
				if _, err := store.NewSkillSnapshotStore(options.Paths.SkillSnapshotsDir).Save(plan.IncomingPath, plan.IncomingContentHash); err != nil {
					return err
				}
				managed := &manifest.Skills[skillIndex]
				managed.ContentHash = plan.ResultContentHash
				managed.BaseContentHash = plan.IncomingContentHash
				managed.UpstreamRevision = plan.TargetRevision
				managed.UpstreamState = domain.SkillUpstreamTracked
				managed.CustomizationState = domain.SkillCustomizationModified
				if plan.ResultContentHash == plan.IncomingContentHash {
					managed.CustomizationState = domain.SkillCustomizationClean
				}
				return nil
			}
		}
	case domain.PlanKindBind:
		binding, create, exists, err := validateBindPlan(options, manifest, plan)
		if err != nil {
			return fail(err, true)
		}
		mutationKind = "bind"
		mutationMessage = "harness binding ensured"
		manifestChanged = !exists
		manifestBeforeMutation = create && !exists
		if !exists {
			manifest.Bindings = append(manifest.Bindings, binding)
		}
		mutate = func() error {
			if create {
				if err := createBindingSymlink(plan.SourcePath, plan.TargetPath); err != nil {
					return err
				}
			}
			return nil
		}
	case domain.PlanKindUnbind:
		bindingIndex, err := validateUnbindPlan(options, manifest, plan)
		if err != nil {
			return fail(err, true)
		}
		mutationKind = "unbind"
		mutationMessage = "managed harness binding removed"
		mutate = func() error {
			if err := removeBindingSymlink(plan.SourcePath, plan.TargetPath); err != nil {
				return err
			}
			manifest.Bindings = append(manifest.Bindings[:bindingIndex], manifest.Bindings[bindingIndex+1:]...)
			return nil
		}
	case domain.PlanKindDelete:
		if isCandidateDeletePlan(plan) {
			targets, err := validateCandidateDeletePlan(plan)
			if err != nil {
				return fail(err, true)
			}
			manifestChanged = false
			backupPaths = append(backupPaths, targets...)
			mutationKind = "delete"
			mutationMessage = "discovered external Skill removed"
			mutate = func() error {
				for _, target := range targets {
					info, statErr := os.Lstat(target)
					if errors.Is(statErr, os.ErrNotExist) {
						continue
					}
					if statErr != nil {
						return statErr
					}
					if info.Mode()&os.ModeSymlink != 0 {
						if err := os.Remove(target); err != nil {
							return err
						}
					} else if err := os.RemoveAll(target); err != nil {
						return err
					}
				}
				return nil
			}
		} else {
			skillIndex, bindings, err := validateDeletePlan(manifest, plan)
			if err != nil {
				return fail(err, true)
			}
			for _, binding := range bindings {
				backupPaths = append(backupPaths, binding.Path)
			}
			mutationKind = "delete"
			mutationMessage = "managed Skill and harness bindings removed"
			mutate = func() error {
				for _, binding := range bindings {
					if err := removeBindingSymlink(binding.SourcePath, binding.Path); err != nil {
						return err
					}
				}
				if err := os.RemoveAll(plan.TargetPath); err != nil {
					return err
				}
				manifest.Skills = append(manifest.Skills[:skillIndex], manifest.Skills[skillIndex+1:]...)
				remainingBindings := manifest.Bindings[:0]
				for _, binding := range manifest.Bindings {
					if filepath.Clean(binding.SourcePath) != filepath.Clean(plan.TargetPath) {
						remainingBindings = append(remainingBindings, binding)
					}
				}
				manifest.Bindings = remainingBindings
				return nil
			}
		}
	case domain.PlanKindRollback:
		backupInfo, err := validateRollbackPlan(options, plan)
		if err != nil {
			return fail(err, true)
		}
		manifestChanged = false
		backupPaths = make([]string, 0, len(backupInfo.Entries))
		for _, entry := range backupInfo.Entries {
			backupPaths = append(backupPaths, entry.TargetPath)
		}
		mutationKind = "rollback"
		mutationMessage = fmt.Sprintf("restored backup from operation %s", plan.RollbackOperationID)
		mutate = func() error {
			return options.BackupStore.Restore(plan.RollbackOperationID)
		}
	default:
		return fail(fmt.Errorf("%w: unsupported kind %q", ErrUnsafeApplyPlan, plan.Kind), true)
	}

	if shouldSkipBackup(ctx) {
		if err := appendApplyEvent(ctx, options.AuditStore, &operation, now(), "backup", "backup skipped by user request", true, plan.TargetPath); err != nil {
			return fail(err, true)
		}
	} else {
		if err := options.BackupStore.Backup(operation.ID, backupPaths); err != nil {
			return fail(err, true)
		}
		backupDone = true
		if err := appendApplyEvent(ctx, options.AuditStore, &operation, now(), "backup", "affected paths backed up", true, manifestPath); err != nil {
			return fail(err, true)
		}
	}
	if manifestChanged && manifestBeforeMutation {
		if err := store.SaveAssetManifestWithPolicy(manifestPath, manifest, policy); err != nil {
			return fail(err, true)
		}
		if err := appendApplyEvent(ctx, options.AuditStore, &operation, now(), "manifest", "asset manifest updated", true, manifestPath); err != nil {
			return fail(err, true)
		}
	}
	if err := mutate(); err != nil {
		return fail(err, true)
	}
	if err := appendApplyEvent(ctx, options.AuditStore, &operation, now(), mutationKind, mutationMessage, true, plan.TargetPath); err != nil {
		return fail(err, true)
	}

	if manifestChanged && !manifestBeforeMutation {
		if err := store.SaveAssetManifestWithPolicy(manifestPath, manifest, policy); err != nil {
			return fail(err, true)
		}
		if err := appendApplyEvent(ctx, options.AuditStore, &operation, now(), "manifest", "asset manifest updated", true, manifestPath); err != nil {
			return fail(err, true)
		}
	}

	if backupDone {
		if err := options.BackupStore.RecordPostState(operation.ID); err != nil {
			return fail(err, true)
		}
	}

	snapshot, err := options.Rescan(ctx)
	if err != nil {
		return fail(err, true)
	}
	if err := validateApplyPostcondition(options.Paths, options.Project, plan); err != nil {
		return fail(err, true)
	}
	if err := appendApplyEvent(ctx, options.AuditStore, &operation, now(), "rescan", "post-apply rescan succeeded", true, ""); err != nil {
		return fail(err, true)
	}
	if plan.Kind == domain.PlanKindMarketplaceInstall {
		cleanupErr := cleanupMarketplaceStaging(options.Paths, plan)
		_ = appendApplyEvent(
			ctx,
			options.AuditStore,
			&operation,
			now(),
			"staging_cleanup",
			applyResultMessage("marketplace staging cleanup", cleanupErr),
			cleanupErr == nil,
			plan.SourcePath,
		)
	}

	completedAt := now()
	plan.Status = domain.PlanStatusApplied
	plan.AppliedAt = &completedAt
	if err := options.PlanStore.Update(plan, domain.PlanStatusDraft); err != nil {
		return fail(err, true)
	}
	currentPlanStatus = domain.PlanStatusApplied
	operation.Status = domain.OperationStatusSucceeded
	operation.CompletedAt = &completedAt
	if err := options.AuditStore.CompleteOperation(ctx, operation); err != nil {
		return fail(err, true)
	}
	if plan.Kind == domain.PlanKindRollback {
		_ = markTargetOperationRolledBack(ctx, options.AuditStore, plan.RollbackOperationID, operation.ID, completedAt)
	}
	if err := releaseLock(); err != nil {
		return fail(err, true)
	}
	return PlanApplyResult{Operation: operation, Snapshot: snapshot}, nil
}

func expirePlan(planStore *store.PlanStore, plan domain.Plan) error {
	plan.Status = domain.PlanStatusExpired
	return planStore.Update(plan, domain.PlanStatusDraft)
}

func finalizeApplyFailure(
	ctx context.Context,
	options ApplyOptions,
	operation *domain.Operation,
	plan *domain.Plan,
	currentPlanStatus domain.PlanStatus,
	backupDone bool,
	consumePlan bool,
	now func() time.Time,
	cause error,
) error {
	finalizeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), applyFinalizationTimeout)
	defer cancel()

	var cleanupErr error
	if err := appendApplyEvent(
		finalizeCtx,
		options.AuditStore,
		operation,
		now(),
		"failure",
		cause.Error(),
		false,
		"",
	); err != nil {
		cleanupErr = errors.Join(cleanupErr, err)
	}

	if backupDone {
		restoreErr := options.BackupStore.Restore(operation.ID)
		if restoreErr == nil {
			operation.RolledBack = true
		}
		if err := appendApplyEvent(
			finalizeCtx,
			options.AuditStore,
			operation,
			now(),
			"rollback",
			applyResultMessage("backup restore", restoreErr),
			restoreErr == nil,
			"",
		); err != nil {
			cleanupErr = errors.Join(cleanupErr, err)
		}
		cleanupErr = errors.Join(cleanupErr, restoreErr)

		if restoreErr == nil {
			_, rescanErr := options.Rescan(finalizeCtx)
			if err := appendApplyEvent(
				finalizeCtx,
				options.AuditStore,
				operation,
				now(),
				"rollback_rescan",
				applyResultMessage("rollback rescan", rescanErr),
				rescanErr == nil,
				"",
			); err != nil {
				cleanupErr = errors.Join(cleanupErr, err)
			}
			cleanupErr = errors.Join(cleanupErr, rescanErr)
		}
	}

	if plan.Kind == domain.PlanKindMarketplaceInstall && (consumePlan || currentPlanStatus == domain.PlanStatusExpired) {
		stagingErr := cleanupMarketplaceStaging(options.Paths, *plan)
		if err := appendApplyEvent(
			finalizeCtx,
			options.AuditStore,
			operation,
			now(),
			"staging_cleanup",
			applyResultMessage("marketplace staging cleanup", stagingErr),
			stagingErr == nil,
			plan.SourcePath,
		); err != nil {
			cleanupErr = errors.Join(cleanupErr, err)
		}
		cleanupErr = errors.Join(cleanupErr, stagingErr)
	}

	if consumePlan {
		plan.Status = domain.PlanStatusFailed
		if errors.Is(cause, ErrPlanExpired) {
			plan.Status = domain.PlanStatusExpired
		}
		plan.AppliedAt = nil
		if err := options.PlanStore.Update(*plan, currentPlanStatus); err != nil {
			cleanupErr = errors.Join(cleanupErr, err)
		}
	}
	completedAt := now()
	operation.Status = domain.OperationStatusFailed
	operation.CompletedAt = &completedAt
	operation.Failure = &domain.OperationFailure{Error: domain.OperationError{
		Code:    "apply_failed",
		Message: "plan apply failed",
		Detail:  cause.Error(),
	}}
	if err := options.AuditStore.CompleteOperation(finalizeCtx, *operation); err != nil {
		cleanupErr = errors.Join(cleanupErr, err)
	}
	return cleanupErr
}

func cleanupMarketplaceStaging(paths platform.Paths, plan domain.Plan) error {
	if plan.Kind != domain.PlanKindMarketplaceInstall {
		return nil
	}
	if !filepath.IsAbs(plan.SourcePath) || !pathIsWithin(paths.PlanDir, plan.SourcePath) {
		return fmt.Errorf("%w: marketplace staging path", ErrUnsafeApplyPlan)
	}
	return os.RemoveAll(plan.SourcePath)
}

func applyResultMessage(operation string, err error) string {
	if err != nil {
		return operation + " failed: " + err.Error()
	}
	return operation + " succeeded"
}

func validateApplyPostcondition(paths platform.Paths, project *platform.ProjectContext, plan domain.Plan) error {
	switch plan.Kind {
	case domain.PlanKindAdopt, domain.PlanKindCopy:
		expectedHash := plan.ExpectedContentHash
		if plan.ResultContentHash != "" {
			expectedHash = plan.ResultContentHash
		}
		if err := validateApplySourceHash(plan.TargetPath, expectedHash); err != nil {
			return fmt.Errorf("%w: adopt canonical hash: %v", ErrApplyPostcondition, err)
		}
		if plan.Kind == domain.PlanKindAdopt && (len(plan.Actions) == 2 || len(plan.Actions) == 3) {
			replaceAction := plan.Actions[1]
			create, err := inspectBindingTarget(replaceAction.SourcePath, replaceAction.TargetPath)
			if err != nil {
				return fmt.Errorf("%w: adopt binding target: %v", ErrApplyPostcondition, err)
			}
			if create {
				return fmt.Errorf("%w: adopt binding target is missing", ErrApplyPostcondition)
			}
			if len(plan.Actions) == 3 && plan.Actions[2].Kind == "remove_legacy_directory" {
				if _, err := os.Lstat(plan.Actions[2].TargetPath); err == nil {
					return fmt.Errorf("%w: legacy adopt directory still exists", ErrApplyPostcondition)
				} else if !errors.Is(err, os.ErrNotExist) {
					return fmt.Errorf("%w: inspect legacy adopt directory: %v", ErrApplyPostcondition, err)
				}
			}
			manifest, err := store.LoadAssetManifestWithPolicy(
				filepath.Join(paths.ManifestDir, "assets.json"),
				manifestPolicy(paths, project),
			)
			if err != nil {
				return fmt.Errorf("%w: load adopt manifest: %v", ErrApplyPostcondition, err)
			}
			found := false
			for _, binding := range manifest.Bindings {
				if binding.Harness == plan.Harness && binding.Scope == plan.Scope &&
					filepath.Clean(binding.Path) == filepath.Clean(replaceAction.TargetPath) &&
					filepath.Clean(binding.SourcePath) == filepath.Clean(replaceAction.SourcePath) {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("%w: adopt manifest binding is missing", ErrApplyPostcondition)
			}
		}
	case domain.PlanKindMarketplaceInstall:
		if err := validateApplySourceHash(plan.TargetPath, plan.ExpectedContentHash); err != nil {
			return fmt.Errorf("%w: marketplace canonical hash: %v", ErrApplyPostcondition, err)
		}
		manifest, err := store.LoadAssetManifestWithPolicy(
			filepath.Join(paths.ManifestDir, "assets.json"),
			manifestPolicy(paths, project),
		)
		if err != nil {
			return fmt.Errorf("%w: load marketplace manifest: %v", ErrApplyPostcondition, err)
		}
		foundSkill := false
		for _, managed := range manifest.Skills {
			if managed.ID == plan.SkillID && managed.ContentHash == plan.ExpectedContentHash &&
				plan.Marketplace != nil && managed.Marketplace != nil && *managed.Marketplace == *plan.Marketplace {
				foundSkill = true
				break
			}
		}
		if !foundSkill {
			return fmt.Errorf("%w: managed marketplace Skill is missing", ErrApplyPostcondition)
		}
	case domain.PlanKindBind:
		create, err := inspectBindingTarget(plan.SourcePath, plan.TargetPath)
		if err != nil {
			return fmt.Errorf("%w: bind target: %v", ErrApplyPostcondition, err)
		}
		if create {
			return fmt.Errorf("%w: bind target is missing", ErrApplyPostcondition)
		}
		manifest, err := store.LoadAssetManifestWithPolicy(
			filepath.Join(paths.ManifestDir, "assets.json"),
			manifestPolicy(paths, project),
		)
		if err != nil {
			return fmt.Errorf("%w: load bind manifest: %v", ErrApplyPostcondition, err)
		}
		found := false
		for _, binding := range manifest.Bindings {
			if binding.Harness == plan.Harness && binding.Scope == plan.Scope &&
				filepath.Clean(binding.Path) == filepath.Clean(plan.TargetPath) &&
				filepath.Clean(binding.SourcePath) == filepath.Clean(plan.SourcePath) {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("%w: bind manifest entry is missing", ErrApplyPostcondition)
		}
	case domain.PlanKindUnbind:
		if _, err := os.Lstat(plan.TargetPath); err == nil {
			return fmt.Errorf("%w: unbind target still exists", ErrApplyPostcondition)
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%w: inspect unbind target: %v", ErrApplyPostcondition, err)
		}
		if _, err := os.Stat(plan.SourcePath); err != nil {
			return fmt.Errorf("%w: inspect unbind canonical: %v", ErrApplyPostcondition, err)
		}
	case domain.PlanKindDelete:
		if isCandidateDeletePlan(plan) {
			for _, action := range plan.Actions {
				if _, err := os.Lstat(action.TargetPath); err == nil {
					return fmt.Errorf("%w: deleted candidate path still exists", ErrApplyPostcondition)
				} else if !errors.Is(err, os.ErrNotExist) {
					return fmt.Errorf("%w: inspect deleted candidate path: %v", ErrApplyPostcondition, err)
				}
			}
			return nil
		}
		if _, err := os.Lstat(plan.TargetPath); err == nil {
			return fmt.Errorf("%w: deleted canonical still exists", ErrApplyPostcondition)
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%w: inspect deleted canonical: %v", ErrApplyPostcondition, err)
		}
		manifest, err := store.LoadAssetManifestWithPolicy(
			filepath.Join(paths.ManifestDir, "assets.json"),
			manifestPolicy(paths, project),
		)
		if err != nil {
			return fmt.Errorf("%w: load delete manifest: %v", ErrApplyPostcondition, err)
		}
		for _, managed := range manifest.Skills {
			if managed.ID == plan.SkillID {
				return fmt.Errorf("%w: deleted Skill manifest entry still exists", ErrApplyPostcondition)
			}
		}
		for _, binding := range manifest.Bindings {
			if filepath.Clean(binding.SourcePath) == filepath.Clean(plan.TargetPath) {
				return fmt.Errorf("%w: deleted Skill binding manifest entry still exists", ErrApplyPostcondition)
			}
		}
		for _, action := range plan.Actions[:len(plan.Actions)-1] {
			if _, err := os.Lstat(action.TargetPath); err == nil {
				return fmt.Errorf("%w: deleted binding still exists", ErrApplyPostcondition)
			} else if !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("%w: inspect deleted binding: %v", ErrApplyPostcondition, err)
			}
		}
	case domain.PlanKindEdit:
		if err := validateApplySourceHash(plan.TargetPath, plan.ResultContentHash); err != nil {
			return fmt.Errorf("%w: edited canonical hash: %v", ErrApplyPostcondition, err)
		}
	case domain.PlanKindUpdate:
		expectedHash := plan.ResultContentHash
		if plan.UpdateStrategy == domain.SkillUpdateKeepLocalDetach {
			expectedHash = plan.ExpectedContentHash
		}
		if err := validateApplySourceHash(plan.TargetPath, expectedHash); err != nil {
			return fmt.Errorf("%w: updated canonical hash: %v", ErrApplyPostcondition, err)
		}
	case domain.PlanKindRollback:
		if err := validateRollbackPostcondition(plan); err != nil {
			return err
		}
	default:
		return fmt.Errorf("%w: unsupported kind %q", ErrApplyPostcondition, plan.Kind)
	}
	return nil
}

func validateBindPlan(
	options ApplyOptions,
	manifest store.AssetManifest,
	plan domain.Plan,
) (store.ManagedBinding, bool, bool, error) {
	if len(plan.Actions) != 1 || plan.Actions[0].Order != 0 ||
		(plan.Actions[0].Kind != "create_symlink" && plan.Actions[0].Kind != "ensure_symlink") ||
		plan.Actions[0].SourcePath != plan.SourcePath || plan.Actions[0].TargetPath != plan.TargetPath ||
		plan.Actions[0].ExpectedContentHash != plan.ExpectedContentHash {
		return store.ManagedBinding{}, false, false, fmt.Errorf("%w: invalid bind action", ErrUnsafeApplyPlan)
	}
	managed, ok := managedSkillByID(manifest, plan.SkillID)
	if !ok {
		return store.ManagedBinding{}, false, false, fmt.Errorf("%w: source is not managed", ErrUnsafeApplyPlan)
	}
	if err := validateSkillName(managed.Name); err != nil {
		return store.ManagedBinding{}, false, false, err
	}
	if filepath.Clean(managed.CanonicalPath) != filepath.Clean(plan.SourcePath) || managed.ContentHash != plan.ExpectedContentHash {
		return store.ManagedBinding{}, false, false, fmt.Errorf("%w: source does not match manifest", ErrUnsafeApplyPlan)
	}
	if err := validateApplySourceHash(plan.SourcePath, plan.ExpectedContentHash); err != nil {
		return store.ManagedBinding{}, false, false, err
	}

	project := options.Project
	if plan.Scope == domain.ScopeRepo {
		if project == nil {
			return store.ManagedBinding{}, false, false, fmt.Errorf("%w: repo scope requires project context", ErrUnsafeApplyPlan)
		}
		validated, err := platform.NewProjectContext(project.RepoRoot, project.CWD)
		if err != nil {
			return store.ManagedBinding{}, false, false, fmt.Errorf("%w: %v", ErrUnsafeApplyPlan, err)
		}
		project = &validated
	} else if plan.Scope != domain.ScopeUser {
		return store.ManagedBinding{}, false, false, fmt.Errorf("%w: unsupported scope %q", ErrUnsafeApplyPlan, plan.Scope)
	}
	registry := options.Registry
	if len(registry.Harnesses()) == 0 {
		registry = harness.NewRegistry()
	}
	roots, capability, known := registry.SkillRoots(plan.Harness, options.Paths, project)
	if !known || capability != harness.CapabilityAvailable {
		return store.ManagedBinding{}, false, false, fmt.Errorf("%w: unavailable harness %q", ErrUnsafeApplyPlan, plan.Harness)
	}
	root, ok := selectedDirectRoot(roots, plan.Scope)
	if !ok {
		return store.ManagedBinding{}, false, false, fmt.Errorf("%w: no direct root", ErrUnsafeApplyPlan)
	}
	wantTarget := filepath.Join(root.Path, managed.Name)
	if filepath.Clean(plan.TargetPath) != filepath.Clean(wantTarget) || filepath.Dir(filepath.Clean(plan.TargetPath)) != filepath.Clean(root.Path) {
		return store.ManagedBinding{}, false, false, fmt.Errorf("%w: bind target %q", ErrUnsafeApplyPlan, plan.TargetPath)
	}

	create, err := inspectBindingTarget(plan.SourcePath, plan.TargetPath)
	if err != nil {
		return store.ManagedBinding{}, false, false, err
	}
	binding := store.ManagedBinding{
		Harness:    plan.Harness,
		Scope:      plan.Scope,
		Path:       filepath.Clean(plan.TargetPath),
		SourcePath: filepath.Clean(plan.SourcePath),
	}
	exists := false
	for _, current := range manifest.Bindings {
		if current.Harness != binding.Harness || current.Scope != binding.Scope ||
			filepath.Clean(current.Path) != binding.Path {
			continue
		}
		if filepath.Clean(current.SourcePath) != binding.SourcePath {
			return store.ManagedBinding{}, false, false, fmt.Errorf("%w: manifest binding points elsewhere", ErrApplyTargetConflict)
		}
		exists = true
	}
	return binding, create, exists, nil
}

func validateReplacePlan(options ApplyOptions, manifest store.AssetManifest, plan domain.Plan) (int, error) {
	if len(plan.Actions) != 1 || plan.Actions[0].Order != 0 || plan.Actions[0].Kind != "replace_directory" ||
		plan.Actions[0].SourcePath != plan.SourcePath || plan.Actions[0].TargetPath != plan.TargetPath ||
		plan.Actions[0].ExpectedContentHash != plan.ExpectedContentHash || plan.ResultContentHash == "" {
		return 0, fmt.Errorf("%w: invalid replace action", ErrUnsafeApplyPlan)
	}
	managed, ok := managedSkillByID(manifest, plan.SkillID)
	if !ok || filepath.Clean(managed.CanonicalPath) != filepath.Clean(plan.TargetPath) || managed.ContentHash != plan.ExpectedContentHash {
		return 0, fmt.Errorf("%w: replace target does not match manifest", ErrUnsafeApplyPlan)
	}
	if !pathIsWithin(options.Paths.PlanDir, plan.SourcePath) {
		return 0, fmt.Errorf("%w: replace source is outside Plan staging", ErrUnsafeApplyPlan)
	}
	if err := validateApplySourceHash(plan.TargetPath, plan.ExpectedContentHash); err != nil {
		return 0, err
	}
	if err := validateApplySourceHash(plan.SourcePath, plan.ResultContentHash); err != nil {
		return 0, err
	}
	for index := range manifest.Skills {
		if manifest.Skills[index].ID == plan.SkillID {
			return index, nil
		}
	}
	return 0, fmt.Errorf("%w: managed Skill index missing", ErrUnsafeApplyPlan)
}

func validateUpdatePlan(options ApplyOptions, manifest store.AssetManifest, plan domain.Plan) (int, bool, error) {
	managed, ok := managedSkillByID(manifest, plan.SkillID)
	if !ok {
		return 0, false, fmt.Errorf("%w: managed Skill missing", ErrUnsafeApplyPlan)
	}
	provenance := domain.SkillProvenance{}
	if managed.Provenance != nil {
		provenance = *managed.Provenance
	}
	if err := validateUpdateTransition(managedUpstreamState(managed, provenance), plan.UpdateStrategy); err != nil {
		return 0, false, fmt.Errorf("%w: %v", ErrUnsafeApplyPlan, err)
	}
	if plan.UpdateStrategy == domain.SkillUpdateKeepLocalDetach {
		if len(plan.Actions) != 1 || plan.Actions[0].Kind != "detach_upstream" || plan.SourcePath != plan.TargetPath || plan.ResultContentHash != plan.ExpectedContentHash {
			return 0, false, fmt.Errorf("%w: invalid detach action", ErrUnsafeApplyPlan)
		}
		if managed.ContentHash != plan.ExpectedContentHash || filepath.Clean(managed.CanonicalPath) != filepath.Clean(plan.TargetPath) {
			return 0, false, fmt.Errorf("%w: detach target does not match manifest", ErrUnsafeApplyPlan)
		}
		for index := range manifest.Skills {
			if manifest.Skills[index].ID == plan.SkillID {
				return index, true, nil
			}
		}
	}
	index, err := validateReplacePlan(options, manifest, plan)
	if err != nil {
		return 0, false, err
	}
	if plan.IncomingContentHash == "" || plan.IncomingPath == "" || plan.TargetRevision == "" ||
		(plan.UpdateStrategy != domain.SkillUpdateMerge && plan.UpdateStrategy != domain.SkillUpdateAcceptUpstream &&
			plan.UpdateStrategy != domain.SkillUpdateRestoreUpstream && plan.UpdateStrategy != domain.SkillUpdateReconnect) {
		return 0, false, fmt.Errorf("%w: incomplete update metadata", ErrUnsafeApplyPlan)
	}
	if !pathIsWithin(options.Paths.PlanDir, plan.IncomingPath) {
		return 0, false, fmt.Errorf("%w: incoming source is outside Plan staging", ErrUnsafeApplyPlan)
	}
	if err := validateApplySourceHash(plan.IncomingPath, plan.IncomingContentHash); err != nil {
		return 0, false, err
	}
	return index, false, nil
}

func pathIsWithin(root, path string) bool {
	if !filepath.IsAbs(root) || !filepath.IsAbs(path) {
		return false
	}
	relative, err := filepath.Rel(filepath.Clean(root), filepath.Clean(path))
	return err == nil && relative != "." && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) && !filepath.IsAbs(relative)
}

func replaceCanonicalDirectory(sourcePath, targetPath, expectedHash string) error {
	if err := validateApplySourceHash(sourcePath, expectedHash); err != nil {
		return err
	}
	temporaryPath, err := os.MkdirTemp(filepath.Dir(targetPath), ".apply-replace-")
	if err != nil {
		return err
	}
	if err := copyApplyDirectoryContents(sourcePath, temporaryPath); err != nil {
		_ = os.RemoveAll(temporaryPath)
		return err
	}
	if err := validateApplySourceHash(temporaryPath, expectedHash); err != nil {
		_ = os.RemoveAll(temporaryPath)
		return err
	}
	previousPath := temporaryPath + ".previous"
	if err := os.Rename(targetPath, previousPath); err != nil {
		_ = os.RemoveAll(temporaryPath)
		return err
	}
	if err := os.Rename(temporaryPath, targetPath); err != nil {
		restoreErr := os.Rename(previousPath, targetPath)
		return errors.Join(err, restoreErr)
	}
	return os.RemoveAll(previousPath)
}

func validateUnbindPlan(options ApplyOptions, manifest store.AssetManifest, plan domain.Plan) (int, error) {
	if len(plan.Actions) != 1 || plan.Actions[0].Order != 0 || plan.Actions[0].Kind != "remove_symlink" ||
		plan.Actions[0].SourcePath != plan.SourcePath || plan.Actions[0].TargetPath != plan.TargetPath ||
		plan.Actions[0].ExpectedContentHash != plan.ExpectedContentHash {
		return 0, fmt.Errorf("%w: invalid unbind action", ErrUnsafeApplyPlan)
	}
	validationPlan := plan
	validationPlan.Actions = append([]domain.PlanAction(nil), plan.Actions...)
	validationPlan.Actions[0].Kind = "ensure_symlink"
	binding, create, owned, err := validateBindPlan(options, manifest, validationPlan)
	if err != nil {
		return 0, err
	}
	if create {
		return 0, fmt.Errorf("%w: managed binding is missing", ErrApplyTargetConflict)
	}
	if !owned {
		return 0, ErrApplyBindingNotOwned
	}
	for index, current := range manifest.Bindings {
		if current.Harness == binding.Harness && current.Scope == binding.Scope &&
			filepath.Clean(current.Path) == binding.Path &&
			filepath.Clean(current.SourcePath) == binding.SourcePath {
			return index, nil
		}
	}
	return 0, ErrApplyBindingNotOwned
}

func isCandidateDeletePlan(plan domain.Plan) bool {
	return plan.Kind == domain.PlanKindDelete && len(plan.Actions) > 0 && plan.Actions[0].Kind == "delete_candidate"
}

func validateCandidateDeletePlan(plan domain.Plan) ([]string, error) {
	if len(plan.Actions) == 0 || filepath.Clean(plan.SourcePath) != filepath.Clean(plan.TargetPath) {
		return nil, fmt.Errorf("%w: invalid candidate delete plan", ErrUnsafeApplyPlan)
	}
	targets := make([]string, 0, len(plan.Actions))
	for index, action := range plan.Actions {
		if action.Order != index || action.Kind != "delete_candidate" ||
			!filepath.IsAbs(action.TargetPath) ||
			action.ExpectedContentHash != plan.ExpectedContentHash {
			return nil, fmt.Errorf("%w: invalid candidate delete action", ErrUnsafeApplyPlan)
		}
		targets = append(targets, filepath.Clean(action.TargetPath))
	}
	if err := validateApplySourceHash(plan.TargetPath, plan.ExpectedContentHash); err != nil {
		return nil, err
	}
	return targets, nil
}

func validateDeletePlan(manifest store.AssetManifest, plan domain.Plan) (int, []store.ManagedBinding, error) {
	skillIndex := -1
	var managed store.ManagedSkill
	for index, current := range manifest.Skills {
		if current.ID == plan.SkillID {
			skillIndex = index
			managed = current
			break
		}
	}
	if skillIndex < 0 || filepath.Clean(managed.CanonicalPath) != filepath.Clean(plan.TargetPath) ||
		filepath.Clean(plan.SourcePath) != filepath.Clean(plan.TargetPath) || managed.ContentHash != plan.ExpectedContentHash {
		return 0, nil, fmt.Errorf("%w: invalid delete Skill identity", ErrUnsafeApplyPlan)
	}

	bindings := make([]store.ManagedBinding, 0, len(manifest.Bindings))
	for _, binding := range manifest.Bindings {
		if filepath.Clean(binding.SourcePath) == filepath.Clean(plan.TargetPath) {
			bindings = append(bindings, binding)
		}
	}
	if len(plan.Actions) != len(bindings)+1 {
		return 0, nil, fmt.Errorf("%w: delete actions do not cover every owned binding", ErrUnsafeApplyPlan)
	}
	for index, binding := range bindings {
		action := plan.Actions[index]
		if action.Order != index || action.Kind != "remove_symlink" ||
			filepath.Clean(action.SourcePath) != filepath.Clean(plan.TargetPath) ||
			filepath.Clean(action.TargetPath) != filepath.Clean(binding.Path) ||
			action.ExpectedContentHash != plan.ExpectedContentHash {
			return 0, nil, fmt.Errorf("%w: invalid delete binding action", ErrUnsafeApplyPlan)
		}
		create, err := inspectBindingTarget(plan.TargetPath, binding.Path)
		if err != nil {
			return 0, nil, err
		}
		if create {
			return 0, nil, fmt.Errorf("%w: managed binding is missing", ErrApplyTargetConflict)
		}
	}
	deleteAction := plan.Actions[len(plan.Actions)-1]
	if deleteAction.Order != len(bindings) || deleteAction.Kind != "delete_directory" ||
		filepath.Clean(deleteAction.SourcePath) != filepath.Clean(plan.TargetPath) ||
		filepath.Clean(deleteAction.TargetPath) != filepath.Clean(plan.TargetPath) ||
		deleteAction.ExpectedContentHash != plan.ExpectedContentHash {
		return 0, nil, fmt.Errorf("%w: invalid delete canonical action", ErrUnsafeApplyPlan)
	}
	if err := validateApplySourceHash(plan.TargetPath, plan.ExpectedContentHash); err != nil {
		return 0, nil, err
	}
	return skillIndex, bindings, nil
}

func validateApplySourceHash(path, expectedHash string) error {
	hash, diagnostics := hashSkillDirectory(path)
	if hash == "" || len(diagnostics) != 0 || hash != expectedHash {
		return ErrApplySourceStale
	}
	return nil
}

func inspectBindingTarget(sourcePath, targetPath string) (bool, error) {
	info, err := os.Lstat(targetPath)
	if errors.Is(err, os.ErrNotExist) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return false, fmt.Errorf("%w: target is not a symlink", ErrApplyTargetConflict)
	}
	resolved, err := filepath.EvalSymlinks(targetPath)
	if err != nil {
		return false, fmt.Errorf("%w: target symlink is broken", ErrApplyTargetConflict)
	}
	if canonicalPath(resolved) != canonicalPath(sourcePath) {
		return false, fmt.Errorf("%w: target points elsewhere", ErrApplyTargetConflict)
	}
	return false, nil
}

func createBindingSymlink(sourcePath, targetPath string) error {
	create, err := inspectBindingTarget(sourcePath, targetPath)
	if err != nil {
		return err
	}
	if !create {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return err
	}
	create, err = inspectBindingTarget(sourcePath, targetPath)
	if err != nil {
		return err
	}
	if !create {
		return nil
	}
	return os.Symlink(sourcePath, targetPath)
}

func removeBindingSymlink(sourcePath, targetPath string) error {
	create, err := inspectBindingTarget(sourcePath, targetPath)
	if err != nil {
		return err
	}
	if create {
		return fmt.Errorf("%w: managed binding is missing", ErrApplyTargetConflict)
	}
	return os.Remove(targetPath)
}

func validatePendingPlan(plan domain.Plan, now time.Time) error {
	if plan.Status != domain.PlanStatusDraft {
		return fmt.Errorf("%w: %q", ErrPlanNotPending, plan.Status)
	}
	if !now.Before(plan.ExpiresAt) {
		return ErrPlanExpired
	}
	if !plan.CanApply || len(plan.Conflicts) != 0 {
		return ErrPlanCannotApply
	}
	hash, err := calculatePlanHash(plan)
	if err != nil {
		return err
	}
	if plan.PlanHash == "" || plan.PlanHash != hash {
		return ErrPlanHashMismatch
	}
	return nil
}

func validateMarketplacePlan(options ApplyOptions, plan domain.Plan) error {
	if plan.Kind != domain.PlanKindMarketplaceInstall {
		return nil
	}
	if plan.Marketplace == nil || !plan.Marketplace.Valid() {
		return fmt.Errorf("%w: marketplace identity missing", ErrUnsafeApplyPlan)
	}
	if !filepath.IsAbs(plan.SourcePath) || !pathIsWithin(options.Paths.PlanDir, plan.SourcePath) {
		return fmt.Errorf("%w: marketplace staging path", ErrUnsafeApplyPlan)
	}
	return nil
}

func validateApplySourceFresh(options ApplyOptions, plan domain.Plan) error {
	if plan.Kind == domain.PlanKindRollback {
		return validateRollbackSourceFresh(context.Background(), options, plan)
	}
	if plan.Kind == domain.PlanKindDelete {
		return validateApplySourceHash(plan.TargetPath, plan.ExpectedContentHash)
	}
	if plan.Kind == domain.PlanKindEdit || plan.Kind == domain.PlanKindUpdate {
		if err := validateApplySourceHash(plan.TargetPath, plan.ExpectedContentHash); err != nil {
			return err
		}
		if plan.UpdateStrategy != domain.SkillUpdateKeepLocalDetach {
			if err := validateApplySourceHash(plan.SourcePath, plan.ResultContentHash); err != nil {
				return err
			}
		}
		return nil
	}
	if plan.Kind == domain.PlanKindMarketplaceInstall {
		parsed := ParseSkillDirectory(plan.SourcePath)
		if parsed.ContentHash == "" || parsed.ContentHash != plan.ExpectedContentHash {
			return ErrApplySourceStale
		}
		if len(parsed.Diagnostics) != 0 || plan.Marketplace == nil {
			return fmt.Errorf("%w: marketplace source diagnostics", ErrUnsafeApplyPlan)
		}
		marketplaceHash, err := store.HashMarketplaceSkillDirectory(plan.SourcePath)
		if err != nil || marketplaceHash != plan.Marketplace.ContentHash {
			return ErrApplySourceStale
		}
		return nil
	}
	if plan.Kind != domain.PlanKindAdopt && plan.Kind != domain.PlanKindCopy {
		return nil
	}
	parsed := ParseSkillDirectory(plan.SourcePath)
	if parsed.ContentHash == "" || parsed.ContentHash != plan.ExpectedContentHash {
		return ErrApplySourceStale
	}
	if len(parsed.Diagnostics) != 0 {
		return fmt.Errorf("%w: source diagnostics", ErrUnsafeApplyPlan)
	}
	if plan.Kind == domain.PlanKindAdopt && plan.Marketplace != nil && canonicalPath(plan.SourcePath) == canonicalPath(plan.TargetPath) {
		return nil
	}
	if plan.Kind == domain.PlanKindCopy && strings.TrimSpace(plan.OriginPluginID) != "" {
		return nil
	}
	currentProvenance, _ := ResolveSkillProvenance(
		ProvenanceOptions{HomeDir: options.Paths.HomeDir},
		plan.SourcePath,
		parsed,
	)
	if plan.Provenance.EvidenceKind == domain.SourceEvidenceCatalogMatch &&
		currentProvenance.Kind == domain.ProvenanceKindLocalUnknown &&
		validCatalogMatchProvenance(plan.Provenance) {
		return nil
	}
	if !pinnedProvenanceMatches(plan.Provenance, currentProvenance) {
		return ErrApplySourceStale
	}
	return nil
}

func validCatalogMatchProvenance(provenance domain.SkillProvenance) bool {
	if provenance.Kind != domain.ProvenanceKindGitHub || !provenance.KnownRepository() {
		return false
	}
	normalized, ok := provenanceFromGitHubReference(
		provenance.RepositoryURL,
		domain.ProvenanceKindGitHub,
		domain.SourceEvidenceCatalogMatch,
	)
	if !ok || !strings.EqualFold(provenance.RepositoryID, normalized.RepositoryID) ||
		!strings.EqualFold(provenance.RepositoryLabel, normalized.RepositoryLabel) {
		return false
	}
	if provenance.Revision == "" && provenance.SourcePath == "" && provenance.SourceURL == "" {
		return true
	}
	revision := strings.TrimSpace(provenance.Revision)
	if (len(revision) != 40 && len(revision) != 64) || !validHex(revision) {
		return false
	}
	sourcePath := strings.TrimSpace(strings.ReplaceAll(provenance.SourcePath, `\`, "/"))
	if sourcePath == "" || path.IsAbs(sourcePath) || path.Clean(sourcePath) != sourcePath ||
		sourcePath == "." || strings.HasPrefix(sourcePath, "../") {
		return false
	}
	wantSourceURL := strings.TrimSuffix(normalized.RepositoryURL, "/") + "/tree/" + revision + "/" + sourcePath
	return provenance.SourceURL == wantSourceURL
}

func validHex(value string) bool {
	_, err := hex.DecodeString(value)
	return err == nil
}

func validateMarketplaceInstallPlan(
	options ApplyOptions,
	manifest store.AssetManifest,
	plan domain.Plan,
) (store.ManagedSkill, error) {
	if plan.Marketplace == nil || !plan.Marketplace.Valid() || len(plan.BindingTargets)+1 != len(plan.Actions) ||
		len(plan.Actions) == 0 || plan.Actions[0].Order != 0 || plan.Actions[0].Kind != "copy_directory" ||
		plan.Actions[0].SourcePath != plan.SourcePath || plan.Actions[0].TargetPath != plan.TargetPath ||
		plan.Actions[0].ExpectedContentHash != plan.ExpectedContentHash || !pathIsWithin(options.Paths.PlanDir, plan.SourcePath) {
		return store.ManagedSkill{}, fmt.Errorf("%w: invalid marketplace install action", ErrUnsafeApplyPlan)
	}
	parsed := ParseSkillDirectory(plan.SourcePath)
	if parsed.ContentHash == "" || parsed.ContentHash != plan.ExpectedContentHash {
		return store.ManagedSkill{}, ErrApplySourceStale
	}
	if len(parsed.Diagnostics) != 0 {
		return store.ManagedSkill{}, fmt.Errorf("%w: marketplace source diagnostics", ErrUnsafeApplyPlan)
	}
	marketplaceHash, err := store.HashMarketplaceSkillDirectory(plan.SourcePath)
	if err != nil || marketplaceHash != plan.Marketplace.ContentHash {
		return store.ManagedSkill{}, ErrApplySourceStale
	}
	if err := validateSkillName(parsed.Name); err != nil {
		return store.ManagedSkill{}, err
	}
	wantTarget := filepath.Join(options.Paths.SharedSkillsDir, parsed.Name)
	if filepath.Clean(plan.TargetPath) != filepath.Clean(wantTarget) || filepath.Dir(filepath.Clean(plan.TargetPath)) != filepath.Clean(options.Paths.SharedSkillsDir) {
		return store.ManagedSkill{}, fmt.Errorf("%w: marketplace target %q", ErrUnsafeApplyPlan, plan.TargetPath)
	}
	if _, err := os.Lstat(plan.TargetPath); err == nil {
		return store.ManagedSkill{}, fmt.Errorf("%w: marketplace target exists", ErrApplyTargetConflict)
	} else if !errors.Is(err, os.ErrNotExist) {
		return store.ManagedSkill{}, err
	}
	for _, managed := range manifest.Skills {
		if managed.ID == plan.SkillID || managed.Name == parsed.Name || filepath.Clean(managed.CanonicalPath) == filepath.Clean(plan.TargetPath) {
			return store.ManagedSkill{}, fmt.Errorf("%w: managed Skill already exists", ErrApplyTargetConflict)
		}
		if managed.Marketplace != nil && managed.Marketplace.CatalogSource == plan.Marketplace.CatalogSource &&
			managed.Marketplace.CatalogItemID == plan.Marketplace.CatalogItemID {
			return store.ManagedSkill{}, fmt.Errorf("%w: marketplace identity already installed", ErrApplyTargetConflict)
		}
	}
	if len(plan.BindingTargets) != 0 || len(plan.Actions) != 1 {
		return store.ManagedSkill{}, fmt.Errorf("%w: marketplace install must not bind Harnesses", ErrUnsafeApplyPlan)
	}
	for _, pending := range manifest.PendingMarketplaceSkills {
		if pending.ID == plan.SkillID || pending.Name == parsed.Name || filepath.Clean(pending.Path) == filepath.Clean(plan.TargetPath) ||
			pending.Marketplace.CatalogItemID == plan.Marketplace.CatalogItemID {
			return store.ManagedSkill{}, fmt.Errorf("%w: pending marketplace Skill already exists", ErrApplyTargetConflict)
		}
	}
	identity := *plan.Marketplace
	return store.ManagedSkill{
		ID: plan.SkillID, Name: parsed.Name, CanonicalPath: filepath.Clean(plan.TargetPath), ContentHash: plan.ExpectedContentHash,
		Provenance: managedSkillProvenance(plan.Provenance), UpstreamState: domain.SkillUpstreamTracked,
		CustomizationState: domain.SkillCustomizationClean, BaseContentHash: plan.ExpectedContentHash,
		UpstreamRevision: identity.Revision, Marketplace: &identity,
	}, nil
}

func validateAdoptPlan(
	options ApplyOptions,
	manifest store.AssetManifest,
	plan domain.Plan,
) (store.ManagedSkill, *store.ManagedBinding, error) {
	if len(plan.Actions) == 1 && plan.Actions[0].Kind == "register_marketplace_candidate" {
		return validatePendingMarketplaceAdopt(options, manifest, plan)
	}
	registerCanonicalCandidate := len(plan.Actions) == 1 && plan.Actions[0].Kind == "register_canonical_candidate"
	if registerCanonicalCandidate {
		action := plan.Actions[0]
		if action.Order != 0 || action.SourcePath != plan.SourcePath || action.TargetPath != plan.TargetPath ||
			action.ExpectedContentHash != plan.ExpectedContentHash || canonicalPath(plan.SourcePath) != canonicalPath(plan.TargetPath) {
			return store.ManagedSkill{}, nil, fmt.Errorf("%w: invalid canonical registration action", ErrUnsafeApplyPlan)
		}
	} else if (len(plan.Actions) != 1 && len(plan.Actions) != 2 && len(plan.Actions) != 3) ||
		plan.Actions[0].Order != 0 || plan.Actions[0].Kind != "copy_directory" ||
		plan.Actions[0].SourcePath != plan.SourcePath || plan.Actions[0].TargetPath != plan.TargetPath ||
		plan.Actions[0].ExpectedContentHash != plan.ExpectedContentHash {
		return store.ManagedSkill{}, nil, fmt.Errorf("%w: invalid adopt action", ErrUnsafeApplyPlan)
	}
	parsed := ParseSkillDirectory(plan.SourcePath)
	if parsed.ContentHash == "" || parsed.ContentHash != plan.ExpectedContentHash {
		return store.ManagedSkill{}, nil, ErrApplySourceStale
	}
	if len(parsed.Diagnostics) != 0 {
		return store.ManagedSkill{}, nil, fmt.Errorf("%w: source diagnostics", ErrUnsafeApplyPlan)
	}
	if err := validateSkillName(parsed.Name); err != nil {
		return store.ManagedSkill{}, nil, err
	}
	wantTarget := filepath.Join(options.Paths.SharedSkillsDir, parsed.Name)
	if filepath.Clean(plan.TargetPath) != filepath.Clean(wantTarget) || filepath.Dir(filepath.Clean(plan.TargetPath)) != filepath.Clean(options.Paths.SharedSkillsDir) {
		return store.ManagedSkill{}, nil, fmt.Errorf("%w: adopt target %q", ErrUnsafeApplyPlan, plan.TargetPath)
	}
	if _, err := os.Lstat(plan.TargetPath); registerCanonicalCandidate {
		if err != nil {
			return store.ManagedSkill{}, nil, err
		}
	} else if err == nil {
		return store.ManagedSkill{}, nil, fmt.Errorf("%w: adopt target exists", ErrUnsafeApplyPlan)
	} else if !errors.Is(err, os.ErrNotExist) {
		return store.ManagedSkill{}, nil, err
	}
	for _, skill := range manifest.Skills {
		if skill.ID == plan.SkillID || skill.Name == parsed.Name || filepath.Clean(skill.CanonicalPath) == filepath.Clean(plan.TargetPath) {
			return store.ManagedSkill{}, nil, fmt.Errorf("%w: managed skill already exists", ErrUnsafeApplyPlan)
		}
	}
	managedSkill := store.ManagedSkill{
		ID:             plan.SkillID,
		Name:           parsed.Name,
		CanonicalPath:  filepath.Clean(plan.TargetPath),
		ContentHash:    plan.ExpectedContentHash,
		Provenance:     managedSkillProvenance(plan.Provenance),
		OriginPluginID: plan.OriginPluginID,
	}
	if plan.Provenance.KnownRepository() {
		if plan.Kind == domain.PlanKindCopy || plan.Provenance.EvidenceKind == domain.SourceEvidenceCatalogMatch {
			managedSkill.UpstreamState = domain.SkillUpstreamDetached
		} else {
			managedSkill.UpstreamState = domain.SkillUpstreamTracked
		}
		managedSkill.CustomizationState = domain.SkillCustomizationClean
		managedSkill.BaseContentHash = plan.ExpectedContentHash
		managedSkill.UpstreamRevision = plan.Provenance.Revision
	} else {
		managedSkill.UpstreamState = domain.SkillUpstreamDetached
		managedSkill.CustomizationState = domain.SkillCustomizationClean
	}
	if len(plan.Actions) == 1 {
		if plan.Harness != "" || plan.Scope != "" {
			return store.ManagedSkill{}, nil, fmt.Errorf("%w: unexpected adopt binding target", ErrUnsafeApplyPlan)
		}
		return managedSkill, nil, nil
	}
	replaceAction := plan.Actions[1]
	isLegacyMigration := len(plan.Actions) == 3
	if isLegacyMigration {
		cleanupAction := plan.Actions[2]
		if replaceAction.Order != 1 || replaceAction.Kind != "create_symlink" ||
			replaceAction.SourcePath != plan.TargetPath ||
			replaceAction.ExpectedContentHash != plan.ExpectedContentHash || plan.Scope != domain.ScopeUser ||
			cleanupAction.Order != 2 || cleanupAction.Kind != "remove_legacy_directory" ||
			filepath.Clean(cleanupAction.TargetPath) != filepath.Clean(plan.SourcePath) ||
			cleanupAction.ExpectedContentHash != plan.ExpectedContentHash {
			return store.ManagedSkill{}, nil, fmt.Errorf("%w: invalid adopt migration action", ErrUnsafeApplyPlan)
		}
	} else if replaceAction.Order != 1 || replaceAction.Kind != "replace_directory_with_symlink" ||
		replaceAction.SourcePath != plan.TargetPath ||
		replaceAction.ExpectedContentHash != plan.ExpectedContentHash || plan.Scope != domain.ScopeUser {
		return store.ManagedSkill{}, nil, fmt.Errorf("%w: invalid adopt replacement action", ErrUnsafeApplyPlan)
	}
	registry := options.Registry
	if len(registry.Harnesses()) == 0 {
		registry = harness.NewRegistry()
	}
	roots, capability, known := registry.SkillRoots(plan.Harness, options.Paths, nil)
	if !known || capability != harness.CapabilityAvailable {
		return store.ManagedSkill{}, nil, fmt.Errorf("%w: unavailable adopt harness %q", ErrUnsafeApplyPlan, plan.Harness)
	}
	root, ok := selectedDirectRoot(roots, domain.ScopeUser)
	if !ok {
		return store.ManagedSkill{}, nil, fmt.Errorf("%w: no user adopt root", ErrUnsafeApplyPlan)
	}
	wantBindingPath := filepath.Join(root.Path, parsed.Name)
	if filepath.Clean(replaceAction.TargetPath) != filepath.Clean(wantBindingPath) ||
		filepath.Dir(filepath.Clean(replaceAction.TargetPath)) != filepath.Clean(root.Path) {
		return store.ManagedSkill{}, nil, fmt.Errorf("%w: adopt binding path %q", ErrUnsafeApplyPlan, replaceAction.TargetPath)
	}
	if isLegacyMigration {
		if _, err := os.Lstat(replaceAction.TargetPath); err == nil {
			return store.ManagedSkill{}, nil, fmt.Errorf("%w: adopt binding target already exists", ErrApplyTargetConflict)
		} else if !errors.Is(err, os.ErrNotExist) {
			return store.ManagedSkill{}, nil, err
		}
	} else {
		info, err := os.Lstat(replaceAction.TargetPath)
		if err != nil {
			return store.ManagedSkill{}, nil, err
		}
		if !info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
			return store.ManagedSkill{}, nil, fmt.Errorf("%w: adopt binding is not a directory or symlink", ErrUnsafeApplyPlan)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			resolved, err := filepath.EvalSymlinks(replaceAction.TargetPath)
			if err != nil {
				return store.ManagedSkill{}, nil, fmt.Errorf("%w: resolve adopt symlink: %v", ErrApplySourceStale, err)
			}
			if canonicalPath(resolved) != canonicalPath(plan.SourcePath) {
				return store.ManagedSkill{}, nil, fmt.Errorf(
					"%w: adopt symlink source changed from %q to %q",
					ErrApplySourceStale,
					plan.SourcePath,
					resolved,
				)
			}
		} else if filepath.Clean(replaceAction.TargetPath) != filepath.Clean(plan.SourcePath) {
			return store.ManagedSkill{}, nil, fmt.Errorf("%w: adopt directory source changed", ErrApplySourceStale)
		}
	}
	binding := store.ManagedBinding{
		Harness:    plan.Harness,
		Scope:      domain.ScopeUser,
		Path:       filepath.Clean(replaceAction.TargetPath),
		SourcePath: filepath.Clean(plan.TargetPath),
	}
	for _, current := range manifest.Bindings {
		if current.Harness == binding.Harness && current.Scope == binding.Scope && filepath.Clean(current.Path) == binding.Path {
			return store.ManagedSkill{}, nil, fmt.Errorf("%w: adopt binding already exists", ErrUnsafeApplyPlan)
		}
	}
	return managedSkill, &binding, nil
}

func validatePendingMarketplaceAdopt(
	options ApplyOptions,
	manifest store.AssetManifest,
	plan domain.Plan,
) (store.ManagedSkill, *store.ManagedBinding, error) {
	action := plan.Actions[0]
	wantTarget := filepath.Join(options.Paths.SharedSkillsDir, filepath.Base(plan.TargetPath))
	if plan.Marketplace == nil || !plan.Marketplace.Valid() || action.Order != 0 ||
		action.SourcePath != plan.SourcePath || action.TargetPath != plan.TargetPath ||
		action.ExpectedContentHash != plan.ExpectedContentHash ||
		canonicalPath(plan.SourcePath) != canonicalPath(plan.TargetPath) ||
		canonicalPath(plan.TargetPath) != canonicalPath(wantTarget) {
		return store.ManagedSkill{}, nil, fmt.Errorf("%w: invalid pending marketplace adopt", ErrUnsafeApplyPlan)
	}
	parsed := ParseSkillDirectory(plan.SourcePath)
	if parsed.ContentHash == "" || parsed.ContentHash != plan.ExpectedContentHash || len(parsed.Diagnostics) != 0 {
		return store.ManagedSkill{}, nil, ErrApplySourceStale
	}
	found := false
	for _, pending := range manifest.PendingMarketplaceSkills {
		if pending.ID == plan.SkillID && canonicalPath(pending.Path) == canonicalPath(plan.SourcePath) &&
			pending.ContentHash == plan.ExpectedContentHash && pending.Marketplace == *plan.Marketplace {
			found = true
			break
		}
	}
	if !found {
		return store.ManagedSkill{}, nil, fmt.Errorf("%w: pending marketplace Skill is missing", ErrUnsafeApplyPlan)
	}
	for _, managed := range manifest.Skills {
		if managed.ID == plan.SkillID || managed.Name == parsed.Name || canonicalPath(managed.CanonicalPath) == canonicalPath(plan.TargetPath) {
			return store.ManagedSkill{}, nil, fmt.Errorf("%w: managed Skill already exists", ErrUnsafeApplyPlan)
		}
	}
	identity := *plan.Marketplace
	return store.ManagedSkill{
		ID: plan.SkillID, Name: parsed.Name, CanonicalPath: filepath.Clean(plan.TargetPath), ContentHash: plan.ExpectedContentHash,
		Provenance: managedSkillProvenance(plan.Provenance), UpstreamState: domain.SkillUpstreamTracked,
		CustomizationState: domain.SkillCustomizationClean, BaseContentHash: plan.ExpectedContentHash,
		UpstreamRevision: identity.Revision, Marketplace: &identity,
	}, nil, nil
}

func removePendingMarketplaceSkill(skills []store.PendingMarketplaceSkill, skillID string) []store.PendingMarketplaceSkill {
	result := make([]store.PendingMarketplaceSkill, 0, len(skills))
	for _, skill := range skills {
		if skill.ID != skillID {
			result = append(result, skill)
		}
	}
	return result
}

func pinnedProvenanceMatches(pinned, current domain.SkillProvenance) bool {
	return canonicalRepositoryID(pinned.RepositoryID) == canonicalRepositoryID(current.RepositoryID) &&
		pinned.Revision == current.Revision &&
		canonicalProvenanceSourcePath(pinned.SourcePath) == canonicalProvenanceSourcePath(current.SourcePath)
}

func canonicalProvenanceSourcePath(sourcePath string) string {
	sourcePath = strings.TrimSpace(strings.ReplaceAll(sourcePath, `\`, "/"))
	if sourcePath == "" {
		return ""
	}
	return path.Clean(sourcePath)
}

func managedSkillProvenance(provenance domain.SkillProvenance) *domain.SkillProvenance {
	if provenance == (domain.SkillProvenance{}) {
		return nil
	}
	copy := provenance
	return &copy
}

func activateAdoptDirectory(
	sourcePath string,
	targetPath string,
	expectedHash string,
	copyDirectory func(sourcePath, targetPath string) error,
) error {
	if _, err := os.Lstat(targetPath); err == nil {
		return fmt.Errorf("adopt target exists: %q", targetPath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return err
	}
	temporaryPath, err := os.MkdirTemp(filepath.Dir(targetPath), ".apply-adopt-*")
	if err != nil {
		return err
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.RemoveAll(temporaryPath)
		}
	}()
	if copyDirectory == nil {
		copyDirectory = copyApplyDirectoryContents
	}
	if err := copyDirectory(sourcePath, temporaryPath); err != nil {
		return err
	}
	if err := validateApplySourceHash(temporaryPath, expectedHash); err != nil {
		return err
	}
	if err := os.Rename(temporaryPath, targetPath); err != nil {
		return err
	}
	keep = true
	return nil
}

func replaceDirectoryWithSymlink(canonicalSourcePath, targetPath, expectedOriginalPath, expectedHash string) error {
	if err := validateApplySourceHash(canonicalSourcePath, expectedHash); err != nil {
		return err
	}
	if err := validateApplySourceHash(targetPath, expectedHash); err != nil {
		return err
	}
	info, err := os.Lstat(targetPath)
	if err != nil {
		return err
	}
	if !info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
		return ErrApplyTargetConflict
	}
	if info.Mode()&os.ModeSymlink != 0 {
		resolved, err := filepath.EvalSymlinks(targetPath)
		if err != nil || canonicalPath(resolved) != canonicalPath(expectedOriginalPath) {
			return ErrApplySourceStale
		}
	} else if filepath.Clean(targetPath) != filepath.Clean(expectedOriginalPath) {
		return ErrApplySourceStale
	}
	stagingRoot, err := os.MkdirTemp(filepath.Dir(targetPath), ".skill-king-adopt-*")
	if err != nil {
		return err
	}
	stagedPath := filepath.Join(stagingRoot, "original")
	stagedOriginal := false
	defer func() {
		if !stagedOriginal {
			_ = os.RemoveAll(stagingRoot)
		}
	}()
	if err := os.Rename(targetPath, stagedPath); err != nil {
		return err
	}
	stagedOriginal = true
	if err := os.Symlink(canonicalSourcePath, targetPath); err != nil {
		restoreErr := os.Rename(stagedPath, targetPath)
		if restoreErr == nil {
			stagedOriginal = false
		}
		return errors.Join(err, restoreErr)
	}
	if err := os.RemoveAll(stagingRoot); err != nil {
		return err
	}
	stagedOriginal = false
	return nil
}

func copyApplyDirectoryContents(sourcePath, targetPath string) error {
	entries, err := os.ReadDir(sourcePath)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := copyApplyPath(filepath.Join(sourcePath, entry.Name()), filepath.Join(targetPath, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

func copyApplyPath(sourcePath, targetPath string) error {
	info, err := os.Lstat(sourcePath)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(sourcePath)
		if err != nil {
			return err
		}
		return os.Symlink(target, targetPath)
	}
	if info.IsDir() {
		if err := os.Mkdir(targetPath, info.Mode().Perm()); err != nil {
			return err
		}
		if err := copyApplyDirectoryContents(sourcePath, targetPath); err != nil {
			return err
		}
		return os.Chmod(targetPath, info.Mode().Perm())
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("unsupported source file type %v", info.Mode().Type())
	}
	source, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer source.Close()
	target, err := os.OpenFile(targetPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return err
	}
	keep := false
	defer func() {
		_ = target.Close()
		if !keep {
			_ = os.Remove(targetPath)
		}
	}()
	if _, err := io.Copy(target, source); err != nil {
		return err
	}
	if err := target.Sync(); err != nil {
		return err
	}
	if err := target.Close(); err != nil {
		return err
	}
	keep = true
	return nil
}

func appendApplyEvent(
	ctx context.Context,
	audit *store.AuditStore,
	operation *domain.Operation,
	now time.Time,
	kind string,
	message string,
	succeeded bool,
	path string,
) error {
	id, err := randomID()
	if err != nil {
		return err
	}
	event := domain.OperationEvent{
		ID:          id,
		OperationID: operation.ID,
		Kind:        kind,
		Message:     message,
		Succeeded:   succeeded,
		OccurredAt:  now,
		Path:        path,
	}
	if err := audit.AppendEvent(ctx, event); err != nil {
		return err
	}
	operation.Events = append(operation.Events, event)
	return nil
}
