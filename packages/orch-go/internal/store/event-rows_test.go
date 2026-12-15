package store

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestEventRowsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/event-rows.ts", dir)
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
		case "newestEventSeq":
			got, err := s.NewestEventSeq(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, c, got)
		case "selectEventsSince":
			seq := parity.Arg[int64](t, c, 0)
			limit := parity.Arg[int](t, c, 1)
			var origin *types.HostId
			if len(c.Args) > 2 && string(c.Args[2]) != "null" {
				var value types.HostId
				if err := json.Unmarshal(c.Args[2], &value); err != nil {
					t.Fatal(err)
				}
				origin = &value
			}
			got, err := s.SelectEventsSince(context.Background(), seq, limit, origin)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, c, got)
		case "oldestEventSeq":
			got, err := s.OldestEventSeq(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, c, got)
		default:
			t.Fatalf("unknown call %q", c.Fn)
		}
	}
}
