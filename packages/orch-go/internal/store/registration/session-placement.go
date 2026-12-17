package registration

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// PlaceSession places the session's environment after its identity transaction commits.
func PlaceSession(ctx context.Context, thisHost hosts.Here, s *store.Store, agentID types.AgentId, input types.SessionAgentInput) error {
	linked, err := s.LinkedHosts(ctx)
	if err != nil {
		return err
	}
	place, err := processplace.PlaceAgent(ctx, thisHost, s, string(agentID), linked)
	if err != nil {
		return err
	}
	if here := processplace.HereOrNull(place); here != nil {
		if err := writePlacedPane(ctx, s, *here, input); err != nil {
			return err
		}
	}
	return writeSessionSpace(ctx, s, agentID, input)
}

// writePlacedPane states the plexer and handle a session carries for the pane the agent runs in, where the pane
// does not yet have them.
func writePlacedPane(ctx context.Context, s *store.Store, here types.HereAgent, input types.SessionAgentInput) error {
	pane, err := s.PaneOf(ctx, here)
	if err != nil {
		return err
	}
	if input.PlexerID.Set && !pane.Plexer.Set {
		if err := s.SetAgentPlexer(ctx, here, types.BackendId(input.PlexerID.Value)); err != nil {
			return err
		}
	}
	if input.Handle.Set && pane.Handle != input.Handle {
		if err := s.SetHandle(ctx, here, int64(input.Now), input.Handle.Value); err != nil {
			return err
		}
	}
	return nil
}

// writeSessionSpace moves the agent to the space a session names, when that differs from the one it is in.
func writeSessionSpace(ctx context.Context, s *store.Store, agentID types.AgentId, input types.SessionAgentInput) error {
	if !input.Space.Set {
		return nil
	}
	environment, err := s.EnvironmentOf(ctx, agentID)
	if err != nil {
		return err
	}
	if environment.Space != input.Space {
		return s.SetSpace(ctx, agentID, int64(input.Now), types.SpaceId(input.Space.Value))
	}
	return nil
}
