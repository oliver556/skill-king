// REQ-012: 宿主分级与外部动态注入只读保护（External Readonly Guard）
package mcp

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	appBundleContentsRe = regexp.MustCompile(`/Applications/([^/]+\.app)(?:/Contents/)?`)
	ephemeralFlagNames  = map[string]bool{
		"--parent-pid": true,
		"--ppid":       true,
		"--pid":        true,
		"--session-id": true,
		"--ipc-socket": true,
		"--window-id":  true,
	}
	ephemeralTokenFlags = map[string]bool{
		"--server-token": true,
		"--auth-token":   true,
		"--session-token": true,
	}
	builtinAppNames = map[string]bool{
		"chatgpt.app":     true,
		"codex.app":       true,
		"claude.app":      true,
		"cursor.app":      true,
		"antigravity.app": true,
		"opencode.app":    true,
	}
)

type ReadonlyVerdict struct {
	OwnershipClass string
	Readonly       bool
	RuleID         string
	Reason         string
}

func EvaluateReadonlyGuard(serverName string, entries []rawEntry, originPluginID string) ReadonlyVerdict {
	if strings.TrimSpace(originPluginID) != "" {
		return ReadonlyVerdict{
			OwnershipClass: OwnershipPluginComponent,
			Readonly:       true,
			RuleID:         "plugin_owned",
			Reason:         fmt.Sprintf("由插件 %s 托管，请在插件页面管理启停或卸载，禁止在 MCP 页面跨端同步或修改", originPluginID),
		}
	}

	for _, e := range entries {
		// Rule 1: Ephemeral process/session binding flags (e.g. --parent-pid, --ipc-socket)
		if flag := findEphemeralProcessFlag(e.Args); flag != "" {
			return ReadonlyVerdict{
				OwnershipClass: OwnershipExternalEphemeral,
				Readonly:       true,
				RuleID:         "ephemeral_process_flag",
				Reason:         fmt.Sprintf("包含动态宿主进程绑定参数（%s），生命周期由外部宿主接管，禁止跨端同步或修改", flag),
			}
		}

		combined := e.Command + " " + strings.Join(e.Args, " ")
		if m := appBundleContentsRe.FindStringSubmatch(combined); len(m) >= 2 {
			appName := m[1]
			lowerApp := strings.ToLower(appName)

			// Rule 2: External app bundle with ephemeral token or local dynamic port (e.g. Dimo.app)
			if hasEphemeralTokenOrPort(e.Args) || strings.Contains(lowerApp, "dimo") {
				return ReadonlyVerdict{
					OwnershipClass: OwnershipExternalEphemeral,
					Readonly:       true,
					RuleID:         "app_bundle_ephemeral_token",
					Reason:         fmt.Sprintf("由外部桌面应用 %s 动态注入（含临时凭据或本地动态端口），禁止跨端同步或修改", appName),
				}
			}

			// Rule 3: Builtin runtime inside known AI client .app bundle (e.g. ChatGPT/Codex node_repl)
			if builtinAppNames[lowerApp] || strings.EqualFold(serverName, "node_repl") {
				return ReadonlyVerdict{
					OwnershipClass: OwnershipBuiltinRuntime,
					Readonly:       true,
					RuleID:         "builtin_app_runtime",
					Reason:         fmt.Sprintf("属于 %s 客户端内置运行时组件，由宿主应用自行维护，仅支持只读查看", appName),
				}
			}
		}

		// Rule 3b: Builtin node_repl with ephemeral token/port even outside /Applications
		if strings.EqualFold(serverName, "node_repl") && strings.Contains(combined, ".app/Contents/") {
			return ReadonlyVerdict{
				OwnershipClass: OwnershipBuiltinRuntime,
				Readonly:       true,
				RuleID:         "builtin_app_runtime",
				Reason:         "属于桌面端内置 node_repl 运行时组件，仅支持只读查看",
			}
		}
	}

	return ReadonlyVerdict{
		OwnershipClass: OwnershipPortable,
		Readonly:       false,
	}
}

func findEphemeralProcessFlag(args []string) string {
	for _, raw := range args {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		flag := trimmed
		if idx := strings.IndexByte(flag, '='); idx > 0 {
			flag = flag[:idx]
		}
		if ephemeralFlagNames[strings.ToLower(flag)] {
			return flag
		}
	}
	return ""
}

func hasEphemeralTokenOrPort(args []string) bool {
	hasPort := false
	hasLoopback := false
	for _, raw := range args {
		trimmed := strings.TrimSpace(raw)
		lower := strings.ToLower(trimmed)
		flag := lower
		if idx := strings.IndexByte(flag, '='); idx > 0 {
			flag = flag[:idx]
		}
		if ephemeralTokenFlags[flag] {
			return true
		}
		if flag == "--port" || flag == "--server-port" || flag == "--listen-port" {
			hasPort = true
		}
		if strings.Contains(lower, "127.0.0.1") || strings.Contains(lower, "localhost") {
			hasLoopback = true
		}
	}
	return hasPort && hasLoopback
}
