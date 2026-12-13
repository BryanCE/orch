package registration

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// differsFrom is true when a stored value is not the one a session states: an unset value differs from any stated one.
func differsFrom(current *string, stated string) bool {
	return current == nil || *current != stated
}

// PlaceSession places the session's environment after its identity transaction commits.
func PlaceSession(ctx context.Context, s *store.Store, agentID string, input types.SessionAgentInput) error {
	linked, err := s.LinkedHosts(ctx)
	if err != nil {
		return err
	}
	place, err := processplace.PlaceAgent(ctx, s, agentID, linked)
	if err != nil {
		return err
	}
	if here := processplace.HereOrNull(place); here != nil {
		pane, err := s.PaneOf(ctx, *here)
		if err != nil {
			return err
		}
		if input.PlexerID != nil && pane.Plexer == nil {
			if err := s.SetAgentPlexer(ctx, *here, *input.PlexerID); err != nil {
				return err
			}
		}
		if input.Handle != nil && differsFrom(pane.Handle, *input.Handle) {
			if err := s.SetHandle(ctx, *here, int64(input.Now), *input.Handle); err != nil {
				return err
			}
		}
	}
	if input.Space != nil {
		environment, err := s.EnvironmentOf(ctx, agentID)
		if err != nil {
			return err
		}
		if differsFrom(environment.Space, *input.Space) {
			return s.SetSpace(ctx, agentID, int64(input.Now), *input.Space)
		}
	}
	return nil
}
