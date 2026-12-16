package tui_test

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
)

// scriptedTerminal is a terminal whose keys are written ahead, and whose output is kept.
type scriptedTerminal struct {
	keys []tui.Key
	out  strings.Builder
}

func (s *scriptedTerminal) Columns() int                 { return 20 }
func (s *scriptedTerminal) Rows() int                    { return 10 }
func (s *scriptedTerminal) Write(text string)            { s.out.WriteString(text) }
func (s *scriptedTerminal) Plain(run func() error) error { return run() }
func (s *scriptedTerminal) ReadKey() (tui.Key, error) {
	if len(s.keys) == 0 {
		return tui.Key{}, io.EOF
	}
	key := s.keys[0]
	s.keys = s.keys[1:]
	return key, nil
}

func named(name string) tui.Key { return tui.Key{Name: name} }

func typed(text string) tui.Key { return tui.Key{Char: text} }

func scripted(keys ...tui.Key) (*scriptedTerminal, tui.Screen) {
	terminal := &scriptedTerminal{keys: keys}
	return terminal, tui.Screen{Terminal: terminal}
}

func TestRunNeedsATerminalAndStopsOnCancel(t *testing.T) {
	never := func(tui.Key) tui.Action { return tui.Continue }
	render := func(tui.Phase) string { return "frame" }
	if _, err := tui.Run(context.Background(), tui.Screen{}, render, tui.IgnoreKey, never); !errors.Is(err, tui.ErrNoTerminal) {
		t.Fatalf("no terminal error = %v", err)
	}
	for _, key := range []tui.Key{named("escape"), named("ctrl+c")} {
		observed := []tui.Key{}
		terminal, screen := scripted(key)
		cancelled, err := tui.Run(context.Background(), screen, render, func(key tui.Key) { observed = append(observed, key) }, never)
		if err != nil || !cancelled || len(observed) != 1 {
			t.Fatalf("%v: cancelled %v, err %v, observed %v", key, cancelled, err, observed)
		}
		if !strings.HasPrefix(terminal.out.String(), tui.HomeCursor+"frame") || !strings.HasSuffix(terminal.out.String(), tui.ShowCursor) {
			t.Fatalf("output = %q", terminal.out.String())
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, screen := scripted(named("return"))
	if _, err := tui.Run(ctx, screen, render, tui.IgnoreKey, never); !errors.Is(err, context.Canceled) {
		t.Fatalf("ended context error = %v", err)
	}
}

func TestRunInlineRedrawsInPlaceAndLeavesTheAnswer(t *testing.T) {
	terminal := &scriptedTerminal{keys: []tui.Key{typed("x"), named("return")}}
	phases := []tui.Phase{}
	cancelled, err := tui.Run(context.Background(), tui.Screen{Terminal: terminal, Inline: true}, func(phase tui.Phase) string {
		phases = append(phases, phase)
		return "one\ntwo"
	}, tui.IgnoreKey, func(key tui.Key) tui.Action {
		if key.Name == "return" {
			return tui.Submit
		}
		return tui.Continue
	})
	if err != nil || cancelled {
		t.Fatalf("cancelled %v, err %v", cancelled, err)
	}
	if phases[len(phases)-1] != tui.Submitted {
		t.Fatalf("phases = %v", phases)
	}
	out := terminal.out.String()
	if strings.Contains(out, tui.HomeCursor) || !strings.HasPrefix(out, tui.HideCursor) || !strings.Contains(out, "\r\x1b[1A") {
		t.Fatalf("output = %q", out)
	}
}

func TestFrameRowsCountsWrappedLines(t *testing.T) {
	if got := tui.FrameRows("ab\n\x1b[32mabcdef\x1b[39m", 4); got != 3 {
		t.Fatalf("rows = %d", got)
	}
	if got := tui.FrameRows("", 4); got != 1 {
		t.Fatalf("empty rows = %d", got)
	}
}

func TestCursorMoveWrappedAndHolds(t *testing.T) {
	if tui.CursorMove(named("up")) != -1 || tui.CursorMove(typed("j")) != 1 || tui.CursorMove(typed("x")) != 0 {
		t.Fatal("CursorMove")
	}
	if tui.Wrapped(0, -1, 3) != 2 || tui.Wrapped(2, 1, 3) != 0 || tui.Wrapped(0, 1, 0) != 0 {
		t.Fatal("Wrapped")
	}
	if !slices.Contains([]string{"a"}, "a") || slices.Contains([]string(nil), "a") {
		t.Fatal("Holds")
	}
}

func TestSelectPicksAndCancels(t *testing.T) {
	initial := "two"
	_, screen := scripted(named("down"), named("return"))
	answer, err := tui.Select(context.Background(), screen, []string{"one", "two", "three"}, &initial, func(_ tui.Phase, cursor int) string { return "" })
	if err != nil || answer == nil || *answer != "three" {
		t.Fatalf("answer = %v, err %v", answer, err)
	}
	_, screen = scripted(named("escape"))
	answer, err = tui.Select(context.Background(), screen, []string{"one"}, nil, func(tui.Phase, int) string { return "" })
	if err != nil || answer != nil {
		t.Fatalf("cancel = %v, err %v", answer, err)
	}
}

func TestMultiSelectSkipsDisabledChoices(t *testing.T) {
	_, screen := scripted(named("space"), named("down"), named("space"), named("return"))
	answer, err := tui.MultiSelect(context.Background(), screen, []string{"off", "one", "two"}, []bool{true, false, false}, nil, func(tui.Phase, int, []string) string { return "" })
	if err != nil || strings.Join(answer, ",") != "one,two" {
		t.Fatalf("answer = %v, err %v", answer, err)
	}
	_, screen = scripted(typed("a"), named("return"))
	answer, err = tui.MultiSelect(context.Background(), screen, []string{"off", "one"}, []bool{true, false}, nil, func(tui.Phase, int, []string) string { return "" })
	if err != nil || strings.Join(answer, ",") != "one" {
		t.Fatalf("a = %v, err %v", answer, err)
	}
	_, screen = scripted(typed("i"), named("return"))
	answer, err = tui.MultiSelect(context.Background(), screen, []string{"one", "two"}, nil, []string{"one"}, func(tui.Phase, int, []string) string { return "" })
	if err != nil || strings.Join(answer, ",") != "two" {
		t.Fatalf("i = %v, err %v", answer, err)
	}
	_, screen = scripted(named("escape"))
	answer, err = tui.MultiSelect(context.Background(), screen, []string{"one"}, nil, nil, func(tui.Phase, int, []string) string { return "" })
	if err != nil || answer != nil {
		t.Fatalf("cancel = %v, err %v", answer, err)
	}
}

func TestInputEditsAndRefuses(t *testing.T) {
	shown := []string{}
	refusal := func(value string) orchd.Optional[string] {
		if value != "" {
			return orchd.Optional[string]{}
		}
		return orchd.Some("needs a value")
	}
	_, screen := scripted(named("return"), named("backspace"), named("home"), typed("<"), named("return"))
	answer, err := tui.Input(context.Background(), screen, "ab", refusal, func(_ tui.Phase, line string, cursor int, problem orchd.Optional[string]) string {
		if problem.Set {
			shown = append(shown, problem.Value)
		}
		return line
	})
	if err != nil || answer != orchd.Some("<a") {
		t.Fatalf("answer = %v, err %v", answer, err)
	}
	if len(shown) == 0 || shown[0] != "needs a value" {
		t.Fatalf("refusals shown = %v", shown)
	}
	_, screen = scripted(named("return"))
	answer, err = tui.Input(context.Background(), screen, "", tui.AcceptAll, func(tui.Phase, string, int, orchd.Optional[string]) string { return "" })
	if err != nil || answer != orchd.Some("") {
		t.Fatalf("AcceptAll refusal = %v, err %v", answer, err)
	}
}

func TestSubmittedText(t *testing.T) {
	typed, empty := "typed", ""
	if tui.SubmittedText("line", &typed) != "typed" || tui.SubmittedText("line", &empty) != "line" || tui.SubmittedText("line", nil) != "line" {
		t.Fatal("SubmittedText")
	}
}

func TestMatchesFiltersByLabelHintAndValue(t *testing.T) {
	fruit := []tui.Option{{Value: "apple", Label: "Apple"}, {Value: "banana", Hint: "yellow"}, {Value: "cherry", Label: "Cherry"}}
	if got := tui.Matches(fruit, "YEL"); len(got) != 1 || got[0] != 1 {
		t.Fatalf("hint match = %v", got)
	}
	if got := tui.Matches(fruit, "rr"); len(got) != 1 || got[0] != 2 {
		t.Fatalf("label match = %v", got)
	}
	if got := tui.Matches(fruit, ""); len(got) != 3 {
		t.Fatalf("empty query = %v", got)
	}
}

func TestAutocompleteNarrowsAndPicks(t *testing.T) {
	fruit := []tui.Option{{Value: "apple", Label: "Apple"}, {Value: "banana", Hint: "yellow"}, {Value: "cherry", Label: "Cherry"}}
	views := []tui.AutocompleteView{}
	_, screen := scripted(typed("c"), typed("h"), named("return"))
	answer, err := tui.Autocomplete(context.Background(), screen, fruit, nil, func(_ tui.Phase, view tui.AutocompleteView) string {
		views = append(views, view)
		return ""
	})
	if err != nil || answer == nil || *answer != "cherry" {
		t.Fatalf("answer = %v, err %v", answer, err)
	}
	if views[len(views)-1].Query != "ch" {
		t.Fatalf("query = %q", views[len(views)-1].Query)
	}
	initial := "banana"
	_, screen = scripted(named("down"), named("return"))
	answer, err = tui.Autocomplete(context.Background(), screen, fruit, &initial, func(tui.Phase, tui.AutocompleteView) string { return "" })
	if err != nil || answer == nil || *answer != "cherry" {
		t.Fatalf("from initial = %v, err %v", answer, err)
	}
	_, screen = scripted(typed("z"), named("return"), named("escape"))
	answer, err = tui.Autocomplete(context.Background(), screen, fruit, nil, func(tui.Phase, tui.AutocompleteView) string { return "" })
	if err != nil || answer != nil {
		t.Fatalf("no match = %v, err %v", answer, err)
	}
}

func TestAutocompleteMultiChecksWithTabAndSpace(t *testing.T) {
	fruit := []tui.Option{{Value: "apple", Label: "Apple"}, {Value: "banana", Hint: "yellow"}, {Value: "cherry", Label: "Cherry"}}
	_, screen := scripted(named("tab"), named("down"), tui.Key{Name: "space", Char: " "}, named("return"))
	answer, err := tui.AutocompleteMulti(context.Background(), screen, fruit, []string{"cherry"}, func(tui.Phase, tui.AutocompleteView) string { return "" })
	if err != nil || strings.Join(answer, ",") != "cherry,apple,banana" {
		t.Fatalf("answer = %v, err %v", answer, err)
	}
	views := []tui.AutocompleteView{}
	_, screen = scripted(tui.Key{Name: "space", Char: " "}, named("return"))
	answer, err = tui.AutocompleteMulti(context.Background(), screen, fruit, nil, func(_ tui.Phase, view tui.AutocompleteView) string {
		views = append(views, view)
		return ""
	})
	if err != nil || len(answer) != 0 || views[len(views)-1].Query != " " {
		t.Fatalf("space types = %v, err %v, views %v", answer, err, views)
	}
	_, screen = scripted(named("escape"))
	answer, err = tui.AutocompleteMulti(context.Background(), screen, fruit, nil, func(tui.Phase, tui.AutocompleteView) string { return "" })
	if err != nil || answer != nil {
		t.Fatalf("cancel = %v, err %v", answer, err)
	}
}
