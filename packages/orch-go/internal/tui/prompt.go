package tui

import (
	"context"
	"errors"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// ErrNoTerminal is what a prompt returns when it has no terminal to run on.
var ErrNoTerminal = errors.New("no terminal to ask on")

// The control strings a prompt draws its frames with.
const (
	ShowCursor   = "\x1b[?25h"
	HideCursor   = "\x1b[?25l"
	homeCursor   = "\x1b[H"
	ClearLineEnd = "\x1b[K"
	clearBelow   = "\x1b[J"
)

// Action is what one key did to a prompt.
type Action int

const (
	// Continue keeps the prompt open.
	Continue Action = iota
	// Submit answers the prompt.
	Submit
)

// Phase is the state a prompt's frame is drawn in.
type Phase int

const (
	// Active is a prompt still taking keys.
	Active Phase = iota
	// Submitted is a prompt that was answered.
	Submitted
	// Cancelled is a prompt that escape, ctrl+c or the end of input left.
	Cancelled
)

// Screen is the terminal a prompt runs on and how it draws there.
type Screen struct {
	Terminal Terminal

	// Inline draws each frame in place below what the terminal already shows and leaves the
	// answered frame behind, as @clack/prompts does. Otherwise each frame fills the screen from its
	// top, as the settings editor does.
	Inline bool
}

// IgnoreKey is the observe of a prompt that sees no key before its handler does.
func IgnoreKey(Key) {}

// Run draws the frame render makes, then hands each key to handle until handle submits the prompt
// or escape, ctrl+c or the end of input cancels it. observe gets every key first, escape
// and ctrl+c included, as @clack/core's key event does. It reports whether the prompt was cancelled.
func Run(ctx context.Context, screen Screen, render func(phase Phase) string, observe func(key Key), handle func(key Key) Action) (bool, error) {
	terminal := screen.Terminal
	if terminal == nil {
		return false, ErrNoTerminal
	}
	defer terminal.Write(ShowCursor)
	paint := &painter{terminal: terminal, inline: screen.Inline}
	paint.draw(render(Active))
	finish := func(phase Phase) {
		if paint.inline {
			paint.draw(render(phase))
			terminal.Write("\r\n")
		}
	}
	for {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		key, err := terminal.ReadKey()
		if errors.Is(err, io.EOF) {
			finish(Cancelled)
			return true, nil
		}
		if err != nil {
			return false, err
		}
		observe(key)
		if key.Name == "escape" || key.Name == "ctrl+c" {
			finish(Cancelled)
			return true, nil
		}
		action := handle(key)
		paint.draw(render(Active))
		if action == Submit {
			finish(Submitted)
			return false, nil
		}
	}
}

// painter writes frames to a terminal, over the screen's top or over the frame it drew last.
type painter struct {
	terminal Terminal
	inline   bool
	rows     int
}

func (p *painter) draw(frame string) {
	body := strings.ReplaceAll(frame, "\n", ClearLineEnd+"\r\n") + ClearLineEnd + clearBelow
	if !p.inline {
		p.terminal.Write(homeCursor + body)
		return
	}
	var start string
	switch {
	case p.rows == 0:
		start = HideCursor
	case p.rows == 1:
		start = "\r"
	default:
		start = "\r\x1b[" + strconv.Itoa(p.rows-1) + "A"
	}
	p.terminal.Write(start + body)
	p.rows = frameRows(frame, p.terminal.Columns())
}

// ansiPattern matches the escape sequences that take no room on the screen.
var ansiPattern = regexp.MustCompile("\x1b\\[[0-9;?]*[ -/]*[@-~]")

// frameRows is how many screen rows frame takes on a screen columns wide, its long lines wrapped.
func frameRows(frame string, columns int) int {
	rows := 0
	for _, line := range strings.Split(frame, "\n") {
		width := utf8.RuneCountInString(ansiPattern.ReplaceAllString(line, ""))
		if columns <= 0 || width <= columns {
			rows++
			continue
		}
		rows += (width + columns - 1) / columns
	}
	return rows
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

// Wrapped is the cursor after a move of delta in a list of total rows, past either end onto the other.
func Wrapped(cursor, delta, total int) int {
	if total == 0 {
		return 0
	}
	return ((cursor+delta)%total + total) % total
}

// Holds reports whether values holds value.
func Holds(values []string, value string) bool {
	for _, held := range values {
		if held == value {
			return true
		}
	}
	return false
}

// without is values with value taken out.
func without(values []string, value string) []string {
	kept := make([]string, 0, len(values))
	for _, held := range values {
		if held != value {
			kept = append(kept, held)
		}
	}
	return kept
}

// Select picks one choice off a list, opening on initial when the list holds it. render draws the
// list with the cursor on a row. Nil on cancel.
func Select(ctx context.Context, screen Screen, choices []string, initial *string, render func(phase Phase, cursor int) string) (*string, error) {
	cursor := 0
	if initial != nil {
		for i, choice := range choices {
			if choice == *initial {
				cursor = i
				break
			}
		}
	}
	cancelled, err := Run(ctx, screen, func(phase Phase) string { return render(phase, cursor) }, IgnoreKey, func(key Key) Action {
		if key.Name == "return" {
			return Submit
		}
		cursor = Wrapped(cursor, cursorMove(key), len(choices))
		return Continue
	})
	if err != nil {
		return nil, err
	}
	if cancelled || cursor >= len(choices) {
		return nil, nil
	}
	answer := choices[cursor]
	return &answer, nil
}

// MultiSelect checks any number of choices off a list, starting with initial checked. disabled, when
// set, marks the choices the cursor skips and nothing checks. Space checks the choice under the
// cursor, a checks every choice or none, i inverts. render draws the list. Nil on cancel.
func MultiSelect(ctx context.Context, screen Screen, choices []string, disabled []bool, initial []string, render func(phase Phase, cursor int, selected []string) string) ([]string, error) {
	enabled := choiceEnabled(disabled)
	cursor := 0
	if len(choices) > 0 && !enabled(cursor) {
		cursor = skipDisabled(choices, enabled, cursor, 1)
	}
	selected := append([]string{}, initial...)
	cancelled, err := Run(ctx, screen, func(phase Phase) string { return render(phase, cursor, selected) }, IgnoreKey, func(key Key) Action {
		if key.Name == "return" {
			return Submit
		}
		cursor, selected = multiSelectStep(key, choices, enabled, cursor, selected)
		return Continue
	})
	if err != nil {
		return nil, err
	}
	if cancelled {
		return nil, nil
	}
	return selected, nil
}

// choiceEnabled reports whether the choice at index can be checked or stepped onto.
func choiceEnabled(disabled []bool) func(index int) bool {
	return func(index int) bool { return index >= len(disabled) || !disabled[index] }
}

// skipDisabled is the cursor moved delta places, wrapping, past any disabled choices.
func skipDisabled(choices []string, enabled func(int) bool, cursor, delta int) int {
	next := Wrapped(cursor, delta, len(choices))
	for steps := 1; delta != 0 && !enabled(next) && steps < len(choices); steps++ {
		next = Wrapped(next, delta, len(choices))
	}
	return next
}

// multiSelectStep applies one key to the cursor and the checked choices of a MultiSelect.
func multiSelectStep(key Key, choices []string, enabled func(int) bool, cursor int, selected []string) (int, []string) {
	switch {
	case key.Name == "space":
		if cursor < len(choices) && enabled(cursor) {
			selected = toggleChoice(selected, choices[cursor])
		}
	case key.Char == "a":
		selected = checkAllOrNone(choices, enabled, selected)
	case key.Char == "i":
		selected = invertChecks(choices, enabled, selected)
	default:
		cursor = skipDisabled(choices, enabled, cursor, cursorMove(key))
	}
	return cursor, selected
}

// toggleChoice checks choice when it is unchecked and unchecks it when it is checked.
func toggleChoice(selected []string, choice string) []string {
	if Holds(selected, choice) {
		return without(selected, choice)
	}
	return append(selected, choice)
}

// checkAllOrNone checks every enabled choice, or none when every enabled choice is already checked.
func checkAllOrNone(choices []string, enabled func(int) bool, selected []string) []string {
	all := true
	for i, choice := range choices {
		all = all && (!enabled(i) || Holds(selected, choice))
	}
	if all {
		return []string{}
	}
	return enabledChoices(choices, enabled)
}

// invertChecks checks the enabled choices that are unchecked and unchecks the rest.
func invertChecks(choices []string, enabled func(int) bool, selected []string) []string {
	inverted := []string{}
	for i, choice := range choices {
		if enabled(i) && !Holds(selected, choice) {
			inverted = append(inverted, choice)
		}
	}
	return inverted
}

// enabledChoices is every choice the cursor can stop on, in order.
func enabledChoices(choices []string, enabled func(int) bool) []string {
	out := []string{}
	for i, choice := range choices {
		if enabled(i) {
			out = append(out, choice)
		}
	}
	return out
}

// SubmittedText is what a text prompt was actually submitted with. @clack seeds the initial input
// into the LINE but not into the answer, so Enter on a prefilled prompt nobody typed into submits
// nothing, which is how a pre-filled answer used to vanish on Enter. An answer that is text is
// taken when it holds anything, and the line otherwise.
func SubmittedText(userInput string, answer *string) string {
	if answer != nil && len(*answer) > 0 {
		return *answer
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

// AcceptAll is the refusal of an input that accepts every value.
func AcceptAll(string) orchd.Optional[string] { return orchd.Optional[string]{} }

// Input asks for one line of text, starting from initial. refusal says why a value is not accepted,
// or absent when it is. Until a key edits the line, Enter submits
// the empty value, as @clack/core's TextPrompt does. render draws the line with the cursor in it
// and the refusal shown, when the last Enter was refused. Absent on cancel.
func Input(ctx context.Context, screen Screen, initial string, refusal func(value string) orchd.Optional[string], render func(phase Phase, line string, cursor int, problem orchd.Optional[string]) string) (orchd.Optional[string], error) {
	line := []rune(initial)
	cursor := len(line)
	typed := false
	failed := false
	problem := ""
	cancelled, err := Run(ctx, screen, func(phase Phase) string {
		return render(phase, string(line), cursor, orchd.Maybe(problem, failed))
	}, IgnoreKey, func(key Key) Action {
		failed = false
		if key.Name != "return" {
			var edited bool
			line, cursor, edited = editLine(line, cursor, key)
			typed = typed || edited
			return Continue
		}
		message := refusal(inputValue(line, typed))
		if message.Set {
			failed = true
			problem = message.Value
			return Continue
		}
		return Submit
	})
	return orchd.Maybe(string(line), err == nil && !cancelled), err
}

// inputValue is the value Enter submits: the line when a key typed into it, the empty value otherwise.
func inputValue(line []rune, typed bool) string {
	if typed {
		return string(line)
	}
	return ""
}

// editLine applies one editing key to the line and cursor. edited reports whether the line was
// changed by typing or deleting, as opposed to only moving the cursor.
func editLine(line []rune, cursor int, key Key) ([]rune, int, bool) {
	switch key.Name {
	case "backspace":
		if cursor > 0 {
			return withoutRuneBefore(line, cursor), cursor - 1, true
		}
		return line, cursor, false
	case "delete":
		if cursor < len(line) {
			return withoutRuneAt(line, cursor), cursor, true
		}
		return line, cursor, false
	case "ctrl+u":
		return []rune{}, 0, true
	case "left", "right", "home", "end":
		return line, moveLineCursor(line, cursor, key.Name), false
	}
	if key.Char == "" {
		return line, cursor, false
	}
	return withText(line, cursor, key.Char), cursor + len([]rune(key.Char)), true
}

// moveLineCursor is the cursor after a movement key: left, right, home or end.
func moveLineCursor(line []rune, cursor int, name string) int {
	switch name {
	case "left":
		return max(0, cursor-1)
	case "right":
		return min(len(line), cursor+1)
	case "home":
		return 0
	}
	return len(line)
}

// Option is one value an autocomplete prompt offers, with the text it is found by.
type Option struct {
	Value string
	Label string
	Hint  string
}

// AutocompleteView is what an autocomplete prompt shows: the query typed, the offered options that
// match it, the cursor among those matches, and the values checked.
type AutocompleteView struct {
	Query    string
	Matches  []int
	Cursor   int
	Selected []string
}

// Matches is the index of every option whose label, hint or value holds query, case ignored, as
// @clack/core's autocomplete filters.
func Matches(options []Option, query string) []int {
	term := strings.ToLower(query)
	matches := []int{}
	for i, option := range options {
		label := option.Label
		if label == "" {
			label = option.Value
		}
		if strings.Contains(strings.ToLower(label), term) || strings.Contains(strings.ToLower(option.Hint), term) || strings.Contains(strings.ToLower(option.Value), term) {
			matches = append(matches, i)
		}
	}
	return matches
}

// autocomplete is the state an autocomplete prompt keeps between keys.
type autocomplete struct {
	options    []Option
	query      []rune
	matches    []int
	cursor     int
	selected   []string
	navigating bool
}

func newAutocomplete(options []Option, focus *string, selected []string) *autocomplete {
	state := &autocomplete{options: options, selected: append([]string{}, selected...)}
	state.matches = Matches(options, "")
	state.focus(focus)
	return state
}

// focus puts the cursor on the match holding value, or on the first match.
func (a *autocomplete) focus(value *string) {
	a.cursor = 0
	if value == nil {
		return
	}
	for i, index := range a.matches {
		if a.options[index].Value == *value {
			a.cursor = i
			return
		}
	}
}

// focused is the value under the cursor, nil when nothing matches.
func (a *autocomplete) focused() *string {
	if a.cursor >= len(a.matches) {
		return nil
	}
	value := a.options[a.matches[a.cursor]].Value
	return &value
}

func (a *autocomplete) view() AutocompleteView {
	return AutocompleteView{Query: string(a.query), Matches: a.matches, Cursor: a.cursor, Selected: a.selected}
}

// toggle checks or unchecks the focused value.
func (a *autocomplete) toggle() {
	value := a.focused()
	if value == nil {
		return
	}
	if Holds(a.selected, *value) {
		a.selected = without(a.selected, *value)
		return
	}
	a.selected = append(a.selected, *value)
}

// edit types or erases in the query and filters the options again, keeping the focused value in
// focus while it still matches.
func (a *autocomplete) edit(key Key) {
	focused := a.focused()
	switch {
	case key.Name == "backspace":
		if len(a.query) == 0 {
			return
		}
		a.query = a.query[:len(a.query)-1]
	case key.Name == "ctrl+u":
		a.query = []rune{}
	case key.Char != "":
		a.query = append(a.query, []rune(key.Char)...)
	default:
		return
	}
	a.matches = Matches(a.options, string(a.query))
	a.focus(focused)
}

// move steps the cursor among the matches, past either end onto the other.
func (a *autocomplete) move(key Key) bool {
	switch key.Name {
	case "up":
		a.cursor = Wrapped(a.cursor, -1, len(a.matches))
	case "down":
		a.cursor = Wrapped(a.cursor, 1, len(a.matches))
	default:
		return false
	}
	a.navigating = true
	return true
}

// Autocomplete picks one option, narrowing the list to the options that match what is typed.
// Up and down move among the matches and Enter takes the one under the cursor. render draws the
// query and the matches. Nil on cancel.
func Autocomplete(ctx context.Context, screen Screen, options []Option, initial *string, render func(phase Phase, view AutocompleteView) string) (*string, error) {
	state := newAutocomplete(options, initial, nil)
	// The one value a single pick holds is the one in focus.
	hold := func() {
		state.selected = []string{}
		if value := state.focused(); value != nil {
			state.selected = []string{*value}
		}
	}
	hold()
	cancelled, err := Run(ctx, screen, func(phase Phase) string { return render(phase, state.view()) }, IgnoreKey, func(key Key) Action {
		if key.Name == "return" {
			if state.focused() == nil {
				return Continue
			}
			return Submit
		}
		if !state.move(key) {
			state.navigating = false
			state.edit(key)
		}
		hold()
		return Continue
	})
	if err != nil {
		return nil, err
	}
	if cancelled {
		return nil, nil
	}
	return state.focused(), nil
}

// AutocompleteMulti checks any number of options, starting with initial checked, narrowing the list
// to the options that match what is typed. Tab checks the option under the cursor, and so does
// space right after up or down; otherwise space types. Enter takes what is checked. Nil on cancel.
func AutocompleteMulti(ctx context.Context, screen Screen, options []Option, initial []string, render func(phase Phase, view AutocompleteView) string) ([]string, error) {
	state := newAutocomplete(options, nil, initial)
	cancelled, err := Run(ctx, screen, func(phase Phase) string { return render(phase, state.view()) }, IgnoreKey, func(key Key) Action {
		switch {
		case key.Name == "return":
			return Submit
		case state.move(key):
		case key.Name == "tab" || (state.navigating && key.Name == "space"):
			state.toggle()
		default:
			state.navigating = false
			state.edit(key)
		}
		return Continue
	})
	if err != nil {
		return nil, err
	}
	if cancelled {
		return nil, nil
	}
	return state.selected, nil
}
