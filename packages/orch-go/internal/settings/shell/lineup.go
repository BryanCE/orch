package shell

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// EditLineup picks the council's members harness by harness, from the models each one lists and may launch, so the row never takes a model models.allowed would refuse.
func EditLineup(ctx context.Context, session *Session, offers composition.HarnessOffers, editing types.EditingState) error {
	clearScreen(session.Terminal)
	current, err := EditTarget(session).Current()
	if err != nil {
		return err
	}
	p := setup.PrompterOn(session.Terminal)
	picked, err := composition.ResolveCouncilModels(ctx, current, composition.Announced(offers, p), current.Enabled.Adapters, composition.CouncilPickersOn(p))
	if err != nil {
		return err
	}
	if picked == nil {
		return CommitPick(ctx, session, editing, nil)
	}
	lineup := make(map[string]any, len(picked))
	for harness, members := range picked {
		names := make([]any, len(members))
		for i, member := range members {
			names[i] = member
		}
		lineup[string(harness)] = names
	}
	return CommitPick(ctx, session, editing, lineup)
}
