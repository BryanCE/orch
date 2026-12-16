package agent

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// unleasedBy is the drive state of an agent no orch drives, shown with the reason as its owner.
func unleasedBy(reason string) orchd.DriveState {
	return orchd.DriveState{Kind: orchd.DriveStateKindUnleased, Owner: reason, Mine: false}
}

// driveStateFrom answers who drives the agent this id addresses.
func driveStateFrom(agentID types.AgentId, facts shared.LeaseFacts, currentOrchID orchd.Optional[string]) (orchd.DriveState, error) {
	view, err := facts.ViewOf(agentID)
	if err != nil {
		return orchd.DriveState{}, err
	}
	if view == nil || view.HeldBy == nil {
		return unleasedBy(shared.NoOrchDriver), nil
	}
	alive, err := facts.HolderAlive(types.AgentId(view.HeldBy.OrchId))
	if err != nil {
		return orchd.DriveState{}, err
	}
	if !alive {
		return unleasedBy(shared.DeadHolderDriver), nil
	}
	owner := view.HeldBy.OrchId
	if holder, err := facts.ViewOf(types.AgentId(view.HeldBy.OrchId)); err != nil {
		return orchd.DriveState{}, err
	} else if holder != nil {
		owner = holder.Name
	}
	mine := currentOrchID == orchd.Some(view.HeldBy.OrchId)
	return orchd.DriveState{Kind: orchd.DriveStateKindLeased, Owner: owner, Mine: mine}, nil
}

// storeLeaseFacts returns lease facts for one agent, read from the store on demand.
func storeLeaseFacts(ctx context.Context, liveness *processplace.Liveness, s *store.Store, linked map[orchd.HostId]store.LinkedHost) shared.LeaseFacts {
	return shared.LeaseFacts{
		ViewOf: func(agentID types.AgentId) (*orchd.AgentView, error) {
			return s.AgentView(ctx, agentID)
		},
		HolderAlive: func(holderID types.AgentId) (bool, error) {
			return liveness.AgentIsLive(ctx, holderID, linked)
		},
	}
}

// DeriveDriveState is one agent's drive state, read from the store on demand. An unreadable store
// means orch cannot name a driver, and "no orch driving it" is the honest answer.
func DeriveDriveState(ctx context.Context, liveness *processplace.Liveness, agentID types.AgentId, options types.DriveStateOptions, s *store.Store, linked map[orchd.HostId]store.LinkedHost) orchd.DriveState {
	state, err := driveStateFrom(agentID, storeLeaseFacts(ctx, liveness, s, linked), options.CurrentOrchID)
	if err != nil {
		return unleasedBy(shared.NoOrchDriver)
	}
	return state
}

// FleetLeaseFacts returns lease facts for the whole fleet from one read: the views passed in,
// the open processes read once, and each holder's liveness asked once.
func FleetLeaseFacts(ctx context.Context, liveness *processplace.Liveness, s *store.Store, views map[string]orchd.AgentView, linked map[orchd.HostId]store.LinkedHost) shared.LeaseFacts {
	processes := map[string]store.StoredProcess(nil)
	processesRead := false
	processReadErr := error(nil)
	aliveOf := map[types.AgentId]bool{}
	return shared.LeaseFacts{
		ViewOf: shared.ViewLookup(views),
		HolderAlive: func(holderID types.AgentId) (bool, error) {
			if alive, asked := aliveOf[holderID]; asked {
				return alive, nil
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
			process, exists := processes[string(holderID)]
			alive := false
			if exists {
				state, err := liveness.Process(ctx, process.HostedProcess, linked)
				if err != nil {
					return false, err
				}
				alive = state != orchd.LivenessDead
			}
			aliveOf[holderID] = alive
			return alive, nil
		},
	}
}

// FleetDriveStates returns the whole fleet's drive states off lease facts already read.
func FleetDriveStates(facts shared.LeaseFacts, currentOrchID orchd.Optional[string]) func(agentID types.AgentId) (orchd.DriveState, error) {
	return func(agentID types.AgentId) (orchd.DriveState, error) {
		return driveStateFrom(agentID, facts, currentOrchID)
	}
}
