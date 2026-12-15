package store

import (
	"context"
	"encoding/json"
	"sort"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRunRowsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/run-rows.ts", dir)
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
		case "selectRuns":
			var filter struct {
				AgentKey *string `json:"agentKey"`
				Limit    *int    `json:"limit"`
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
		case "selectRun":
			got, err := s.SelectRun(context.Background(), parity.Arg[string](t, c, 0))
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
}
