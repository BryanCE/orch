package adapters

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/runtimes"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestClaudeHooksParity(t *testing.T) {
	getenv := func(name string) string {
		if name == "CLAUDE_CONFIG_DIR" {
			return "/tmp/claude-config"
		}
		return ""
	}
	for _, recorded := range parity.Calls(t, "scripts/parity/adapters/claude-hooks.ts") {
		switch recorded.Fn {
		case "claudeHooksSettingsPath":
			parity.Same(t, recorded, ClaudeHooksSettingsPath(parity.Arg[types.OrchDir](t, recorded, 0)))
		case "claudeHookShimPath":
			parity.Same(t, recorded, ClaudeHookShimPath(parity.Arg[string](t, recorded, 0)))
		case "claudeHookCommand":
			parity.Same(t, recorded, ClaudeHookCommand(getenv, parity.Arg[string](t, recorded, 0), parity.Arg[string](t, recorded, 1), parity.Arg[runtimes.OrchRuntime](t, recorded, 2), parity.Arg[types.OrchDir](t, recorded, 3)))
		case "claudeHookEvents":
			parity.Same(t, recorded, ClaudeHookEvents)
		case "claudeHookMatchers":
			parity.Same(t, recorded, ClaudeHookMatchers)
		default:
			t.Fatalf("unknown parity function %q", recorded.Fn)
		}
	}
}
