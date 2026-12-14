package shell

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
)

// Key is one key press a prompt reads.
type Key = tui.Key

// Terminal is the screen and the keyboard the settings prompts run on.
type Terminal = tui.Terminal

// errNoTerminal is what a prompt returns when no terminal has been set.
var errNoTerminal = tui.ErrNoTerminal

const showCursor = tui.ShowCursor

// promptAction is what one key did to a prompt.
type promptAction = tui.Action

const (
	promptContinue = tui.Continue
	promptSubmit   = tui.Submit
)

// screenOn is terminal as a prompt's screen, every frame drawn over the whole of it.
func screenOn(terminal Terminal) tui.Screen { return tui.Screen{Terminal: terminal} }

// runPrompt draws the frame render makes, then hands each key to handle until handle submits the
// prompt or escape or ctrl+c cancels it. It reports whether the prompt was cancelled.
func runPrompt(ctx context.Context, terminal Terminal, render func() string, handle func(key Key) promptAction) (bool, error) {
	return runObservedPrompt(ctx, terminal, render, tui.IgnoreKey, handle)
}

// runObservedPrompt is runPrompt for a prompt whose key handler also sees the keys that cancel it: observe
// gets every key first, escape and ctrl+c included, as @clack/core's key event does.
func runObservedPrompt(ctx context.Context, terminal Terminal, render func() string, observe func(key Key), handle func(key Key) promptAction) (bool, error) {
	return tui.Run(ctx, screenOn(terminal), func(tui.Phase) string { return render() }, observe, handle)
}

// clearScreen writes a cleared screen to terminal.
func clearScreen(terminal Terminal) {
	if terminal != nil {
		terminal.Write(tui.ClearScreen)
	}
}

// terminalSize is the columns and rows of the terminal, or the size @clack/core assumes for none.
func terminalSize(terminal Terminal) (int, int) {
	if terminal == nil {
		return tui.DefaultColumns, tui.DefaultRows
	}
	return terminal.Columns(), terminal.Rows()
}

// promptFrame is the settings screen at the terminal's size, with a prompt's overlay and key bar on it.
func promptFrame(session *Session, overlay []string, keybar string) (string, error) {
	screen, err := screenOf(session)
	if err != nil {
		return "", err
	}
	columns, rows := terminalSize(session.Terminal)
	return settings.SettingsFrame(screen, columns, rows, overlay, keybar), nil
}

// frameDrawer makes a prompt's frame from its overlay and keeps the first error that stopped it.
type frameDrawer struct {
	session *Session
	keybar  string
	err     error
}

func (d *frameDrawer) frame(overlay []string) string {
	frame, err := promptFrame(d.session, overlay, d.keybar)
	if err != nil {
		if d.err == nil {
			d.err = err
		}
		return ""
	}
	return frame
}

// askChoice picks one choice off a list; notes is what each choice carries now. Nil on cancel.
func askChoice(ctx context.Context, session *Session, choices []string, initial *string, notes map[string]string) (*string, error) {
	clearScreen(session.Terminal)
	drawer := &frameDrawer{session: session, keybar: settings.SelectKeybar}
	answer, err := tui.Select(ctx, screenOn(session.Terminal), choices, initial, func(_ tui.Phase, cursor int) string {
		return drawer.frame(settings.SelectOverlay(choices, cursor, notes))
	})
	if err != nil {
		return nil, err
	}
	if drawer.err != nil {
		return nil, drawer.err
	}
	return answer, nil
}

// askMulti checks any number of choices off a list. Nil on cancel.
func askMulti(ctx context.Context, session *Session, choices []string, initial []string) ([]string, error) {
	clearScreen(session.Terminal)
	drawer := &frameDrawer{session: session, keybar: settings.MultiKeybar}
	answer, err := tui.MultiSelect(ctx, screenOn(session.Terminal), choices, nil, initial, func(_ tui.Phase, cursor int, selected []string) string {
		return drawer.frame(settings.MultiOverlay(choices, cursor, selected, nil))
	})
	if err != nil {
		return nil, err
	}
	if drawer.err != nil {
		return nil, drawer.err
	}
	return answer, nil
}

// submittedText is what a text prompt was actually submitted with: an answer that is text when it
// holds anything, and the line otherwise.
func submittedText(userInput string, answer any) string { return tui.SubmittedText(userInput, answer) }

// blankRefusal refuses a blank value. The message names label.
func blankRefusal(label string) func(value string) *string {
	return func(value string) *string {
		if js.Trim(value) != "" {
			return nil
		}
		message := label + " needs a value"
		return &message
	}
}

// askValue asks for one value a chosen sink carries. Nil on cancel. initial is only ever what is
// already recorded: a seeded line commits a value nobody typed. refusal says why a value is not
// accepted, or nil when it is.
func askValue(ctx context.Context, session *Session, label string, initial string, example *string, refusal func(value string) *string) (*string, error) {
	clearScreen(session.Terminal)
	drawer := &frameDrawer{session: session, keybar: settings.InputKeybar}
	answer, err := tui.Input(ctx, screenOn(session.Terminal), initial, refusal, func(_ tui.Phase, line string, cursor int, problem *string) string {
		return drawer.frame(settings.InputOverlay(label, settings.InputCursor(line, cursor), problem, example))
	})
	if err != nil {
		return nil, err
	}
	if drawer.err != nil {
		return nil, drawer.err
	}
	return answer, nil
}
