package adapters_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// TestClaudeAdapterParity checks the Claude adapter's launch commands without an install file, its
// lifecycle text, thinking flags and model parsing against claude.ts.
func TestClaudeAdapterParity(t *testing.T) {
	adapter := adapters.NewClaudeAdapter("", nil)
	for _, call := range parity.Calls(t, "scripts/parity/adapters/claude.ts") {
		switch call.Fn {
		case "interactiveArgv":
			sameArgv(t, call)(adapter.InteractiveArgv(parity.Arg[types.SpawnOpts](t, call, 0)))
		case "headlessCmd":
			sameArgv(t, call)(adapter.HeadlessCmd(parity.Arg[string](t, call, 0), parity.Arg[types.SpawnOpts](t, call, 1)))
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

// sameArgv compares a launch's argv, or its error, with the recorded TypeScript call.
func sameArgv(t *testing.T, call parity.Call) func([]string, error) {
	return func(argv []string, err error) {
		t.Helper()
		if err != nil {
			parity.SameError(t, call, err)
			return
		}
		parity.Same(t, call, argv)
	}
}

// mustArgv fails the test when a launch fails and returns its argv otherwise.
func mustArgv(t *testing.T) func([]string, error) []string {
	return func(argv []string, err error) []string {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return argv
	}
}
