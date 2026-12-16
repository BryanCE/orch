package server_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func normalizeStatePid(t *testing.T, value any) any {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var plain any
	if err := json.Unmarshal(encoded, &plain); err != nil {
		t.Fatal(err)
	}
	return normalizeStatePidValue(plain)
}

func normalizeStatePidValue(value any) any {
	switch item := value.(type) {
	case []any:
		for i, child := range item {
			item[i] = normalizeStatePidValue(child)
		}
		return item
	case map[string]any:
		for key, child := range item {
			if key == "pid" && child != nil {
				item[key] = "<pid>"
			} else {
				item[key] = normalizeStatePidValue(child)
			}
		}
		return item
	default:
		return value
	}
}

func TestStateParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/state.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	state.Services.Logger = log.CreateLogger(types.LoggerOptions{File: log.LogFile(state.Directory), Level: types.LogLevelTrace, Proc: orchd.Orchd, Now: time.Now})
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			var got any
			switch call.Fn {
			case "leaseHolderIsAlive":
				_ = parity.Arg[types.OrchDir](t, call, 0)
				holder := parity.Arg[string](t, call, 1)
				alive, err := server.LeaseHolderIsAlive(ctx, state.Liveness, state.Store.Get(), types.AgentId(holder))
				parity.SameResult(t, call, alive, err)
				return
			case "fleetStatus":
				caller := parity.Arg[string](t, call, 0)
				result, err := state.Fleet.Status(ctx, orchd.Some(caller))
				if err != nil {
					parity.SameError(t, call, err)
					return
				}
				got = result
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
			parity.Same(t, call, normalizeStatePid(t, got))
		})
	}
}
