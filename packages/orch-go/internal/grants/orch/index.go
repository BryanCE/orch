// Package orch implements orch's own grant layer, level 1.
package orch

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/grants"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const noSignature = "orch's own grants take no signature: your answer in your own terminal approves a grant"

// OrchGrants returns orch's own grants for a store. Until chosen, no request is approved.
func OrchGrants(ctx context.Context, db *store.Store, settings types.GrantSettings, chosen bool, now func() float64) types.GrantLayerGuard {
	return grantGuard{GrantLayerGuard: grants.StoreGrants(ctx, db, now), db: db, settings: settings, chosen: chosen, now: now}
}

func requirePending(ctx context.Context, db *store.Store, id string) error {
	state, err := db.GrantRequestState(ctx, id)
	if err != nil {
		return err
	}
	if state == "unknown" {
		return refusal.GuardRefusal{Code: "unknown", Message: fmt.Sprintf("no grant request %s", id)}
	}
	if state == "decided" {
		return refusal.GuardRefusal{Code: "decided", Message: fmt.Sprintf("grant request %s is decided already: a request is decided once", id)}
	}
	return nil
}

type grantGuard struct {
	types.GrantLayerGuard
	db       *store.Store
	settings types.GrantSettings
	chosen   bool
	now      func() float64
}

func (g grantGuard) Signing(context.Context) (*types.GrantSigning, error) {
	if !g.chosen {
		return nil, nil
	}
	return &types.GrantSigning{Kind: types.SignerKind("orch")}, nil
}

func (g grantGuard) Approve(ctx context.Context, id string) (float64, error) {
	if !g.chosen {
		return 0, refusal.GuardRefusal{Code: "not-chosen", Message: "no way of approving grants is chosen, so none is approved: choose one in orch settings, on the grants.signer row"}
	}
	if err := requirePending(ctx, g.db, id); err != nil {
		return 0, err
	}
	at := g.now()
	expires := at + float64(g.settings.ApprovalTTLMS)
	expiresAt := int64(expires)
	if err := g.db.DecideGrantRequest(ctx, id, "approve", int64(at), &expiresAt); err != nil {
		return 0, err
	}
	return expires, nil
}

func (g grantGuard) Deny(ctx context.Context, id string) error {
	if err := requirePending(ctx, g.db, id); err != nil {
		return err
	}
	return g.db.DecideGrantRequest(ctx, id, "deny", int64(g.now()), nil)
}

func (grantGuard) Challenge(context.Context, string) (types.GuardChallenge, error) {
	return types.GuardChallenge{}, refusal.GuardRefusal{Code: "signing-off", Message: noSignature}
}

func (grantGuard) ApproveSigned(context.Context, string, string, string) (float64, error) {
	return 0, refusal.GuardRefusal{Code: "signing-off", Message: noSignature}
}

func (grantGuard) SetSigning(context.Context, types.SigningChoice, *orchd.EnrolledKey) (types.SigningStep, error) {
	return types.SigningStep{}, refusal.GuardRefusal{Code: "signing-off", Message: noSignature}
}
