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
	terminal, restore, err := tui.OpenTerminal()
	if err != nil {
		return err
	}
	previous := Console
	Console, consoleRestore = terminal, restore
	defer func() {
		consoleRestore()
		Console, consoleRestore = previous, nil
	}()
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

// consoleRestore puts the terminal back in the mode it had before the editor opened its Console.
var consoleRestore func()

// suspendConsole hands the terminal back in the mode it had before the editor opened, for a program
// that reads it as a plain terminal, and returns the func that opens the editor's Console again.
// Outside the editor it does nothing.
func suspendConsole() (resume func() error) {
	if consoleRestore == nil {
		return func() error { return nil }
	}
	consoleRestore()
	consoleRestore = func() {}
	return func() error {
		terminal, restore, err := tui.OpenTerminal()
		if err != nil {
			return err
		}
		Console, consoleRestore = terminal, restore
		return nil
	}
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
