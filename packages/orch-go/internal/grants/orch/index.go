// Package orch implements orch's own grant layer, level 1.
package orch

import (
	"context"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/grants"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const noSignature = "orch's own grants take no signature: your answer in your own terminal approves a grant"

// OrchGrants returns orch's own grants for a store. Until chosen, no request is approved.
func OrchGrants(ctx context.Context, db *store.Store, settings types.GrantSettings, chosen bool, now func() time.Time) Guard {
	return Guard{GrantLayerGuard: grants.StoreGrants(ctx, db, now), db: db, settings: settings, chosen: chosen, now: now}
}

func requirePending(ctx context.Context, db *store.Store, id string) error {
	state, err := db.GrantRequestState(ctx, id)
	if err != nil {
		return err
	}
	if state == "unknown" {
		return grants.GuardRefusal{Code: "unknown", Message: fmt.Sprintf("no grant request %s", id)}
	}
	if state == "decided" {
		return grants.GuardRefusal{Code: "decided", Message: fmt.Sprintf("grant request %s is decided already: a request is decided once", id)}
	}
	return nil
}

// Guard is orch's own grants over a store: no request is approved until the layer is chosen.
type Guard struct {
	types.GrantLayerGuard
	db       *store.Store
	settings types.GrantSettings
	chosen   bool
	now      func() time.Time
}

func (g Guard) Signing(context.Context) (*types.GrantSigning, error) {
	if !g.chosen {
		return nil, nil
	}
	return &types.GrantSigning{Kind: types.SignerKind("orch")}, nil
}

func (g Guard) Approve(ctx context.Context, id string) (float64, error) {
	if !g.chosen {
		return 0, grants.GuardRefusal{Code: "not-chosen", Message: "no way of approving grants is chosen, so none is approved: choose one in orch settings, on the grants.signer row"}
	}
	if err := requirePending(ctx, g.db, id); err != nil {
		return 0, err
	}
	at := types.Millis(g.now())
	expires := at + float64(g.settings.ApprovalTTLMS)
	expiresAt := int64(expires)
	if err := g.db.DecideGrantRequest(ctx, id, "approve", int64(at), &expiresAt); err != nil {
		return 0, err
	}
	return expires, nil
}

func (g Guard) Deny(ctx context.Context, id string) error {
	if err := requirePending(ctx, g.db, id); err != nil {
		return err
	}
	return g.db.DecideGrantRequest(ctx, id, "deny", g.now().UnixMilli(), nil)
}

func (Guard) Challenge(context.Context, string) (types.GuardChallenge, error) {
	return types.GuardChallenge{}, grants.GuardRefusal{Code: "signing-off", Message: noSignature}
}

func (Guard) ApproveSigned(context.Context, string, string, string) (float64, error) {
	return 0, grants.GuardRefusal{Code: "signing-off", Message: noSignature}
}

func (Guard) SetSigning(context.Context, types.SigningChoice, *orchd.EnrolledKey) (types.SigningStep, error) {
	return types.SigningStep{}, grants.GuardRefusal{Code: "signing-off", Message: noSignature}
}
