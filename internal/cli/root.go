// REQ-001, REQ-002: CLI 本地服务启停、单实例复用与无头 Sidecar 入口
package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/oliver556/skill-king/internal/aitool"
	appcommands "github.com/oliver556/skill-king/internal/app/commands"
	appdoctor "github.com/oliver556/skill-king/internal/app/doctor"
	apphooks "github.com/oliver556/skill-king/internal/app/hooks"
	appmarketplace "github.com/oliver556/skill-king/internal/app/marketplace"
	appmcp "github.com/oliver556/skill-king/internal/app/mcp"
	appplugins "github.com/oliver556/skill-king/internal/app/plugins"
	apprules "github.com/oliver556/skill-king/internal/app/rules"
	appsettings "github.com/oliver556/skill-king/internal/app/settings"
	appskills "github.com/oliver556/skill-king/internal/app/skills"
	apptools "github.com/oliver556/skill-king/internal/app/tools"
	"github.com/oliver556/skill-king/internal/applog"
	"github.com/oliver556/skill-king/internal/clientinventory"
	"github.com/oliver556/skill-king/internal/domain"
	"github.com/oliver556/skill-king/internal/harness"
	"github.com/oliver556/skill-king/internal/httpserver"
	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/pluginadapter"
	appruntime "github.com/oliver556/skill-king/internal/runtime"
	"github.com/oliver556/skill-king/internal/store"
	"github.com/oliver556/skill-king/internal/version"
	"github.com/spf13/cobra"
)

type options struct {
	host           string
	port           int
	frontendDist   string
	openBrowser    bool
	headless       bool
	authTokenStdin bool
	listenAndServe func(context.Context, httpserver.Config) error
}

func Execute() error {
	opts := defaultOptions()
	root := &cobra.Command{
		Use:           "skill-king",
		Short:         "Launch and manage the local skill-king app.",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.Version = version.Version
	root.PersistentFlags().StringVar(&opts.host, "host", opts.host, "server host")
	root.PersistentFlags().IntVar(&opts.port, "port", opts.port, "server port")
	root.PersistentFlags().StringVar(&opts.frontendDist, "frontend-dist", "", "frontend dist directory")
	root.PersistentFlags().BoolVar(&opts.openBrowser, "open-browser", opts.openBrowser, "open browser after start")
	root.AddCommand(serveCommand(&opts), startCommand(&opts), stopCommand(&opts), statusCommand(&opts), doctorCommand(&opts))
	return root.Execute()
}

func defaultOptions() options {
	return options{host: "127.0.0.1", port: 8001, openBrowser: true}
}

func serveCommand(opts *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run the app server in the foreground.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, cancel := context.WithCancel(cmd.Context())
			defer cancel()

			var authToken string
			if opts.authTokenStdin {
				reader := bufio.NewReader(os.Stdin)
				line, err := reader.ReadString('\n')
				if err != nil && len(line) == 0 {
					return fmt.Errorf("read auth token from stdin: %w", err)
				}
				authToken = strings.TrimSpace(line)
				if authToken == "" {
					return fmt.Errorf("auth token from stdin cannot be empty")
				}
				// Exit gracefully if parent sidecar process closes stdin pipe.
				go func() {
					_, _ = io.Copy(io.Discard, reader)
					cancel()
				}()
			}

			paths, err := platform.ResolvePaths(opts.frontendDist)
			if err != nil {
				return err
			}
			applicationLogs, err := applog.NewStore(paths.LogFile)
			if err != nil {
				return err
			}
			applicationLogs.Log("info", "startup", "Skill King server is starting")
			marketplaceClient := &http.Client{Timeout: 20 * time.Second}
			marketplaceCatalog := appmarketplace.NewSkillsShAdapter(marketplaceClient, os.Getenv("SKILL_KING_SKILLS_SH_BASE_URL"))
			marketplaceResolver := appmarketplace.NewGitHubResolver(marketplaceClient, appmarketplace.GitHubResolverOptions{
				APIBaseURL: os.Getenv("SKILL_KING_GITHUB_API_BASE_URL"), RepositoryCacheDir: filepath.Join(paths.MarketplaceCacheDir, "repos"),
			})
			catalogMatcher := appmarketplace.NewVerifiedCatalogMatcher(
				marketplaceCatalog,
				marketplaceResolver,
				filepath.Join(paths.MarketplaceCacheDir, "provenance-staging"),
			)
			skillService, closeService, err := newSkillService(paths, catalogMatcher)
			if err != nil {
				return err
			}
			defer closeService()
			toolRunner := appruntime.CommandRunner{}
			pluginService, closePluginService, err := newPluginService(paths, toolRunner)
			if err != nil {
				return err
			}
			defer closePluginService()
			toolDB, err := store.OpenSQLite(paths.DatabaseFile)
			if err != nil {
				return err
			}
			defer toolDB.Close()
			toolStore, err := store.NewToolStore(toolDB)
			if err != nil {
				return err
			}
			toolService, err := apptools.NewServiceWithStore(aitool.NewRegistry(aitool.Dependencies{Runner: toolRunner}), toolRunner, toolStore)
			if err != nil {
				return err
			}
			toolService.SetAssetCountsProvider(apptools.NewSkillAssetCountsProvider(skillService))
			clientService := clientinventory.NewService(clientinventory.Dependencies{})
			marketplaceService := appmarketplace.NewServiceWithInstall(
				marketplaceCatalog,
				marketplaceResolver,
				appmarketplace.NewCache(paths.MarketplaceCacheDir),
				appmarketplace.InstallServiceOptions{
					Paths: paths, Planner: skillService, Registry: harness.NewRegistry(),
				},
			)
			listenAndServe := opts.listenAndServe
			if listenAndServe == nil {
				listenAndServe = httpserver.ListenAndServe
			}
			var onReady func(string)
			if opts.headless {
				onReady = func(addr string) {
					host, portStr, _ := net.SplitHostPort(addr)
					portNum, _ := strconv.Atoi(portStr)
					payload, _ := json.Marshal(map[string]any{
						"host":    host,
						"port":    portNum,
						"pid":     os.Getpid(),
						"version": version.Version,
					})
					fmt.Fprintln(os.Stdout, string(payload))
				}
			}
			rulesService := apprules.NewService("", paths.DataDir)
			mcpService, closeMCPService, err := newMCPService(paths)
			if err != nil {
				return err
			}
			defer closeMCPService()
			hooksService := apphooks.NewService("", paths.DataDir)
			commandsService := appcommands.NewService("", paths.DataDir)
			settingsService, err := appsettings.NewService(appsettings.Options{
				Paths:       paths,
				ToolsBridge: toolService,
			})
			if err != nil {
				return err
			}
			doctorService := appdoctor.NewService(appdoctor.Options{
				Paths:           paths,
				HarnessSettings: settingsService,
			})
			return listenAndServe(ctx, httpserver.Config{
				Host:               opts.host,
				Port:               opts.port,
				FrontendDist:       paths.FrontendDist,
				Headless:           opts.headless,
				AuthToken:          authToken,
				OnReady:            onReady,
				SkillService:       skillService,
				ToolService:        toolService,
				ClientService:      clientService,
				ApplicationLogs:    applicationLogs,
				MarketplaceService: marketplaceService,
				PluginService:      pluginService,
				RulesService:       rulesService,
				MCPService:         mcpService,
				HooksService:       hooksService,
				CommandsService:    commandsService,
				SettingsService:    settingsService,
				DoctorService:      doctorService,
			})
		},
	}
	cmd.Flags().BoolVar(&opts.headless, "headless", false, "run as embedded sidecar and print JSON ready handshake")
	cmd.Flags().BoolVar(&opts.authTokenStdin, "auth-token-stdin", false, "read bearer auth token from stdin and exit on stdin EOF")
	return cmd
}

func newPluginService(
	paths platform.Paths,
	runner appruntime.Runner,
) (*appplugins.Service, func() error, error) {
	if err := os.MkdirAll(filepath.Dir(paths.DatabaseFile), 0o700); err != nil {
		return nil, nil, fmt.Errorf("create Plugin data directory: %w", err)
	}
	db, err := store.OpenSQLite(paths.DatabaseFile)
	if err != nil {
		return nil, nil, err
	}
	audit, err := store.NewAuditStore(db)
	if err != nil {
		_ = db.Close()
		return nil, nil, err
	}
	codexHome := os.Getenv("CODEX_HOME")
	if codexHome == "" {
		codexHome = filepath.Join(paths.HomeDir, ".codex")
	}
	service := appplugins.NewService(appplugins.ServiceOptions{
		Adapter: pluginadapter.NewCodex(pluginadapter.CodexOptions{
			Runner: runner, Executable: "codex", CodexHome: codexHome,
		}),
		Plans: store.NewPlanStore(paths.PlanDir),
		Audit: audit,
	})
	return service, db.Close, nil
}

func newMCPService(paths platform.Paths) (*appmcp.Service, func() error, error) {
	if err := os.MkdirAll(filepath.Dir(paths.DatabaseFile), 0o700); err != nil {
		return nil, nil, fmt.Errorf("create MCP data directory: %w", err)
	}
	db, err := store.OpenSQLite(paths.DatabaseFile)
	if err != nil {
		return nil, nil, err
	}
	auditStore, err := store.NewAuditStore(db)
	if err != nil {
		_ = db.Close()
		return nil, nil, err
	}
	allowedRoots := []string{paths.SharedMCPDir}
	if paths.SharedMCPDir == "" {
		allowedRoots = []string{filepath.Join(paths.DataDir, "shared", "mcp")}
	}
	service := appmcp.NewServiceWithOptions(appmcp.ServiceOptions{
		HomeDir:   paths.HomeDir,
		DataDir:   paths.DataDir,
		PlanStore: store.NewPlanStore(paths.PlanDir),
		BackupStore: store.NewBackupStoreWithAllowedFiles(
			paths.BackupDir,
			allowedRoots,
			platform.MCPAllowedConfigFiles(paths.HomeDir),
		),
		AuditStore: auditStore,
		ApplyLock:  store.NewApplyLock(filepath.Join(paths.DataDir, "runtime", "apply.lock")),
	})
	return service, db.Close, nil
}

type planExecutorFunc func(context.Context, string) (appskills.PlanApplyResult, error)

func (apply planExecutorFunc) Apply(ctx context.Context, planID string) (appskills.PlanApplyResult, error) {
	return apply(ctx, planID)
}

func newSkillService(paths platform.Paths, catalogMatchers ...appskills.CatalogMatcher) (*appskills.Service, func() error, error) {
	if err := os.MkdirAll(filepath.Dir(paths.DatabaseFile), 0o700); err != nil {
		return nil, nil, fmt.Errorf("create data directory: %w", err)
	}
	db, err := store.OpenSQLite(paths.DatabaseFile)
	if err != nil {
		return nil, nil, err
	}
	auditStore, err := store.NewAuditStore(db)
	if err != nil {
		_ = db.Close()
		return nil, nil, err
	}

	planStore := store.NewPlanStore(paths.PlanDir)
	var service *appskills.Service
	executor := planExecutorFunc(func(ctx context.Context, planID string) (appskills.PlanApplyResult, error) {
		plan, err := planStore.Load(planID)
		if err != nil {
			return appskills.PlanApplyResult{}, err
		}
		project, err := planProjectContext(plan)
		if err != nil {
			return appskills.PlanApplyResult{}, err
		}
		registry := harness.NewRegistry()
		apply := appskills.NewApplyExecutor(appskills.ApplyOptions{
			Paths:       paths,
			Project:     project,
			Registry:    registry,
			PlanStore:   planStore,
			BackupStore: store.NewBackupStoreWithAllowedFiles(
				paths.BackupDir,
				applyAllowedRoots(paths, project, registry),
				platform.MCPAllowedConfigFiles(paths.HomeDir),
			),
			AuditStore:  auditStore,
			Lock:        store.NewApplyLock(filepath.Join(paths.DataDir, "runtime", "apply.lock")),
			Rescan: func(context.Context) (appskills.ScanSnapshot, error) {
				return service.Scan(project)
			},
		})
		return apply.Apply(ctx, planID)
	})
	var catalogMatcher appskills.CatalogMatcher
	if len(catalogMatchers) != 0 {
		catalogMatcher = catalogMatchers[0]
	}
	service = appskills.NewServiceWithOptions(paths, appskills.ServiceOptions{
		PlanStore:      planStore,
		AuditStore:     auditStore,
		Executor:       executor,
		CatalogMatcher: catalogMatcher,
	})
	return service, db.Close, nil
}

func planProjectContext(plan domain.Plan) (*platform.ProjectContext, error) {
	if plan.ProjectContext == nil {
		return nil, nil
	}
	project, err := platform.NewProjectContext(
		plan.ProjectContext.RepoRoot,
		plan.ProjectContext.CWD,
	)
	if err != nil {
		return nil, fmt.Errorf("invalid Plan project context: %w", err)
	}
	return &project, nil
}

func applyAllowedRoots(
	paths platform.Paths,
	project *platform.ProjectContext,
	registry harness.Registry,
) []string {
	roots := []string{paths.SharedSkillsDir, paths.ManifestDir}
	seen := map[string]struct{}{
		filepath.Clean(paths.SharedSkillsDir): {},
		filepath.Clean(paths.ManifestDir):     {},
	}
	if paths.SkillSnapshotsDir != "" {
		cleaned := filepath.Clean(paths.SkillSnapshotsDir)
		seen[cleaned] = struct{}{}
		roots = append(roots, cleaned)
	}
	if paths.SharedMCPDir != "" {
		cleaned := filepath.Clean(paths.SharedMCPDir)
		if _, exists := seen[cleaned]; !exists {
			seen[cleaned] = struct{}{}
			roots = append(roots, cleaned)
		}
	}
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
			cleaned := filepath.Clean(root.Path)
			if _, exists := seen[cleaned]; exists {
				continue
			}
			seen[cleaned] = struct{}{}
			roots = append(roots, cleaned)
		}
	}
	return roots
}

func startCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "Launch one managed background app instance.",
		RunE: func(_ *cobra.Command, _ []string) error {
			paths, err := platform.ResolvePaths(opts.frontendDist)
			if err != nil {
				return err
			}
			if state, ok, err := appruntime.LoadState(paths.RuntimeFile); err != nil {
				return err
			} else if ok && appruntime.IsProcessRunning(state.PID) {
				fmt.Printf("skill-king is already running at %s (pid %d)\n", state.BaseURL, state.PID)
				if opts.openBrowser {
					appruntime.OpenBrowser(state.BaseURL)
				}
				return nil
			}
			port, err := appruntime.ChoosePort(opts.host, opts.port)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(paths.LogFile), 0o755); err != nil {
				return err
			}
			logFile, err := os.OpenFile(paths.LogFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
			if err != nil {
				return err
			}
			defer logFile.Close()
			exe, err := os.Executable()
			if err != nil {
				return err
			}
			args := []string{"serve", "--host", opts.host, "--port", fmt.Sprint(port), "--frontend-dist", paths.FrontendDist, "--open-browser=false"}
			process := exec.Command(exe, args...)
			process.Stdout = logFile
			process.Stderr = logFile
			if err := process.Start(); err != nil {
				return err
			}
			baseURL := fmt.Sprintf("http://%s:%d", opts.host, port)
			if !appruntime.WaitForHealth(baseURL, 6*time.Second) {
				_ = process.Process.Kill()
				return fmt.Errorf("skill-king failed to start; see log: %s", paths.LogFile)
			}
			if err := appruntime.WriteState(paths.RuntimeFile, appruntime.State{
				PID:       process.Process.Pid,
				Host:      opts.host,
				Port:      port,
				BaseURL:   baseURL,
				Version:   version.Version,
				StartedAt: time.Now(),
			}); err != nil {
				return err
			}
			fmt.Printf("skill-king started at %s (pid %d)\n", baseURL, process.Process.Pid)
			if opts.openBrowser {
				appruntime.OpenBrowser(baseURL)
			}
			return nil
		},
	}
}

func stopCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Stop the managed background app instance.",
		RunE: func(_ *cobra.Command, _ []string) error {
			paths, err := platform.ResolvePaths(opts.frontendDist)
			if err != nil {
				return err
			}
			state, ok, err := appruntime.LoadState(paths.RuntimeFile)
			if err != nil {
				return err
			}
			if !ok || !appruntime.IsProcessRunning(state.PID) {
				_ = appruntime.ClearState(paths.RuntimeFile)
				fmt.Println("skill-king is not running.")
				return nil
			}
			if err := appruntime.StopProcess(state.PID); err != nil {
				return err
			}
			_ = appruntime.ClearState(paths.RuntimeFile)
			fmt.Printf("Stopped skill-king at %s (pid %d)\n", state.BaseURL, state.PID)
			return nil
		},
	}
}

func statusCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show status for the managed background instance.",
		RunE: func(_ *cobra.Command, _ []string) error {
			paths, err := platform.ResolvePaths(opts.frontendDist)
			if err != nil {
				return err
			}
			state, ok, err := appruntime.LoadState(paths.RuntimeFile)
			if err != nil {
				return err
			}
			if !ok || !appruntime.IsProcessRunning(state.PID) {
				_ = appruntime.ClearState(paths.RuntimeFile)
				fmt.Println("skill-king is not running.")
				return nil
			}
			resp, err := http.Get(state.BaseURL + "/api/health")
			if err == nil {
				_ = resp.Body.Close()
			}
			fmt.Printf("skill-king is running at %s (pid %d)\n", state.BaseURL, state.PID)
			return nil
		},
	}
}

func doctorCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check local paths and runtime readiness.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			paths, err := platform.ResolvePaths(opts.frontendDist)
			if err != nil {
				return err
			}
			var harnessSettings appdoctor.HarnessConfigProvider
			if svc, svcErr := appsettings.NewService(appsettings.Options{Paths: paths}); svcErr == nil {
				harnessSettings = svc
			}
			doctorSvc := appdoctor.NewService(appdoctor.Options{
				Paths:           paths,
				HarnessSettings: harnessSettings,
				ServiceStatus:   "cli",
			})
			report := doctorSvc.Run(cmd.Context())
			fmt.Println("skill-king doctor")
			fmt.Printf("version: %s\n", version.Version)
			fmt.Printf("platform: %s/%s\n", report.Platform.OS, report.Platform.Arch)
			fmt.Printf("data dir: %s\n", paths.DataDir)
			fmt.Printf("runtime state: %s\n", paths.RuntimeFile)
			fmt.Printf("server log: %s\n", paths.LogFile)
			fmt.Printf("frontend dist: %s\n", paths.FrontendDist)
			fmt.Printf("summary: status=%s healthy=%d warnings=%d errors=%d\n",
				report.Summary.OverallStatus, report.Summary.Healthy, report.Summary.Warnings, report.Summary.Errors)
			for _, h := range report.Harnesses {
				fmt.Printf("harness %s: status=%s path=%s\n", h.ID, h.Status, h.AssetPath)
				if h.Remediation != "" && (h.Status == appdoctor.HarnessStatusError || h.Status == appdoctor.HarnessStatusWarning) {
					fmt.Printf("  fix: %s\n", h.Remediation)
				}
			}
			for _, st := range report.Storage {
				fmt.Printf("storage %s: status=%s path=%s\n", st.ID, st.Status, st.Path)
				if st.Remediation != "" && st.Status != appdoctor.StatusHealthy {
					fmt.Printf("  fix: %s\n", st.Remediation)
				}
			}
			fmt.Println("update: check GitHub Release, npm wrapper, or Homebrew tap manually")
			return nil
		},
	}
}

func init() {
	cobra.EnableCommandSorting = false
	context.Background()
}
