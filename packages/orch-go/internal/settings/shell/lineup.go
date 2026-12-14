package shell

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// editLineup picks the council's members harness by harness, from the models each one lists and may launch, so the row never takes a model models.allowed would refuse.
func editLineup(ctx context.Context, session *Session, offers composition.HarnessOffers, editing types.EditingState) error {
	clearScreen(session.Terminal)
	current, err := editTarget(session).Current()
	if err != nil {
		return err
	}
	p := setup.PrompterOn(session.Terminal)
	picked, err := composition.ResolveCouncilModels(ctx, current, composition.Announced(offers, p), current.Enabled.Adapters, composition.CouncilPickersOn(p))
	if err != nil {
		return err
	}
	if picked == nil {
		return commitPick(ctx, session, editing, types.UnsetValue{})
	}
	lineup := make(map[string][]string, len(picked))
	for harness, members := range picked {
		lineup[string(harness)] = members
	}
	return commitPick(ctx, session, editing, types.LineupValueOf(lineup))
}
