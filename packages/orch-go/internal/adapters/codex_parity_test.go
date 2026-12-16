package adapters_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// TestCodexAdapterParity checks the Codex adapter's launch commands, resume command and state against codex.ts.
func TestCodexAdapterParity(t *testing.T) {
	adapter := &codexAdapter{}
	acp := codexACP{adapter}
	for _, call := range parity.Calls(t, "scripts/parity/adapters/codex.ts") {
		switch call.Fn {
		case "interactiveArgv":
			sameArgv(t, call)(adapter.InteractiveArgv(parity.Arg[types.SpawnOpts](t, call, 0)))
		case "headlessCmd":
			sameArgv(t, call)(adapter.HeadlessCmd(parity.Arg[string](t, call, 0), parity.Arg[types.SpawnOpts](t, call, 1)))
		case "message":
			parity.Same(t, call, adapter.Message(parity.Arg[types.MessageRequest](t, call, 0)))
		case "detectState":
			state, err := adapter.DetectState(context.Background(), parity.Arg[types.StateDetectionInput](t, call, 0))
			parity.SameResult(t, call, state, err)
		case "acpArgv":
			parity.Same(t, call, acp.Argv(parity.Arg[types.SpawnOpts](t, call, 0)))
		case "acpEnv":
			parity.Same(t, call, acp.Env(parity.Arg[types.SpawnOpts](t, call, 0)))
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
