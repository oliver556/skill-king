package mcp

import "testing"

func TestEvaluateReadonlyGuard(t *testing.T) {
	t.Run("Dimo dynamic host with parent-pid and server-token is external_readonly", func(t *testing.T) {
		v := EvaluateReadonlyGuard("Dimo-superagent-mcp", []rawEntry{{
			Harness: HarnessAntigravity,
			Name:    "Dimo-superagent-mcp",
			Command: "/Applications/Dimo.app/Contents/Resources/bin/dimo-mcp",
			Args:    []string{"--parent-pid", "12345", "--port", "51423", "--server-token", "tok_live"},
		}}, "")
		if !v.Readonly || v.OwnershipClass != OwnershipExternalEphemeral {
			t.Fatalf("verdict = %+v, want readonly external_ephemeral", v)
		}
	})

	t.Run("ChatGPT builtin node_repl is external_readonly", func(t *testing.T) {
		v := EvaluateReadonlyGuard("node_repl", []rawEntry{{
			Harness: HarnessCodex,
			Name:    "node_repl",
			Command: "/Applications/ChatGPT.app/Contents/Resources/node_repl",
		}}, "")
		if !v.Readonly || v.OwnershipClass != OwnershipBuiltinRuntime {
			t.Fatalf("verdict = %+v, want readonly builtin_runtime", v)
		}
	})

	t.Run("Plugin owned MCP is external_readonly", func(t *testing.T) {
		v := EvaluateReadonlyGuard("bundled-mcp", []rawEntry{{
			Harness: HarnessCodex,
			Name:    "bundled-mcp",
			Command: "node",
			Args:    []string{"server.js"},
		}}, "codex:official:superpowers")
		if !v.Readonly || v.OwnershipClass != OwnershipPluginComponent {
			t.Fatalf("verdict = %+v, want readonly plugin_component", v)
		}
	})

	t.Run("Standalone rea and codegraph are portable", func(t *testing.T) {
		for _, tc := range []rawEntry{
			{Harness: HarnessCodex, Name: "rea", Command: "npx", Args: []string{"-y", "reverse-engineer-anything-mcp"}},
			{Harness: HarnessClaude, Name: "codegraph", Command: "codegraph", Args: []string{"serve", "--mcp"}},
		} {
			v := EvaluateReadonlyGuard(tc.Name, []rawEntry{tc}, "")
			if v.Readonly || v.OwnershipClass != OwnershipPortable {
				t.Fatalf("server %s verdict = %+v, want portable", tc.Name, v)
			}
		}
	})
}
