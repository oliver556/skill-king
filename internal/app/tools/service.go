package tools

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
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
	slots          chan struct{}
	channelLocks   map[domain.ToolInstallChannel]*sync.Mutex
	broker         appruntime.ElevationBroker
	assetCounts    AssetCountsProvider
	streams        map[string]map[chan OperationStreamEvent]struct{}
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
		slots: make(chan struct{}, 2), channelLocks: map[domain.ToolInstallChannel]*sync.Mutex{},
		broker:  appruntime.SystemElevationBroker{},
		streams: map[string]map[chan OperationStreamEvent]struct{}{},
	}
	if toolStore != nil {
		ctx := context.Background()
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

func (s *Service) List(ctx context.Context) (ToolList, error) {
	s.mu.RLock()
	hasSnapshots := len(s.snapshots) > 0
	s.mu.RUnlock()
	if !hasSnapshots {
		return s.Scan(ctx, true)
	}
	s.refreshAssetCounts(ctx)
	return s.currentList(), nil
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
			} else if refreshVersions && snapshot.InstallState == domain.ToolInstallInstalled && definition.ManagementMode == domain.ToolManagementFull {
				latest, latestErr := adapter.ResolveLatest(ctx, snapshot)
				if latestErr != nil {
					snapshot.UpdateState = domain.ToolUpdateCheckFailed
					snapshot.Diagnostics = append(snapshot.Diagnostics, domain.ToolDiagnostic{Code: "version_check_failed", Message: "Latest version could not be checked", Detail: latestErr.Error()})
				} else {
					snapshot.LatestVersion = latest.Version
					if compareVersions(snapshot.CurrentVersion, latest.Version) < 0 {
						snapshot.UpdateState = domain.ToolUpdateAvailable
					} else {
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

func compareVersions(left, right string) int {
	if left == right {
		return 0
	}
	var la, lb, lc, ra, rb, rc int
	if _, err := fmt.Sscanf(left, "%d.%d.%d", &la, &lb, &lc); err != nil {
		return 0
	}
	if _, err := fmt.Sscanf(right, "%d.%d.%d", &ra, &rb, &rc); err != nil {
		return 0
	}
	if la != ra {
		if la < ra {
			return -1
		}
		return 1
	}
	if lb != rb {
		if lb < rb {
			return -1
		}
		return 1
	}
	if lc < rc {
		return -1
	}
	if lc > rc {
		return 1
	}
	return 0
}

func (s *Service) currentList() ToolList {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := ToolList{Tools: make([]domain.ToolSnapshot, 0, len(s.registry.Adapters()))}
	for _, adapter := range s.registry.Adapters() {
		snapshot := s.snapshots[adapter.Definition().ID]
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
	s.setOperationStatus(operationID, domain.ToolOperationVerifying)
	after, verifyErr := adapter.Verify(ctx, plan)
	if executeErr == nil {
		executeErr = verifyErr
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
