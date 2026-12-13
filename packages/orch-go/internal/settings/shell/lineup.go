package shell

import (
	"context"
	"io"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// EditLineup picks the council's members harness by harness, from the models each one lists and may launch, so the row never takes a model models.allowed would refuse.
func EditLineup(ctx context.Context, session *Session, offers composition.HarnessOffers, editing types.EditingState) error {
	if err := writeLineupScreen(os.Stdout); err != nil {
		return err
	}
	current, err := EditTarget(session).Current()
	if err != nil {
		return err
	}
	picked, err := composition.ResolveCouncilModels(ctx, current, offers, current.Enabled.Adapters)
	if err != nil {
		return err
	}
	if picked == nil {
		return CommitPick(ctx, session, editing, nil)
	}
	return CommitPick(ctx, session, editing, picked)
}

func writeLineupScreen(out io.Writer) error {
	_, err := io.WriteString(out, tui.ClearScreen)
	return err
}
