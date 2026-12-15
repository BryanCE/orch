package server

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"os"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRecordControlOutcomeParity(t *testing.T) {
	directory, err := os.MkdirTemp(t.TempDir(), "control-outcomes-")
	if err != nil {
		t.Fatal(err)
	}
	calls := parity.Calls(t, "scripts/parity/daemon/server/control-outcomes.ts", directory)
	handle := storetest.Handle(t, directory)
	db := handle.Get()
	for _, call := range calls {
		switch call.Fn {
		case "RecordControlOutcome":
			report := parity.Arg[types.ControlOutcomeReport](t, call, 0)
			if err := RecordControlOutcome(context.Background(), report, db, presence.NewBook(handle, types.OrchDir(directory), processplace.NewLiveness(testprobe.Process{}, handle), func(error) {}), control.NewPrompts(), func() time.Time {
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
