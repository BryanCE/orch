package server

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRecordControlOutcomeParity(t *testing.T) {
	directory, err := os.MkdirTemp(t.TempDir(), "control-outcomes-")
	if err != nil {
		t.Fatal(err)
	}
	calls := parity.Calls(t, "scripts/parity/daemon/server/control-outcomes.ts", directory)
	db, err := store.Open(context.Background(), directory, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, call := range calls {
		switch call.Fn {
		case "RecordControlOutcome":
			report := parity.Arg[types.ControlOutcomeReport](t, call, 0)
			if err := RecordControlOutcome(context.Background(), types.OrchDir(directory), report, db, presence.NewBook(func(error) {}), control.NewPrompts(), func() time.Time {
				return time.UnixMilli(100)
			}); err != nil {
				t.Fatalf("%s: %v", call.Fn, err)
			}
			parity.Same(t, call, nil)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
