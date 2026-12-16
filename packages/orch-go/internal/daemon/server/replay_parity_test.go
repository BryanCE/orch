package server_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestReplayParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/replay.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	var log string
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "eventLogId":
				var expected string
				if err := json.Unmarshal(call.Result, &expected); err != nil {
					t.Fatal(err)
				}
				parts := strings.SplitN(expected, "@", 2)
				log = expected
				got, err := server.EventLogID(ctx, state.Store.Get(), parts[1], time.UnixMilli(0))
				parity.SameResult(t, call, got, err)
			case "resume":
				place := parity.Arg[orchd.EventLogPlace](t, call, 1)
				buffer := server.NewReplayBuffer(state.Store.Get(), strings.SplitN(log, "@", 2)[1], state.Clock)
				got, ok, err := buffer.Resume(ctx, place, orchd.Optional[orchd.HostId]{})
				if err != nil {
					parity.SameError(t, call, err)
					return
				}
				if !ok {
					parity.Same(t, call, json.RawMessage("null"))
					return
				}
				parity.Same(t, call, got)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
