package setup

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
)

// confirmPrompter answers a select with what it was given, and remembers where the select opened.
type confirmPrompter struct {
	fakePrompter
	answer  *string
	initial *string
	offered []PromptOption
}

func (p *confirmPrompter) PromptSelect(_ string, options []PromptOption, initial *string) (*string, error) {
	p.initial, p.offered = initial, options
	return p.answer, nil
}

func TestPromptConfirm(t *testing.T) {
	yes := "yes"
	p := &confirmPrompter{answer: &yes}
	answer, err := PromptConfirm(p, "trust?", false)
	if err != nil || answer == nil || !*answer {
		t.Fatalf("yes = %v, err %v", answer, err)
	}
	if p.initial == nil || *p.initial != "no" || len(p.offered) != 2 {
		t.Fatalf("opened on %v with %v", p.initial, p.offered)
	}
	no := "no"
	p = &confirmPrompter{answer: &no}
	answer, err = PromptConfirm(p, "trust?", true)
	if err != nil || answer == nil || *answer || *p.initial != "yes" {
		t.Fatalf("no = %v, err %v", answer, err)
	}
	p = &confirmPrompter{}
	answer, err = PromptConfirm(p, "trust?", true)
	if err != nil || answer != nil {
		t.Fatalf("cancel = %v, err %v", answer, err)
	}
}

func TestDefaultPrompterNeedsATerminal(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "stdin"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	previous := os.Stdin
	os.Stdin = file
	defer func() { os.Stdin = previous }()
	if _, err := DefaultPrompter.PromptText("name", nil); err == nil {
		t.Fatal("PromptText ran without a terminal")
	}
	if _, err := DefaultPrompter.PromptMultiselect("pick", IdOptions([]string{"a"})); err == nil {
		t.Fatal("PromptMultiselect ran without a terminal")
	}
}

func TestPromptFramesShowThePhase(t *testing.T) {
	options := IdOptions([]string{"one", "two"})
	view := tui.AutocompleteView{Query: "", Matches: []int{0, 1}, Cursor: 1, Selected: []string{"two"}}
	active := autocompleteFrame(tui.Active, "pick", options, view, 1, true)
	if !strings.Contains(active, "pick") || !strings.Contains(active, "two") || strings.Contains(active, "one") {
		t.Fatalf("active frame = %q", active)
	}
	if got := answeredFrame(tui.Submitted, "pick", labelsOf(options, []string{"two"})); !strings.Contains(got, markSubmit) || !strings.Contains(got, "two") {
		t.Fatalf("submitted frame = %q", got)
	}
	if got := answeredFrame(tui.Cancelled, "pick", ""); !strings.Contains(got, markCancel) {
		t.Fatalf("cancelled frame = %q", got)
	}
}

func TestWithSpinnerReturnsWhatTheCallReturns(t *testing.T) {
	got, err := WithSpinner("start", "stop", func() (int, error) { return 7, nil })
	if err != nil || got != 7 {
		t.Fatalf("got %d, err %v", got, err)
	}
	failed := errors.New("failed")
	if _, err := WithSpinner("start", "stop", func() (int, error) { return 0, failed }); !errors.Is(err, failed) {
		t.Fatalf("err = %v", err)
	}
}

func TestLogLineStaysOnTheRail(t *testing.T) {
	var out strings.Builder
	logLine(&out, markInfo, "first\nsecond")
	if !strings.Contains(out.String(), markInfo+"  first\n") || !strings.Contains(out.String(), markBar+"\x1b[39m  second\n") {
		t.Fatalf("log = %q", out.String())
	}
}
