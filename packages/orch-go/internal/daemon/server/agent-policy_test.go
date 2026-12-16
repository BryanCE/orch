package server_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"os"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestStoredHeaderContextParity(t *testing.T) {
	directory, err := os.MkdirTemp(t.TempDir(), "agent-policy-")
	if err != nil {
		t.Fatal(err)
	}
	calls := parity.Calls(t, "scripts/parity/daemon/server/agent-policy.ts", directory)
	db, err := store.Open(context.Background(), directory, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	}()
	for _, call := range calls {
		switch call.Fn {
		case "StoredHeaderContext":
			got, err := server.StoredHeaderContext(context.Background(), types.AgentId(parity.Arg[string](t, call, 0)), db)
			if err != nil {
				t.Fatalf("%s: %v", call.Fn, err)
			}
			// TypeScript returns Pick<WorkerHeaderContext, "readOnly">: compare that half only.
			parity.Same(t, call, struct {
				ReadOnly *types.ReadOnly `json:"readOnly,omitempty"`
			}{got.ReadOnly})
		case "ReadOnlyOf":
			got, err := db.ReadOnlyOf(context.Background(), types.AgentId(parity.Arg[string](t, call, 0)))
			if err != nil {
				t.Fatalf("%s: %v", call.Fn, err)
			}
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
