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
	"strings"
	"time"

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
	handler := newRouterWithAllServicesAndSystem(cfg.FrontendDist, cfg.SkillService, cfg.ToolService, cfg.ClientService, cfg.ApplicationLogs, cfg.MarketplaceService, cfg.PluginService, cfg.RulesService, cfg.MCPService, cfg.HooksService, cfg.CommandsService, cfg.SettingsService, cfg.DoctorService)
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
	return newRouterWithAllServicesAndSystem(frontendDist, service, tools, clients, logs, marketplace, plugins, rules, mcp, hooks, commands, nil, nil)
}

func newRouterWithAllServicesAndSystem(frontendDist string, service *appskills.Service, tools ToolService, clients ClientService, logs *applog.Store, marketplace MarketplaceService, plugins PluginService, rules RulesService, mcp MCPService, hooks HooksService, commands CommandsService, settings SettingsService, doctor DoctorService) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", healthHandler)
	mux.HandleFunc("GET /api/overview", overviewHandler(service, tools))
	registerSkillRoutes(mux, service, plugins)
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

func overviewHandler(service *appskills.Service, toolService ToolService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		inUse := 0
		needsReview := 0
		if service != nil {
			managed, err := service.List(appskills.ListViewManaged)
			if err != nil {
				writeAPIError(
					w,
					http.StatusInternalServerError,
					"scan_failed",
					"skill inventory could not be loaded",
					err.Error(),
				)
				return
			}
			review, err := service.List(appskills.ListViewReview)
			if err != nil {
				writeAPIError(
					w,
					http.StatusInternalServerError,
					"scan_failed",
					"skill inventory could not be loaded",
					err.Error(),
				)
				return
			}
			inUse = snapshotSkillCount(managed)
			needsReview = snapshotSkillCount(review)
		}

		harnessRoots := 3
		harnesses := []map[string]any{
			{"id": "codex", "label": "Codex", "enabled": true, "detected": true},
			{"id": "claude_code", "label": "Claude Code", "enabled": true, "detected": false},
			{"id": "cursor", "label": "Cursor", "enabled": true, "detected": false},
		}
		if toolService != nil {
			tools, err := toolService.List(r.Context())
			if err != nil {
				writeAPIError(w, http.StatusInternalServerError, "tool_scan_failed", "tool inventory could not be loaded", err.Error())
				return
			}
			harnessRoots = tools.Summary.Detected
			harnesses = make([]map[string]any, 0, len(tools.Tools))
			for _, tool := range tools.Tools {
				harnesses = append(harnesses, map[string]any{
					"id": string(tool.Definition.ID), "label": tool.Definition.Name, "enabled": true,
					"detected": tool.InstallState == domain.ToolInstallInstalled,
				})
			}
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"summary": map[string]any{
				"skills":        map[string]int{"total": inUse + needsReview, "inUse": inUse, "needsReview": needsReview},
				"slashCommands": map[string]int{"total": 0, "inUse": 0, "needsReview": 0},
				"mcpServers":    map[string]int{"total": 0, "inUse": 0, "needsReview": 0},
				"harnessRoots":  harnessRoots,
			},
			"queues": []map[string]any{
				{"kind": "skill", "label": "Skills need review", "count": needsReview, "route": "/assets?kind=skills&state=review", "description": "Skills waiting for review."},
				{"kind": "slash_command", "label": "Slash commands need review", "count": 0, "route": "/assets?kind=slash-commands&state=review", "description": "Prompt command review starts after Skill."},
				{"kind": "mcp", "label": "MCP servers need review", "count": 0, "route": "/assets?kind=mcp&state=review", "description": "MCP support starts after Slash command."},
			},
			"harnesses": harnesses,
		})
	}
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
