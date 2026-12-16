package shell_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
)

// scriptedTerminal is a terminal whose keys are written ahead, and whose output is kept.
type scriptedTerminal struct {
	columns int
	rows    int
	keys    []shell.Key
	out     strings.Builder
}

func (s *scriptedTerminal) Columns() int                 { return s.columns }
func (s *scriptedTerminal) Rows() int                    { return s.rows }
func (s *scriptedTerminal) Write(text string)            { s.out.WriteString(text) }
func (s *scriptedTerminal) Plain(run func() error) error { return run() }
func (s *scriptedTerminal) ReadKey() (shell.Key, error) {
	if len(s.keys) == 0 {
		return shell.Key{}, io.EOF
	}
	key := s.keys[0]
	s.keys = s.keys[1:]
	return key, nil
}

// scripted is a terminal that types keys and keeps what is drawn on it.
func scripted(keys ...shell.Key) *scriptedTerminal {
	return &scriptedTerminal{columns: 100, rows: 30, keys: keys}
}

func named(name string) shell.Key { return shell.Key{Name: name} }

func typed(text string) shell.Key { return shell.Key{Char: text} }

func askSession(t testing.TB, terminal *scriptedTerminal) *shell.Session {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	session := stubSession(reg, shell.GlobalSaveMode{}, &savedWrites{}, editorRow("a.one", "a", true))
	if terminal != nil {
		session.Terminal = terminal
	}
	return session
}

func TestPromptFrameUsesTheTerminalSize(t *testing.T) {
	terminal := scripted()
	frame, err := shell.XPromptFrame(askSession(t, terminal), []string{"overlay line"}, "keybar text")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(frame, "overlay line") || !strings.Contains(frame, "keybar text") || !strings.Contains(frame, "a.one") {
		t.Fatalf("frame = %q", frame)
	}
	if _, err := shell.XPromptFrame(askSession(t, terminal), nil, "keys"); err != nil {
		t.Fatalf("a frame with no terminal: %v", err)
	}
}

func TestAskChoicePicksTheChoiceUnderTheCursor(t *testing.T) {
	terminal := scripted(named("down"), named("down"), named("return"))
	answer, err := shell.XAskChoice(context.Background(), askSession(t, terminal), []string{"one", "two", "three"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if answer == nil || *answer != "three" {
		t.Fatalf("answer = %v", answer)
	}
	if !strings.Contains(terminal.out.String(), "three") {
		t.Fatalf("the prompt never drew the choices: %q", terminal.out.String())
	}
	if !strings.HasSuffix(terminal.out.String(), shell.XShowCursor) {
		t.Fatal("the cursor was left hidden")
	}
}

func TestAskChoiceStartsOnTheInitialChoiceAndWraps(t *testing.T) {
	initial := "two"
	terminal := scripted(named("return"))
	answer, err := shell.XAskChoice(context.Background(), askSession(t, terminal), []string{"one", "two", "three"}, &initial, nil)
	if err != nil || answer == nil || *answer != "two" {
		t.Fatalf("answer = %v, err %v", answer, err)
	}
	unknown := "four"
	terminal = scripted(named("up"), named("return"))
	answer, err = shell.XAskChoice(context.Background(), askSession(t, terminal), []string{"one", "two", "three"}, &unknown, nil)
	if err != nil || answer == nil || *answer != "three" {
		t.Fatalf("up from the first choice = %v, err %v", answer, err)
	}
	terminal = scripted(typed("j"), typed("j"), typed("j"), typed("k"), named("return"))
	answer, err = shell.XAskChoice(context.Background(), askSession(t, terminal), []string{"one", "two", "three"}, nil, nil)
	if err != nil || answer == nil || *answer != "three" {
		t.Fatalf("vim keys = %v, err %v", answer, err)
	}
}

func TestAskChoiceIsNilOnCancel(t *testing.T) {
	terminal := scripted(named("down"), named("escape"))
	answer, err := shell.XAskChoice(context.Background(), askSession(t, terminal), []string{"one", "two"}, nil, nil)
	if err != nil || answer != nil {
		t.Fatalf("answer = %v, err %v", answer, err)
	}
	terminal = scripted(named("ctrl+c"))
	answer, err = shell.XAskChoice(context.Background(), askSession(t, terminal), []string{"one", "two"}, nil, nil)
	if err != nil || answer != nil {
		t.Fatalf("ctrl+c answer = %v, err %v", answer, err)
	}
	terminal = scripted()
	answer, err = shell.XAskChoice(context.Background(), askSession(t, terminal), []string{"one"}, nil, nil)
	if err != nil || answer != nil {
		t.Fatalf("ended input answer = %v, err %v", answer, err)
	}
}

func TestAskPromptsNeedATerminal(t *testing.T) {
	if _, err := shell.XAskChoice(context.Background(), askSession(t, nil), []string{"one"}, nil, nil); !errors.Is(err, tui.ErrNoTerminal) {
		t.Fatalf("AskChoice error = %v", err)
	}
	if _, err := shell.XAskMulti(context.Background(), askSession(t, nil), []string{"one"}, nil); !errors.Is(err, tui.ErrNoTerminal) {
		t.Fatalf("AskMulti error = %v", err)
	}
	if _, err := shell.XAskValue(context.Background(), askSession(t, nil), "label", "", orchd.Optional[string]{}, shell.XBlankRefusal("label")); !errors.Is(err, tui.ErrNoTerminal) {
		t.Fatalf("AskValue error = %v", err)
	}
}

func TestAskPromptsStopWhenTheContextEnds(t *testing.T) {
	terminal := scripted(named("down"), named("return"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := shell.XAskChoice(ctx, askSession(t, terminal), []string{"one", "two"}, nil, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v", err)
	}
}

func TestAskMultiChecksChoices(t *testing.T) {
	terminal := scripted(named("space"), named("down"), named("down"), named("space"), named("return"))
	answer, err := shell.XAskMulti(context.Background(), askSession(t, terminal), []string{"one", "two", "three"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(answer, ",") != "one,three" {
		t.Fatalf("answer = %v", answer)
	}
	terminal = scripted(named("space"), named("return"))
	answer, err = shell.XAskMulti(context.Background(), askSession(t, terminal), []string{"one", "two"}, []string{"one", "two"})
	if err != nil || strings.Join(answer, ",") != "two" {
		t.Fatalf("unchecking one = %v, err %v", answer, err)
	}
	terminal = scripted(named("return"))
	answer, err = shell.XAskMulti(context.Background(), askSession(t, terminal), []string{"one", "two"}, nil)
	if err != nil || answer == nil || len(answer) != 0 {
		t.Fatalf("nothing checked = %v, err %v", answer, err)
	}
}

func TestAskMultiToggleAllAndInvert(t *testing.T) {
	terminal := scripted(typed("a"), named("return"))
	answer, err := shell.XAskMulti(context.Background(), askSession(t, terminal), []string{"one", "two"}, nil)
	if err != nil || strings.Join(answer, ",") != "one,two" {
		t.Fatalf("a checks all = %v, err %v", answer, err)
	}
	terminal = scripted(typed("a"), named("return"))
	answer, err = shell.XAskMulti(context.Background(), askSession(t, terminal), []string{"one", "two"}, []string{"one", "two"})
	if err != nil || len(answer) != 0 {
		t.Fatalf("a with all checked = %v, err %v", answer, err)
	}
	terminal = scripted(typed("i"), named("return"))
	answer, err = shell.XAskMulti(context.Background(), askSession(t, terminal), []string{"one", "two", "three"}, []string{"two"})
	if err != nil || strings.Join(answer, ",") != "one,three" {
		t.Fatalf("i inverts = %v, err %v", answer, err)
	}
}

func TestAskMultiIsNilOnCancel(t *testing.T) {
	terminal := scripted(named("space"), named("escape"))
	answer, err := shell.XAskMulti(context.Background(), askSession(t, terminal), []string{"one"}, nil)
	if err != nil || answer != nil {
		t.Fatalf("answer = %v, err %v", answer, err)
	}
}

func TestSubmittedText(t *testing.T) {
	typed, empty := "typed", ""
	if got := tui.SubmittedText("line", &typed); got != "typed" {
		t.Errorf("a typed answer = %q", got)
	}
	if got := tui.SubmittedText("line", &empty); got != "line" {
		t.Errorf("an empty answer = %q", got)
	}
	if got := tui.SubmittedText("line", nil); got != "line" {
		t.Errorf("no answer = %q", got)
	}
}

func TestAskValueTakesTypedText(t *testing.T) {
	terminal := scripted(typed("h"), typed("é"), typed("y"), named("return"))
	answer, err := shell.XAskValue(context.Background(), askSession(t, terminal), "url", "", orchd.Optional[string]{}, shell.XBlankRefusal("url"))
	if err != nil || !answer.Set || answer.Value != "héy" {
		t.Fatalf("answer = %v, err %v", answer, err)
	}
}

func TestAskValueEditsTheLine(t *testing.T) {
	terminal := scripted(named("backspace"), named("left"), named("delete"), typed("X"), named("home"), typed("<"), named("end"), typed(">"), named("return"))
	answer, err := shell.XAskValue(context.Background(), askSession(t, terminal), "url", "abcd", orchd.Optional[string]{}, shell.XBlankRefusal("url"))
	if err != nil || !answer.Set || answer.Value != "<abX>" {
		t.Fatalf("answer = %v, err %v", answer, err)
	}
	terminal = scripted(named("ctrl+u"), typed("z"), named("return"))
	answer, err = shell.XAskValue(context.Background(), askSession(t, terminal), "url", "abcd", orchd.Optional[string]{}, shell.XBlankRefusal("url"))
	if err != nil || !answer.Set || answer.Value != "z" {
		t.Fatalf("ctrl+u answer = %v, err %v", answer, err)
	}
}

func TestAskValueRefusesABlankValueAndShowsWhy(t *testing.T) {
	terminal := scripted(named("return"), typed("v"), named("return"))
	answer, err := shell.XAskValue(context.Background(), askSession(t, terminal), "url", "", orchd.Optional[string]{}, shell.XBlankRefusal("url"))
	if err != nil || !answer.Set || answer.Value != "v" {
		t.Fatalf("answer = %v, err %v", answer, err)
	}
	if !strings.Contains(terminal.out.String(), "url needs a value") {
		t.Fatalf("the refusal was never shown: %q", terminal.out.String())
	}
}

func TestAskValueRefusesAPrefilledLineNobodyTypedInto(t *testing.T) {
	terminal := scripted(named("return"), named("escape"))
	answer, err := shell.XAskValue(context.Background(), askSession(t, terminal), "url", "https://example.test", orchd.Optional[string]{}, shell.XBlankRefusal("url"))
	if err != nil || answer.Set {
		t.Fatalf("answer = %v, err %v", answer, err)
	}
	if !strings.Contains(terminal.out.String(), "url needs a value") {
		t.Fatalf("Enter on an untouched prefill was accepted: %q", terminal.out.String())
	}
}

func TestAskValueUsesTheRefusalItIsGiven(t *testing.T) {
	refusal := func(value string) orchd.Optional[string] {
		if strings.HasPrefix(value, "https://") {
			return orchd.Optional[string]{}
		}
		return orchd.Some("needs https")
	}
	example := orchd.Some("https://example.test")
	terminal := scripted(typed("x"), named("return"), named("backspace"), typed("h"), typed("t"), typed("t"), typed("p"), typed("s"), typed(":"), typed("/"), typed("/"), named("return"))
	answer, err := shell.XAskValue(context.Background(), askSession(t, terminal), "url", "", example, refusal)
	if err != nil || !answer.Set || answer.Value != "https://" {
		t.Fatalf("answer = %v, err %v", answer, err)
	}
	if !strings.Contains(terminal.out.String(), "needs https") || !strings.Contains(terminal.out.String(), "for example: ") {
		t.Fatalf("output = %q", terminal.out.String())
	}
}

func TestAskValueIsNilOnCancel(t *testing.T) {
	terminal := scripted(typed("a"), named("escape"))
	answer, err := shell.XAskValue(context.Background(), askSession(t, terminal), "url", "", orchd.Optional[string]{}, shell.XBlankRefusal("url"))
	if err != nil || answer.Set {
		t.Fatalf("answer = %v, err %v", answer, err)
	}
}
