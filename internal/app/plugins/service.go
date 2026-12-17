// REQ-021: Codex Plugin 发现、来源分组与注册链完全接管
package plugins

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/pluginadapter"
	"github.com/oliver556/skill-king/internal/store"
)

var ErrPluginNotFound = errors.New("plugin not found")

type ServiceOptions struct {
	Adapter pluginadapter.Adapter
	Plans   *store.PlanStore
	Audit   *store.AuditStore
	Now     func() time.Time
}

type Service struct {
	adapter pluginadapter.Adapter
	plans   *store.PlanStore
	audit   *store.AuditStore
	now     func() time.Time
	applyMu sync.Mutex
}

func NewService(options ServiceOptions) *Service {
	now := options.Now
	if now == nil {
		now = time.Now
	}
	return &Service{
		adapter: options.Adapter, plans: options.Plans, now: now, audit: options.Audit,
	}
}

func (service *Service) ListOperations(ctx context.Context) ([]domain.Operation, error) {
	if service.audit == nil {
		return []domain.Operation{}, nil
	}
	operations, err := service.audit.ListOperations(ctx)
	if err != nil {
		return nil, err
	}
	plugins := make([]domain.Operation, 0, len(operations))
	for _, operation := range operations {
		if operation.Kind.Plugin() {
			plugins = append(plugins, operation)
		}
	}
	return plugins, nil
}

func (service *Service) List(ctx context.Context) (Snapshot, error) {
	return service.Scan(ctx)
}

func (service *Service) Get(ctx context.Context, id string) (Plugin, error) {
	snapshot, err := service.List(ctx)
	if err != nil {
		return Plugin{}, err
	}
	for _, plugin := range snapshot.Plugins {
		if plugin.ID == id {
			return plugin, nil
		}
	}
	return Plugin{}, ErrPluginNotFound
}

func (service *Service) GetPlan(id string) (domain.Plan, error) {
	if service.plans == nil {
		return domain.Plan{}, store.ErrPlanNotFound
	}
	return service.plans.Load(id)
}

func (service *Service) Scan(ctx context.Context) (Snapshot, error) {
	observed, err := service.adapter.Discover(ctx)
	if err != nil {
		return Snapshot{
			Plugins: []Plugin{}, Summary: Summary{}, ScannedAt: service.now().UTC(),
			Diagnostics: []Diagnostic{{
				Code: "codex_plugin_discovery_failed", Message: "Codex Plugin inventory is unavailable", Detail: err.Error(),
			}},
		}, nil
	}
	plugins := make([]Plugin, 0, len(observed.Plugins))
	for _, item := range observed.Plugins {
		if !item.Installed {
			continue
		}
		plugin := buildPlugin(item, service.adapter.Capabilities())
		plugins = append(plugins, plugin)
	}
	sort.Slice(plugins, func(i, j int) bool {
		if plugins[i].Name == plugins[j].Name {
			return plugins[i].MarketplaceName < plugins[j].MarketplaceName
		}
		return plugins[i].Name < plugins[j].Name
	})
	snapshot := Snapshot{Plugins: plugins, Summary: summarize(plugins), ScannedAt: service.now().UTC(), Diagnostics: []Diagnostic{}}
	return snapshot, nil
}
