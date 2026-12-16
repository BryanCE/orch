package setup

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
)

func TestCheckedValuesDefaultsOmittedOptionsToChecked(t *testing.T) {
	checked := true
	unchecked := false
	options := []PromptOption{
		{Value: "omitted"},
		{Value: "false", Checked: orchd.Some(unchecked)},
		{Value: "true", Checked: orchd.Some(checked)},
	}
	got := checkedValues(options)
	if len(got) != 2 || got[0] != "omitted" || got[1] != "true" {
		t.Fatalf("checked values = %v", got)
	}
}

func TestTerminalPrompterNeedsATerminal(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "stdin"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := file.Close(); err != nil {
			t.Errorf("close stdin file: %v", err)
		}
	})
	previous := os.Stdin
	os.Stdin = file
	defer func() { os.Stdin = previous }()
	if _, err := TerminalPrompter(output.New(os.Stdout)).PromptText("name", nil); err == nil {
		t.Fatal("PromptText ran without a terminal")
	}
	if _, err := TerminalPrompter(output.New(os.Stdout)).PromptMultiselect("pick", idOptions([]string{"a"})); err == nil {
		t.Fatal("PromptMultiselect ran without a terminal")
	}
}

func TestPromptFramesShowThePhase(t *testing.T) {
	options := idOptions([]string{"one", "two"})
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

func TestLogTextStaysOnTheRail(t *testing.T) {
	got := logText(markInfo, "first\nsecond")
	if !strings.Contains(got, markInfo+"  first\n") || !strings.Contains(got, markBar+"\x1b[39m  second\n") {
		t.Fatalf("log = %q", got)
	}
}
