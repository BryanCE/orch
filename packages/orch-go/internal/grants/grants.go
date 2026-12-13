// Package grants composes the store's grant rows into grant guards.
package grants

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// StoreGrants asks, gates and spends grants in the store.
func StoreGrants(ctx context.Context, db *store.Store, now func() float64) types.GrantLayerGuard {
	request := func(action types.GrantAction, by *string, reuse bool) (orchd.GrantRequest, error) {
		if reuse {
			pending, err := db.PendingGrantFor(ctx, action)
			if err != nil {
				return orchd.GrantRequest{}, err
			}
			if pending != nil {
				return *pending, nil
			}
		}
		request, err := db.RecordGrantRequest(ctx, action, by, int64(now()))
		if err != nil {
			return orchd.GrantRequest{}, err
		}
		return *request, nil
	}
	return storeGuard{db: db, ctx: ctx, now: now, request: request}
}

type storeGuard struct {
	db      *store.Store
	ctx     context.Context
	now     func() float64
	request func(types.GrantAction, *string, bool) (orchd.GrantRequest, error)
}

func (g storeGuard) Signing(context.Context) (*types.GrantSigning, error) { return nil, nil }
func (g storeGuard) Signer(context.Context) (*types.GrantSigner, error)   { return nil, nil }
func (g storeGuard) Pending(context.Context) ([]orchd.GrantRequest, error) {
	rows, err := g.db.PendingGrantRequests(g.ctx)
	if err != nil {
		return nil, err
	}
	result := make([]orchd.GrantRequest, 0, len(rows))
	for _, row := range rows {
		result = append(result, *row)
	}
	return result, nil
}
func (g storeGuard) Request(_ context.Context, action types.GrantAction, by *string, reuse bool) (orchd.GrantRequest, error) {
	return g.request(action, by, reuse)
}
func (g storeGuard) Gate(_ context.Context, action types.GrantAction, by *string) (types.GateVerdict, error) {
	id, err := g.db.AdmissibleGrant(g.ctx, action, int64(g.now()))
	if err != nil {
		return types.GateVerdict{}, err
	}
	if id != nil {
		return types.GateVerdict{Granted: true}, nil
	}
	request, err := g.request(action, by, true)
	if err != nil {
		return types.GateVerdict{}, err
	}
	return types.GateVerdict{Granted: false, RequestID: request.Id}, nil
}
func (g storeGuard) Spend(_ context.Context, action types.GrantAction, by *string) (bool, error) {
	id, err := g.db.AdmissibleGrant(g.ctx, action, int64(g.now()))
	if err != nil || id == nil {
		return false, err
	}
	if err := g.db.SpendGrant(g.ctx, *id, by, int64(g.now())); err != nil {
		return false, err
	}
	return true, nil
}
func (g storeGuard) Approve(context.Context, string) (float64, error) {
	return 0, refusalError("approval is not available")
}
func (g storeGuard) Deny(context.Context, string) error {
	return refusalError("denial is not available")
}
func (g storeGuard) Challenge(context.Context, string) (types.GuardChallenge, error) {
	return types.GuardChallenge{}, refusalError("signing is not available")
}
func (g storeGuard) ApproveSigned(context.Context, string, string, string) (float64, error) {
	return 0, refusalError("signing is not available")
}

type refusalError string

func (e refusalError) Error() string { return string(e) }
