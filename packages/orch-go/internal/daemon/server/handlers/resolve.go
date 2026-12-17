package handlers

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ownershipOf is the holder of a key and whether the caller owns it.
func ownershipOf(ctx context.Context, thisHost hosts.Here, db *store.Store, credential orchd.Caller, key types.AgentId) (orchd.Optional[string], bool, error) {
	lease, err := db.CurrentLease(ctx, key)
	if err != nil {
		return orchd.Optional[string]{}, false, err
	}
	var holder orchd.Optional[string]
	if lease != nil {
		holder = orchd.Some(string(lease.OrchID))
	}
	owns, err := authority.CallerOwns(ctx, thisHost, db, credential, key, holder)
	if err != nil {
		return orchd.Optional[string]{}, false, err
	}
	return holder, owns, nil
}

// ResolveTargetEntity resolves one target, inside orchd, for the caller the credential names.
func ResolveTargetEntity(ctx context.Context, state *server.DaemonState, params wire.ResolveTargetParams) (wire.ResolveTargetResult, error) {
	db := state.Store.Get()
	settings, err := state.Services.GlobalSettings()
	if err != nil {
		return wire.ResolveTargetResult{}, err
	}
	opts := entities.ResolveOptions{}
	if params.All.Set && params.All.Value {
		opts.All = true
	}
	if params.CrossSpace.Set && params.CrossSpace.Value {
		opts.CrossSpace = true
	}
	entity, err := entities.ResolveTargetFor(ctx, state.Here, db, state.Presence, settings, state.Census, params.Caller, params.Target, &opts)
	if err != nil {
		return wire.ResolveTargetResult{}, err
	}
	view, err := db.AgentView(ctx, types.AgentId(entity.Key))
	if err != nil {
		return wire.ResolveTargetResult{}, err
	}
	holder, owns, err := ownershipOf(ctx, state.Here, db, params.Caller, types.AgentId(entity.Key))
	if err != nil {
		return wire.ResolveTargetResult{}, err
	}
	return wire.ResolveTargetResult{Entity: entity, View: view, Holder: holder, CallerOwns: owns}, nil
}

// lifecyclePlace is where a resolved agent runs, as the caller is told it: the pane coordinates of
// one on this machine, or only the name of the host whose orchd acts on it. A target with no agent
// row is a pane this machine's plexer listed, so its coordinates are this machine's.
func lifecyclePlace(ctx context.Context, thisHost hosts.Here, db *store.Store, resolution entities.LifecycleResolution) (orchd.LifecyclePlace, error) {
	here, err := hereLifecyclePlace(resolution)
	if err != nil {
		return orchd.LifecyclePlace{}, err
	}
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return orchd.LifecyclePlace{}, err
	}
	place, err := processplace.PlaceAgentIfAny(ctx, thisHost, db, resolution.Key, linked)
	if err != nil {
		return orchd.LifecyclePlace{}, err
	}
	if place == nil {
		return here, nil
	}
	switch p := place.(type) {
	case types.HereAgentPlace:
		return here, nil
	case types.LinkedAgentPlace:
		return hostLifecyclePlace(p.Host.Name)
	case types.UnreachableAgentPlace:
		name := string(p.Host)
		host, err := db.HostByID(ctx, p.Host)
		if err != nil {
			return orchd.LifecyclePlace{}, err
		}
		if host != nil {
			name = host.Name
		}
		return hostLifecyclePlace(name)
	default:
		return orchd.LifecyclePlace{}, fmt.Errorf("unknown agent place %v", place)
	}
}

// hereLifecyclePlace is the pane coordinates of an agent on this machine.
func hereLifecyclePlace(resolution entities.LifecycleResolution) (orchd.LifecyclePlace, error) {
	return orchd.NewLifecyclePlaceHere(orchd.LifecyclePlaceHere{Kind: "here", Plexer: resolution.BackendID, Handle: resolution.Handle})
}

// hostLifecyclePlace is the name of the linked host that runs an agent.
func hostLifecyclePlace(host string) (orchd.LifecyclePlace, error) {
	return orchd.NewLifecyclePlaceHost(orchd.LifecyclePlaceHost{Kind: "host", Host: host})
}

// ResolveLifecycleEntity resolves the target of a lifecycle verb for the caller.
func ResolveLifecycleEntity(ctx context.Context, state *server.DaemonState, params wire.ResolveLifecycleParams) (wire.ResolveLifecycleResult, error) {
	db := state.Store.Get()
	settings, err := state.Services.GlobalSettings()
	if err != nil {
		return wire.ResolveLifecycleResult{}, err
	}
	resolution, err := entities.LifecycleResolutionFor(ctx, state.Here, state.Backends, db, state.Presence, settings, params.Caller, params.Target)
	if err != nil {
		return wire.ResolveLifecycleResult{}, err
	}
	place, err := lifecyclePlace(ctx, state.Here, db, resolution)
	if err != nil {
		return wire.ResolveLifecycleResult{}, err
	}
	holder, owns, err := ownershipOf(ctx, state.Here, db, params.Caller, types.AgentId(resolution.Key))
	if err != nil {
		return wire.ResolveLifecycleResult{}, err
	}
	return wire.ResolveLifecycleResult{Entity: resolution.Entity, Key: resolution.Key, View: resolution.View, Place: place, Holder: holder, CallerOwns: owns}, nil
}
