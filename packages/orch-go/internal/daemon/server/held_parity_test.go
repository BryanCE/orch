package server_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/pty"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestHeldParity(t *testing.T) {
	calls := parity.Calls(t, "scripts/parity/daemon/server/held.ts", t.TempDir())
	holder := server.NewPtyHold(nil, pty.HeldScreens, func() types.HeldPtySettings {
		return types.HeldPtySettings{Cols: 80, Rows: 24, ScrollbackLines: 100, Term: "xterm-256color"}
	}, nil, nil, logtest.NewRecorder())
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "count":
				parity.SameResult(t, call, holder.Count(), nil)
			case "openScreenCount":
				key := parity.Arg[string](t, call, 0)
				_, err := holder.OpenScreen(key, types.PtyScreenSize{Cols: 80, Rows: 24})
				if err != nil {
					t.Fatal(err)
				}
				parity.SameResult(t, call, holder.Count(), nil)
			case "duplicateScreen":
				key := parity.Arg[string](t, call, 0)
				_, err := holder.OpenScreen(key, types.PtyScreenSize{Cols: 80, Rows: 24})
				parity.SameError(t, call, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
