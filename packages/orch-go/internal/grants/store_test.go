package grants_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestStoreGrantRequestsAreReusedByExactAction(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, t.TempDir(), time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(t.Context()); err != nil {
			t.Error(err)
		}
	})
	clockCalls := 0
	guard := grants.StoreGrants(ctx, db, func() time.Time { clockCalls++; return time.UnixMilli(12) })
	action := types.GrantAction{Kind: types.GrantKindCommandRun, Params: map[string]string{"command": "echo hello"}}
	by := "operator"
	first, err := guard.Request(ctx, action, orchd.Some(by), false)
	if err != nil {
		t.Fatal(err)
	}
	second, err := guard.Request(ctx, action, orchd.Some(by), true)
	if err != nil {
		t.Fatal(err)
	}
	if first.Id != second.Id {
		t.Fatalf("reused request ids differ: %s and %s", first.Id, second.Id)
	}
	if clockCalls != 1 {
		t.Fatalf("clock called %d times, want once", clockCalls)
	}
}
