package adapters

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// TestCodexAdapterParity checks the Codex adapter's launch commands, resume command and state against codex.ts.
func TestCodexAdapterParity(t *testing.T) {
	adapter := &CodexAdapter{}
	acp := codexACP{adapter}
	for _, call := range parity.Calls(t, "scripts/parity/adapters/codex.ts") {
		switch call.Fn {
		case "interactiveArgv":
			parity.Same(t, call, adapter.InteractiveArgv(parity.Arg[types.SpawnOpts](t, call, 0)))
		case "headlessCmd":
			parity.Same(t, call, adapter.HeadlessCmd(parity.Arg[string](t, call, 0), parity.Arg[types.SpawnOpts](t, call, 1)))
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
