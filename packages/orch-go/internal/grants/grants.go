// Package grants composes the store's grant rows into grant guards.
package grants

import (
	"context"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// StoreGrants asks, gates and spends grants in the store.
func StoreGrants(ctx context.Context, db *store.Store, now func() time.Time) storeGuard {
	request := func(ctx context.Context, action types.GrantAction, by orchd.Optional[string], reuse bool) (orchd.GrantRequest, error) {
		if reuse {
			pending, err := db.PendingGrantFor(ctx, action)
			if err != nil {
				return orchd.GrantRequest{}, err
			}
			if pending != nil {
				return *pending, nil
			}
		}
		request, err := db.RecordGrantRequest(ctx, action, by, now().UnixMilli())
		if err != nil {
			return orchd.GrantRequest{}, err
		}
		return *request, nil
	}
	return storeGuard{db: db, now: now, request: request}
}

// storeGuard asks, gates and spends grants in the store, with no signer.
type storeGuard struct {
	db      *store.Store
	now     func() time.Time
	request func(context.Context, types.GrantAction, orchd.Optional[string], bool) (orchd.GrantRequest, error)
}

func (g storeGuard) Signing(context.Context) (*types.GrantSigning, error) { return nil, nil }
func (g storeGuard) Signer(context.Context) (*types.GrantSigner, error)   { return nil, nil }
func (g storeGuard) Pending(ctx context.Context) ([]orchd.GrantRequest, error) {
	rows, err := g.db.PendingGrantRequests(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]orchd.GrantRequest, 0, len(rows))
	for _, row := range rows {
		result = append(result, *row)
	}
	return result, nil
}
func (g storeGuard) Request(ctx context.Context, action types.GrantAction, by orchd.Optional[string], reuse bool) (orchd.GrantRequest, error) {
	return g.request(ctx, action, by, reuse)
}
func (g storeGuard) Gate(ctx context.Context, action types.GrantAction, by orchd.Optional[string]) (types.GateVerdict, error) {
	now := g.now().UnixMilli()
	id, err := g.db.AdmissibleGrant(ctx, action, now)
	if err != nil {
		return types.GateVerdict{}, err
	}
	if id != nil {
		return types.GateVerdict{Granted: true}, nil
	}
	request, err := g.request(ctx, action, by, true)
	if err != nil {
		return types.GateVerdict{}, err
	}
	return types.GateVerdict{Granted: false, RequestID: types.RequestId(request.Id)}, nil
}
func (g storeGuard) Spend(ctx context.Context, action types.GrantAction, by orchd.Optional[string]) (bool, error) {
	spent := false
	now := g.now().UnixMilli()
	err := g.db.Atomically(ctx, func(ctx context.Context) error {
		id, err := g.db.AdmissibleGrant(ctx, action, now)
		if err != nil || id == nil {
			return err
		}
		if err := g.db.SpendGrant(ctx, *id, by, now); err != nil {
			return err
		}
		spent = true
		return nil
	})
	return spent, err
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
