// REQ-012: MCP Server 6 端统一纳管、全链路脱敏、外部只读保护与 Plan/Apply/回滚领域模型
package mcp

import (
	"errors"
	"slices"

	"github.com/oliver556/skill-king/internal/domain"
)

const (
	HarnessCodex       = "codex"
	HarnessAntigravity = "antigravity"
	HarnessClaude      = "claude"
	HarnessCursor      = "cursor"
	HarnessOpenCode    = "opencode"
	HarnessGemini      = "gemini"
)

var AllHarnesses = []string{
	HarnessCodex,
	HarnessAntigravity,
	HarnessClaude,
	HarnessCursor,
	HarnessOpenCode,
	HarnessGemini,
}

func IsValidHarness(h string) bool {
	return slices.Contains(AllHarnesses, h)
}

const (
	ManagementObserved         = "observed"
	ManagementManaged          = "managed"
	ManagementDrifted          = "drifted"
	ManagementDisabled         = "disabled"
	ManagementExternalReadonly = "external_readonly"
)

const (
	OwnershipPortable          = "portable"
	OwnershipPluginComponent   = "plugin_component"
	OwnershipBuiltinRuntime    = "builtin_runtime"
	OwnershipExternalEphemeral = "external_ephemeral"
)

const (
	BindingSynced           = "synced"
	BindingDrifted          = "drifted"
	BindingUnmanaged        = "unmanaged"
	BindingDisabled         = "disabled"
	BindingBrokenPath       = "broken_path"
	BindingReadonlyExternal = "readonly_external"
)

const (
	HealthHealthy     = "healthy"
	HealthBrokenPath  = "broken_path"
	HealthDrift       = "drift"
	HealthProbeFailed = "probe_failed"
)

var (
	ErrServerNotFound    = errors.New("mcp server not found")
	ErrExternalReadonly  = errors.New("mcp server is external readonly")
	ErrAdoptConflict     = errors.New("mcp server has conflicting definitions across harnesses")
	ErrNotManaged        = errors.New("mcp server must be adopted before cross-harness binding")
	ErrInvalidRequest    = errors.New("invalid mcp request")
	ErrBackupRequired    = errors.New("backup is mandatory and cannot be skipped")
	ErrOpenCodeJSONC     = errors.New("opencode jsonc migration required")
	ErrPlanUnavailable   = errors.New("mcp plan store is unavailable")
	ErrPlanNotPending    = errors.New("mcp plan is not in draft status")
	ErrPlanExpired       = errors.New("mcp plan expired")
	ErrPlanCannotApply   = errors.New("mcp plan has blocking conflicts and cannot be applied")
	ErrPlanHashMismatch  = errors.New("mcp plan integrity hash mismatch")
	ErrStaleConfig       = errors.New("mcp target configuration changed externally since plan creation")
	ErrInvalidHostConfig = errors.New("host mcp configuration file is invalid")
	ErrMissingSecret     = errors.New("referenced mcp secret is missing from local vault")
)

type MCPIssue struct {
	Harness          string `json:"harness"`
	ConfigPath       string `json:"configPath"`
	Reason           string `json:"reason"`
	CurrentCommand   string `json:"currentCommand,omitempty"`
	SuggestedCommand string `json:"suggestedCommand,omitempty"`
}

type MCPRedactionSummary struct {
	EnvCount    int  `json:"envCount"`
	ArgCount    int  `json:"argCount"`
	HeaderCount int  `json:"headerCount"`
	URLRedacted bool `json:"urlRedacted"`
}

type MCPVariantSnapshot struct {
	Harness       string            `json:"harness"`
	ConfigPath    string            `json:"configPath"`
	Transport     string            `json:"transport"`
	Command       string            `json:"command,omitempty"`
	Args          []string          `json:"args,omitempty"`
	URL           string            `json:"url,omitempty"`
	MaskedEnv     map[string]string `json:"maskedEnv,omitempty"`
	MaskedHeaders map[string]string `json:"maskedHeaders,omitempty"`
	BindingState  string            `json:"bindingState"`
	Fingerprint   string            `json:"fingerprint"`
	DiffSummary   string            `json:"diffSummary,omitempty"`
}

type MCPServerItem struct {
	ID               string                        `json:"id"`
	Name             string                        `json:"name"`
	Transport        string                        `json:"transport"` // "stdio" | "http"
	Command          string                        `json:"command,omitempty"`
	Args             []string                      `json:"args,omitempty"`
	URL              string                        `json:"url,omitempty"`
	Cwd              string                        `json:"cwd,omitempty"`
	TimeoutMs        int                           `json:"timeoutMs,omitempty"`
	SourceType       string                        `json:"sourceType"`
	SourceLabel      string                        `json:"sourceLabel"`
	SourceDetail     string                        `json:"sourceDetail,omitempty"`
	Adopted          bool                          `json:"adopted"`
	ManagementState  string                        `json:"managementState"`
	OwnershipClass   string                        `json:"ownershipClass"`
	ReadonlyReason   string                        `json:"readonlyReason,omitempty"`
	OriginPluginID   string                        `json:"originPluginId,omitempty"`
	OriginHarness    string                        `json:"originHarness,omitempty"`
	ContentHash      string                        `json:"contentHash,omitempty"`
	ConfigPaths      map[string]string             `json:"configPaths,omitempty"`
	MaskedEnv        map[string]string             `json:"maskedEnv,omitempty"`
	MaskedHeaders    map[string]string             `json:"maskedHeaders,omitempty"`
	SecretRefs       []string                      `json:"secretRefs,omitempty"`
	RedactionSummary *MCPRedactionSummary          `json:"redactionSummary,omitempty"`
	Bindings         map[string]bool               `json:"bindings"`
	HarnessStates    map[string]string             `json:"harnessStates"`
	Variants         map[string]MCPVariantSnapshot `json:"variants,omitempty"`
	Health           string                        `json:"health"` // "healthy" | "broken_path" | "drift" | "probe_failed"
	HealthNote       string                        `json:"healthNote"`
	Issues           []MCPIssue                    `json:"issues"`
	LastProbe        *MCPProbeResult               `json:"lastProbe,omitempty"`
}

type MCPSummary struct {
	Total    int `json:"total"`
	Healthy  int `json:"healthy"`
	Issues   int `json:"issues"`
	Managed  int `json:"managed"`
	Observed int `json:"observed"`
	Drifted  int `json:"drifted"`
	Readonly int `json:"readonly"`
}

type MCPListResponse struct {
	Servers []MCPServerItem `json:"servers"`
	Summary MCPSummary      `json:"summary"`
}

type UpsertServerRequest struct {
	Name      string            `json:"name"`
	Transport string            `json:"transport"`
	Command   string            `json:"command"`
	Args      []string          `json:"args"`
	URL       string            `json:"url"`
	Cwd       string            `json:"cwd,omitempty"`
	TimeoutMs int               `json:"timeoutMs,omitempty"`
	Env       map[string]string `json:"env"`
	Headers   map[string]string `json:"headers,omitempty"`
	Targets   map[string]bool   `json:"targets"`
}

type AdoptPlanRequest struct {
	SourceHarness       string   `json:"sourceHarness,omitempty"`
	AlignOtherHarnesses bool     `json:"alignOtherHarnesses,omitempty"`
	BindTargets         []string `json:"bindTargets,omitempty"`
}

type BindPlanRequest struct {
	Harnesses []string `json:"harnesses"`
}

type UnbindPlanRequest struct {
	Harnesses []string `json:"harnesses"`
}

type SyncPlanRequest struct {
	Direction       string   `json:"direction"` // "push_canonical" | "pull_harness"
	SourceHarness   string   `json:"sourceHarness,omitempty"`
	TargetHarnesses []string `json:"targetHarnesses,omitempty"`
}

type FixPlanRequest struct {
	Harness string `json:"harness,omitempty"`
}

type DeletePlanRequest struct {
	Scope     string   `json:"scope,omitempty"` // "bindings_only" | "all"
	Harnesses []string `json:"harnesses,omitempty"`
}

type ApplyResult struct {
	Operation domain.Operation `json:"operation"`
	Snapshot  MCPListResponse  `json:"snapshot"`
}
