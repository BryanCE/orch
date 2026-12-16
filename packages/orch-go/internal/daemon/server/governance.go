package server

import (
	"context"
	"encoding/json"
	"fmt"

	selfid "github.com/BryanCE/orch/packages/orch-go/internal/identity/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// stampGovernance resolves who a governed write comes from and stamps its raw params.
func stampGovernance(ctx context.Context, state *DaemonState, params json.RawMessage) (json.RawMessage, error) {
	value, err := schema.Decode(params)
	if err != nil {
		return nil, err
	}
	if value.Kind != schema.Object {
		return nil, fmt.Errorf("governance params must be an object")
	}
	callerValue := value.Get("caller")
	if callerValue == nil {
		return nil, fmt.Errorf("a governed write must carry the caller's credential: orchd stamps who it comes from, and a client never says it.")
	}
	var credential orchd.Caller
	if err := json.Unmarshal(schema.Encode(callerValue), &credential); err != nil {
		return nil, err
	}
	db := state.Store.Get()
	kind, err := authority.CallerKindOf(ctx, db, credential)
	if err != nil {
		return nil, err
	}
	if value.Get("steal") != nil && value.Get("steal").Kind == schema.Bool && value.Get("steal").Bool && kind != orchd.CallerKindOperator {
		return nil, operatorOnly("--steal")
	}
	if value.Get("crossSpace") != nil && value.Get("crossSpace").Kind == schema.Bool && value.Get("crossSpace").Bool && kind != orchd.CallerKindOperator {
		return nil, operatorOnly("--space")
	}
	withoutActor(value)
	self, err := selfid.SelfIdentityOf(ctx, db, credential)
	if err != nil {
		return nil, err
	}
	if self == nil {
		return schema.Encode(value), nil
	}
	value.Set("actor", &schema.Value{Kind: schema.String, Str: self.ID})
	space, err := selfid.SpaceOfAgent(ctx, db, self.ID)
	if err != nil {
		return nil, err
	}
	if space.Set {
		value.Set("actorSpace", &schema.Value{Kind: schema.String, Str: space.Value})
	}
	value.Set("actorIsOperator", &schema.Value{Kind: schema.Bool, Bool: kind == orchd.CallerKindOperator})
	return schema.Encode(value), nil
}

// governedParams returns locally stamped params, or removes actor fields from a peer-governed write.
func governedParams(ctx context.Context, state *DaemonState, params json.RawMessage, peer orchd.Optional[orchd.HostId]) (json.RawMessage, error) {
	if !peer.Set {
		return stampGovernance(ctx, state, params)
	}
	value, err := schema.Decode(params)
	if err != nil {
		return nil, err
	}
	if value.Kind != schema.Object {
		return nil, fmt.Errorf("governance params must be an object")
	}
	withoutActor(value)
	return schema.Encode(value), nil
}

// governed wraps a handler so its raw params are stamped before it runs.
func Governed(state *DaemonState, handler types.RpcHandler) types.RpcHandler {
	return func(ctx context.Context, params json.RawMessage, emit types.RpcEventEmitter, request types.RpcRequestContext) (json.RawMessage, error) {
		stamped, err := stampGovernance(ctx, state, params)
		if err != nil {
			return nil, err
		}
		return handler(ctx, stamped, emit, request)
	}
}

// GovernedOrPeer wraps a handler that accepts writes governed by a linked host.
func GovernedOrPeer(state *DaemonState, handler types.RpcHandler) types.RpcHandler {
	return func(ctx context.Context, params json.RawMessage, emit types.RpcEventEmitter, request types.RpcRequestContext) (json.RawMessage, error) {
		stamped, err := governedParams(ctx, state, params, request.Peer)
		if err != nil {
			return nil, err
		}
		return handler(ctx, stamped, emit, request)
	}
}

func withoutActor(value *schema.Value) {
	for _, key := range []string{"actor", "actorSpace", "actorIsOperator"} {
		util.RemoveObjectField(value, key)
	}
}

func operatorOnly(flag string) error {
	return fmt.Errorf("%s is operator-only: a driving session may only touch agents it holds.", flag)
}
