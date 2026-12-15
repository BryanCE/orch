package store

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestStatusRowsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/status-rows.ts", dir)
	s, err := Open(context.Background(), dir, time.Second)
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
			got, err := s.SelectAgentStatus(context.Background(), parity.Arg[string](t, c, 0))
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
			parity.Same(t, c, FilesTouchedOf(*row))
		default:
			t.Fatalf("unknown call %q", c.Fn)
		}
	}
}
