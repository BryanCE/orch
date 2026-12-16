package server_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestPeerOrchsParity(t *testing.T) {
	directory := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/peer-orchs.ts", directory)
	db, err := store.Open(context.Background(), directory, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("close store: %v", err)
		}
	}()
	for _, call := range calls {
		switch call.Fn {
		case "IsLeadingOrch":
			id := parity.Arg[string](t, call, 0)
			row := types.AgentRow{ID: types.AgentId(id), Kind: orchd.CallerKindSession}
			if id == "peer-b" {
				spawner := "missing"
				row.SpawnedBy = orchd.Some(spawner)
			}
			got, err := server.IsLeadingOrch(context.Background(), db, row)
			if err != nil {
				t.Fatalf("%s: %v", call.Fn, err)
			}
			parity.Same(t, call, got)
		case "JoinsLeadingOrchs":
			got, err := server.JoinsLeadingOrchs(context.Background(), db, parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1))
			if err != nil {
				t.Fatalf("%s: %v", call.Fn, err)
			}
			parity.Same(t, call, got)
		case "RequirePaired":
			got := server.RequirePaired(context.Background(), db, parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1))
			parity.SameError(t, call, got)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
