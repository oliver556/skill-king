package domain

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

type ToolID string

const (
	ToolCodex       ToolID = "codex"
	ToolClaudeCode  ToolID = "claude_code"
	ToolCursor      ToolID = "cursor"
	ToolAntigravity ToolID = "antigravity"
	ToolOpenCode    ToolID = "opencode"
	ToolOpenClaw    ToolID = "openclaw"
	ToolGeminiCLI   ToolID = "gemini_cli"
	ToolQwenCode    ToolID = "qwen_code"
	ToolWindsurf    ToolID = "windsurf"
	ToolVSCode      ToolID = "vscode"
	ToolTrae        ToolID = "trae"
	ToolKiro        ToolID = "kiro"
)

func (v ToolID) Valid() bool {
	switch v {
	case ToolCodex, ToolClaudeCode, ToolCursor, ToolAntigravity,
		ToolOpenCode, ToolOpenClaw, ToolGeminiCLI, ToolQwenCode,
		ToolWindsurf, ToolVSCode, ToolTrae, ToolKiro:
		return true
	default:
		return false
	}
}

type ToolKind string

const (
	ToolKindCLI        ToolKind = "cli"
	ToolKindDesktopApp ToolKind = "desktop_app"
)

type ToolManagementMode string

const (
	ToolManagementFull       ToolManagementMode = "full"
	ToolManagementDetectOnly ToolManagementMode = "detect_only"
)

type ToolInstallState string

const (
	ToolInstallNotDetected  ToolInstallState = "not_detected"
	ToolInstallNotInstalled ToolInstallState = "not_installed"
	ToolInstallInstalled    ToolInstallState = "installed"
)

type ToolHealthState string

const (
	ToolHealthHealthy           ToolHealthState = "healthy"
	ToolHealthPathInvalid       ToolHealthState = "path_invalid"
	ToolHealthVersionUnreadable ToolHealthState = "version_unreadable"
	ToolHealthChannelUnknown    ToolHealthState = "channel_unknown"
	ToolHealthDetectionFailed   ToolHealthState = "detection_failed"
)

type ToolUpdateState string

const (
	ToolUpdateUnknown     ToolUpdateState = "unknown"
	ToolUpdateChecking    ToolUpdateState = "checking"
	ToolUpdateUpToDate    ToolUpdateState = "up_to_date"
	ToolUpdateAvailable   ToolUpdateState = "available"
	ToolUpdateCheckFailed ToolUpdateState = "check_failed"
)

type ToolInstallChannel string

const (
	ToolChannelAuto     ToolInstallChannel = "auto"
	ToolChannelNPM      ToolInstallChannel = "npm"
	ToolChannelHomebrew ToolInstallChannel = "homebrew"
	ToolChannelUnknown  ToolInstallChannel = "unknown"
)

type ToolInstallScope string

const (
	ToolScopeUser    ToolInstallScope = "user"
	ToolScopeSystem  ToolInstallScope = "system"
	ToolScopeUnknown ToolInstallScope = "unknown"
)

type ToolAction string

const (
	ToolActionInstall   ToolAction = "install"
	ToolActionUpdate    ToolAction = "update"
	ToolActionRepair    ToolAction = "repair"
	ToolActionUninstall ToolAction = "uninstall"
)

func (v ToolAction) Valid() bool {
	return v == ToolActionInstall || v == ToolActionUpdate || v == ToolActionRepair || v == ToolActionUninstall
}

const OfficialNPMRegistry = "https://registry.npmjs.org/"

type ToolRegistryMode string

const (
	ToolRegistryOfficial ToolRegistryMode = "official"
	ToolRegistrySystem   ToolRegistryMode = "system"
	ToolRegistryCustom   ToolRegistryMode = "custom"
)

func (v ToolRegistryMode) Valid() bool {
	return v == ToolRegistryOfficial || v == ToolRegistrySystem || v == ToolRegistryCustom
}

type ToolSettings struct {
	NPMRegistryMode    ToolRegistryMode `json:"npmRegistryMode"`
	CustomNPMRegistry  string           `json:"customNpmRegistry,omitempty"`
	FallbackToOfficial bool             `json:"fallbackToOfficial"`
}

func DefaultToolSettings() ToolSettings {
	return ToolSettings{
		NPMRegistryMode:    ToolRegistryOfficial,
		FallbackToOfficial: true,
	}
}

func (s ToolSettings) Normalized() (ToolSettings, error) {
	if s.NPMRegistryMode == "" {
		s.NPMRegistryMode = ToolRegistryOfficial
	}
	if !s.NPMRegistryMode.Valid() {
		return ToolSettings{}, fmt.Errorf("invalid npmRegistryMode %q", s.NPMRegistryMode)
	}
	s.CustomNPMRegistry = strings.TrimSpace(s.CustomNPMRegistry)
	if s.NPMRegistryMode == ToolRegistryCustom {
		if s.CustomNPMRegistry == "" {
			return ToolSettings{}, fmt.Errorf("customNpmRegistry is required when mode is custom")
		}
		parsed, err := url.Parse(s.CustomNPMRegistry)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return ToolSettings{}, fmt.Errorf("customNpmRegistry must be a valid http or https URL")
		}
		if !strings.HasSuffix(s.CustomNPMRegistry, "/") {
			s.CustomNPMRegistry += "/"
		}
	} else if s.CustomNPMRegistry != "" {
		parsed, err := url.Parse(s.CustomNPMRegistry)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return ToolSettings{}, fmt.Errorf("customNpmRegistry must be a valid http or https URL")
		}
		if !strings.HasSuffix(s.CustomNPMRegistry, "/") {
			s.CustomNPMRegistry += "/"
		}
	}
	return s, nil
}

func (s ToolSettings) EffectiveNPMRegistry(systemRegistry string) string {
	switch s.NPMRegistryMode {
	case ToolRegistryCustom:
		if trimmed := strings.TrimSpace(s.CustomNPMRegistry); trimmed != "" {
			return trimmed
		}
		return OfficialNPMRegistry
	case ToolRegistrySystem:
		if trimmed := strings.TrimSpace(systemRegistry); trimmed != "" {
			return trimmed
		}
		return OfficialNPMRegistry
	default:
		return OfficialNPMRegistry
	}
}

type ToolSettingsView struct {
	NPMRegistryMode      ToolRegistryMode `json:"npmRegistryMode"`
	CustomNPMRegistry    string           `json:"customNpmRegistry,omitempty"`
	FallbackToOfficial   bool             `json:"fallbackToOfficial"`
	EffectiveNPMRegistry string           `json:"effectiveNpmRegistry"`
	SystemNPMRegistry    string           `json:"systemNpmRegistry,omitempty"`
	OfficialNPMRegistry  string           `json:"officialNpmRegistry"`
}

type ToolDefinition struct {
	ID             ToolID             `json:"id"`
	Name           string             `json:"name"`
	Kind           ToolKind           `json:"kind"`
	ManagementMode ToolManagementMode `json:"managementMode"`
	Description    string             `json:"description"`
	OfficialDocs   string             `json:"officialDocs"`
}

func (d ToolDefinition) SupportedActions() []ToolAction {
	if d.ManagementMode != ToolManagementFull {
		return []ToolAction{}
	}
	return []ToolAction{ToolActionInstall, ToolActionUpdate, ToolActionRepair, ToolActionUninstall}
}

type ToolAssetCounts struct {
	Skills        int `json:"skills"`
	MCPServers    int `json:"mcpServers"`
	SlashCommands int `json:"slashCommands"`
	Plugins       int `json:"plugins"`
}

type ToolDiagnostic struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}

type ToolSnapshot struct {
	Definition      ToolDefinition        `json:"definition"`
	DetectedAt      time.Time             `json:"detectedAt"`
	InstallState    ToolInstallState      `json:"installState"`
	HealthState     ToolHealthState       `json:"healthState"`
	UpdateState     ToolUpdateState       `json:"updateState"`
	CurrentVersion  string                `json:"currentVersion,omitempty"`
	LatestVersion   string                `json:"latestVersion,omitempty"`
	ExecutablePath  string                `json:"executablePath,omitempty"`
	ResolvedPath    string                `json:"resolvedExecutablePath,omitempty"`
	AlternatePaths  []string              `json:"alternatePaths,omitempty"`
	InstallChannel  ToolInstallChannel    `json:"installChannel"`
	InstallScope    ToolInstallScope      `json:"installScope"`
	AssetCounts     ToolAssetCounts       `json:"assetCounts"`
	Diagnostics     []ToolDiagnostic      `json:"diagnostics"`
	ActiveOperation *ToolOperationSummary `json:"activeOperation,omitempty"`
}

type ToolVersionResult struct {
	Version   string
	CheckedAt time.Time
}
