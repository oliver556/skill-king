// REQ-002, REQ-004: HTTP 服务、Sidecar Bearer Token 鉴权与首页全资产聚合
package httpserver

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	apprules "github.com/oliver556/skill-king/internal/app/rules"
	appskills "github.com/oliver556/skill-king/internal/app/skills"
	"github.com/oliver556/skill-king/internal/applog"
	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/version"
)

type Config struct {
	Host               string
	Port               int
	FrontendDist       string
	Headless           bool
	AuthToken          string
	OnReady            func(addr string)
	SkillService       *appskills.Service
	ToolService        ToolService
	ClientService      ClientService
	ApplicationLogs    *applog.Store
	MarketplaceService MarketplaceService
	PluginService      PluginService
	RulesService       RulesService
	MCPService         MCPService
	HooksService       HooksService
	CommandsService    CommandsService
	SettingsService    SettingsService
	DoctorService      DoctorService
}

func ListenAndServe(ctx context.Context, cfg Config) error {
	ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", cfg.Host, cfg.Port))
	if err != nil {
		return err
	}
	handler := newRouterWithAllServicesAndSystemAndAddr(
		cfg.FrontendDist,
		cfg.SkillService,
		cfg.ToolService,
		cfg.ClientService,
		cfg.ApplicationLogs,
		cfg.MarketplaceService,
		cfg.PluginService,
		cfg.RulesService,
		cfg.MCPService,
		cfg.HooksService,
		cfg.CommandsService,
		cfg.SettingsService,
		cfg.DoctorService,
		ln.Addr().String(),
	)
	if cfg.AuthToken != "" {
		handler = requireBearerToken(cfg.AuthToken, handler)
	}
	server := &http.Server{
		Addr:              ln.Addr().String(),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	if cfg.OnReady != nil {
		cfg.OnReady(ln.Addr().String())
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- server.Serve(ln)
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func requireBearerToken(token string, next http.Handler) http.Handler {
	expected := []byte("Bearer " + token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			got := []byte(r.Header.Get("Authorization"))
			if len(got) != len(expected) || subtle.ConstantTimeCompare(got, expected) != 1 {
				writeAPIError(w, http.StatusUnauthorized, "unauthorized", "missing or invalid bearer token", "")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func NewRouter(frontendDist string) http.Handler {
	return NewRouterWithServices(frontendDist, nil, nil)
}

func NewRouterWithService(frontendDist string, service *appskills.Service) http.Handler {
	return NewRouterWithServices(frontendDist, service, nil)
}

func NewRouterWithServices(frontendDist string, service *appskills.Service, tools ToolService) http.Handler {
	return NewRouterWithApplicationLogs(frontendDist, service, tools, nil)
}

func NewRouterWithApplicationLogs(frontendDist string, service *appskills.Service, tools ToolService, logs *applog.Store) http.Handler {
	return NewRouterWithAllServices(frontendDist, service, tools, nil, logs, nil)
}

func NewRouterWithMarketplace(frontendDist string, service *appskills.Service, tools ToolService, marketplace MarketplaceService) http.Handler {
	return NewRouterWithAllServices(frontendDist, service, tools, nil, nil, marketplace)
}

func NewRouterWithAllServices(frontendDist string, service *appskills.Service, tools ToolService, clients ClientService, logs *applog.Store, marketplace MarketplaceService) http.Handler {
	return newRouterWithAllServices(frontendDist, service, tools, clients, logs, marketplace, nil)
}

func NewRouterWithPluginService(frontendDist string, plugins PluginService) http.Handler {
	return newRouterWithAllServices(frontendDist, nil, nil, nil, nil, nil, plugins)
}

func newRouterWithAllServices(frontendDist string, service *appskills.Service, tools ToolService, clients ClientService, logs *applog.Store, marketplace MarketplaceService, plugins PluginService) http.Handler {
	return newRouterWithAllServicesAndGovernance(frontendDist, service, tools, clients, logs, marketplace, plugins, nil, nil, nil, nil)
}

func NewRouterWithSettingsAndDoctor(frontendDist string, settings SettingsService, doctor DoctorService, tools ToolService) http.Handler {
	return newRouterWithAllServicesAndSystem(frontendDist, nil, tools, nil, nil, nil, nil, nil, nil, nil, nil, settings, doctor)
}

func newRouterWithAllServicesAndGovernance(frontendDist string, service *appskills.Service, tools ToolService, clients ClientService, logs *applog.Store, marketplace MarketplaceService, plugins PluginService, rules RulesService, mcp MCPService, hooks HooksService, commands CommandsService) http.Handler {
	return newRouterWithAllServicesAndSystemAndAddr(frontendDist, service, tools, clients, logs, marketplace, plugins, rules, mcp, hooks, commands, nil, nil, "")
}

func newRouterWithAllServicesAndGovernanceAndAddr(frontendDist string, service *appskills.Service, tools ToolService, clients ClientService, logs *applog.Store, marketplace MarketplaceService, plugins PluginService, rules RulesService, mcp MCPService, hooks HooksService, commands CommandsService, listenAddr string) http.Handler {
	return newRouterWithAllServicesAndSystemAndAddr(frontendDist, service, tools, clients, logs, marketplace, plugins, rules, mcp, hooks, commands, nil, nil, listenAddr)
}

func newRouterWithAllServicesAndSystem(frontendDist string, service *appskills.Service, tools ToolService, clients ClientService, logs *applog.Store, marketplace MarketplaceService, plugins PluginService, rules RulesService, mcp MCPService, hooks HooksService, commands CommandsService, settings SettingsService, doctor DoctorService) http.Handler {
	return newRouterWithAllServicesAndSystemAndAddr(frontendDist, service, tools, clients, logs, marketplace, plugins, rules, mcp, hooks, commands, settings, doctor, "")
}

func newRouterWithAllServicesAndSystemAndAddr(frontendDist string, service *appskills.Service, tools ToolService, clients ClientService, logs *applog.Store, marketplace MarketplaceService, plugins PluginService, rules RulesService, mcp MCPService, hooks HooksService, commands CommandsService, settings SettingsService, doctor DoctorService, listenAddr string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", healthHandler)
	mux.HandleFunc("GET /api/overview", overviewHandler(overviewDeps{
		skills:     service,
		tools:      tools,
		plugins:    plugins,
		rules:      rules,
		mcp:        mcp,
		hooks:      hooks,
		commands:   commands,
		listenAddr: listenAddr,
	}))
	registerSkillRoutes(mux, service, plugins, mcp)
	registerRollbackRoutes(mux, service)
	registerPluginRoutes(mux, plugins)
	registerToolRoutes(mux, tools)
	registerClientRoutes(mux, clients)
	registerApplicationLogRoutes(mux, logs)
	registerMarketplaceRoutes(mux, marketplace)
	registerRuleRoutes(mux, rules)
	registerMCPRoutes(mux, mcp)
	registerHookRoutes(mux, hooks)
	registerCommandRoutes(mux, commands)
	registerSettingsRoutes(mux, settings)
	registerDoctorRoutes(mux, doctor)
	mux.HandleFunc("/", staticHandler(frontendDist))
	handler := recoverJSON(mux)
	if logs != nil {
		handler = logRequests(logs, handler)
	}
	return handler
}

type logResponseWriter struct {
	http.ResponseWriter
	status int
}

func (w *logResponseWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *logResponseWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func logRequests(logs *applog.Store, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		wrapped := &logResponseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(wrapped, r)
		logs.Log("info", "http", fmt.Sprintf("%s %s %d %s", r.Method, r.URL.Path, wrapped.status, time.Since(started).Round(time.Millisecond)))
	})
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"version":     version.Version,
		"service":     "skill-king",
		"apiRevision": 3,
	})
}

type overviewDeps struct {
	skills     *appskills.Service
	tools      ToolService
	plugins    PluginService
	rules      RulesService
	mcp        MCPService
	hooks      HooksService
	commands   CommandsService
	listenAddr string
}

type overviewAssetSummary struct {
	Total       int `json:"total"`
	InUse       int `json:"inUse"`
	NeedsReview int `json:"needsReview"`
}

func overviewHandler(deps overviewDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		degradedModules := []string{}
		var recentScanAt time.Time
		recordScanTime := func(ts time.Time) {
			if !ts.IsZero() && ts.After(recentScanAt) {
				recentScanAt = ts
			}
		}

		skillsSummary := overviewAssetSummary{}
		if deps.skills != nil {
			managed, managedErr := deps.skills.List(appskills.ListViewManaged)
			review, reviewErr := deps.skills.List(appskills.ListViewReview)
			if managedErr != nil || reviewErr != nil {
				degradedModules = append(degradedModules, "skills")
			} else {
				inUse := snapshotSkillCount(managed)
				needsReview := snapshotSkillCount(review)
				skillsSummary = overviewAssetSummary{
					Total:       inUse + needsReview,
					InUse:       inUse,
					NeedsReview: needsReview,
				}
				recordScanTime(managed.ScannedAt)
				recordScanTime(review.ScannedAt)
			}
		}

		harnessRoots := 3
		updatableTools := 0
		harnesses := []map[string]any{
			{"id": "codex", "label": "Codex", "enabled": true, "detected": true},
			{"id": "claude_code", "label": "Claude Code", "enabled": true, "detected": false},
			{"id": "cursor", "label": "Cursor", "enabled": true, "detected": false},
		}
		if deps.tools != nil {
			toolsList, err := deps.tools.List(ctx)
			if err != nil {
				degradedModules = append(degradedModules, "tools")
			} else {
				harnessRoots = toolsList.Summary.Detected
				updatableTools = toolsList.Summary.UpdatesAvailable
				countedUpdates := 0
				harnesses = make([]map[string]any, 0, len(toolsList.Tools))
				for _, tool := range toolsList.Tools {
					harnesses = append(harnesses, map[string]any{
						"id": string(tool.Definition.ID), "label": tool.Definition.Name, "enabled": true,
						"detected": tool.InstallState == domain.ToolInstallInstalled,
					})
					if tool.UpdateState == domain.ToolUpdateAvailable {
						countedUpdates++
					}
					recordScanTime(tool.DetectedAt)
				}
				if updatableTools == 0 && countedUpdates > 0 {
					updatableTools = countedUpdates
				}
			}
		}

		commandsSummary := overviewAssetSummary{}
		if deps.commands != nil {
			res, err := deps.commands.List(ctx)
			if err != nil {
				degradedModules = append(degradedModules, "slash_commands")
			} else {
				total := res.Summary.Total
				inUse := res.Summary.Synced
				needsReview := res.Summary.Drifted
				if total == 0 && len(res.Items) > 0 {
					total = len(res.Items)
					for _, item := range res.Items {
						if item.InSync {
							inUse++
						} else {
							needsReview++
						}
					}
				}
				commandsSummary = overviewAssetSummary{Total: total, InUse: inUse, NeedsReview: needsReview}
			}
		}

		mcpSummary := overviewAssetSummary{}
		if deps.mcp != nil {
			res, err := deps.mcp.List(ctx)
			if err != nil {
				degradedModules = append(degradedModules, "mcp")
			} else {
				total := res.Summary.Total
				inUse := res.Summary.Healthy
				needsReview := res.Summary.Issues
				if total == 0 && len(res.Servers) > 0 {
					total = len(res.Servers)
					for _, srv := range res.Servers {
						if len(srv.Issues) > 0 || (srv.Health != "" && srv.Health != "healthy") {
							needsReview++
						} else {
							inUse++
						}
					}
				}
				mcpSummary = overviewAssetSummary{Total: total, InUse: inUse, NeedsReview: needsReview}
			}
		}

		pluginsSummary := overviewAssetSummary{}
		if deps.plugins != nil {
			snap, err := deps.plugins.List(ctx)
			if err != nil {
				degradedModules = append(degradedModules, "plugins")
			} else {
				recordScanTime(snap.ScannedAt)
				if len(snap.Plugins) > 0 {
					pluginsSummary.Total = len(snap.Plugins)
					for _, plugin := range snap.Plugins {
						if plugin.EnabledState == domain.PluginEnabled || (plugin.EnabledState == "" && plugin.InstallationState == domain.PluginInstallationInstalled) {
							pluginsSummary.InUse++
						}
						if plugin.UpdateState == domain.PluginUpdateAvailable || (plugin.HealthState != "" && plugin.HealthState != domain.PluginHealthHealthy) {
							pluginsSummary.NeedsReview++
						}
					}
				} else {
					pluginsSummary = overviewAssetSummary{
						Total:       snap.Summary.Installed,
						InUse:       snap.Summary.Enabled,
						NeedsReview: snap.Summary.NeedsAttention,
					}
				}
			}
		}

		hooksSummary := overviewAssetSummary{}
		if deps.hooks != nil {
			res, err := deps.hooks.List(ctx)
			if err != nil {
				degradedModules = append(degradedModules, "hooks")
			} else {
				total := res.Summary.Total
				inUse := res.Summary.Healthy
				needsReview := res.Summary.Zombie
				if total == 0 && len(res.Items) > 0 {
					total = len(res.Items)
					for _, item := range res.Items {
						switch item.Status {
						case "healthy":
							inUse++
						case "zombie":
							needsReview++
						}
					}
				}
				hooksSummary = overviewAssetSummary{Total: total, InUse: inUse, NeedsReview: needsReview}
			}
		}

		rulesSummary := overviewAssetSummary{}
		if deps.rules != nil {
			snap, err := deps.rules.Snapshot(ctx)
			if err != nil {
				degradedModules = append(degradedModules, "rules")
			} else {
				total := len(snap.Rules)
				inUse := 0
				for _, rule := range snap.Rules {
					if ruleHasActiveTarget(rule) {
						inUse++
					}
				}
				needsReview := 0
				for _, target := range snap.Targets {
					if target.NeedsSync || target.Status == "drift" || target.Status == "unmanaged" {
						needsReview++
					}
				}
				rulesSummary = overviewAssetSummary{Total: total, InUse: inUse, NeedsReview: needsReview}
			}
		}

		if recentScanAt.IsZero() {
			recentScanAt = time.Now().UTC()
		}
		serviceAddress, servicePort := resolveServiceEndpoint(deps.listenAddr, r.Host)
		serviceStatus := map[string]any{
			"running":          true,
			"version":          version.Version,
			"recentScanAt":     recentScanAt.UTC().Format(time.RFC3339),
			"inventoryHealthy": len(degradedModules) == 0,
			"degradedModules":  degradedModules,
		}
		if serviceAddress != "" {
			serviceStatus["address"] = serviceAddress
		}
		if servicePort > 0 {
			serviceStatus["port"] = servicePort
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"summary": map[string]any{
				"skills":        skillsSummary,
				"slashCommands": commandsSummary,
				"mcpServers":    mcpSummary,
				"harnessRoots":  harnessRoots,
				"plugins":       pluginsSummary,
				"rules":         rulesSummary,
				"hooks":         hooksSummary,
			},
			"queues": []map[string]any{
				{"kind": "skill", "label": "Skills need review", "count": skillsSummary.NeedsReview, "route": "/assets?kind=skills&state=review", "description": "Locally discovered Skills waiting for review and adoption."},
				{"kind": "slash_command", "label": "Slash commands drifted", "count": commandsSummary.NeedsReview, "route": "/assets?kind=slash-commands", "description": "Slash commands out of sync across AI tools."},
				{"kind": "mcp", "label": "MCP server issues", "count": mcpSummary.NeedsReview, "route": "/assets?kind=mcp", "description": "MCP servers with broken paths, drift, or configuration issues."},
				{"kind": "hook", "label": "Hooks need cleanup", "count": hooksSummary.NeedsReview, "route": "/hooks", "description": "Zombie or broken hooks detected in local AI tool configs."},
				{"kind": "rule", "label": "Rules need sync", "count": rulesSummary.NeedsReview, "route": "/rules", "description": "AI tool rule targets drifted or containing unmanaged blocks."},
				{"kind": "plugin", "label": "Plugins need attention", "count": pluginsSummary.NeedsReview, "route": "/plugins", "description": "Installed plugins with available updates or health issues."},
				{"kind": "tool", "label": "AI tools updatable", "count": updatableTools, "route": "/tools", "description": "Local AI tools with newer versions available."},
			},
			"harnesses":     harnesses,
			"serviceStatus": serviceStatus,
		})
	}
}

func ruleHasActiveTarget(rule apprules.RuleItem) bool {
	if rule.Targets == nil {
		return true
	}
	for _, enabled := range rule.Targets {
		if enabled {
			return true
		}
	}
	return false
}

func resolveServiceEndpoint(listenAddr, reqHost string) (string, int) {
	raw := strings.TrimSpace(listenAddr)
	if raw == "" {
		raw = strings.TrimSpace(reqHost)
	}
	if raw == "" {
		return "", 0
	}
	port := 0
	if _, portStr, err := net.SplitHostPort(raw); err == nil {
		if parsed, convErr := strconv.Atoi(portStr); convErr == nil && parsed > 0 {
			port = parsed
		}
	}
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return raw, port
	}
	return "http://" + raw, port
}

func snapshotSkillCount(snapshot appskills.ScanSnapshot) int {
	count := 0
	for _, group := range snapshot.SourceGroups {
		count += len(group.Skills)
	}
	return count
}

func staticHandler(frontendDist string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": map[string]string{"code": "not_found", "message": "unknown api path"}})
			return
		}
		if frontendDist == "" {
			writeMissingFrontend(w)
			return
		}
		root, err := filepath.Abs(frontendDist)
		if err != nil {
			writeMissingFrontend(w)
			return
		}
		path := filepath.Join(root, filepath.Clean(r.URL.Path))
		if info, err := os.Stat(path); err == nil && !info.IsDir() && strings.HasPrefix(path, root) {
			http.ServeFile(w, r, path)
			return
		}
		index := filepath.Join(root, "index.html")
		if _, err := os.Stat(index); err == nil {
			http.ServeFile(w, r, index)
			return
		}
		writeMissingFrontend(w)
	}
}

func writeMissingFrontend(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("<!doctype html><title>skill-king</title><h1>skill-king</h1><p>Frontend build missing. Run npm run build --prefix frontend.</p>"))
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func recoverJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": map[string]string{"code": "internal_error", "message": "internal server error"}})
			}
		}()
		next.ServeHTTP(w, r)
	})
}
