package shell

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
)

// RunSettingsEditor runs the interactive settings editor on terminal: every row as it stands here, every edit to the file save names. It owns no settings logic: all edits go through the reducer.
func RunSettingsEditor(ctx context.Context, layers SettingsLayers, save SaveMode, offers composition.HarnessOffers, terminal terminal) error {
	terminal.Write(tui.EnterAltScreen)
	defer terminal.Write(tui.ExitAltScreen)

	repair, err := repairSettingsFile(ctx, layers, terminal)
	if err != nil || !repair {
		return err
	}
	session, err := openSession(layers, save, terminal)
	if err != nil {
		return err
	}
	return runSettingsEditorLoop(ctx, func() bool { return session.Quit }, func(ctx context.Context) (string, error) {
		return browseOnce(ctx, session)
	}, func(ctx context.Context) error {
		return editFocused(ctx, session, offers)
	})
}

func runSettingsEditorLoop(ctx context.Context, quit func() bool, browse func(context.Context) (string, error), edit func(context.Context) error) error {
	for !quit() {
		outcome, err := browse(ctx)
		if err != nil {
			return err
		}
		if outcome == string(browseQuit) {
			return nil
		}
		if outcome == string(browseAgain) {
			continue
		}
		if err := edit(ctx); err != nil {
			return err
		}
	}
	return nil
}
