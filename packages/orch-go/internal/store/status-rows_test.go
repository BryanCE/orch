package store_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestStatusRowsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/status-rows.ts", dir)
	s, err := store.Open(context.Background(), dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	for _, c := range calls {
		switch c.Fn {
		case "selectAgentStatus":
			got, err := s.SelectAgentStatus(context.Background(), parity.Arg[types.AgentId](t, c, 0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, c, got)
		case "selectAgentStatuses":
			got, err := s.SelectAgentStatuses(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, c, got)
		case "filesTouchedOf":
			compareFilesTouchedCall(t, c)
		default:
			t.Fatalf("unknown call %q", c.Fn)
		}
	}
}

// compareFilesTouchedCall decodes the recorded status row and compares FilesTouchedOf with the recorded result.
func compareFilesTouchedCall(t *testing.T, c parity.Call) {
	t.Helper()
	var row *orchd.AgentStatusRow
	data, err := json.Marshal(c.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &row); err != nil {
		t.Fatal(err)
	}
	if row == nil {
		t.Fatal("missing row")
	}
	parity.Same(t, c, store.FilesTouchedOf(*row))
}
