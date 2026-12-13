package grants

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestStoreGrants(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, t.TempDir(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	guard := StoreGrants(ctx, db, func() float64 { return 10 })
	action := types.GrantAction{Kind: types.GrantKindCommandRun, Params: map[string]string{"command": "echo"}}
	request, err := guard.Request(ctx, action, nil, false)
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
	verdict, err := guard.Gate(ctx, action, nil)
	if err != nil {
		t.Fatal(err)
	}
	if verdict.Granted || verdict.RequestID != request.Id {
		t.Fatalf("verdict = %#v", verdict)
	}
}
