package orca_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/orca"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestOrcaCliParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/orca/cli.ts") {
		switch call.Fn {
		case "orcaBinary":
			parity.Same(t, call, orca.OrcaBinary(parity.Arg[orchd.HostOs](t, call, 0)))
		case "GONE_HANDLE_CODES":
			parity.Same(t, call, []string{"terminal_gone", "terminal_handle_stale", "terminal_not_found"})
		case "ORCA_INPUT_RETRY":
			parity.Same(t, call, *orca.InputRetry())
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func TestOrcaTerminalList(t *testing.T) {
	recorder := &run.Recorder{Reply: func(run.Command) ([]byte, error) {
		return []byte(`{"ok":true,"id":"x","result":{"terminals":[{"handle":"h","ptyId":null,"worktreeId":"w","worktreePath":"/w","branch":"main","tabId":"t","leafId":"l","title":null,"connected":true,"writable":true,"lastOutputAt":null},{"bad":true}]}}`), nil
	}}
	cli := orca.CreateOrcaCli(context.Background(), recorder.Run, time.Now, func(types.ToolExecRecord) {})
	terminals, err := cli.Terminals(orchd.Optional[string]{})
	if err != nil {
		t.Fatal(err)
	}
	if len(terminals) != 1 || terminals[0].Handle != "h" {
		t.Fatalf("unexpected terminals: %#v", terminals)
	}
}
