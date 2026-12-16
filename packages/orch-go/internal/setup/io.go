// Package setup contains setup wizard helpers.
package setup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
)

// Prompter supplies the interactive setup operations. TerminalPrompter runs them on the terminal;
// the settings editor answers them on its own screen.
type Prompter interface {
	PromptText(ctx context.Context, message string, suggested *string) (orchd.Optional[string], error)
	PromptSelect(ctx context.Context, message string, options []PromptOption, initial *string) (*string, error)
	PromptAutocomplete(ctx context.Context, message string, options []PromptOption, initial *string, maxItems int) (*string, error)
	PromptMultiselect(ctx context.Context, message string, options []PromptOption) ([]string, error)
	PromptAutocompleteMultiselect(ctx context.Context, message string, options []PromptOption, maxItems int) ([]string, error)
	LogStep(message string)
	LogWarning(message string)
}

// PromptOption is one offered prompt value.
type PromptOption struct {
	Value    string                 `json:"value"`
	Label    string                 `json:"label"`
	Hint     orchd.Optional[string] `json:"hint,omitzero"`
	Checked  orchd.Optional[bool]   `json:"checked,omitzero"`
	Disabled orchd.Optional[bool]   `json:"disabled,omitzero"`
}

// validatePromptSelection validates a single prompt answer against the offered options.
func validatePromptSelection(value string, options []string) (string, error) {
	for _, option := range options {
		if value == option {
			return value, nil
		}
	}
	return "", fmt.Errorf("prompt returned a value that was not one of the offered choices: %s", value)
}

// validatePromptSelections validates every multi-select answer against the offered options.
func validatePromptSelections(values []string, options []string) ([]string, error) {
	for _, value := range values {
		if _, err := validatePromptSelection(value, options); err != nil {
			return nil, err
		}
	}
	return values, nil
}

// idOptions makes options whose label is the id itself.
func idOptions(ids []string) []PromptOption {
	options := make([]PromptOption, len(ids))
	for i, id := range ids {
		options[i] = PromptOption{Value: id, Label: id}
	}
	return options
}

// PromptText prompts for one free-text value; the trimmed answer, absent when the user cancels.
// suggested both hints and answers: enter on an empty field accepts it.
func PromptText(ctx context.Context, p Prompter, message string, suggested *string) (orchd.Optional[string], error) {
	answer, err := p.PromptText(ctx, message, suggested)
	return orchd.Maybe(js.Trim(answer.Value), answer.Set), err
}

// PromptSelect runs a single-select prompt and validates its answer.
func PromptSelect(ctx context.Context, p Prompter, message string, options []PromptOption, initial *string) (*string, error) {
	answer, err := p.PromptSelect(ctx, message, options, initial)
	if err != nil || answer == nil {
		return answer, err
	}
	value, err := validatePromptSelection(*answer, optionValues(options))
	return &value, err
}

// promptAutocomplete runs a bounded searchable single-select prompt.
func promptAutocomplete(ctx context.Context, p Prompter, message string, options []PromptOption, initial *string, maxItems int) (*string, error) {
	answer, err := p.PromptAutocomplete(ctx, message, options, initial, maxItems)
	if err != nil || answer == nil {
		return answer, err
	}
	value, err := validatePromptSelection(*answer, optionValues(options))
	return &value, err
}

// PromptMultiselect runs a multi-select prompt; options start checked unless Checked is false.
// Nil on cancel; empty options give an empty answer without asking.
func PromptMultiselect(ctx context.Context, p Prompter, message string, options []PromptOption) ([]string, error) {
	if len(options) == 0 {
		return []string{}, nil
	}
	values, err := p.PromptMultiselect(ctx, message, options)
	if err != nil || values == nil {
		return values, err
	}
	return validatePromptSelections(values, optionValues(options))
}

// promptAutocompleteMultiselect runs a bounded searchable multi-select prompt. Nil on cancel.
func promptAutocompleteMultiselect(ctx context.Context, p Prompter, message string, options []PromptOption, maxItems int) ([]string, error) {
	values, err := p.PromptAutocompleteMultiselect(ctx, message, options, maxItems)
	if err != nil || values == nil {
		return values, err
	}
	return validatePromptSelections(values, optionValues(options))
}

func optionValues(options []PromptOption) []string {
	ids := make([]string, len(options))
	for i, option := range options {
		ids[i] = option.Value
	}
	return ids
}

// checkedValues returns the values of options that start checked. Omitted Checked values default to true.
func checkedValues(options []PromptOption) []string {
	values := make([]string, 0, len(options))
	for _, option := range options {
		if !option.Checked.Set || option.Checked.Value {
			values = append(values, option.Value)
		}
	}
	return values
}

func optionFrame(phase tui.Phase, message string, options []PromptOption, line func(i int, option PromptOption) string) string {
	var frame strings.Builder
	frame.WriteString(promptTitle(phase, message))
	for i, option := range options {
		frame.WriteString(cyan(markBar) + "  " + line(i, option) + "\n")
	}
	frame.WriteString(cyan(markBarEnd))
	return frame.String()
}

// The marks @clack/prompts draws its guide rail and its options with.
const (
	markActive   = "◆"
	markCancel   = "■"
	markSubmit   = "◇"
	markBar      = "│"
	markBarEnd   = "└"
	markRadioOn  = "●"
	markRadioOff = "○"
	markBoxOn    = "◼"
	markBoxOff   = "◻"
	markInfo     = "●"
	markWarn     = "▲"
	cancelLine   = "Cancelled."
	searchHint   = "Type to search; clear the query to browse all"
	noMatches    = "No matches found"
)

// spinnerFrame is the frame @clack/prompts' spinner shows on a turn, and spinnerInterval is how often it turns.
func spinnerFrame(turn int) string {
	frames := []string{"◒", "◐", "◓", "◑"}
	return frames[turn%len(frames)]
}

const spinnerInterval = 80 * time.Millisecond

// paint wraps text in one style and the reset of that style alone, so the styles around it survive.
func paint(open, close, text string) string {
	return "\x1b[" + open + "m" + text + "\x1b[" + close + "m"
}

func gray(text string) string    { return paint("90", "39", text) }
func cyan(text string) string    { return paint("36", "39", text) }
func green(text string) string   { return paint("32", "39", text) }
func red(text string) string     { return paint("31", "39", text) }
func yellow(text string) string  { return paint("33", "39", text) }
func blue(text string) string    { return paint("34", "39", text) }
func magenta(text string) string { return paint("35", "39", text) }
func inverse(text string) string { return paint("7", "27", text) }
func strike(text string) string  { return paint("9", "29", text) }

// promptTitle is the rail and the message a prompt opens with, its mark showing its phase.
func promptTitle(phase tui.Phase, message string) string {
	var mark string
	switch phase {
	case tui.Active:
		mark = cyan(markActive)
	case tui.Submitted:
		mark = green(markSubmit)
	case tui.Cancelled:
		mark = red(markCancel)
	}
	return gray(markBar) + "\n" + mark + "  " + message + "\n"
}

// answeredFrame is a prompt's frame once it is answered or cancelled, showing what was chosen.
func answeredFrame(phase tui.Phase, message, answer string) string {
	if phase == tui.Cancelled {
		if answer == "" {
			return promptTitle(phase, message) + gray(markBar)
		}
		return promptTitle(phase, message) + gray(markBar) + "  " + strike(tui.Dim(answer)) + "\n" + gray(markBar)
	}
	return promptTitle(phase, message) + gray(markBar) + "  " + tui.Dim(answer)
}

// lineWithCursor is a typed line with the cursor drawn on it, or the placeholder when nothing is typed.
func lineWithCursor(line string, cursor int, placeholder string) string {
	if line == "" {
		if placeholder == "" {
			return inverse(" ")
		}
		runes := []rune(placeholder)
		return inverse(string(runes[0])) + tui.Dim(string(runes[1:]))
	}
	runes := []rune(line)
	if cursor >= len(runes) {
		return line + inverse(" ")
	}
	return string(runes[:cursor]) + inverse(string(runes[cursor])) + string(runes[cursor+1:])
}

func optionLabel(option PromptOption) string {
	if option.Label != "" {
		return option.Label
	}
	return option.Value
}

func optionHint(option PromptOption) string {
	if !option.Hint.Set || option.Hint.Value == "" {
		return ""
	}
	return " " + tui.Dim("("+option.Hint.Value+")")
}

// labelsOf joins the labels of the chosen values, or says none was chosen.
func labelsOf(options []PromptOption, values []string) string {
	labels := []string{}
	for _, option := range options {
		if slices.Contains(values, option.Value) {
			labels = append(labels, optionLabel(option))
		}
	}
	if len(labels) == 0 {
		return "none"
	}
	return strings.Join(labels, ", ")
}

// window is the first and last rows to show of total so that focus shows, at most limit rows.
func window(total, focus, limit int) (int, int) {
	if limit <= 0 || total <= limit {
		return 0, total
	}
	start := max(0, min(focus-limit/2, total-limit))
	return start, start + limit
}

// terminalPrompter runs each prompt on its bound terminal, as @clack/prompts does.
type terminalPrompter[Term tui.Terminal] struct {
	open func() (Term, func() error, error)
	line func(text string)
}

// TerminalPrompter is the Prompter that asks on the terminal, each prompt drawn below what the
// terminal already shows and left there once answered. out is where its plain lines go.
func TerminalPrompter(out *output.Output) terminalPrompter[*tui.ConsoleTerminal] {
	return terminalPrompter[*tui.ConsoleTerminal]{
		open: tui.OpenTerminal,
		line: out.Print,
	}
}

// PrompterOn asks on a terminal that is already open.
func PrompterOn(terminal tui.Terminal) terminalPrompter[tui.Terminal] {
	return terminalPrompter[tui.Terminal]{
		open: func() (tui.Terminal, func() error, error) { return terminal, func() error { return nil }, nil },
		line: func(text string) { terminal.Write(strings.ReplaceAll(text, "\n", "\r\n")) },
	}
}

// onTerminal runs one prompt on the prompter's terminal, writes the cancel line when answered says
// it was cancelled, and puts the terminal back. It returns the answer, or the zero answer and the error.
func onTerminal[Term tui.Terminal, T any](p terminalPrompter[Term], ask func(screen tui.Screen) (T, error), answered func(T) bool) (answer T, err error) {
	var zero T
	terminal, restore, err := p.open()
	if err != nil {
		return zero, err
	}
	defer func() { err = errors.Join(err, restore()) }()
	answer, err = ask(tui.Screen{Terminal: terminal, Inline: true})
	if err != nil {
		return zero, err
	}
	if !answered(answer) {
		terminal.Write(gray(markBarEnd) + "  " + red(cancelLine) + "\r\n\r\n")
	}
	return answer, nil
}

// choiceAnswered is whether a select prompt was answered.
func choiceAnswered(answer *string) bool { return answer != nil }

// textAnswered is whether a text prompt was answered.
func textAnswered(answer orchd.Optional[string]) bool { return answer.Set }

// listAnswered is whether a multiselect prompt was answered.
func listAnswered(answer []string) bool { return answer != nil }

func (p terminalPrompter[Term]) PromptText(ctx context.Context, message string, suggested *string) (orchd.Optional[string], error) {
	placeholder := ""
	if suggested != nil {
		placeholder = *suggested
	}
	answer, err := onTerminal(p, func(screen tui.Screen) (orchd.Optional[string], error) {
		return tui.Input(ctx, screen, "", tui.AcceptAll, func(phase tui.Phase, line string, cursor int, _ orchd.Optional[string]) string {
			if phase != tui.Active {
				shown := line
				if shown == "" && phase == tui.Submitted {
					shown = placeholder
				}
				return answeredFrame(phase, message, shown)
			}
			return promptTitle(phase, message) + cyan(markBar) + "  " + lineWithCursor(line, cursor, placeholder) + "\n" + cyan(markBarEnd)
		})
	}, textAnswered)
	if answer.Set && answer.Value == "" && suggested != nil {
		return orchd.Some(*suggested), err
	}
	return answer, err
}

func (p terminalPrompter[Term]) PromptSelect(ctx context.Context, message string, options []PromptOption, initial *string) (*string, error) {
	values := optionValues(options)
	return onTerminal(p, func(screen tui.Screen) (*string, error) {
		return tui.Select(ctx, screen, values, initial, func(phase tui.Phase, cursor int) string {
			if phase != tui.Active {
				chosen := ""
				if cursor < len(options) {
					chosen = optionLabel(options[cursor])
				}
				return answeredFrame(phase, message, chosen)
			}
			return optionFrame(phase, message, options, func(i int, option PromptOption) string {
				if i == cursor {
					return green(markRadioOn) + " " + optionLabel(option) + optionHint(option)
				}
				return tui.Dim(markRadioOff) + " " + tui.Dim(optionLabel(option))
			})
		})
	}, choiceAnswered)
}

func (p terminalPrompter[Term]) PromptMultiselect(ctx context.Context, message string, options []PromptOption) ([]string, error) {
	values := optionValues(options)
	disabled := make([]bool, len(options))
	initial := checkedValues(options)
	for i, option := range options {
		disabled[i] = option.Disabled.Set && option.Disabled.Value
	}
	return onTerminal(p, func(screen tui.Screen) ([]string, error) {
		return tui.MultiSelect(ctx, screen, values, disabled, initial, func(phase tui.Phase, cursor int, selected []string) string {
			if phase != tui.Active {
				return answeredFrame(phase, message, labelsOf(options, selected))
			}
			return optionFrame(phase, message, options, func(i int, option PromptOption) string {
				checked := slices.Contains(selected, option.Value)
				var line string
				switch {
				case disabled[i]:
					line = gray(markBoxOff) + " " + strike(gray(optionLabel(option)))
				case checked:
					line = green(markBoxOn) + " " + optionLabel(option)
				case i == cursor:
					line = cyan(markBoxOff) + " " + optionLabel(option)
				default:
					line = tui.Dim(markBoxOff) + " " + tui.Dim(optionLabel(option))
				}
				if i == cursor {
					line += optionHint(option)
				}
				return line
			})
		})
	}, listAnswered)
}

// searchOptions are the options as the autocomplete engine finds them.
func searchOptions(options []PromptOption) []tui.Option {
	found := make([]tui.Option, len(options))
	for i, option := range options {
		hint := ""
		if option.Hint.Set {
			hint = option.Hint.Value
		}
		found[i] = tui.Option{Value: option.Value, Label: option.Label, Hint: hint}
	}
	return found
}

// autocompleteFrame draws a searchable list: the query, then at most maxItems matches around the cursor.
func autocompleteFrame(phase tui.Phase, message string, options []PromptOption, view tui.AutocompleteView, maxItems int, multiple bool) string {
	var frame strings.Builder
	frame.WriteString(promptTitle(phase, message))
	frame.WriteString(cyan(markBar) + "  " + tui.Dim("Search:") + " " + lineWithCursor(view.Query, len([]rune(view.Query)), searchHint))
	frame.WriteString(tui.Dim(fmt.Sprintf(" (%d match%s)", len(view.Matches), plural(len(view.Matches), "es"))) + "\n")
	if len(view.Matches) == 0 {
		frame.WriteString(cyan(markBar) + "  " + yellow(noMatches) + "\n")
	}
	first, last := window(len(view.Matches), view.Cursor, maxItems)
	for row := first; row < last; row++ {
		option := options[view.Matches[row]]
		focused := row == view.Cursor
		frame.WriteString(cyan(markBar) + "  ")
		switch {
		case multiple && slices.Contains(view.Selected, option.Value):
			frame.WriteString(green(markBoxOn) + " " + optionLabel(option))
		case multiple && focused:
			frame.WriteString(cyan(markBoxOff) + " " + optionLabel(option))
		case multiple:
			frame.WriteString(tui.Dim(markBoxOff) + " " + tui.Dim(optionLabel(option)))
		case focused:
			frame.WriteString(green(markRadioOn) + " " + optionLabel(option))
		default:
			frame.WriteString(tui.Dim(markRadioOff) + " " + tui.Dim(optionLabel(option)))
		}
		if focused {
			frame.WriteString(optionHint(option))
		}
		frame.WriteString("\n")
	}
	keys := "↑/↓ to select • Enter: confirm • Type: to search"
	if multiple {
		keys = "↑/↓ to navigate • Tab: select • Enter: confirm • Type: to search"
	}
	frame.WriteString(cyan(markBarEnd) + "  " + tui.Dim(keys))
	return frame.String()
}

func plural(count int, suffix string) string {
	if count == 1 {
		return ""
	}
	return suffix
}

func autocompleteRender(message string, options []PromptOption, maxItems int, multi bool) func(tui.Phase, tui.AutocompleteView) string {
	return func(phase tui.Phase, view tui.AutocompleteView) string {
		if phase != tui.Active {
			return answeredFrame(phase, message, labelsOf(options, view.Selected))
		}
		return autocompleteFrame(phase, message, options, view, maxItems, multi)
	}
}

func (p terminalPrompter[Term]) PromptAutocomplete(ctx context.Context, message string, options []PromptOption, initial *string, maxItems int) (*string, error) {
	return onTerminal(p, func(screen tui.Screen) (*string, error) {
		return tui.Autocomplete(ctx, screen, searchOptions(options), initial, autocompleteRender(message, options, maxItems, false))
	}, choiceAnswered)
}

func (p terminalPrompter[Term]) PromptAutocompleteMultiselect(ctx context.Context, message string, options []PromptOption, maxItems int) ([]string, error) {
	initial := checkedValues(options)
	return onTerminal(p, func(screen tui.Screen) ([]string, error) {
		return tui.AutocompleteMulti(ctx, screen, searchOptions(options), initial, autocompleteRender(message, options, maxItems, true))
	}, listAnswered)
}

// WithSpinner wraps a side-effecting call in a spinner, marking the stop line failed if it returns an error.
func WithSpinner[T any](startMsg string, stopMsg string, fn func() (T, error)) (T, error) {
	stop, err := startSpinner(os.Stdout, startMsg)
	if err != nil {
		var zero T
		return zero, err
	}
	result, err := fn()
	finishedText := stopMsg
	if err != nil {
		finishedText += " (failed)"
	}
	finished := stop(finishedText)
	if err != nil {
		return result, errors.Join(err, finished)
	}
	return result, finished
}

// startSpinner turns a spinner beside message on out until the returned func stops it with a
// finished line.
func startSpinner(out io.Writer, message string) (stop func(finished string) error, err error) {
	if _, err := io.WriteString(out, tui.HideCursor+gray(markBar)+"\n"); err != nil {
		return nil, err
	}
	done := make(chan struct{})
	writeErrors := make(chan error, 1)
	var turning sync.WaitGroup
	turning.Add(1)
	go func() {
		defer turning.Done()
		ticker := time.NewTicker(spinnerInterval)
		defer ticker.Stop()
		for frame := 0; ; frame++ {
			if _, err := io.WriteString(out, "\r"+tui.ClearLineEnd+magenta(spinnerFrame(frame))+"  "+message); err != nil {
				writeErrors <- err
				return
			}
			select {
			case <-done:
				return
			case <-ticker.C:
			}
		}
	}()
	var once sync.Once
	return func(finished string) error {
		var writeErr error
		once.Do(func() {
			close(done)
			turning.Wait()
			_, writeErr = io.WriteString(out, "\r"+tui.ClearLineEnd+green(markSubmit)+"  "+finished+"\n"+tui.ShowCursor)
		})
		select {
		case err := <-writeErrors:
			return errors.Join(err, writeErr)
		default:
			return writeErr
		}
	}, nil
}

// LogStep emits one progress line inside the wizard's guide rail.
func (p terminalPrompter[Term]) LogStep(message string) { p.line(logText(blue(markInfo), message)) }

// LogWarning emits one warning line inside the wizard's guide rail.
func (p terminalPrompter[Term]) LogWarning(message string) {
	p.line(logText(yellow(markWarn), message))
}

// logText formats one message on the guide rail under mark, as @clack/prompts' log does.
func logText(mark, message string) string {
	lines := strings.Split(message, "\n")
	var text strings.Builder
	text.WriteString(gray(markBar) + "\n" + mark + "  " + lines[0] + "\n")
	for _, line := range lines[1:] {
		text.WriteString(gray(markBar) + "  " + line + "\n")
	}
	return text.String()
}
