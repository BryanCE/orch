package store

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const grantRowsParityScript = "scripts/parity/store/grant-rows.ts"

func TestGrantRowsParity(t *testing.T) {
	ctx := t.Context()
	seeded := t.TempDir()
	calls := parity.Calls(t, grantRowsParityScript, seeded)
	s, err := Open(ctx, seeded, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	compareGrantCalls(t, s, calls)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	fresh := t.TempDir()
	written, err := Open(ctx, fresh, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	action := types.GrantAction{Kind: "command.run", Params: map[string]string{"command": "echo", "cwd": "/tmp"}}
	if err := written.ChooseGrantLayer(ctx, types.GrantLayerOrch, 10); err != nil {
		t.Fatal(err)
	}
	request, err := written.RecordGrantRequest(ctx, action, nil, 11)
	if err != nil {
		t.Fatal(err)
	}
	if err := written.DecideGrantRequest(ctx, request.Id, "approve", 12, int64Ptr(50)); err != nil {
		t.Fatal(err)
	}
	if err := written.SpendGrant(ctx, request.Id, nil, 21); err != nil {
		t.Fatal(err)
	}
	if err := written.Close(); err != nil {
		t.Fatal(err)
	}
	got := parity.Calls(t, grantRowsParityScript, fresh, "--read-only")
	requireParityCalls(t, calls, got)
}

func compareGrantCalls(t *testing.T, s *Store, calls []parity.Call) {
	t.Helper()
	ctx := t.Context()
	var seededID string
	if err := s.db.QueryRowContext(ctx, "SELECT id FROM grant_requests LIMIT 1").Scan(&seededID); err != nil {
		t.Fatal(err)
	}
	for _, call := range calls {
		switch call.Fn {
		case "write:recordGrantRequest":
			rows, err := s.db.QueryContext(ctx, "SELECT "+GrantRequestsColumns+" FROM grant_requests")
			if err != nil {
				t.Fatal(err)
			}
			if !rows.Next() {
				_ = rows.Close()
				t.Fatal("missing seeded grant request")
			}
			row, err := ScanGrantRequests(rows.Scan)
			if closeErr := rows.Close(); closeErr != nil {
				t.Fatal(closeErr)
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := grantRequest(ctx, s.db, row)
			if err != nil {
				t.Fatal(err)
			}
			got.Id = "<minted-1>"
			parity.Same(t, call, got)
			continue
		case "mintedIdFormat":
			parity.Same(t, call, true)
		case "selectGrantLayer":
			got, err := s.SelectGrantLayer(ctx)
			sameOrError(t, call, got, err)
		case "grantRequestState":
			got, err := s.GrantRequestState(ctx, seededID)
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
		var wantValue, gotValue any
		if err := json.Unmarshal(want[i].Result, &wantValue); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(got[i].Result, &gotValue); err != nil {
			t.Fatal(err)
		}
		parity.Same(t, want[i], gotValue)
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
