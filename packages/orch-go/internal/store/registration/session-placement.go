package registration

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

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
		if input.PlexerID.Set && !pane.Plexer.Set {
			if err := s.SetAgentPlexer(ctx, *here, input.PlexerID.Value); err != nil {
				return err
			}
		}
		if input.Handle.Set && pane.Handle != input.Handle {
			if err := s.SetHandle(ctx, *here, int64(input.Now), input.Handle.Value); err != nil {
				return err
			}
		}
	}
	if input.Space.Set {
		environment, err := s.EnvironmentOf(ctx, agentID)
		if err != nil {
			return err
		}
		if orchd.OfPointer(environment.Space) != input.Space {
			return s.SetSpace(ctx, agentID, int64(input.Now), input.Space.Value)
		}
	}
	return nil
}
