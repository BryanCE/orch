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

func TestStoreGrantsSpend(t *testing.T) {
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
	guard := grants.StoreGrants(ctx, db, func() time.Time { return time.UnixMilli(10) })
	action := types.GrantAction{Kind: types.GrantKindCommandRun, Params: map[string]string{"command": "echo"}}

	spent, err := guard.Spend(ctx, action, orchd.Optional[string]{})
	if err != nil {
		t.Fatal(err)
	}
	if spent {
		t.Fatal("Spend without an admissible grant = true, want false")
	}

	request, err := db.RecordGrantRequest(ctx, action, orchd.Optional[string]{}, 10)
	if err != nil {
		t.Fatal(err)
	}
	expiresAt := int64(100)
	if err := db.DecideGrantRequest(ctx, request.Id, "approve", 10, &expiresAt); err != nil {
		t.Fatal(err)
	}
	spent, err = guard.Spend(ctx, action, orchd.Optional[string]{})
	if err != nil {
		t.Fatal(err)
	}
	if !spent {
		t.Fatal("Spend with an admissible grant = false, want true")
	}
	spent, err = guard.Spend(ctx, action, orchd.Optional[string]{})
	if err != nil {
		t.Fatal(err)
	}
	if spent {
		t.Fatal("Spend after the grant was spent = true, want false")
	}
}

func TestStoreGrants(t *testing.T) {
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
	guard := grants.StoreGrants(ctx, db, func() time.Time { return time.UnixMilli(10) })
	action := types.GrantAction{Kind: types.GrantKindCommandRun, Params: map[string]string{"command": "echo"}}
	request, err := guard.Request(ctx, action, orchd.Optional[string]{}, false)
	if err != nil {
		t.Fatal(err)
	}
	pending, err := guard.Pending(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].Id != request.Id {
		t.Fatalf("pending = %#v", pending)
	}
	verdict, err := guard.Gate(ctx, action, orchd.Optional[string]{})
	if err != nil {
		t.Fatal(err)
	}
	if verdict.Granted || verdict.RequestID != types.RequestId(request.Id) {
		t.Fatalf("verdict = %#v", verdict)
	}
}
