package grants

import (
	"context"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// askedByParam marks a request held for another host to decide.
const askedByParam = "asked_by"

// forHostParam marks the asking-host copy of a linked request.
const forHostParam = "for_host"

// originAction marks an action for the host that decides it.
func originAction(action types.GrantAction, origin orchd.HostId) types.GrantAction {
	params := cloneParams(action.Params)
	params[askedByParam] = string(origin)
	action.Params = params
	return action
}

// ForHostAction creates the action the human approves for a linked host's request.
func ForHostAction(request orchd.GrantRequest, host string) types.GrantAction {
	params := cloneParams(request.Params)
	params[forHostParam] = host
	return types.GrantAction{Kind: types.GrantKind(request.Kind), Params: params}
}

// IsLinkedRequest reports whether request is one half of a linked pair.
func IsLinkedRequest(request orchd.GrantRequest) bool {
	_, asked := request.Params[askedByParam]
	_, hosted := request.Params[forHostParam]
	return asked || hosted
}
func cloneParams(params map[string]string) map[string]string {
	cloned := make(map[string]string, len(params))
	for key, value := range params {
		cloned[key] = value
	}
	return cloned
}

// OriginGrants manages grants for work this host runs for origin.
func OriginGrants(ctx context.Context, db *store.Store, origin orchd.HostId, now func() time.Time) originGuard {
	return originGuard{GrantLayerGuard: StoreGrants(ctx, db, now), ctx: ctx, db: db, origin: origin}
}

// originGuard manages the grants for work this host runs for another host.
type originGuard struct {
	types.GrantLayerGuard
	ctx    context.Context
	db     *store.Store
	origin orchd.HostId
}

func (g originGuard) Pending(context.Context) ([]orchd.GrantRequest, error) {
	return OriginRequests(g.ctx, g.db, g.origin)
}
func (g originGuard) Request(ctx context.Context, action types.GrantAction, by orchd.Optional[string], reuse bool) (orchd.GrantRequest, error) {
	return g.GrantLayerGuard.Request(ctx, originAction(action, g.origin), by, reuse)
}
func (g originGuard) Gate(ctx context.Context, action types.GrantAction, by orchd.Optional[string]) (types.GateVerdict, error) {
	return g.GrantLayerGuard.Gate(ctx, originAction(action, g.origin), by)
}
func (g originGuard) Spend(ctx context.Context, action types.GrantAction, by orchd.Optional[string]) (bool, error) {
	return g.GrantLayerGuard.Spend(ctx, originAction(action, g.origin), by)
}
func (g originGuard) Approve(context.Context, string) (float64, error) {
	return 0, GuardRefusal{Code: GuardRefusalCode("signing-off"), Message: decidedThere}
}
func (g originGuard) Deny(context.Context, string) error {
	return GuardRefusal{Code: GuardRefusalCode("signing-off"), Message: decidedThere}
}
func (g originGuard) Challenge(context.Context, string) (types.GuardChallenge, error) {
	return types.GuardChallenge{}, GuardRefusal{Code: GuardRefusalCode("signing-off"), Message: decidedThere}
}
func (g originGuard) ApproveSigned(context.Context, string, string, string) (float64, error) {
	return 0, GuardRefusal{Code: GuardRefusalCode("signing-off"), Message: decidedThere}
}
func (g originGuard) SetSigning(context.Context, types.SigningChoice, *orchd.EnrolledKey) (types.SigningStep, error) {
	return types.SigningStep{}, GuardRefusal{Code: GuardRefusalCode("signing-off"), Message: decidedThere}
}

const decidedThere = "this request is decided on the host that asked for its agent: the human answers it there, with orch grant"

// OriginRequests returns requests waiting for origin, without their marking parameter.
func OriginRequests(ctx context.Context, db *store.Store, origin orchd.HostId) ([]orchd.GrantRequest, error) {
	rows, err := db.PendingGrantRequests(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]orchd.GrantRequest, 0)
	for _, row := range rows {
		if row.Params[askedByParam] != string(origin) {
			continue
		}
		request := *row
		request.Params = cloneParams(row.Params)
		delete(request.Params, askedByParam)
		result = append(result, request)
	}
	return result, nil
}

// DecideOriginRequest records origin's decision on a request waiting for that host.
func DecideOriginRequest(ctx context.Context, db *store.Store, id string, origin orchd.HostId, decision string, ttlMs, now float64) (orchd.Optional[float64], error) {
	rows, err := OriginRequests(ctx, db, origin)
	if err != nil {
		return orchd.Optional[float64]{}, err
	}
	found := false
	for _, row := range rows {
		if row.Id == id {
			found = true
			break
		}
	}
	if !found {
		return orchd.Optional[float64]{}, fmt.Errorf("no grant request %s waits for the host asking", id)
	}
	var expires orchd.Optional[float64]
	if decision == "approve" {
		value := now + ttlMs
		expires = orchd.Some(value)
	}
	if decision != "approve" && decision != "deny" {
		return orchd.Optional[float64]{}, fmt.Errorf("invalid decision %q", decision)
	}
	if err := db.DecideGrantRequest(ctx, id, decision, int64(now), func() *int64 {
		if !expires.Set {
			return nil
		}
		value := int64(expires.Value)
		return &value
	}()); err != nil {
		return orchd.Optional[float64]{}, err
	}
	return expires, nil
}
