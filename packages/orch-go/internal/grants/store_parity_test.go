package grants_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type storeParityResult struct {
	Value json.RawMessage      `json:"value"`
	Rows  []orchd.GrantRequest `json:"rows"`
}

// TestStoreGrantsParity compares requests, gates and spends with the TypeScript store grant layer.
func TestStoreGrantsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/grants/store.ts", dir)
	ctx := context.Background()
	db, err := store.Open(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	guard := grants.StoreGrants(ctx, db, func() time.Time { return time.UnixMilli(12) })
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			value, ok := storeCallValue(ctx, t, guard, call)
			if !ok {
				return
			}
			rows, err := db.PendingGrantRequests(ctx)
			if err != nil {
				t.Fatal(err)
			}
			normalized := make([]orchd.GrantRequest, 0, len(rows))
			for _, row := range rows {
				copy := *row
				copy.Id = "<id>"
				normalized = append(normalized, copy)
			}
			parity.Same(t, call, storeParityResult{Value: value, Rows: normalized})
		})
	}
}

// storeCallValue runs one store grant call and returns its JSON value with generated ids replaced.
// It reports false when the call failed, after comparing the error.
func storeCallValue(ctx context.Context, t *testing.T, guard grants.StoreGuard, call parity.Call) (json.RawMessage, bool) {
	switch call.Fn {
	case "request":
		action := parity.Arg[types.GrantAction](t, call, 0)
		by := parity.Arg[string](t, call, 1)
		reuse := parity.Arg[bool](t, call, 2)
		request, err := guard.Request(ctx, action, orchd.Some(by), reuse)
		if err != nil {
			parity.SameResult(t, call, storeParityResult{}, err)
			return nil, false
		}
		request.Id = "<id>"
		value, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		return value, true
	case "gate":
		action := parity.Arg[types.GrantAction](t, call, 0)
		by := parity.Arg[string](t, call, 1)
		verdict, err := guard.Gate(ctx, action, orchd.Some(by))
		if err != nil {
			parity.SameResult(t, call, storeParityResult{}, err)
			return nil, false
		}
		verdict.RequestID = "<id>"
		value, err := json.Marshal(verdict)
		if err != nil {
			t.Fatal(err)
		}
		return value, true
	case "spend":
		action := parity.Arg[types.GrantAction](t, call, 0)
		by := parity.Arg[string](t, call, 1)
		spent, err := guard.Spend(ctx, action, orchd.Some(by))
		if err != nil {
			parity.SameResult(t, call, storeParityResult{}, err)
			return nil, false
		}
		value, err := json.Marshal(spent)
		if err != nil {
			t.Fatal(err)
		}
		return value, true
	default:
		t.Fatalf("unknown parity function %q", call.Fn)
		return nil, false
	}
}
