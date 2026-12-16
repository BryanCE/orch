package handlers

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CheckHost brings a host's link up and reports it; refuses with why the host is offline.
func CheckHost(ctx context.Context, state *server.DaemonState, params wire.HostCheckParams) (wire.HostCheckResult, error) {
	hostLink, err := state.Hosts.Link(params.Name)
	if err != nil {
		return wire.HostCheckResult{}, err
	}
	if _, err := hostLink.RequireUp(ctx); err != nil {
		return wire.HostCheckResult{}, err
	}
	return hostLink.View(ctx)
}

// agentHostActs is what to do with an agent, by where it runs.
type agentHostActs[T any] struct {
	// Here runs when the agent runs on this orchd's host: this orchd's own code answers, with the proof.
	Here func(ctx context.Context, agent types.HereAgent) (T, error)
	// There runs when the agent runs on a linked host, whose link is up.
	There func(ctx context.Context, hostLink *link.HostLink, host types.LinkedHost) (T, error)
}

// atAgentHost acts on an agent where it runs: here, or over its host's link once that link is up. An
// offline host refuses with when it was last seen; a host orch has no link to refuses by name.
func atAgentHost[T any](ctx context.Context, state *server.DaemonState, key string, act agentHostActs[T]) (T, error) {
	var zero T
	db := state.Store.Get()
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return zero, err
	}
	place, err := processplace.PlaceAgent(ctx, db, key, linked)
	if err != nil {
		return zero, err
	}
	switch placed := place.(type) {
	case types.HereAgentPlace:
		return act.Here(ctx, placed.Agent)
	case types.LinkedAgentPlace:
		hostLink, err := state.Hosts.Link(placed.Host.Name)
		if err != nil {
			return zero, err
		}
		if _, err := hostLink.RequireUp(ctx); err != nil {
			return zero, err
		}
		return act.There(ctx, hostLink, placed.Host)
	case types.UnreachableAgentPlace:
		known, err := db.HostByID(ctx, placed.Host)
		if err != nil {
			return zero, err
		}
		name := string(placed.Host)
		if known != nil {
			name = known.Name
		}
		return zero, fmt.Errorf("%s runs on host %s, which orch has no link to", key, name)
	default:
		return zero, fmt.Errorf("unknown agent place %v", place)
	}
}

// driveWaitMs is how long the far orchd may take over one drive verb, beyond the link's own request
// time: as long as that verb waits on its agent there.
func driveWaitMs(timeouts types.OrchSettingsTimeouts, request orchd.PeerDrive) (int64, error) {
	variant, err := request.Variant()
	if err != nil {
		return 0, err
	}
	switch v := variant.(type) {
	case orchd.PeerDriveModel:
		return timeouts.AdapterCommandMS, nil
	case orchd.PeerDriveClear:
		return timeouts.ResetReadyMS, nil
	case orchd.PeerDriveAbort:
		return timeouts.AbortGapMS, nil
	case orchd.PeerDriveLifecycle:
		// A restart waits on the old harness to quit, then on the new one to come up.
		return 2 * timeouts.ResetReadyMS, nil
	case orchd.PeerDriveDispatch, orchd.PeerDriveMessage, orchd.PeerDriveRename, orchd.PeerDriveClose, orchd.PeerDriveReap, orchd.PeerDrivePane:
		return 0, nil
	case orchd.PeerDriveWait:
		return v.TimeoutMs, nil
	}
	return 0, fmt.Errorf("unknown peer drive %v", request)
}

// driveOnHost asks a linked host's orchd to do a drive or kill verb on its agent, and reads its answer
// as the one that verb gives. This orchd has ruled on the verb already.
func driveOnHost(ctx context.Context, state *server.DaemonState, hostLink *link.HostLink, request orchd.PeerDrive) (orchd.PeerDriveResult, error) {
	settings, err := state.Services.Settings.Current()
	if err != nil {
		return orchd.PeerDriveResult{}, err
	}
	wait, err := driveWaitMs(settings.Timeouts, request)
	if err != nil {
		return orchd.PeerDriveResult{}, err
	}
	answer, err := link.Deliver(ctx, hostLink, wire.PeerDriveCall(request), wait)
	if err != nil {
		return orchd.PeerDriveResult{}, err
	}
	asked, err := request.Kind()
	if err != nil {
		return orchd.PeerDriveResult{}, err
	}
	answered, err := answer.Kind()
	if err != nil {
		return orchd.PeerDriveResult{}, err
	}
	if !answeredFor(answered, asked) {
		return orchd.PeerDriveResult{}, fmt.Errorf("%s answered %s to %s", hostLinkName(hostLink), answered, asked)
	}
	return answer, nil
}

// driveThere is an agentHostActs There arm: it sends one drive to the agent's host, reads the answer
// as its arm R, and shapes that as T.
func driveThere[R, T any](state *server.DaemonState, build func() (orchd.PeerDrive, error), read func(orchd.PeerDriveResult) (R, error), shape func(R) T) func(context.Context, *link.HostLink, types.LinkedHost) (T, error) {
	return func(ctx context.Context, hostLink *link.HostLink, _ types.LinkedHost) (T, error) {
		var zero T
		drive, err := build()
		if err != nil {
			return zero, err
		}
		answer, err := driveOnHost(ctx, state, hostLink, drive)
		if err != nil {
			return zero, err
		}
		arm, err := read(answer)
		if err != nil {
			return zero, err
		}
		return shape(arm), nil
	}
}

// hostLinkName is the name of the host a link goes to, read from its view.
func hostLinkName(hostLink *link.HostLink) string {
	view, err := hostLink.View(context.Background())
	if err != nil {
		return ""
	}
	return view.Name
}

func answeredFor(answered orchd.PeerDriveResultKind, asked orchd.PeerDriveKind) bool {
	return string(answered) == string(asked)
}

// expectVariant reads a linked host's drive answer as the variant V that its drive gets. Any other variant is a refusal.
func expectVariant[V orchd.PeerDriveResultVariant](answer orchd.PeerDriveResult) (V, error) {
	var zero V
	variant, err := answer.Variant()
	if err != nil {
		return zero, err
	}
	switch typed := variant.(type) {
	case V:
		return typed, nil
	}
	return zero, fmt.Errorf("a linked host answered %T, not %T", variant, zero)
}

// AgentReaderOf is the reader of the agents this orchd runs.
func AgentReaderOf(state *server.DaemonState) agent.AgentReader {
	return agent.AgentReader{
		OrchDir:     state.Directory,
		PackageRoot: state.PackageRoot(),
		Logger:      state.Services.Logger,
		Held:        func() agent.AgentReadHeld { return state.Held },
		Store:       state.Store.Get(),
		Presence:    state.Presence,
		Backends:    state.Backends,
	}
}

// ReadAgentAnywhere reads an agent's result or session tail from the store that holds it: this one, or
// its linked host's orchd over the link. The answer names that host.
func ReadAgentAnywhere(ctx context.Context, state *server.DaemonState, params wire.AgentReadParams) (wire.AgentReadResult, error) {
	db := state.Store.Get()
	mayResolve, err := entities.CallerMayResolveFor(ctx, db, params.Caller, orchd.Entity{Key: params.Key})
	if err != nil {
		return wire.AgentReadResult{}, err
	}
	if !mayResolve {
		return wire.AgentReadResult{}, entities.RefuseForeignTarget(params.Key)
	}
	return atAgentHost(ctx, state, params.Key, agentHostActs[wire.AgentReadResult]{
		Here: func(ctx context.Context, here types.HereAgent) (wire.AgentReadResult, error) {
			reading, err := agent.ReadAgent(ctx, AgentReaderOf(state), here, params.Read)
			if err != nil {
				return wire.AgentReadResult{}, err
			}
			return wire.AgentReadResult{Reading: reading}, nil
		},
		There: func(ctx context.Context, hostLink *link.HostLink, host types.LinkedHost) (wire.AgentReadResult, error) {
			reading, err := link.Call(ctx, hostLink, wire.PeerReadCall(orchd.PeerReadRequest{Key: params.Key, Read: params.Read}), 0)
			if err != nil {
				return wire.AgentReadResult{}, err
			}
			name := host.Name
			return wire.AgentReadResult{Host: orchd.Some(name), Reading: reading}, nil
		},
	})
}

// ForgetHost drops the link and the id the name was bound to, so the next host to answer on its route binds it.
func ForgetHost(ctx context.Context, state *server.DaemonState, params wire.HostForgetParams) (wire.HostForgetResult, error) {
	hostLink, err := state.Hosts.Link(params.Name)
	if err != nil {
		return wire.HostForgetResult{}, err
	}
	hostLink.Close()
	if err := state.Store.Get().UnbindHostName(ctx, params.Name); err != nil {
		return wire.HostForgetResult{}, err
	}
	return wire.HostForgetResult{Name: params.Name}, nil
}
