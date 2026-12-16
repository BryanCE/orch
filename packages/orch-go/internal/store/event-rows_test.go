package store_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestEventRowsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/event-rows.ts", dir)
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
		replayEventCall(t, s, c)
	}
}

func replayEventCall(t *testing.T, s *store.Store, c parity.Call) {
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
		got, err := s.SelectEventsSince(context.Background(), seq, limit, decodeSelectOrigin(t, c))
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

func decodeSelectOrigin(t *testing.T, c parity.Call) orchd.Optional[orchd.HostId] {
	var none orchd.Optional[orchd.HostId]
	if len(c.Args) <= 2 || string(c.Args[2]) == "null" {
		return none
	}
	var value orchd.HostId
	if err := json.Unmarshal(c.Args[2], &value); err != nil {
		t.Fatal(err)
	}
	return orchd.Some(value)
}
