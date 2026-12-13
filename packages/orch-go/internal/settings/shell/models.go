package shell

import (
	"context"
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// EditModels picks each enabled harness's default and allowed models from what the harness lists,
// the same picker orch settings models runs, so a model row never takes a name no harness knows.
func EditModels(ctx context.Context, session *Session, offers composition.HarnessOffers, editing types.EditingState) error {
	fmt.Fprint(os.Stdout, tui.ClearScreen)
	target := EditTarget(session)
	current, err := target.Current()
	if err != nil {
		return err
	}
	chosen, err := composition.ResolveHarnessModels(ctx, current, offers, nil, current.Enabled.Adapters, true)
	if err != nil {
		return err
	}
	if chosen == nil {
		CancelEdit(session, editing, nil)
		return nil
	}
	status := fmt.Sprintf("models saved to %s %s", settings.LayerLabel(target), target.File())
	return ApplyWrite(ctx, session, editing.Focused.Spec.Key, func() error {
		return composition.RecordHarnessModels(ctx, target, current, *chosen)
	}, status)
}
