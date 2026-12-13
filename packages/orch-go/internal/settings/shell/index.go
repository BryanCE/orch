package shell

import (
	"context"
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
)

// RunSettingsEditor runs the interactive settings editor: every row as it stands here, every edit to the file save names. It owns no settings logic: all edits go through the reducer.
func RunSettingsEditor(ctx context.Context, layers SettingsLayers, save SaveMode, offers composition.HarnessOffers) error {
	fmt.Fprint(os.Stdout, tui.EnterAltScreen)
	defer fmt.Fprint(os.Stdout, tui.ExitAltScreen)

	repair, err := RepairSettingsFile(ctx, layers)
	if err != nil || !repair {
		return err
	}
	entries, err := LoadEntries(layers)
	if err != nil {
		return err
	}
	session := &Session{
		State:          settings.CreateEditorState(entries),
		Layers:         layers,
		Save:           save,
		Filter:         "",
		Searching:      false,
		Status:         nil,
		Quit:           false,
		FilterKeySpent: false,
		Queued:         nil,
	}
	return runSettingsEditorLoop(ctx, func() bool { return session.Quit }, func(ctx context.Context) (string, error) {
		return BrowseOnce(ctx, session)
	}, func(ctx context.Context) error {
		return EditFocused(ctx, session, offers)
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
