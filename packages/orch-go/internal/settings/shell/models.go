package shell

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// editModels picks each enabled harness's default and allowed models from what the harness lists,
// the same picker orch settings models runs, so a model row never takes a name no harness knows.
func editModels(ctx context.Context, session *session, offers composition.HarnessOffers, editing types.EditingState) error {
	clearScreen(session.Terminal)
	target := editTarget(session)
	current, err := target.Current()
	if err != nil {
		return err
	}
	chosen, err := composition.ResolveHarnessModels(ctx, setup.PrompterOn(session.Terminal), &current, offers, nil, current.Enabled.Adapters, true)
	if err != nil {
		return err
	}
	if chosen == nil {
		cancelEdit(session, editing, orchd.Optional[string]{})
		return nil
	}
	status := fmt.Sprintf("models saved to %s %s", settings.LayerLabel(target), target.File())
	return applyWrite(ctx, session, editing.Focused.Spec.Key, func() error {
		return composition.RecordHarnessModels(ctx, session.Layers.Registry, target, current, chosen.HarnessModelChoices)
	}, status)
}
