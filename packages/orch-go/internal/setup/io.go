// Package setup contains setup wizard helpers.
package setup

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
)

// Prompter supplies the interactive setup operations. DefaultPrompter runs them on the terminal;
// the settings editor answers them on its own screen.
type Prompter interface {
	PromptText(message string, suggested *string) (*string, error)
	PromptSelect(message string, options []PromptOption, initial *string) (*string, error)
	PromptAutocomplete(message string, options []PromptOption, initial *string, maxItems int) (*string, error)
	PromptMultiselect(message string, options []PromptOption) ([]string, error)
	PromptAutocompleteMultiselect(message string, options []PromptOption, maxItems int) ([]string, error)
}

// PromptOption is one offered prompt value.
type PromptOption struct {
	Value    string  `json:"value"`
	Label    string  `json:"label"`
	Hint     *string `json:"hint,omitempty"`
	Checked  *bool   `json:"checked,omitempty"`
	Disabled *bool   `json:"disabled,omitempty"`
}

// ValidatePromptSelection validates a single prompt answer against the offered options.
func ValidatePromptSelection(value string, options []string) (string, error) {
	for _, option := range options {
		if value == option {
			return value, nil
		}
	}
	return "", fmt.Errorf("prompt returned a value that was not one of the offered choices: %s", value)
}

// ValidatePromptSelections validates every multi-select answer against the offered options.
func ValidatePromptSelections(values []string, options []string) ([]string, error) {
	for _, value := range values {
		if _, err := ValidatePromptSelection(value, options); err != nil {
			return nil, err
		}
	}
	return values, nil
}

// IdOptions makes options whose label is the id itself.
func IdOptions(ids []string) []PromptOption {
	options := make([]PromptOption, len(ids))
	for i, id := range ids {
		options[i] = PromptOption{Value: id, Label: id}
	}
	return options
}

// PromptText prompts for one free-text value; the trimmed answer, or nil when the user cancels.
// suggested both hints and answers: enter on an empty field accepts it.
func PromptText(p Prompter, message string, suggested *string) (*string, error) {
	answer, err := p.PromptText(message, suggested)
	if err != nil || answer == nil {
		return answer, err
	}
	trimmed := strings.TrimSpace(*answer)
	return &trimmed, nil
}

// PromptSelect runs a single-select prompt and validates its answer.
func PromptSelect(p Prompter, message string, options []PromptOption, initial *string) (*string, error) {
	answer, err := p.PromptSelect(message, options, initial)
	if err != nil || answer == nil {
		return answer, err
	}
	value, err := ValidatePromptSelection(*answer, optionValues(options))
	return &value, err
}

// PromptAutocomplete runs a bounded searchable single-select prompt.
func PromptAutocomplete(p Prompter, message string, options []PromptOption, initial *string, maxItems int) (*string, error) {
	answer, err := p.PromptAutocomplete(message, options, initial, maxItems)
	if err != nil || answer == nil {
		return answer, err
	}
	value, err := ValidatePromptSelection(*answer, optionValues(options))
	return &value, err
}

// PromptMultiselect runs a multi-select prompt; options start checked unless Checked is false.
// Nil on cancel; empty options give an empty answer without asking.
func PromptMultiselect(p Prompter, message string, options []PromptOption) ([]string, error) {
	if len(options) == 0 {
		return []string{}, nil
	}
	values, err := p.PromptMultiselect(message, options)
	if err != nil || values == nil {
		return values, err
	}
	return ValidatePromptSelections(values, optionValues(options))
}

// PromptAutocompleteMultiselect runs a bounded searchable multi-select prompt. Nil on cancel.
func PromptAutocompleteMultiselect(p Prompter, message string, options []PromptOption, maxItems int) ([]string, error) {
	values, err := p.PromptAutocompleteMultiselect(message, options, maxItems)
	if err != nil || values == nil {
		return values, err
	}
	return ValidatePromptSelections(values, optionValues(options))
}

// The values a confirm prompt offers.
const (
	confirmYes = "yes"
	confirmNo  = "no"
)

// PromptConfirm asks a yes or no question, opening on initial. Nil means cancelled.
func PromptConfirm(p Prompter, message string, initial bool) (*bool, error) {
	start := confirmNo
	if initial {
		start = confirmYes
	}
	options := []PromptOption{{Value: confirmYes, Label: "Yes"}, {Value: confirmNo, Label: "No"}}
	answer, err := PromptSelect(p, message, options, &start)
	if err != nil || answer == nil {
		return nil, err
	}
	yes := *answer == confirmYes
	return &yes, nil
}

func optionValues(options []PromptOption) []string {
	ids := make([]string, len(options))
	for i, option := range options {
		ids[i] = option.Value
	}
	return ids
}

// checkedByDefault reports whether an option starts checked: every option does unless Checked is false.
func checkedByDefault(option PromptOption) bool { return option.Checked == nil || *option.Checked }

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

// spinnerFrames and spinnerInterval are the frames @clack/prompts' spinner turns through and how
// often it turns.
var spinnerFrames = []string{"◒", "◐", "◓", "◑"}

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
	mark := cyan(markActive)
	switch phase {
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
	if option.Hint == nil || *option.Hint == "" {
		return ""
	}
	return " " + tui.Dim("("+*option.Hint+")")
}

// labelsOf joins the labels of the chosen values, or says none was chosen.
func labelsOf(options []PromptOption, values []string) string {
	labels := []string{}
	for _, option := range options {
		if tui.Holds(values, option.Value) {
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

// defaultPrompter runs each prompt on the terminal, as @clack/prompts does.
type defaultPrompter struct{}

// DefaultPrompter is the Prompter that asks on the terminal, each prompt drawn below what the
// terminal already shows and left there once answered.
var DefaultPrompter Prompter = defaultPrompter{}

// onTerminal opens the terminal for one prompt, runs it, writes the cancel line when it was
// cancelled, and puts the terminal back.
func onTerminal(ask func(screen tui.Screen) (bool, error)) error {
	terminal, restore, err := tui.OpenTerminal()
	if err != nil {
		return err
	}
	defer restore()
	answered, err := ask(tui.Screen{Terminal: terminal, Inline: true})
	if err == nil && !answered {
		terminal.Write(gray(markBarEnd) + "  " + red(cancelLine) + "\r\n\r\n")
	}
	return err
}

func (defaultPrompter) PromptText(message string, suggested *string) (*string, error) {
	placeholder := ""
	if suggested != nil {
		placeholder = *suggested
	}
	var answer *string
	err := onTerminal(func(screen tui.Screen) (bool, error) {
		var err error
		answer, err = tui.Input(context.Background(), screen, "", nil, func(phase tui.Phase, line string, cursor int, _ *string) string {
			if phase != tui.Active {
				shown := line
				if shown == "" && phase == tui.Submitted {
					shown = placeholder
				}
				return answeredFrame(phase, message, shown)
			}
			return promptTitle(phase, message) + cyan(markBar) + "  " + lineWithCursor(line, cursor, placeholder) + "\n" + cyan(markBarEnd)
		})
		return answer != nil, err
	})
	if err != nil || answer == nil {
		return nil, err
	}
	if *answer == "" && suggested != nil {
		value := *suggested
		return &value, nil
	}
	return answer, nil
}

func (defaultPrompter) PromptSelect(message string, options []PromptOption, initial *string) (*string, error) {
	values := optionValues(options)
	var answer *string
	err := onTerminal(func(screen tui.Screen) (bool, error) {
		var err error
		answer, err = tui.Select(context.Background(), screen, values, initial, func(phase tui.Phase, cursor int) string {
			if phase != tui.Active {
				chosen := ""
				if cursor < len(options) {
					chosen = optionLabel(options[cursor])
				}
				return answeredFrame(phase, message, chosen)
			}
			var frame strings.Builder
			frame.WriteString(promptTitle(phase, message))
			for i, option := range options {
				frame.WriteString(cyan(markBar) + "  ")
				if i == cursor {
					frame.WriteString(green(markRadioOn) + " " + optionLabel(option) + optionHint(option))
				} else {
					frame.WriteString(tui.Dim(markRadioOff) + " " + tui.Dim(optionLabel(option)))
				}
				frame.WriteString("\n")
			}
			frame.WriteString(cyan(markBarEnd))
			return frame.String()
		})
		return answer != nil, err
	})
	if err != nil {
		return nil, err
	}
	return answer, nil
}

func (defaultPrompter) PromptMultiselect(message string, options []PromptOption) ([]string, error) {
	values := optionValues(options)
	disabled := make([]bool, len(options))
	initial := []string{}
	for i, option := range options {
		disabled[i] = option.Disabled != nil && *option.Disabled
		if checkedByDefault(option) {
			initial = append(initial, option.Value)
		}
	}
	var answer []string
	err := onTerminal(func(screen tui.Screen) (bool, error) {
		var err error
		answer, err = tui.MultiSelect(context.Background(), screen, values, disabled, initial, func(phase tui.Phase, cursor int, selected []string) string {
			if phase != tui.Active {
				return answeredFrame(phase, message, labelsOf(options, selected))
			}
			var frame strings.Builder
			frame.WriteString(promptTitle(phase, message))
			for i, option := range options {
				frame.WriteString(cyan(markBar) + "  ")
				checked := tui.Holds(selected, option.Value)
				switch {
				case disabled[i]:
					frame.WriteString(gray(markBoxOff) + " " + strike(gray(optionLabel(option))))
				case checked:
					frame.WriteString(green(markBoxOn) + " " + optionLabel(option))
				case i == cursor:
					frame.WriteString(cyan(markBoxOff) + " " + optionLabel(option))
				default:
					frame.WriteString(tui.Dim(markBoxOff) + " " + tui.Dim(optionLabel(option)))
				}
				if i == cursor {
					frame.WriteString(optionHint(option))
				}
				frame.WriteString("\n")
			}
			frame.WriteString(cyan(markBarEnd))
			return frame.String()
		})
		return answer != nil, err
	})
	if err != nil {
		return nil, err
	}
	return answer, nil
}

// searchOptions are the options as the autocomplete engine finds them.
func searchOptions(options []PromptOption) []tui.Option {
	found := make([]tui.Option, len(options))
	for i, option := range options {
		hint := ""
		if option.Hint != nil {
			hint = *option.Hint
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
		case multiple && tui.Holds(view.Selected, option.Value):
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

func (defaultPrompter) PromptAutocomplete(message string, options []PromptOption, initial *string, maxItems int) (*string, error) {
	var answer *string
	err := onTerminal(func(screen tui.Screen) (bool, error) {
		var err error
		answer, err = tui.Autocomplete(context.Background(), screen, searchOptions(options), initial, func(phase tui.Phase, view tui.AutocompleteView) string {
			if phase != tui.Active {
				return answeredFrame(phase, message, labelsOf(options, view.Selected))
			}
			return autocompleteFrame(phase, message, options, view, maxItems, false)
		})
		return answer != nil, err
	})
	if err != nil {
		return nil, err
	}
	return answer, nil
}

func (defaultPrompter) PromptAutocompleteMultiselect(message string, options []PromptOption, maxItems int) ([]string, error) {
	initial := []string{}
	for _, option := range options {
		if checkedByDefault(option) {
			initial = append(initial, option.Value)
		}
	}
	var answer []string
	err := onTerminal(func(screen tui.Screen) (bool, error) {
		var err error
		answer, err = tui.AutocompleteMulti(context.Background(), screen, searchOptions(options), initial, func(phase tui.Phase, view tui.AutocompleteView) string {
			if phase != tui.Active {
				return answeredFrame(phase, message, labelsOf(options, view.Selected))
			}
			return autocompleteFrame(phase, message, options, view, maxItems, true)
		})
		return answer != nil, err
	})
	if err != nil {
		return nil, err
	}
	return answer, nil
}

// WithSpinner wraps a side-effecting call in a spinner, marking the stop line failed if it returns an error.
func WithSpinner[T any](startMsg string, stopMsg string, fn func() (T, error)) (T, error) {
	stop := startSpinner(os.Stdout, startMsg)
	result, err := fn()
	if err != nil {
		stop(stopMsg + " (failed)")
		return result, err
	}
	stop(stopMsg)
	return result, nil
}

// startSpinner turns a spinner beside message on out until the returned func stops it with a
// finished line.
func startSpinner(out io.Writer, message string) (stop func(finished string)) {
	_, _ = io.WriteString(out, tui.HideCursor+gray(markBar)+"\n")
	done := make(chan struct{})
	var turning sync.WaitGroup
	turning.Add(1)
	go func() {
		defer turning.Done()
		ticker := time.NewTicker(spinnerInterval)
		defer ticker.Stop()
		for frame := 0; ; frame++ {
			_, _ = io.WriteString(out, "\r"+tui.ClearLineEnd+magenta(spinnerFrames[frame%len(spinnerFrames)])+"  "+message)
			select {
			case <-done:
				return
			case <-ticker.C:
			}
		}
	}()
	var once sync.Once
	return func(finished string) {
		once.Do(func() {
			close(done)
			turning.Wait()
			_, _ = io.WriteString(out, "\r"+tui.ClearLineEnd+green(markSubmit)+"  "+finished+"\n"+tui.ShowCursor)
		})
	}
}

// LogStep emits one progress line inside the wizard's guide rail.
func LogStep(message string) { logLine(os.Stdout, blue(markInfo), message) }

// LogWarning emits one warning line inside the wizard's guide rail.
func LogWarning(message string) { logLine(os.Stdout, yellow(markWarn), message) }

// logLine writes one message on the guide rail under mark, as @clack/prompts' log does.
func logLine(out io.Writer, mark, message string) {
	lines := strings.Split(message, "\n")
	var text strings.Builder
	text.WriteString(gray(markBar) + "\n" + mark + "  " + lines[0] + "\n")
	for _, line := range lines[1:] {
		text.WriteString(gray(markBar) + "  " + line + "\n")
	}
	_, _ = io.WriteString(out, text.String())
}
