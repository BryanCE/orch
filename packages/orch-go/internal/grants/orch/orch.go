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
	return guard{GrantLayerGuard: grants.StoreGrants(ctx, db, now), ctx: ctx, db: db, settings: settings, chosen: chosen, now: now}
}

type guard struct {
	types.GrantLayerGuard
	ctx      context.Context
	db       *store.Store
	settings types.GrantSettings
	chosen   bool
	now      func() float64
}

func (g guard) Signing(context.Context) (*types.GrantSigning, error) {
	if !g.chosen {
		return nil, nil
	}
	return &types.GrantSigning{Kind: types.SignerKind("orch")}, nil
}
func (g guard) Approve(_ context.Context, id string) (float64, error) {
	if !g.chosen {
		return 0, refusal.GuardRefusal{Code: "not-chosen", Message: "no way of approving grants is chosen, so none is approved: choose one in orch settings, on the grants.signer row"}
	}
	state, err := g.db.GrantRequestState(g.ctx, id)
	if err != nil {
		return 0, err
	}
	if state == "unknown" {
		return 0, refusal.GuardRefusal{Code: "unknown", Message: fmt.Sprintf("no grant request %s", id)}
	}
	if state == "decided" {
		return 0, refusal.GuardRefusal{Code: "decided", Message: fmt.Sprintf("grant request %s is decided already: a request is decided once", id)}
	}
	at := g.now()
	expires := int64(at) + g.settings.ApprovalTTLMS
	if err := g.db.DecideGrantRequest(g.ctx, id, "approve", int64(at), &expires); err != nil {
		return 0, err
	}
	return float64(expires), nil
}
func (g guard) Deny(_ context.Context, id string) error {
	state, err := g.db.GrantRequestState(g.ctx, id)
	if err != nil {
		return err
	}
	if state == "unknown" {
		return refusal.GuardRefusal{Code: "unknown", Message: fmt.Sprintf("no grant request %s", id)}
	}
	if state == "decided" {
		return refusal.GuardRefusal{Code: "decided", Message: fmt.Sprintf("grant request %s is decided already: a request is decided once", id)}
	}
	return g.db.DecideGrantRequest(g.ctx, id, "deny", int64(g.now()), nil)
}
func (g guard) Challenge(context.Context, string) (types.GuardChallenge, error) {
	return types.GuardChallenge{}, refusal.GuardRefusal{Code: "signing-off", Message: noSignature}
}
func (g guard) ApproveSigned(context.Context, string, string, string) (float64, error) {
	return 0, refusal.GuardRefusal{Code: "signing-off", Message: noSignature}
}
func (g guard) SetSigning(context.Context, types.SigningChoice, *orchd.EnrolledKey) (types.SigningStep, error) {
	return types.SigningStep{}, refusal.GuardRefusal{Code: "signing-off", Message: noSignature}
}
