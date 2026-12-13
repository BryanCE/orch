package shell

import (
	"context"
	"errors"
	"io"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
)

// Key is one key press a prompt reads. Name is the key's name when it has one: return, escape, up,
// down, left, right, backspace, delete, home, end, tab, space, ctrl+c or ctrl+u. A key that types
// text has no name and carries it in Char; space has both.
type Key struct {
	Name string
	Char string
}

// Terminal is the screen and the keyboard the settings prompts run on, which the TypeScript reads
// from process.stdout and process.stdin through @clack/core. Columns and Rows are the size of the
// screen, 80 and 20 when it has none. ReadKey blocks for the next key and returns io.EOF when the
// input ends.
type Terminal interface {
	Columns() int
	Rows() int
	Write(text string)
	ReadKey() (Key, error)
}

// Console is the terminal the prompts run on. The code that opens the editor sets it.
var Console Terminal

// ErrNoTerminal is what a prompt returns when no terminal has been set.
var ErrNoTerminal = errors.New("no terminal to ask on")

const (
	defaultColumns = 80
	defaultRows    = 20
	showCursor     = "\x1b[?25h"
	homeCursor     = "\x1b[H"
	clearLineEnd   = "\x1b[K"
	clearBelow     = "\x1b[J"
)

// promptAction is what one key did to a prompt.
type promptAction int

const (
	promptContinue promptAction = iota
	promptSubmit
)

// runPrompt draws the frame render makes, then hands each key to handle until handle submits the
// prompt or escape or ctrl+c cancels it. It reports whether the prompt was cancelled.
func runPrompt(ctx context.Context, render func() string, handle func(key Key) promptAction) (bool, error) {
	return runObservedPrompt(ctx, render, nil, handle)
}

// runObservedPrompt is runPrompt for a prompt whose key handler also sees the keys that cancel it: observe
// gets every key first, escape and ctrl+c included, as @clack/core's key event does.
func runObservedPrompt(ctx context.Context, render func() string, observe func(key Key), handle func(key Key) promptAction) (bool, error) {
	terminal := Console
	if terminal == nil {
		return false, ErrNoTerminal
	}
	defer terminal.Write(showCursor)
	draw := func() {
		frame := strings.ReplaceAll(render(), "\n", clearLineEnd+"\r\n")
		terminal.Write(homeCursor + frame + clearLineEnd + clearBelow)
	}
	draw()
	for {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		key, err := terminal.ReadKey()
		if errors.Is(err, io.EOF) {
			return true, nil
		}
		if err != nil {
			return false, err
		}
		if observe != nil {
			observe(key)
		}
		if key.Name == "escape" || key.Name == "ctrl+c" {
			return true, nil
		}
		action := handle(key)
		draw()
		if action == promptSubmit {
			return false, nil
		}
	}
}

// clearScreen writes a cleared screen to the terminal.
func clearScreen() {
	if Console != nil {
		Console.Write(tui.ClearScreen)
	}
}

// terminalSize is the columns and rows of the terminal, or the size @clack/core assumes for none.
func terminalSize() (int, int) {
	if Console == nil {
		return defaultColumns, defaultRows
	}
	return Console.Columns(), Console.Rows()
}

// PromptFrame is the settings screen at the terminal's size, with a prompt's overlay and key bar on it.
func PromptFrame(session *Session, overlay []string, keybar string) (string, error) {
	screen, err := ScreenOf(session)
	if err != nil {
		return "", err
	}
	columns, rows := terminalSize()
	return settings.SettingsFrame(screen, columns, rows, overlay, keybar), nil
}

// frameDrawer makes a prompt's frame from its overlay and keeps the first error that stopped it.
type frameDrawer struct {
	session *Session
	keybar  string
	err     error
}

func (d *frameDrawer) frame(overlay []string) string {
	frame, err := PromptFrame(d.session, overlay, d.keybar)
	if err != nil {
		if d.err == nil {
			d.err = err
		}
		return ""
	}
	return frame
}

// cursorMove is the move a key makes in a list: -1 up, 1 down, 0 none. The vim keys move too, as
// they do in every @clack/core prompt that does not take typed text.
func cursorMove(key Key) int {
	switch key.Name {
	case "up", "left":
		return -1
	case "down", "right":
		return 1
	}
	switch key.Char {
	case "k", "h":
		return -1
	case "j", "l":
		return 1
	}
	return 0
}

// wrapped is the cursor after a move of delta in a list of total rows, past either end onto the other.
func wrapped(cursor, delta, total int) int {
	if total == 0 {
		return 0
	}
	return ((cursor+delta)%total + total) % total
}

func holdsChoice(values []string, value string) bool {
	for _, held := range values {
		if held == value {
			return true
		}
	}
	return false
}

// AskChoice picks one choice off a list; notes is what each choice carries now. Nil on cancel.
func AskChoice(ctx context.Context, session *Session, choices []string, initial *string, notes map[string]string) (*string, error) {
	clearScreen()
	cursor := 0
	if initial != nil {
		for i, choice := range choices {
			if choice == *initial {
				cursor = i
				break
			}
		}
	}
	drawer := &frameDrawer{session: session, keybar: settings.SelectKeybar}
	cancelled, err := runPrompt(ctx, func() string {
		return drawer.frame(settings.SelectOverlay(choices, cursor, notes))
	}, func(key Key) promptAction {
		if key.Name == "return" {
			return promptSubmit
		}
		cursor = wrapped(cursor, cursorMove(key), len(choices))
		return promptContinue
	})
	if err != nil {
		return nil, err
	}
	if drawer.err != nil {
		return nil, drawer.err
	}
	if cancelled || cursor >= len(choices) {
		return nil, nil
	}
	answer := choices[cursor]
	return &answer, nil
}

// AskMulti checks any number of choices off a list. Nil on cancel.
func AskMulti(ctx context.Context, session *Session, choices []string, initial []string) ([]string, error) {
	clearScreen()
	cursor := 0
	selected := append([]string{}, initial...)
	toggle := func(choice string) {
		if holdsChoice(selected, choice) {
			kept := make([]string, 0, len(selected))
			for _, held := range selected {
				if held != choice {
					kept = append(kept, held)
				}
			}
			selected = kept
			return
		}
		selected = append(selected, choice)
	}
	drawer := &frameDrawer{session: session, keybar: settings.MultiKeybar}
	cancelled, err := runPrompt(ctx, func() string {
		return drawer.frame(settings.MultiOverlay(choices, cursor, selected, nil))
	}, func(key Key) promptAction {
		switch {
		case key.Name == "return":
			return promptSubmit
		case key.Name == "space":
			if cursor < len(choices) {
				toggle(choices[cursor])
			}
		case key.Char == "a":
			// Every choice, or none when every choice is already checked.
			all := true
			for _, choice := range choices {
				all = all && holdsChoice(selected, choice)
			}
			selected = []string{}
			if !all {
				selected = append(selected, choices...)
			}
		case key.Char == "i":
			inverted := []string{}
			for _, choice := range choices {
				if !holdsChoice(selected, choice) {
					inverted = append(inverted, choice)
				}
			}
			selected = inverted
		default:
			cursor = wrapped(cursor, cursorMove(key), len(choices))
		}
		return promptContinue
	})
	if err != nil {
		return nil, err
	}
	if drawer.err != nil {
		return nil, drawer.err
	}
	if cancelled {
		return nil, nil
	}
	return selected, nil
}

// SubmittedText is what a text prompt was actually submitted with. @clack seeds the initial input
// into the LINE but not into the answer, so Enter on a prefilled prompt nobody typed into submits
// nothing, which is how a pre-filled answer used to vanish on Enter. An answer that is text is
// taken when it holds anything, and the line otherwise.
func SubmittedText(userInput string, answer any) string {
	if text, ok := answer.(string); ok && len(text) > 0 {
		return text
	}
	return userInput
}

// withoutRuneBefore is the line without the character before the cursor.
func withoutRuneBefore(line []rune, cursor int) []rune {
	return append(append([]rune{}, line[:cursor-1]...), line[cursor:]...)
}

// withoutRuneAt is the line without the character at the cursor.
func withoutRuneAt(line []rune, cursor int) []rune {
	return append(append([]rune{}, line[:cursor]...), line[cursor+1:]...)
}

// withText is the line with text typed at the cursor.
func withText(line []rune, cursor int, text string) []rune {
	typed := []rune(text)
	return append(append(append([]rune{}, line[:cursor]...), typed...), line[cursor:]...)
}

// AskValue asks for one value a chosen sink carries. Nil on cancel. initial is only ever what is
// already recorded: a seeded line commits a value nobody typed. refusal says why a value is not
// accepted, or nil when it is; a nil refusal asks only that the value is not blank.
func AskValue(ctx context.Context, session *Session, label string, initial string, example *string, refusal func(value string) *string) (*string, error) {
	if refusal == nil {
		refusal = func(value string) *string {
			if strings.TrimSpace(value) != "" {
				return nil
			}
			message := label + " needs a value"
			return &message
		}
	}
	clearScreen()
	line := []rune(initial)
	cursor := len(line)
	typed := false
	failed := false
	problem := ""
	drawer := &frameDrawer{session: session, keybar: settings.InputKeybar}
	cancelled, err := runPrompt(ctx, func() string {
		var shown *string
		if failed {
			shown = &problem
		}
		return drawer.frame(settings.InputOverlay(label, settings.InputCursor(string(line), cursor), shown, example))
	}, func(key Key) promptAction {
		failed = false
		switch key.Name {
		case "return":
			value := ""
			if typed {
				value = string(line)
			}
			if message := refusal(value); message != nil {
				failed = true
				problem = *message
				return promptContinue
			}
			return promptSubmit
		case "backspace":
			if cursor > 0 {
				line = withoutRuneBefore(line, cursor)
				cursor--
				typed = true
			}
		case "delete":
			if cursor < len(line) {
				line = withoutRuneAt(line, cursor)
				typed = true
			}
		case "left":
			cursor = max(0, cursor-1)
		case "right":
			cursor = min(len(line), cursor+1)
		case "home":
			cursor = 0
		case "end":
			cursor = len(line)
		case "ctrl+u":
			line = []rune{}
			cursor = 0
			typed = true
		default:
			if key.Char != "" {
				line = withText(line, cursor, key.Char)
				cursor += len([]rune(key.Char))
				typed = true
			}
		}
		return promptContinue
	})
	if err != nil {
		return nil, err
	}
	if drawer.err != nil {
		return nil, drawer.err
	}
	if cancelled {
		return nil, nil
	}
	var answer any
	if typed {
		answer = string(line)
	}
	text := SubmittedText(string(line), answer)
	return &text, nil
}
