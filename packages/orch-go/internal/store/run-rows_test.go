package store_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"sort"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRunRowsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/run-rows.ts", dir)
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
		if c.Fn == "selectRuns" {
			replaySelectRunsCall(t, s, c)
			continue
		}
		replayRunCall(t, s, c)
	}
}

// replaySelectRunsCall runs a recorded selectRuns call with its filter decoded from the first argument.
func replaySelectRunsCall(t *testing.T, s *store.Store, c parity.Call) {
	t.Helper()
	var filter struct {
		AgentKey string `json:"agentKey"`
		Limit    *int   `json:"limit"`
	}
	if len(c.Args) > 0 {
		if err := json.Unmarshal(c.Args[0], &filter); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.SelectRuns(context.Background(), filter.AgentKey, filter.Limit)
	if err != nil {
		t.Fatal(err)
	}
	parity.Same(t, c, got)
}

// replayRunCall runs the other recorded run readers and checks what each returned.
func replayRunCall(t *testing.T, s *store.Store, c parity.Call) {
	t.Helper()
	switch c.Fn {
	case "selectRun":
		got, err := s.SelectRun(context.Background(), parity.Arg[types.DispatchId](t, c, 0))
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, c, got)
	case "latestResultTexts":
		got, err := s.LatestResultTexts(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, c, got)
	case "settledDispatchIds":
		got, err := s.SettledDispatchIds(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		ids := make([]string, 0, len(got))
		for id := range got {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		parity.Same(t, c, ids)
	default:
		t.Fatalf("unknown call %q", c.Fn)
	}
}
