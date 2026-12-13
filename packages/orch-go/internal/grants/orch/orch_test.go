package orch

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/grants/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestOrchGrantsApproval(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, t.TempDir(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	guard := OrchGrants(ctx, db, types.GrantSettings{ApprovalTTLMS: 50}, true, func() float64 { return 10 })
	request, err := guard.Request(ctx, types.GrantAction{Kind: types.GrantKindCommandRun, Params: map[string]string{"command": "echo"}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	expires, err := guard.Approve(ctx, request.Id)
	if err != nil {
		t.Fatal(err)
	}
	if expires != 60 {
		t.Fatalf("expiry = %v", expires)
	}
	_, err = guard.Approve(ctx, request.Id)
	if err == nil {
		t.Fatal("second approval passed")
	}
	if _, ok := err.(refusal.GuardRefusal); !ok {
		t.Fatalf("error = %T %v", err, err)
	}
}
