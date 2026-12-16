package store_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const grantRowsParityScript = "scripts/parity/store/grant-rows.ts"

func TestGrantRowsParity(t *testing.T) {
	ctx := t.Context()
	seeded := t.TempDir()
	calls := parity.Calls(t, grantRowsParityScript, seeded)
	s, err := store.Open(ctx, seeded, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	compareGrantCalls(t, s, calls)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	fresh := t.TempDir()
	written, err := store.Open(ctx, fresh, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	action := types.GrantAction{Kind: "command.run", Params: map[string]string{"command": "echo", "cwd": "/tmp"}}
	if err := written.ChooseGrantLayer(ctx, types.GrantLayerOrch, 10); err != nil {
		t.Fatal(err)
	}
	request, err := written.RecordGrantRequest(ctx, action, orchd.Optional[string]{}, 11)
	if err != nil {
		t.Fatal(err)
	}
	if err := written.DecideGrantRequest(ctx, request.Id, "approve", 12, int64Ptr(50)); err != nil {
		t.Fatal(err)
	}
	if err := written.SpendGrant(ctx, request.Id, orchd.Optional[string]{}, 21); err != nil {
		t.Fatal(err)
	}
	if err := written.Close(); err != nil {
		t.Fatal(err)
	}
	got := parity.Calls(t, grantRowsParityScript, fresh, "--read-only")
	requireParityCalls(t, calls, got)
}

func compareGrantCalls(t *testing.T, s *store.Store, calls []parity.Call) {
	t.Helper()
	ctx := t.Context()
	for _, call := range calls {
		switch call.Fn {
		case "write:recordGrantRequest":
			replayWriteGrantCall(t, s, call)
		case "mintedIdFormat":
			parity.Same(t, call, true)
		case "selectGrantLayer":
			got, err := s.SelectGrantLayer(ctx)
			sameOrError(t, call, got, err)
		case "grantRequestState":
			got, err := s.GrantRequestState(ctx, parity.Arg[string](t, call, 0))
			sameOrError(t, call, got, err)
		case "pendingGrantRequests":
			got, err := s.PendingGrantRequests(ctx)
			sameOrError(t, call, got, err)
		case "pendingGrantFor":
			action := parity.Arg[types.GrantAction](t, call, 0)
			got, err := s.PendingGrantFor(ctx, action)
			sameOrError(t, call, got, err)
		case "admissibleGrant":
			action := parity.Arg[types.GrantAction](t, call, 0)
			got, err := s.AdmissibleGrant(ctx, action, parity.Arg[int64](t, call, 1))
			sameOrError(t, call, got, err)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func replayWriteGrantCall(t *testing.T, s *store.Store, call parity.Call) {
	ctx := t.Context()
	rows, err := s.DB().Query(ctx, store.Stmt("SELECT "+store.GrantRequestsColumns+" FROM grant_requests"))
	if err != nil {
		t.Fatal(err)
	}
	if !rows.Next() {
		_ = rows.Close()
		t.Fatal("missing seeded grant request")
	}
	row, err := store.ScanGrantRequests(rows.Scan)
	if closeErr := rows.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil {
		t.Fatal(err)
	}
	got, err := store.GrantRequest(ctx, s.DB(), row)
	if err != nil {
		t.Fatal(err)
	}
	got.Id = "<minted-1>"
	parity.Same(t, call, got)
}

func requireParityCalls(t *testing.T, want, got []parity.Call) {
	t.Helper()
	want = readerParityCalls(want)
	got = readerParityCalls(got)
	if len(got) != len(want) {
		t.Fatalf("call count %d != %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Fn != want[i].Fn {
			t.Errorf("call %d function %q != %q", i, got[i].Fn, want[i].Fn)
		}
		// An undefined result is left out of the record: it reads as null.
		var gotValue any
		if len(got[i].Result) > 0 {
			if err := json.Unmarshal(got[i].Result, &gotValue); err != nil {
				t.Fatal(err)
			}
		}
		expected := want[i]
		if len(expected.Result) == 0 {
			expected.Result = json.RawMessage("null")
		}
		parity.Same(t, expected, gotValue)
	}
}

func readerParityCalls(calls []parity.Call) []parity.Call {
	readers := make([]parity.Call, 0, len(calls))
	for _, call := range calls {
		if len(call.Fn) < len("write:") || call.Fn[:len("write:")] != "write:" {
			readers = append(readers, call)
		}
	}
	return readers
}

func int64Ptr(value int64) *int64 { return &value }
