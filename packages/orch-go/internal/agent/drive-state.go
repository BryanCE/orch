package agent

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var unleased = orchd.DriveState{Kind: orchd.DriveStateKindUnleased, Owner: shared.NoOrchDriver, Mine: false}
var holderGone = orchd.DriveState{Kind: orchd.DriveStateKindUnleased, Owner: shared.DeadHolderDriver, Mine: false}

// driveStateFrom answers who drives the agent this id addresses.
func driveStateFrom(agentID string, facts shared.LeaseFacts, currentOrchID *string) (orchd.DriveState, error) {
	view, err := facts.ViewOf(agentID)
	if err != nil {
		return orchd.DriveState{}, err
	}
	if view == nil || view.HeldBy == nil {
		return unleased, nil
	}
	alive, err := facts.HolderAlive(view.HeldBy.OrchId)
	if err != nil {
		return orchd.DriveState{}, err
	}
	if !alive {
		return holderGone, nil
	}
	owner := view.HeldBy.OrchId
	if holder, err := facts.ViewOf(view.HeldBy.OrchId); err != nil {
		return orchd.DriveState{}, err
	} else if holder != nil {
		owner = holder.Name
	}
	mine := currentOrchID != nil && view.HeldBy.OrchId == *currentOrchID
	return orchd.DriveState{Kind: orchd.DriveStateKindLeased, Owner: owner, Mine: mine}, nil
}

// StoreLeaseFacts returns lease facts for one agent, read from the store on demand.
func StoreLeaseFacts(ctx context.Context, s *store.Store, linked map[orchd.HostId]store.LinkedHost) shared.LeaseFacts {
	return shared.LeaseFacts{
		ViewOf: func(agentID string) (*orchd.AgentView, error) {
			return s.AgentView(ctx, agentID)
		},
		HolderAlive: func(holderID string) (bool, error) {
			return processplace.RecordedProcessIsLive(ctx, s, holderID, linked)
		},
	}
}

// DeriveDriveState is one agent's drive state, read from the store on demand. An unreadable store
// means orch cannot name a driver, and "no orch driving it" is the honest answer.
func DeriveDriveState(ctx context.Context, agentID string, options types.DriveStateOptions, s *store.Store, linked map[orchd.HostId]store.LinkedHost) orchd.DriveState {
	state, err := driveStateFrom(agentID, StoreLeaseFacts(ctx, s, linked), options.CurrentOrchID)
	if err != nil {
		return unleased
	}
	return state
}

// FleetLeaseFacts returns lease facts for the whole fleet from one read: the views passed in,
// the open processes read once, and each holder's liveness asked once.
func FleetLeaseFacts(ctx context.Context, s *store.Store, views map[string]orchd.AgentView, linked map[orchd.HostId]store.LinkedHost) shared.LeaseFacts {
	processes := map[string]store.StoredProcess(nil)
	processesRead := false
	processReadErr := error(nil)
	liveness := map[string]bool{}
	known := map[string]bool{}
	return shared.LeaseFacts{
		ViewOf: func(id string) (*orchd.AgentView, error) {
			view, ok := views[id]
			if !ok {
				return nil, nil
			}
			return &view, nil
		},
		HolderAlive: func(holderID string) (bool, error) {
			if known[holderID] {
				return liveness[holderID], nil
			}
			if !processesRead {
				processes, processReadErr = s.CurrentProcesses(ctx)
				processesRead = true
				if processReadErr != nil {
					return false, processReadErr
				}
			}
			if processReadErr != nil {
				return false, processReadErr
			}
			process, exists := processes[holderID]
			alive := false
			if exists {
				state, err := processplace.ProcessLiveness(process.HostedProcess, linked)
				if err != nil {
					return false, err
				}
				alive = state != orchd.LivenessDead
			}
			known[holderID] = true
			liveness[holderID] = alive
			return alive, nil
		},
	}
}

// FleetDriveStates returns the whole fleet's drive states off lease facts already read.
func FleetDriveStates(facts shared.LeaseFacts, currentOrchID *string) func(agentID string) (orchd.DriveState, error) {
	return func(agentID string) (orchd.DriveState, error) {
		return driveStateFrom(agentID, facts, currentOrchID)
	}
}
