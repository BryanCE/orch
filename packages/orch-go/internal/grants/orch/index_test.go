package orch_test

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants/orch"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/grants"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func openGrantStore(t *testing.T) (*store.Store, context.Context) {
	t.Helper()
	ctx := context.Background()
	db, err := store.Open(ctx, t.TempDir(), time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(t.Context()) })
	return db, ctx
}

func TestOrchGrantsApproval(t *testing.T) {
	db, ctx := openGrantStore(t)
	guard := orch.OrchGrants(ctx, db, types.GrantSettings{ApprovalTTLMS: 50}, true, func() time.Time { return time.UnixMilli(10) })
	request, err := guard.Request(ctx, types.GrantAction{Kind: types.GrantKindCommandRun, Params: map[string]string{"command": "echo"}}, orchd.Optional[string]{}, false)
	if err != nil {
		t.Fatal(err)
	}
	expires, err := guard.Approve(ctx, request.Id)
	if err != nil {
		t.Fatal(err)
	}
	if expires != 60 {
		t.Fatalf("expiry = %v, want 60", expires)
	}
	if err := orch.RequirePending(ctx, db, request.Id); err == nil {
		t.Fatal("orch.RequirePending accepted an already decided request")
	}
	if _, err := guard.Approve(ctx, request.Id); err == nil {
		t.Fatal("second approval passed")
	} else if refusalErr, ok := guardRefusal(err); !ok || refusalErr.Code != "decided" {
		t.Fatalf("second approval error = %T %v, want decided refusal", err, err)
	}
}

func TestOrchGrantsUnchosenAndSigningOff(t *testing.T) {
	db, ctx := openGrantStore(t)
	guard := orch.OrchGrants(ctx, db, types.GrantSettings{ApprovalTTLMS: 50}, false, func() time.Time { return time.UnixMilli(10) })
	signing, err := guard.Signing(ctx)
	if err != nil || signing != nil {
		t.Fatalf("Signing() = (%v, %v), want (nil, nil)", signing, err)
	}
	if _, err := guard.Approve(ctx, "request"); err == nil {
		t.Fatal("approval passed before orch grants were chosen")
	} else if refusalErr, ok := guardRefusal(err); !ok || refusalErr.Code != "not-chosen" {
		t.Fatalf("Approve() error = %T %v, want not-chosen refusal", err, err)
	}
	if _, err := guard.Challenge(ctx, "request"); err == nil {
		t.Fatal("Challenge() passed for orch's own grant layer")
	} else if refusalErr, ok := guardRefusal(err); !ok || refusalErr.Code != "signing-off" || refusalErr.Message != orch.NoSignature {
		t.Fatalf("Challenge() error = %T %v, want signing-off refusal", err, err)
	}
	if _, err := guard.ApproveSigned(ctx, "request", "nonce", "signature"); err == nil {
		t.Fatal("ApproveSigned() passed for orch's own grant layer")
	}
}

func TestOrchGrantsDenyAndUnknownRequest(t *testing.T) {
	db, ctx := openGrantStore(t)
	guard := orch.OrchGrants(ctx, db, types.GrantSettings{}, true, func() time.Time { return time.UnixMilli(20) })
	if err := orch.RequirePending(ctx, db, "missing"); err == nil {
		t.Fatal("orch.RequirePending accepted an unknown request")
	} else if refusalErr, ok := guardRefusal(err); !ok || refusalErr.Code != "unknown" {
		t.Fatalf("orch.RequirePending() error = %T %v, want unknown refusal", err, err)
	}
	request, err := guard.Request(ctx, types.GrantAction{Kind: types.GrantKindCommandRun, Params: map[string]string{"command": "false"}}, orchd.Optional[string]{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := guard.Deny(ctx, request.Id); err != nil {
		t.Fatal(err)
	}
	if err := guard.Deny(ctx, request.Id); err == nil {
		t.Fatal("second denial passed")
	} else if refusalErr, ok := guardRefusal(err); !ok || refusalErr.Code != "decided" {
		t.Fatalf("second denial error = %T %v, want decided refusal", err, err)
	}
}

// guardRefusal is err as the guard's refusal, and false when it is another error.
func guardRefusal(err error) (grants.GuardRefusal, bool) {
	var refused grants.GuardRefusal
	return refused, errors.As(err, &refused)
}
