// REQ-012: MCP Server 6 端统一扫描、Canonical 主库存融合、全链路脱敏、外部只读锁与 Plan/Apply 入口
package mcp

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/oliver556/skill-king/internal/platform"
	"github.com/oliver556/skill-king/internal/store"
)

type ServiceOptions struct {
	HomeDir         string
	DataDir         string
	PlanStore       *store.PlanStore
	BackupStore     *store.BackupStore
	AuditStore      *store.AuditStore
	ApplyLock       *store.ApplyLock
	LookPath        func(string) (string, error)
	Now             func() time.Time
	PluginOwnership func(serverName string) string
	ProbeHTTPClient *http.Client
}

type Service struct {
	mu              sync.Mutex
	homeDir         string
	dataDir         string
	planStore       *store.PlanStore
	backupStore     *store.BackupStore
	auditStore      *store.AuditStore
	applyLock       *store.ApplyLock
	look            func(string) (string, error)
	now             func() time.Time
	pluginOwnership func(string) string
	probeHTTPClient *http.Client
	probeLocksMu    sync.Mutex
	probeLocks      map[string]*sync.Mutex
	lastProbes      map[string]MCPProbeResult
}

func NewService(homeDir, dataDir string) *Service {
	return NewServiceWithOptions(ServiceOptions{
		HomeDir: homeDir,
		DataDir: dataDir,
	})
}

func NewServiceWithOptions(opts ServiceOptions) *Service {
	homeDir := opts.HomeDir
	if homeDir == "" {
		homeDir, _ = os.UserHomeDir()
	}
	dataDir := opts.DataDir
	planStore := opts.PlanStore
	if planStore == nil && dataDir != "" {
		planStore = store.NewPlanStore(filepath.Join(dataDir, "manifests", "plans"))
	}
	backupStore := opts.BackupStore
	if backupStore == nil && dataDir != "" {
		allowedRoots := []string{filepath.Join(dataDir, "shared", "mcp")}
		backupStore = store.NewBackupStoreWithAllowedFiles(
			filepath.Join(dataDir, "backups"),
			allowedRoots,
			platform.MCPAllowedConfigFiles(homeDir),
		)
	}
	applyLock := opts.ApplyLock
	if applyLock == nil && dataDir != "" {
		applyLock = store.NewApplyLock(filepath.Join(dataDir, "runtime", "apply.lock"))
	}
	look := opts.LookPath
	if look == nil {
		look = exec.LookPath
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	return &Service{
		homeDir:         homeDir,
		dataDir:         dataDir,
		planStore:       planStore,
		backupStore:     backupStore,
		auditStore:      opts.AuditStore,
		applyLock:       applyLock,
		look:            look,
		now:             nowFn,
		pluginOwnership: opts.PluginOwnership,
		probeHTTPClient: opts.ProbeHTTPClient,
		probeLocks:      map[string]*sync.Mutex{},
		lastProbes:      map[string]MCPProbeResult{},
	}
}

func (s *Service) registryFilePath() string {
	return filepath.Join(s.dataDir, "shared", "mcp", "mcp_registry.json")
}

type aggregatedServer struct {
	name           string
	canonical      *CanonicalServer
	rawByHarness   map[string]rawEntry
	verdict        ReadonlyVerdict
	originPluginID string
}

func (a *aggregatedServer) activeHarnesses() []string {
	out := make([]string, 0, len(a.rawByHarness))
	for _, h := range AllHarnesses {
		if e, ok := a.rawByHarness[h]; ok && !e.Disabled {
			out = append(out, h)
		}
	}
	return out
}

type collectedState struct {
	registry     RegistryFile
	registryHash string
	vault        SecretVaultFile
	vaultOK      bool
	byName       map[string]*aggregatedServer
	order        []string
}

func (s *Service) collectStateLocked() (collectedState, error) {
	reg, regHash, err := LoadRegistry(s.registryFilePath())
	if err != nil {
		return collectedState{}, err
	}
	vault, vaultOK, _ := LoadSecretVault(s.secretVaultPath())
	entries, _ := scanAllHarnesses(s.homeDir)

	byName := map[string]*aggregatedServer{}
	ensureAgg := func(name string) *aggregatedServer {
		agg, ok := byName[name]
		if !ok {
			agg = &aggregatedServer{
				name:         name,
				rawByHarness: map[string]rawEntry{},
			}
			byName[name] = agg
		}
		return agg
	}

	for i := range reg.Servers {
		srv := reg.Servers[i]
		agg := ensureAgg(srv.ID)
		copySrv := srv
		agg.canonical = &copySrv
	}
	for _, e := range entries {
		agg := ensureAgg(e.Name)
		agg.rawByHarness[e.Harness] = e
	}

	order := make([]string, 0, len(byName))
	for name, agg := range byName {
		order = append(order, name)
		var allEntries []rawEntry
		for _, h := range AllHarnesses {
			if e, ok := agg.rawByHarness[h]; ok {
				allEntries = append(allEntries, e)
			}
		}
		originPlugin := ""
		if s.pluginOwnership != nil {
			originPlugin = s.pluginOwnership(name)
		}
		agg.originPluginID = originPlugin
		agg.verdict = EvaluateReadonlyGuard(name, allEntries, originPlugin)
	}
	sort.Strings(order)

	return collectedState{
		registry:     reg,
		registryHash: regHash,
		vault:        vault,
		vaultOK:      vaultOK,
		byName:       byName,
		order:        order,
	}, nil
}

func (s *Service) List(_ context.Context) (MCPListResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.listLocked()
}

func (s *Service) Scan(_ context.Context) (MCPListResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.listLocked()
}

func (s *Service) Get(_ context.Context, serverID string) (MCPServerItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.listLocked()
	if err != nil {
		return MCPServerItem{}, err
	}
	for _, srv := range res.Servers {
		if srv.ID == serverID {
			return srv, nil
		}
	}
	return MCPServerItem{}, fmt.Errorf("%w: %s", ErrServerNotFound, serverID)
}

func (s *Service) listLocked() (MCPListResponse, error) {
	state, err := s.collectStateLocked()
	if err != nil {
		return MCPListResponse{}, err
	}

	servers := make([]MCPServerItem, 0, len(state.order))
	summary := MCPSummary{}

	for _, name := range state.order {
		agg := state.byName[name]
		item := s.buildServerItemLocked(agg, state.vault, state.vaultOK)
		summary.Total++
		switch item.Health {
		case HealthHealthy:
			summary.Healthy++
		default:
			summary.Issues++
		}
		switch item.ManagementState {
		case ManagementManaged, ManagementDisabled:
			summary.Managed++
		case ManagementObserved:
			summary.Observed++
		case ManagementDrifted:
			summary.Drifted++
		case ManagementExternalReadonly:
			summary.Readonly++
		}
		servers = append(servers, item)
	}

	return MCPListResponse{
		Servers: servers,
		Summary: summary,
	}, nil
}

func (s *Service) buildServerItemLocked(agg *aggregatedServer, vault SecretVaultFile, vaultOK bool) MCPServerItem {
	// Determine primary definition for top-level display (canonical if managed, otherwise first active harness).
	var primaryDef ServerDefinition
	var primaryRawForSource rawEntry
	hasPrimary := false

	if agg.canonical != nil {
		primaryDef = agg.canonical.Definition()
		primaryRawForSource = rawEntry{
			Name:      agg.name,
			Transport: primaryDef.Transport,
			Command:   primaryDef.Command,
			Args:      primaryDef.Args,
			URL:       primaryDef.URL,
		}
		hasPrimary = true
	}
	for _, h := range AllHarnesses {
		e, ok := agg.rawByHarness[h]
		if !ok {
			continue
		}
		if !hasPrimary {
			primaryDef = e.Definition()
			primaryRawForSource = e
			hasPrimary = true
		}
		break
	}

	redactedArgs, argRedactCount := RedactArgs(primaryDef.Args)
	redactedURL, urlRedacted := RedactURL(primaryDef.URL)
	maskedEnv, envRedactCount := RedactEnv(primaryDef.Env)
	maskedHeaders, headerRedactCount := RedactHeaders(primaryDef.Headers)

	// Merge env & header keys across observed harnesses so maskedEnv reflects all configured keys.
	mergedEnv := cloneStringMap(primaryDef.Env)
	mergedHeaders := cloneStringMap(primaryDef.Headers)
	for _, h := range AllHarnesses {
		e, ok := agg.rawByHarness[h]
		if !ok {
			continue
		}
		for k, v := range e.Env {
			if mergedEnv == nil {
				mergedEnv = map[string]string{}
			}
			if _, exists := mergedEnv[k]; !exists {
				mergedEnv[k] = v
			}
		}
		for k, v := range e.Headers {
			if mergedHeaders == nil {
				mergedHeaders = map[string]string{}
			}
			if _, exists := mergedHeaders[k]; !exists {
				mergedHeaders[k] = v
			}
		}
	}
	if len(mergedEnv) > 0 {
		maskedEnv, envRedactCount = RedactEnv(mergedEnv)
	}
	if len(mergedHeaders) > 0 {
		maskedHeaders, headerRedactCount = RedactHeaders(mergedHeaders)
	}

	var redactionSummary *MCPRedactionSummary
	if envRedactCount > 0 || argRedactCount > 0 || headerRedactCount > 0 || urlRedacted {
		redactionSummary = &MCPRedactionSummary{
			EnvCount:    envRedactCount,
			ArgCount:    argRedactCount,
			HeaderCount: headerRedactCount,
			URLRedacted: urlRedacted,
		}
	}

	canonicalFP := ""
	resolvedCanonicalFP := ""
	if agg.canonical != nil {
		cDef := agg.canonical.Definition()
		canonicalFP = ComputeCanonicalFingerprint(cDef)
		if vaultOK && len(ExtractSecretRefs(cDef)) > 0 {
			if resolvedDef, missing := ResolveServerDefinitionSecrets(cDef, vault); len(missing) == 0 {
				resolvedCanonicalFP = ComputeCanonicalFingerprint(resolvedDef)
			}
		}
	}

	configPaths := map[string]string{}
	bindings := map[string]bool{}
	harnessStates := map[string]string{}
	variants := map[string]MCPVariantSnapshot{}
	issues := []MCPIssue{}

	hasBrokenPath := false
	hasDriftedHarness := false
	activeCount := 0
	observedFingerprints := map[string]struct{}{}

	for _, h := range AllHarnesses {
		e, present := agg.rawByHarness[h]
		if !present {
			bindings[h] = false
			if agg.verdict.Readonly {
				harnessStates[h] = BindingDisabled
			} else if agg.canonical != nil && agg.canonical.Bindings[h] {
				harnessStates[h] = BindingDrifted
				hasDriftedHarness = true
			} else {
				harnessStates[h] = BindingDisabled
			}
			continue
		}

		configPaths[h] = e.ConfigPath
		isActive := !e.Disabled
		bindings[h] = isActive
		if isActive {
			activeCount++
		}

		var issue *MCPIssue
		if isActive {
			issue = s.checkEntryHealth(e)
		}
		if issue != nil {
			issues = append(issues, *issue)
			hasBrokenPath = true
		}
		if e.FromJSONC {
			issues = append(issues, MCPIssue{
				Harness:    HarnessOpenCode,
				ConfigPath: e.ConfigPath,
				Reason:     fmt.Sprintf("检测到 OpenCode 使用带注释的 opencode.jsonc，为避免破坏注释请先迁移至 %s 后再进行同步", HarnessConfigPath(s.homeDir, HarnessOpenCode)),
			})
		}

		vDef := e.Definition()
		vFP := ComputeCanonicalFingerprint(vDef)
		if isActive {
			observedFingerprints[vFP] = struct{}{}
		}

		var bState string
		var diffSummary string
		switch {
		case agg.verdict.Readonly:
			bState = BindingReadonlyExternal
		case issue != nil:
			bState = BindingBrokenPath
		case !isActive:
			bState = BindingDisabled
		case agg.canonical != nil:
			if vFP == canonicalFP || (resolvedCanonicalFP != "" && vFP == resolvedCanonicalFP) {
				bState = BindingSynced
			} else {
				bState = BindingDrifted
				hasDriftedHarness = true
				diffSummary = describeDefinitionDiff(agg.canonical.Definition(), vDef)
			}
		default:
			bState = BindingUnmanaged
		}
		harnessStates[h] = bState

		vArgs, _ := RedactArgs(vDef.Args)
		vURL, _ := RedactURL(vDef.URL)
		vEnv, _ := RedactEnv(vDef.Env)
		vHdr, _ := RedactHeaders(vDef.Headers)
		variants[h] = MCPVariantSnapshot{
			Harness:       h,
			ConfigPath:    e.ConfigPath,
			Transport:     vDef.Transport,
			Command:       vDef.Command,
			Args:          vArgs,
			URL:           vURL,
			MaskedEnv:     vEnv,
			MaskedHeaders: vHdr,
			BindingState:  bState,
			Fingerprint:   vFP,
			DiffSummary:   diffSummary,
		}
	}

	// Determine managementState
	var managementState string
	switch {
	case agg.verdict.Readonly:
		managementState = ManagementExternalReadonly
	case agg.canonical != nil:
		switch {
		case hasDriftedHarness:
			managementState = ManagementDrifted
		case activeCount == 0:
			managementState = ManagementDisabled
		default:
			managementState = ManagementManaged
		}
	default:
		if len(observedFingerprints) > 1 {
			managementState = ManagementDrifted
			hasDriftedHarness = true
			// Populate diffSummary relative to first active variant
			var refDef ServerDefinition
			refSet := false
			for _, h := range AllHarnesses {
				e, ok := agg.rawByHarness[h]
				if !ok || e.Disabled {
					continue
				}
				if !refSet {
					refDef = e.Definition()
					refSet = true
					continue
				}
				if v, ok := variants[h]; ok {
					v.DiffSummary = describeDefinitionDiff(refDef, e.Definition())
					variants[h] = v
				}
			}
		} else {
			managementState = ManagementObserved
		}
	}

	health := HealthHealthy
	healthNote := "可执行路径与配置正常"
	switch {
	case hasBrokenPath:
		health = HealthBrokenPath
		healthNote = issues[0].Reason
	case hasDriftedHarness:
		health = HealthDrift
		if agg.canonical != nil {
			healthNote = "部分客户端配置与主库存存在漂移，可选择推送覆盖或反向拉取"
		} else {
			healthNote = "多端同名配置存在差异，采纳时请显式选择主源"
		}
	case len(issues) > 0:
		healthNote = issues[0].Reason
	}

	item := MCPServerItem{
		ID:               agg.name,
		Name:             agg.name,
		Transport:        primaryDef.Transport,
		Command:          primaryDef.Command,
		Args:             redactedArgs,
		URL:              redactedURL,
		Cwd:              primaryDef.Cwd,
		TimeoutMs:        primaryDef.TimeoutMs,
		Adopted:          agg.canonical != nil,
		ManagementState:  managementState,
		OwnershipClass:   agg.verdict.OwnershipClass,
		ReadonlyReason:   agg.verdict.Reason,
		OriginPluginID:   agg.originPluginID,
		ConfigPaths:      configPaths,
		MaskedEnv:        maskedEnv,
		MaskedHeaders:    maskedHeaders,
		SecretRefs:       ExtractSecretRefs(primaryDef),
		RedactionSummary: redactionSummary,
		Bindings:         bindings,
		HarnessStates:    harnessStates,
		Variants:         variants,
		Health:           health,
		HealthNote:       healthNote,
		Issues:           issues,
	}
	if lp, ok := s.lastProbes[agg.name]; ok {
		lpCopy := lp
		item.LastProbe = &lpCopy
	}
	if agg.canonical != nil {
		item.OriginHarness = agg.canonical.OriginHarness
		item.ContentHash = agg.canonical.ContentHash
	} else {
		item.ContentHash = ComputeCanonicalFingerprint(primaryDef)
	}
	if len(item.ConfigPaths) == 0 {
		item.ConfigPaths = nil
	}
	if len(item.Variants) == 0 {
		item.Variants = nil
	}
	item.SourceType, item.SourceLabel, item.SourceDetail = inferMCPSource(&primaryRawForSource, &item)
	return item
}

// Legacy direct-write methods (kept backwards-compatible; internally route through Plan/Apply with mandatory backup & readonly guard).

func (s *Service) UpsertServer(ctx context.Context, req UpsertServerRequest) (MCPListResponse, error) {
	plan, err := s.CreateUpsertPlan(ctx, req)
	if err != nil {
		return MCPListResponse{}, err
	}
	if !plan.CanApply && len(plan.Conflicts) > 0 {
		return MCPListResponse{}, fmt.Errorf("%w: %s", ErrPlanCannotApply, plan.Conflicts[0].Message)
	}
	res, err := s.ApplyPlan(ctx, plan.ID)
	if err != nil {
		return MCPListResponse{}, err
	}
	return res.Snapshot, nil
}

func (s *Service) FixIssue(ctx context.Context, serverID, harness string) (MCPListResponse, error) {
	plan, err := s.CreateFixPlan(ctx, serverID, FixPlanRequest{Harness: harness})
	if err != nil {
		return MCPListResponse{}, err
	}
	if !plan.CanApply && len(plan.Conflicts) > 0 {
		return MCPListResponse{}, fmt.Errorf("%w: %s", ErrPlanCannotApply, plan.Conflicts[0].Message)
	}
	res, err := s.ApplyPlan(ctx, plan.ID)
	if err != nil {
		return MCPListResponse{}, err
	}
	return res.Snapshot, nil
}

// DeleteServer forbids skipBackup=true per CR-002 decision #1 (mandatory backup invariant).
func (s *Service) DeleteServer(ctx context.Context, serverID string, skipBackup bool) (MCPListResponse, error) {
	if skipBackup {
		return MCPListResponse{}, ErrBackupRequired
	}
	plan, err := s.CreateDeletePlan(ctx, serverID, DeletePlanRequest{Scope: "all"})
	if err != nil {
		return MCPListResponse{}, err
	}
	if !plan.CanApply && len(plan.Conflicts) > 0 {
		return MCPListResponse{}, fmt.Errorf("%w: %s", ErrPlanCannotApply, plan.Conflicts[0].Message)
	}
	res, err := s.ApplyPlan(ctx, plan.ID)
	if err != nil {
		return MCPListResponse{}, err
	}
	return res.Snapshot, nil
}

var (
	appBundleRe  = regexp.MustCompile(`/Applications/([^/]+\.app)`)
	localShareRe = regexp.MustCompile(`/\.local/share/([^/]+)`)
	agyPluginRe  = regexp.MustCompile(`/\.gemini/config/plugins/([^/]+)`)
)

func inferMCPSource(raw *rawEntry, it *MCPServerItem) (string, string, string) {
	combined := raw.Command + " " + strings.Join(raw.Args, " ")

	if it.OriginPluginID != "" {
		return "plugin", "插件 · " + it.OriginPluginID, fmt.Sprintf("由插件 %s 托管的 MCP 组件", it.OriginPluginID)
	}

	if it.Transport == "http" || (raw.Command == "" && raw.URL != "") {
		host := it.URL
		if idx := strings.Index(host, "://"); idx >= 0 {
			host = host[idx+3:]
		}
		if slash := strings.Index(host, "/"); slash >= 0 {
			host = host[:slash]
		}
		if at := strings.LastIndex(host, "@"); at >= 0 {
			host = host[at+1:]
		}
		if host == "" {
			host = "HTTP"
		}
		return "remote", "远程服务 · " + host, "通过 HTTP/SSE 接入的远程 MCP 服务"
	}

	if m := appBundleRe.FindStringSubmatch(combined); len(m) >= 2 {
		appName := m[1]
		lower := strings.ToLower(appName)
		switch {
		case strings.Contains(lower, "chatgpt") || strings.Contains(lower, "codex"):
			return "builtin", "内置 · Codex / ChatGPT", fmt.Sprintf("来自 /Applications/%s（Codex 桌面端内置运行时）", appName)
		case strings.Contains(lower, "claude") || strings.Contains(lower, "cursor") || strings.Contains(lower, "antigravity") || strings.Contains(lower, "opencode"):
			base := strings.TrimSuffix(appName, ".app")
			return "builtin", "内置 · " + base, fmt.Sprintf("来自 /Applications/%s 客户端内置组件", appName)
		default:
			return "external_app", "外部应用 · " + appName, fmt.Sprintf("由外部桌面应用 /Applications/%s 自动注入", appName)
		}
	}

	if strings.Contains(combined, "/.npm/_npx/") {
		return "npx_cache", "npx 临时缓存", "指向 npx 临时缓存目录，缓存清理后易失效，建议改用全局命令"
	}

	if m := agyPluginRe.FindStringSubmatch(combined); len(m) >= 2 {
		return "local_tool", "插件 · " + m[1], fmt.Sprintf("来自 Antigravity 插件 %s", m[1])
	}

	if m := localShareRe.FindStringSubmatch(combined); len(m) >= 2 {
		return "local_tool", "本地工具 · " + m[1], fmt.Sprintf("来自本地安装目录 ~/.local/share/%s", m[1])
	}

	baseCmd := filepath.Base(strings.TrimSpace(raw.Command))
	if baseCmd == "npx" || baseCmd == "uvx" || baseCmd == "bunx" {
		return "global_cli", "按需运行 · " + baseCmd, fmt.Sprintf("通过 %s 动态拉取并运行", baseCmd)
	}

	if raw.Command != "" && (!strings.Contains(raw.Command, "/") || strings.Contains(raw.Command, "/.nvm/") || strings.HasPrefix(raw.Command, "/opt/homebrew/") || strings.HasPrefix(raw.Command, "/usr/local/bin/")) {
		return "global_cli", "全局 CLI", "来自本机 PATH 全局安装的命令行工具"
	}

	return "user", "用户自定义", "手动配置的本地 MCP 服务"
}

func (s *Service) checkEntryHealth(e rawEntry) *MCPIssue {
	if e.Transport == "http" || strings.TrimSpace(e.Command) == "" {
		return nil
	}
	if filepath.IsAbs(e.Command) {
		if _, err := os.Stat(e.Command); err != nil {
			suggested := ""
			base := filepath.Base(e.Command)
			if _, lookErr := s.look(base); lookErr == nil {
				suggested = base
			}
			return &MCPIssue{
				Harness:          e.Harness,
				ConfigPath:       e.ConfigPath,
				Reason:           fmt.Sprintf("%s 中指向的可执行路径不存在：%s", e.Harness, e.Command),
				CurrentCommand:   e.Command,
				SuggestedCommand: suggested,
			}
		}
		return nil
	}
	if _, err := s.look(e.Command); err != nil {
		return &MCPIssue{
			Harness:        e.Harness,
			ConfigPath:     e.ConfigPath,
			Reason:         fmt.Sprintf("%s 中命令 %q 未在 PATH 中找到", e.Harness, e.Command),
			CurrentCommand: e.Command,
		}
	}
	return nil
}

func describeDefinitionDiff(base, other ServerDefinition) string {
	var diffs []string
	if normalizeTransport(base.Transport, base.Command, base.URL) != normalizeTransport(other.Transport, other.Command, other.URL) {
		diffs = append(diffs, "transport")
	}
	if strings.TrimSpace(base.Command) != strings.TrimSpace(other.Command) {
		diffs = append(diffs, "command")
	}
	if strings.Join(base.Args, "\x00") != strings.Join(other.Args, "\x00") {
		diffs = append(diffs, "args")
	}
	if strings.TrimSpace(base.URL) != strings.TrimSpace(other.URL) {
		diffs = append(diffs, "url")
	}
	if mapDigest(base.Env) != mapDigest(other.Env) {
		diffs = append(diffs, "env")
	}
	if mapDigest(base.Headers) != mapDigest(other.Headers) {
		diffs = append(diffs, "headers")
	}
	if len(diffs) == 0 {
		return ""
	}
	return "差异字段：" + strings.Join(diffs, ", ")
}

func mapDigest(m map[string]string) string {
	if len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var sb strings.Builder
	for _, k := range keys {
		sb.WriteString(k)
		sb.WriteByte('=')
		sb.WriteString(m[k])
		sb.WriteByte('\x00')
	}
	return sb.String()
}
