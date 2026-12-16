package store_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestOrchPairRowsParity(t *testing.T) {
	seedDir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/orch-pair-rows.ts", seedDir)
	s, err := store.Open(context.Background(), seedDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	comparePairCalls(t, s, calls)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	goDir := t.TempDir()
	goStore, err := store.Open(context.Background(), goDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	seedParityAgents(context.Background(), t, goStore, "lead-a", "lead-b", "lead-c")
	for _, pair := range []store.Pair{{Low: "lead-a", High: "lead-b"}, {Low: "lead-a", High: "lead-c"}, {Low: "lead-b", High: "lead-c"}} {
		if err := goStore.InsertOrchPair(context.Background(), pair, 10); err != nil {
			t.Fatal(err)
		}
	}
	if err := goStore.Close(); err != nil {
		t.Fatal(err)
	}
	goCalls := parity.Calls(t, "scripts/parity/store/orch-pair-rows.ts", goDir, "--read-only")
	if len(calls) != len(goCalls) {
		t.Fatalf("call count %d != %d", len(calls), len(goCalls))
	}
	for i := range calls {
		var result any
		if err := json.Unmarshal(goCalls[i].Result, &result); err != nil {
			t.Fatal(err)
		}
		parity.Same(t, calls[i], result)
	}
}

func comparePairCalls(t *testing.T, s *store.Store, calls []parity.Call) {
	t.Helper()
	for _, call := range calls {
		switch call.Fn {
		case "orchPair":
			first, second := parity.Arg[string](t, call, 0), parity.Arg[string](t, call, 1)
			got, err := store.OrchPair(first, second)
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		case "pairedOrchIds":
			got, err := s.PairedOrchIDs(context.Background(), parity.Arg[string](t, call, 0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
