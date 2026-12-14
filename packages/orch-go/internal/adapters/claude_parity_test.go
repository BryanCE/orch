package adapters

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// TestClaudeAdapterParity checks the Claude adapter's launch commands without an install file, its
// lifecycle text, thinking flags and model parsing against claude.ts.
func TestClaudeAdapterParity(t *testing.T) {
	adapter := NewClaudeAdapter("", nil)
	for _, call := range parity.Calls(t, "scripts/parity/adapters/claude.ts") {
		switch call.Fn {
		case "interactiveArgv":
			parity.Same(t, call, adapter.InteractiveArgv(parity.Arg[types.SpawnOpts](t, call, 0)))
		case "headlessCmd":
			parity.Same(t, call, adapter.HeadlessCmd(parity.Arg[string](t, call, 0), parity.Arg[types.SpawnOpts](t, call, 1)))
		case "message":
			parity.Same(t, call, adapter.Message(parity.Arg[types.MessageRequest](t, call, 0)))
		case "lifecycleCmd":
			parity.Same(t, call, adapter.LifecycleCmd(parity.Arg[types.LifecycleVerb](t, call, 0)))
		case "launchArgs":
			parity.Same(t, call, adapter.LaunchArgs(parity.Arg[types.ThinkingLevel](t, call, 0)))
		case "listModels":
			parity.Same(t, call, adapter.ListModels(fakeCatalogue{output: parity.Arg[string](t, call, 0)}))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
