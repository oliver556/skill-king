package domain

import "time"

type ToolID string

const (
	ToolCodex      ToolID = "codex"
	ToolClaudeCode ToolID = "claude_code"
	ToolCursor     ToolID = "cursor"
)

func (v ToolID) Valid() bool { return v == ToolCodex || v == ToolClaudeCode || v == ToolCursor }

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
