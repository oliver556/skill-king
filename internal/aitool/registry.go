package aitool

import (
	"fmt"

	"github.com/oliver556/skill-king/internal/domain"
)

type Registry struct {
	adapters []Adapter
	byID     map[domain.ToolID]Adapter
}

func NewRegistry(raw Dependencies) Registry {
	deps := normalizeDependencies(raw)
	adapters := []Adapter{
		&commandAdapter{definition: domain.ToolDefinition{ID: domain.ToolCodex, Name: "Codex CLI", Kind: domain.ToolKindCLI, ManagementMode: domain.ToolManagementFull, Description: "OpenAI local coding agent.", OfficialDocs: "https://github.com/openai/codex"}, binary: "codex", npmPackage: "@openai/codex", brewPackage: "codex", deps: deps},
		&commandAdapter{definition: domain.ToolDefinition{ID: domain.ToolClaudeCode, Name: "Claude Code CLI", Kind: domain.ToolKindCLI, ManagementMode: domain.ToolManagementFull, Description: "Anthropic local coding agent.", OfficialDocs: "https://code.claude.com/docs/en/setup"}, binary: "claude", npmPackage: "@anthropic-ai/claude-code", brewPackage: "claude-code", deps: deps},
		&commandAdapter{definition: domain.ToolDefinition{ID: domain.ToolCursor, Name: "Cursor", Kind: domain.ToolKindDesktopApp, ManagementMode: domain.ToolManagementDetectOnly, Description: "Cursor AI code editor desktop application.", OfficialDocs: "https://cursor.com"}, binary: "cursor", desktopApps: []string{"Cursor.app"}, latestVersionURL: "https://cursor.com/api/download?platform=darwin-arm64&releaseTrack=stable", deps: deps},
		&commandAdapter{definition: domain.ToolDefinition{ID: domain.ToolAntigravity, Name: "Antigravity", Kind: domain.ToolKindDesktopApp, ManagementMode: domain.ToolManagementDetectOnly, Description: "Google Antigravity desktop application and CLI.", OfficialDocs: "https://antigravity.google"}, binary: "agy", desktopApps: []string{"Antigravity.app", "Antigravity Prism.app"}, latestVersionURL: "https://formulae.brew.sh/api/cask/antigravity.json", deps: deps},
		&commandAdapter{definition: domain.ToolDefinition{ID: domain.ToolOpenCode, Name: "OpenCode", Kind: domain.ToolKindCLI, ManagementMode: domain.ToolManagementFull, Description: "Open-source terminal AI coding agent.", OfficialDocs: "https://opencode.ai"}, binary: "opencode", npmPackage: "opencode-ai", brewPackage: "opencode", deps: deps},
		&commandAdapter{definition: domain.ToolDefinition{ID: domain.ToolOpenClaw, Name: "OpenClaw", Kind: domain.ToolKindCLI, ManagementMode: domain.ToolManagementFull, Description: "Local personal AI agent runtime with Skills and MCP support.", OfficialDocs: "https://docs.openclaw.ai"}, binary: "openclaw", npmPackage: "openclaw", deps: deps},
		&commandAdapter{definition: domain.ToolDefinition{ID: domain.ToolGeminiCLI, Name: "Gemini CLI", Kind: domain.ToolKindCLI, ManagementMode: domain.ToolManagementFull, Description: "Google open-source terminal AI agent.", OfficialDocs: "https://github.com/google-gemini/gemini-cli"}, binary: "gemini", npmPackage: "@google/gemini-cli", brewPackage: "gemini-cli", deps: deps},
		&commandAdapter{definition: domain.ToolDefinition{ID: domain.ToolQwenCode, Name: "Qwen Code", Kind: domain.ToolKindCLI, ManagementMode: domain.ToolManagementFull, Description: "Alibaba Qwen terminal coding agent.", OfficialDocs: "https://github.com/QwenLM/qwen-code"}, binary: "qwen", npmPackage: "@qwen-code/qwen-code", deps: deps},
		&commandAdapter{definition: domain.ToolDefinition{ID: domain.ToolWindsurf, Name: "Windsurf", Kind: domain.ToolKindDesktopApp, ManagementMode: domain.ToolManagementDetectOnly, Description: "Windsurf agentic IDE desktop application.", OfficialDocs: "https://windsurf.com"}, binary: "windsurf", desktopApps: []string{"Windsurf.app"}, latestVersionURL: "https://formulae.brew.sh/api/cask/windsurf.json", deps: deps},
		&commandAdapter{definition: domain.ToolDefinition{ID: domain.ToolVSCode, Name: "VS Code", Kind: domain.ToolKindDesktopApp, ManagementMode: domain.ToolManagementDetectOnly, Description: "Visual Studio Code editor with GitHub Copilot & MCP support.", OfficialDocs: "https://code.visualstudio.com"}, binary: "code", desktopApps: []string{"Visual Studio Code.app"}, latestVersionURL: "https://formulae.brew.sh/api/cask/visual-studio-code.json", deps: deps},
		&commandAdapter{definition: domain.ToolDefinition{ID: domain.ToolTrae, Name: "Trae", Kind: domain.ToolKindDesktopApp, ManagementMode: domain.ToolManagementDetectOnly, Description: "Trae AI IDE desktop application.", OfficialDocs: "https://www.trae.ai"}, binary: "trae", desktopApps: []string{"Trae.app"}, latestVersionURL: "https://formulae.brew.sh/api/cask/trae.json", deps: deps},
		&commandAdapter{definition: domain.ToolDefinition{ID: domain.ToolKiro, Name: "Kiro", Kind: domain.ToolKindDesktopApp, ManagementMode: domain.ToolManagementDetectOnly, Description: "AWS Kiro spec-driven AI IDE desktop application.", OfficialDocs: "https://kiro.dev"}, binary: "kiro", desktopApps: []string{"Kiro.app"}, latestVersionURL: "https://formulae.brew.sh/api/cask/kiro.json", deps: deps},
	}
	return NewRegistryWithAdapters(adapters...)
}

func NewRegistryWithAdapters(adapters ...Adapter) Registry {
	byID := make(map[domain.ToolID]Adapter, len(adapters))
	for _, adapter := range adapters {
		byID[adapter.Definition().ID] = adapter
	}
	return Registry{adapters: append([]Adapter{}, adapters...), byID: byID}
}

func (r Registry) Adapters() []Adapter { return append([]Adapter{}, r.adapters...) }

func (r Registry) Get(id domain.ToolID) (Adapter, bool) {
	adapter, ok := r.byID[id]
	return adapter, ok
}

func (r Registry) MustGet(id domain.ToolID) Adapter {
	adapter, ok := r.Get(id)
	if !ok {
		panic(fmt.Sprintf("unknown Tool %q", id))
	}
	return adapter
}

func (r Registry) SetSettingsProvider(fn func() domain.ToolSettings) {
	for _, adapter := range r.adapters {
		if configurable, ok := adapter.(*commandAdapter); ok {
			configurable.setSettingsProvider(fn)
		}
	}
}
