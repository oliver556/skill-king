// REQ-018, REQ-019: AI 工具 12 项检测、CLI 生命周期管理与 npm 镜像源回退
package tools

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/oliver556/skill-king/internal/aitool"
	"github.com/oliver556/skill-king/internal/domain"
	appruntime "github.com/oliver556/skill-king/internal/runtime"
	"github.com/oliver556/skill-king/internal/store"
)

var (
	ErrToolNotFound        = errors.New("tool not found")
	ErrOperationNotFound   = errors.New("tool operation not found")
	ErrOperationConflict   = errors.New("tool operation already active")
	ErrIdempotencyConflict = errors.New("idempotency key reused for another action")
	ErrInvalidSettings     = errors.New("invalid tool settings")
)

type Summary struct {
	Detected         int `json:"detected"`
	UpdatesAvailable int `json:"updatesAvailable"`
	NotInstalled     int `json:"notInstalled"`
}

type ToolList struct {
	Tools   []domain.ToolSnapshot `json:"tools"`
	Summary Summary               `json:"summary"`
}

type idempotencyRecord struct {
	ToolID      domain.ToolID
	Action      domain.ToolAction
	OperationID string
}

type Service struct {
	registry aitool.Registry
	runner   appruntime.Runner
	now      func() time.Time

	mu             sync.RWMutex
	streamMu       sync.Mutex
	snapshots      map[domain.ToolID]domain.ToolSnapshot
	operations     map[string]domain.ToolOperation
	operationOrder []string
	idempotency    map[string]idempotencyRecord
	store          *store.ToolStore
	settings       domain.ToolSettings
	slots          chan struct{}
	channelLocks   map[domain.ToolInstallChannel]*sync.Mutex
	broker         appruntime.ElevationBroker
	assetCounts    AssetCountsProvider
	streams            map[string]map[chan OperationStreamEvent]struct{}
	activeStreams      map[string][]OperationStreamEvent
	refreshingVersions bool
}

func (s *Service) SetAssetCountsProvider(provider AssetCountsProvider) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.assetCounts = provider
}

func NewService(registry aitool.Registry, runner appruntime.Runner) *Service {
	service, _ := NewServiceWithStore(registry, runner, nil)
	return service
}

func NewServiceWithStore(registry aitool.Registry, runner appruntime.Runner, toolStore *store.ToolStore) (*Service, error) {
	if runner == nil {
		runner = appruntime.CommandRunner{}
	}
	service := &Service{
		registry: registry, runner: runner, now: time.Now,
		snapshots: map[domain.ToolID]domain.ToolSnapshot{}, operations: map[string]domain.ToolOperation{},
		idempotency: map[string]idempotencyRecord{}, store: toolStore,
		settings: domain.DefaultToolSettings(),
		slots:    make(chan struct{}, 2), channelLocks: map[domain.ToolInstallChannel]*sync.Mutex{},
		broker:        appruntime.SystemElevationBroker{},
		streams:       map[string]map[chan OperationStreamEvent]struct{}{},
		activeStreams: map[string][]OperationStreamEvent{},
	}
	registry.SetSettingsProvider(service.currentSettings)
	if toolStore != nil {
		ctx := context.Background()
		if loadedSettings, ok, err := toolStore.LoadSettings(ctx); err != nil {
			return nil, err
		} else if ok {
			service.settings = loadedSettings
		}
		if err := toolStore.InterruptActive(ctx, service.now().UTC()); err != nil {
			return nil, err
		}
		snapshots, err := toolStore.LoadSnapshots(ctx)
		if err != nil {
			return nil, err
		}
		for _, snapshot := range snapshots {
			if snapshot.ActiveOperation != nil && snapshot.ActiveOperation.Status.Active() {
				snapshot.ActiveOperation = nil
				_ = toolStore.SaveSnapshot(ctx, snapshot)
			}
			service.snapshots[snapshot.Definition.ID] = snapshot
		}
		operations, err := toolStore.ListOperations(ctx)
		if err != nil {
			return nil, err
		}
		for index := len(operations) - 1; index >= 0; index-- {
			op := operations[index]
			service.operations[op.ID] = op
			service.operationOrder = append(service.operationOrder, op.ID)
		}
	}
	return service, nil
}

func (s *Service) currentSettings() domain.ToolSettings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings
}

func (s *Service) GetSettings(ctx context.Context) domain.ToolSettingsView {
	settings := s.currentSettings()
	return s.buildSettingsView(ctx, settings)
}

func (s *Service) UpdateSettings(ctx context.Context, next domain.ToolSettings) (domain.ToolSettingsView, error) {
	normalized, err := next.Normalized()
	if err != nil {
		return domain.ToolSettingsView{}, fmt.Errorf("%w: %v", ErrInvalidSettings, err)
	}
	s.mu.Lock()
	if s.store != nil {
		if err := s.store.SaveSettings(ctx, normalized, s.now().UTC()); err != nil {
			s.mu.Unlock()
			return domain.ToolSettingsView{}, err
		}
	}
	s.settings = normalized
	s.mu.Unlock()
	return s.buildSettingsView(ctx, normalized), nil
}

func (s *Service) buildSettingsView(ctx context.Context, settings domain.ToolSettings) domain.ToolSettingsView {
	systemRegistry := aitool.DetectSystemNPMRegistry(ctx, s.runner, "")
	return domain.ToolSettingsView{
		NPMRegistryMode:      settings.NPMRegistryMode,
		CustomNPMRegistry:    settings.CustomNPMRegistry,
		FallbackToOfficial:   settings.FallbackToOfficial,
		EffectiveNPMRegistry: settings.EffectiveNPMRegistry(systemRegistry),
		SystemNPMRegistry:    systemRegistry,
		OfficialNPMRegistry:  domain.OfficialNPMRegistry,
	}
}

func (s *Service) List(ctx context.Context) (ToolList, error) {
	s.mu.RLock()
	hasAllSnapshots := len(s.snapshots) > 0
	needsVersionRefresh := false
	if hasAllSnapshots {
		for _, adapter := range s.registry.Adapters() {
			snap, ok := s.snapshots[adapter.Definition().ID]
			if !ok {
				hasAllSnapshots = false
				break
			}
			if snap.InstallState == domain.ToolInstallInstalled && snap.LatestVersion == "" && snap.UpdateState == domain.ToolUpdateUnknown {
				needsVersionRefresh = true
			}
		}
	}
	s.mu.RUnlock()
	if !hasAllSnapshots {
		// Return fast local detection immediately without blocking on remote version checks;
		// remote latest versions are refreshed asynchronously in the background.
		list, err := s.Scan(ctx, false)
		if err != nil {
			return ToolList{}, err
		}
		s.triggerBackgroundVersionRefresh()
		return list, nil
	}
	if needsVersionRefresh {
		s.triggerBackgroundVersionRefresh()
	}
	s.refreshAssetCounts(ctx)
	return s.currentList(), nil
}

func (s *Service) triggerBackgroundVersionRefresh() {
	s.mu.Lock()
	if s.refreshingVersions {
		s.mu.Unlock()
		return
	}
	s.refreshingVersions = true
	s.mu.Unlock()
	go func() {
		defer func() {
			s.mu.Lock()
			s.refreshingVersions = false
			s.mu.Unlock()
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		_, _ = s.Scan(ctx, true)
	}()
}

func (s *Service) Get(ctx context.Context, id domain.ToolID) (domain.ToolSnapshot, error) {
	if _, ok := s.registry.Get(id); !ok {
		return domain.ToolSnapshot{}, ErrToolNotFound
	}
	if _, err := s.List(ctx); err != nil {
		return domain.ToolSnapshot{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snapshots[id], nil
}

func (s *Service) Scan(ctx context.Context, refreshVersions bool) (ToolList, error) {
	adapters := s.registry.Adapters()
	results := make([]domain.ToolSnapshot, len(adapters))
	var wg sync.WaitGroup
	for index, adapter := range adapters {
		wg.Add(1)
		go func(index int, adapter aitool.Adapter) {
			defer wg.Done()
			definition := adapter.Definition()
			defer func() {
				if recovered := recover(); recovered != nil {
					results[index] = domain.ToolSnapshot{
						Definition: definition, DetectedAt: s.now().UTC(), InstallState: domain.ToolInstallNotDetected,
						HealthState: domain.ToolHealthDetectionFailed, UpdateState: domain.ToolUpdateUnknown,
						InstallChannel: domain.ToolChannelUnknown, InstallScope: domain.ToolScopeUnknown,
						Diagnostics: []domain.ToolDiagnostic{{Code: "detection_panic", Message: "Tool detection failed", Detail: fmt.Sprint(recovered)}},
					}
				}
			}()
			snapshot, err := adapter.Detect(ctx)
			if err != nil {
				snapshot = domain.ToolSnapshot{
					Definition: definition, DetectedAt: s.now().UTC(), InstallState: domain.ToolInstallNotDetected,
					HealthState: domain.ToolHealthDetectionFailed, UpdateState: domain.ToolUpdateUnknown,
					InstallChannel: domain.ToolChannelUnknown, InstallScope: domain.ToolScopeUnknown,
					Diagnostics: []domain.ToolDiagnostic{{Code: "detection_failed", Message: "Tool detection failed", Detail: err.Error()}},
				}
			} else if refreshVersions && snapshot.InstallState == domain.ToolInstallInstalled {
				latest, latestErr := adapter.ResolveLatest(ctx, snapshot)
				if latestErr != nil {
					if !errors.Is(latestErr, aitool.ErrActionNotSupported) && definition.ManagementMode == domain.ToolManagementFull {
						snapshot.UpdateState = domain.ToolUpdateCheckFailed
						snapshot.Diagnostics = append(snapshot.Diagnostics, domain.ToolDiagnostic{Code: "version_check_failed", Message: "Latest version could not be checked", Detail: latestErr.Error()})
					}
				} else {
					snapshot.LatestVersion = latest.Version
					if snapshot.CurrentVersion != "" && compareVersions(snapshot.CurrentVersion, latest.Version) < 0 {
						snapshot.UpdateState = domain.ToolUpdateAvailable
					} else if snapshot.CurrentVersion != "" {
						snapshot.UpdateState = domain.ToolUpdateUpToDate
					}
				}
			}
			results[index] = snapshot
		}(index, adapter)
	}
	wg.Wait()
	s.mu.Lock()
	for _, snapshot := range results {
		if previous, ok := s.snapshots[snapshot.Definition.ID]; ok && previous.ActiveOperation != nil {
			snapshot.ActiveOperation = previous.ActiveOperation
		}
		s.snapshots[snapshot.Definition.ID] = snapshot
		if s.store != nil {
			_ = s.store.SaveSnapshot(context.Background(), snapshot)
		}
	}
	s.mu.Unlock()
	s.refreshAssetCounts(ctx)
	return s.currentList(), nil
}

func (s *Service) refreshAssetCounts(ctx context.Context) {
	s.mu.RLock()
	provider := s.assetCounts
	s.mu.RUnlock()
	if provider == nil {
		return
	}
	counts, err := provider.AssetCounts(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	for toolID, snapshot := range s.snapshots {
		if err == nil {
			snapshot.AssetCounts = counts[toolID]
		}
		snapshot.Diagnostics = withoutDiagnostic(snapshot.Diagnostics, "asset_counts_failed")
		if err != nil {
			snapshot.Diagnostics = append(snapshot.Diagnostics, domain.ToolDiagnostic{
				Code: "asset_counts_failed", Message: "Tool asset counts could not be loaded", Detail: err.Error(),
			})
		}
		s.snapshots[toolID] = snapshot
		if s.store != nil {
			_ = s.store.SaveSnapshot(context.Background(), snapshot)
		}
	}
}

func withoutDiagnostic(diagnostics []domain.ToolDiagnostic, code string) []domain.ToolDiagnostic {
	filtered := make([]domain.ToolDiagnostic, 0, len(diagnostics))
	for _, diagnostic := range diagnostics {
		if diagnostic.Code != code {
			filtered = append(filtered, diagnostic)
		}
	}
	return filtered
}

type parsedSemVer struct {
	major      int
	minor      int
	patch      int
	prerelease []string
}

func parseSemVer(raw string) (parsedSemVer, bool) {
	s := strings.TrimSpace(raw)
	if len(s) > 0 && (s[0] == 'v' || s[0] == 'V') {
		s = s[1:]
	}
	if s == "" {
		return parsedSemVer{}, false
	}
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		s = s[:idx]
	}
	core := s
	var prerelease []string
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		core = s[:idx]
		pre := s[idx+1:]
		if pre == "" {
			return parsedSemVer{}, false
		}
		parts := strings.Split(pre, ".")
		for _, p := range parts {
			if p == "" {
				return parsedSemVer{}, false
			}
		}
		prerelease = parts
	}
	coreParts := strings.Split(core, ".")
	if len(coreParts) != 2 && len(coreParts) != 3 {
		return parsedSemVer{}, false
	}
	nums := [3]int{}
	for i, part := range coreParts {
		if !isASCIIDigits(part) {
			return parsedSemVer{}, false
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			return parsedSemVer{}, false
		}
		nums[i] = n
	}
	return parsedSemVer{
		major:      nums[0],
		minor:      nums[1],
		patch:      nums[2],
		prerelease: prerelease,
	}, true
}

func isASCIIDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func compareNumericStrings(left, right string) int {
	l := strings.TrimLeft(left, "0")
	r := strings.TrimLeft(right, "0")
	if len(l) != len(r) {
		if len(l) < len(r) {
			return -1
		}
		return 1
	}
	return strings.Compare(l, r)
}

func compareVersions(left, right string) int {
	if left == right {
		return 0
	}
	lv, ok := parseSemVer(left)
	if !ok {
		return 0
	}
	rv, ok := parseSemVer(right)
	if !ok {
		return 0
	}
	if lv.major != rv.major {
		if lv.major < rv.major {
			return -1
		}
		return 1
	}
	if lv.minor != rv.minor {
		if lv.minor < rv.minor {
			return -1
		}
		return 1
	}
	if lv.patch != rv.patch {
		if lv.patch < rv.patch {
			return -1
		}
		return 1
	}
	if len(lv.prerelease) == 0 && len(rv.prerelease) == 0 {
		return 0
	}
	if len(lv.prerelease) == 0 {
		return 1
	}
	if len(rv.prerelease) == 0 {
		return -1
	}
	limit := len(lv.prerelease)
	if len(rv.prerelease) < limit {
		limit = len(rv.prerelease)
	}
	for i := 0; i < limit; i++ {
		lp, rp := lv.prerelease[i], rv.prerelease[i]
		if lp == rp {
			continue
		}
		lNum := isASCIIDigits(lp)
		rNum := isASCIIDigits(rp)
		switch {
		case lNum && rNum:
			if cmp := compareNumericStrings(lp, rp); cmp != 0 {
				return cmp
			}
		case lNum:
			return -1
		case rNum:
			return 1
		default:
			if cmp := strings.Compare(lp, rp); cmp != 0 {
				return cmp
			}
		}
	}
	if len(lv.prerelease) < len(rv.prerelease) {
		return -1
	}
	if len(lv.prerelease) > len(rv.prerelease) {
		return 1
	}
	return 0
}

func (s *Service) currentList() ToolList {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := ToolList{Tools: make([]domain.ToolSnapshot, 0, len(s.registry.Adapters()))}
	for _, adapter := range s.registry.Adapters() {
		snapshot, ok := s.snapshots[adapter.Definition().ID]
		if !ok {
			snapshot = domain.ToolSnapshot{
				Definition:     adapter.Definition(),
				InstallState:   domain.ToolInstallNotDetected,
				HealthState:    domain.ToolHealthHealthy,
				UpdateState:    domain.ToolUpdateUnknown,
				InstallChannel: domain.ToolChannelUnknown,
				InstallScope:   domain.ToolScopeUnknown,
				Diagnostics:    []domain.ToolDiagnostic{},
			}
		}
		list.Tools = append(list.Tools, snapshot)
		if snapshot.InstallState == domain.ToolInstallInstalled {
			list.Summary.Detected++
		}
		if snapshot.InstallState == domain.ToolInstallNotInstalled {
			list.Summary.NotInstalled++
		}
		if snapshot.UpdateState == domain.ToolUpdateAvailable {
			list.Summary.UpdatesAvailable++
		}
	}
	return list
}

func (s *Service) StartAction(ctx context.Context, toolID domain.ToolID, action domain.ToolAction, request aitool.ActionRequest, idempotencyKey string) (domain.ToolOperation, error) {
	adapter, ok := s.registry.Get(toolID)
	if !ok {
		return domain.ToolOperation{}, ErrToolNotFound
	}
	if idempotencyKey == "" {
		return domain.ToolOperation{}, errors.New("idempotency key is required")
	}
	if s.store != nil {
		record, exists, err := s.store.GetIdempotency(ctx, idempotencyKey)
		if err != nil {
			return domain.ToolOperation{}, err
		}
		if exists {
			if record.ToolID != toolID || record.Action != action {
				return domain.ToolOperation{}, ErrIdempotencyConflict
			}
			return s.store.GetOperation(ctx, record.OperationID)
		}
	}
	s.mu.Lock()
	if record, exists := s.idempotency[idempotencyKey]; exists {
		if record.ToolID != toolID || record.Action != action {
			s.mu.Unlock()
			return domain.ToolOperation{}, ErrIdempotencyConflict
		}
		op := s.operations[record.OperationID]
		s.mu.Unlock()
		return op, nil
	}
	for _, op := range s.operations {
		if op.ToolID == toolID && op.Status.Active() {
			s.mu.Unlock()
			return domain.ToolOperation{}, ErrOperationConflict
		}
	}
	snapshot := s.snapshots[toolID]
	s.mu.Unlock()
	if snapshot.Definition.ID == "" {
		var err error
		snapshot, err = s.Get(ctx, toolID)
		if err != nil {
			return domain.ToolOperation{}, err
		}
	}
	plan, err := adapter.BuildPlan(ctx, action, request, snapshot)
	if err != nil {
		return domain.ToolOperation{}, err
	}
	opID := newID("tool-op")
	op := domain.ToolOperation{
		ID: opID, PlanID: plan.ID, ToolID: toolID, Action: action, Status: domain.ToolOperationQueued,
		StartedAt: s.now().UTC(), BeforeSnapshot: snapshot, Events: []domain.ToolOperationEvent{},
	}
	s.mu.Lock()
	s.operations[opID] = op
	s.operationOrder = append(s.operationOrder, opID)
	s.idempotency[idempotencyKey] = idempotencyRecord{ToolID: toolID, Action: action, OperationID: opID}
	summary := domain.ToolOperationSummary{ID: opID, Action: action, Status: domain.ToolOperationQueued}
	snapshot.ActiveOperation = &summary
	s.snapshots[toolID] = snapshot
	if s.store != nil {
		if err := s.store.SaveOperation(ctx, op, idempotencyKey); err != nil {
			s.mu.Unlock()
			return domain.ToolOperation{}, err
		}
		_ = s.store.SaveSnapshot(ctx, snapshot)
	}
	s.mu.Unlock()
	go s.execute(context.Background(), adapter, plan, opID)
	return op, nil
}

func (s *Service) execute(ctx context.Context, adapter aitool.Adapter, plan domain.ToolPlan, operationID string) {
	s.slots <- struct{}{}
	defer func() { <-s.slots }()
	channelLock := s.channelLock(plan.Channel)
	channelLock.Lock()
	defer channelLock.Unlock()
	s.setOperationStatus(operationID, domain.ToolOperationRunning)
	if plan.Channel == domain.ToolChannelNPM {
		regLabel := plan.Registry
		if regLabel == "" {
			regLabel = "system (.npmrc)"
		}
		s.publishOperationEvent(operationID, OperationStreamEvent{
			Type:   OperationStreamOutput,
			Stream: appruntime.OutputStdout,
			Data:   fmt.Sprintf("[skill-king] action=%s channel=%s registry=%s\n", plan.Action, plan.Channel, regLabel),
		})
	}
	var executeErr error
	for _, command := range plan.Commands {
		var err error
		if command.RequiresElevation {
			s.setOperationStatus(operationID, domain.ToolOperationAwaitingAuthorization)
			var result appruntime.CommandResult
			var runErr error
			if broker, ok := s.broker.(appruntime.StreamingElevationBroker); ok {
				result, runErr = broker.RunStreaming(ctx, command, func(chunk appruntime.OutputChunk) {
					s.publishOperationEvent(operationID, OperationStreamEvent{Type: OperationStreamOutput, Stream: chunk.Stream, Data: chunk.Data})
				})
			} else {
				result, runErr = s.broker.Run(ctx, command)
				s.publishCommandResult(operationID, result)
			}
			err = runErr
			s.setOperationStatus(operationID, domain.ToolOperationRunning)
		} else {
			_, err = s.runCommand(ctx, operationID, command)
		}
		if err != nil {
			executeErr = err
			break
		}
	}
	s.setOperationStatus(operationID, domain.ToolOperationVerifying)
	after, verifyErr := adapter.Verify(ctx, plan)
	healthErr := verifySnapshotHealth(plan.Action, after)
	if executeErr == nil {
		if verifyErr != nil {
			executeErr = verifyErr
		} else if healthErr != nil {
			executeErr = healthErr
		}
	}

	settings := s.currentSettings()
	if executeErr != nil && plan.Action != domain.ToolActionUninstall && plan.Channel == domain.ToolChannelNPM &&
		settings.FallbackToOfficial && !isOfficialRegistry(plan.Registry) {
		s.publishOperationEvent(operationID, OperationStreamEvent{
			Type:   OperationStreamOutput,
			Stream: appruntime.OutputStdout,
			Data:   fmt.Sprintf("\n[skill-king] 检测到安装或健康校验失败（%s），自动回退至 npm 官方源 (%s) 强制重装…\n", executeErr.Error(), domain.OfficialNPMRegistry),
		})
		s.setOperationStatus(operationID, domain.ToolOperationRunning)
		fallbackPlan, fbPlanErr := adapter.BuildPlan(ctx, domain.ToolActionRepair, aitool.ActionRequest{
			Version:               plan.RequestedVersion,
			Channel:               plan.Channel,
			ForceOfficialRegistry: true,
		}, plan.BeforeSnapshot)
		if fbPlanErr == nil {
			var fbErr error
			for _, command := range fallbackPlan.Commands {
				if _, err := s.runCommand(ctx, operationID, command); err != nil {
					fbErr = err
					break
				}
			}
			s.setOperationStatus(operationID, domain.ToolOperationVerifying)
			fbAfter, fbVerifyErr := adapter.Verify(ctx, fallbackPlan)
			fbHealthErr := verifySnapshotHealth(fallbackPlan.Action, fbAfter)
			after = fbAfter
			if fbErr != nil {
				executeErr = fbErr
			} else if fbVerifyErr != nil {
				executeErr = fbVerifyErr
			} else if fbHealthErr != nil {
				executeErr = fbHealthErr
			} else {
				executeErr = nil
			}
		}
	}

	compensationAttempted := false
	compensationSucceeded := false
	if executeErr != nil && plan.Action == domain.ToolActionUpdate && plan.BeforeSnapshot.CurrentVersion != "" {
		compensationAttempted = true
		compensation, planErr := adapter.BuildPlan(ctx, domain.ToolActionRepair, aitool.ActionRequest{Version: plan.BeforeSnapshot.CurrentVersion, Channel: plan.Channel}, plan.BeforeSnapshot)
		if planErr == nil {
			compensationSucceeded = true
			for _, command := range compensation.Commands {
				if _, err := s.runner.Run(ctx, command); err != nil {
					compensationSucceeded = false
					break
				}
			}
		}
	}
	if executeErr == nil && plan.Action != domain.ToolActionUninstall && after.InstallState == domain.ToolInstallInstalled {
		if latest, latestErr := adapter.ResolveLatest(ctx, after); latestErr == nil && latest.Version != "" {
			after.LatestVersion = latest.Version
			if after.CurrentVersion != "" && compareVersions(after.CurrentVersion, latest.Version) < 0 {
				after.UpdateState = domain.ToolUpdateAvailable
			} else if after.CurrentVersion != "" {
				after.UpdateState = domain.ToolUpdateUpToDate
			}
		} else if plan.BeforeSnapshot.LatestVersion != "" {
			after.LatestVersion = plan.BeforeSnapshot.LatestVersion
			if after.CurrentVersion != "" && compareVersions(after.CurrentVersion, after.LatestVersion) >= 0 {
				after.UpdateState = domain.ToolUpdateUpToDate
			}
		}
	}
	now := s.now().UTC()
	s.mu.Lock()
	op := s.operations[operationID]
	op.CompletedAt = &now
	op.AfterSnapshot = &after
	op.CompensationAttempted = compensationAttempted
	op.CompensationSucceeded = compensationSucceeded
	if executeErr != nil {
		op.Status = domain.ToolOperationFailed
		code := "command_failed"
		message := "Tool operation failed"
		if errors.Is(executeErr, appruntime.ErrAuthorizationCancelled) {
			code, message = "authorization_cancelled", "System authorization was cancelled"
		} else if errors.Is(executeErr, appruntime.ErrAuthorizationUnavailable) {
			code, message = "authorization_unavailable", "System authorization is unavailable"
		}
		op.Failure = &domain.ToolOperationFailure{Code: code, Message: message, Detail: executeErr.Error()}
	} else {
		op.Status = domain.ToolOperationSucceeded
	}
	s.operations[operationID] = op
	after.ActiveOperation = nil
	s.snapshots[plan.ToolID] = after
	if s.store != nil {
		_ = s.store.SaveOperation(context.Background(), op, "")
		_ = s.store.SaveSnapshot(context.Background(), after)
	}
	s.mu.Unlock()
	s.publishOperationEvent(operationID, OperationStreamEvent{Type: OperationStreamStatus, Status: op.Status})
}

func (s *Service) runCommand(ctx context.Context, operationID string, command domain.ToolCommandSpec) (appruntime.CommandResult, error) {
	cmdLine := strings.TrimSpace(command.Executable + " " + strings.Join(command.Args, " "))
	if cmdLine != "" {
		s.publishOperationEvent(operationID, OperationStreamEvent{
			Type:   OperationStreamOutput,
			Stream: appruntime.OutputStdout,
			Data:   "$ " + cmdLine + "\n",
		})
	}
	if runner, ok := s.runner.(appruntime.StreamingRunner); ok {
		return runner.RunStreaming(ctx, command, func(chunk appruntime.OutputChunk) {
			s.publishOperationEvent(operationID, OperationStreamEvent{Type: OperationStreamOutput, Stream: chunk.Stream, Data: chunk.Data})
		})
	}
	result, err := s.runner.Run(ctx, command)
	s.publishCommandResult(operationID, result)
	return result, err
}

func (s *Service) publishCommandResult(operationID string, result appruntime.CommandResult) {
	if result.Stdout != "" {
		s.publishOperationEvent(operationID, OperationStreamEvent{Type: OperationStreamOutput, Stream: appruntime.OutputStdout, Data: result.Stdout})
	}
	if result.Stderr != "" {
		s.publishOperationEvent(operationID, OperationStreamEvent{Type: OperationStreamOutput, Stream: appruntime.OutputStderr, Data: result.Stderr})
	}
}

func (s *Service) channelLock(channel domain.ToolInstallChannel) *sync.Mutex {
	s.mu.Lock()
	defer s.mu.Unlock()
	lock := s.channelLocks[channel]
	if lock == nil {
		lock = &sync.Mutex{}
		s.channelLocks[channel] = lock
	}
	return lock
}

func (s *Service) setOperationStatus(id string, status domain.ToolOperationStatus) {
	s.mu.Lock()
	op := s.operations[id]
	op.Status = status
	s.operations[id] = op
	snapshot := s.snapshots[op.ToolID]
	snapshot.ActiveOperation = &domain.ToolOperationSummary{ID: id, Action: op.Action, Status: status}
	s.snapshots[op.ToolID] = snapshot
	if s.store != nil {
		_ = s.store.SaveOperation(context.Background(), op, "")
		_ = s.store.SaveSnapshot(context.Background(), snapshot)
	}
	s.mu.Unlock()
	s.publishOperationEvent(id, OperationStreamEvent{Type: OperationStreamStatus, Status: status})
}

func (s *Service) GetOperation(id string) (domain.ToolOperation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	op, ok := s.operations[id]
	if !ok && s.store != nil {
		return s.store.GetOperation(context.Background(), id)
	}
	if !ok {
		return domain.ToolOperation{}, ErrOperationNotFound
	}
	return op, nil
}

func (s *Service) ListOperations() []domain.ToolOperation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]domain.ToolOperation, 0, len(s.operationOrder))
	for index := len(s.operationOrder) - 1; index >= 0; index-- {
		result = append(result, s.operations[s.operationOrder[index]])
	}
	return result
}

func newID(prefix string) string {
	data := make([]byte, 12)
	_, _ = rand.Read(data)
	return prefix + "-" + hex.EncodeToString(data)
}

func isOfficialRegistry(reg string) bool {
	trimmed := strings.TrimSpace(strings.TrimRight(reg, "/"))
	official := strings.TrimRight(domain.OfficialNPMRegistry, "/")
	return strings.EqualFold(trimmed, official)
}

func verifySnapshotHealth(action domain.ToolAction, snapshot domain.ToolSnapshot) error {
	if action == domain.ToolActionUninstall {
		return nil
	}
	if snapshot.InstallState != domain.ToolInstallInstalled {
		return fmt.Errorf("verification failed: tool is not installed after %s", action)
	}
	switch snapshot.HealthState {
	case domain.ToolHealthVersionUnreadable, domain.ToolHealthPathInvalid, domain.ToolHealthDetectionFailed:
		for _, diag := range snapshot.Diagnostics {
			if diag.Detail != "" {
				return fmt.Errorf("verification failed (%s): %s", snapshot.HealthState, diag.Detail)
			}
			if diag.Message != "" {
				return fmt.Errorf("verification failed (%s): %s", snapshot.HealthState, diag.Message)
			}
		}
		return fmt.Errorf("verification failed: tool health is %s", snapshot.HealthState)
	default:
		return nil
	}
}
