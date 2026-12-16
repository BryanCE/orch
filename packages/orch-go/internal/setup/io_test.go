package setup_test

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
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
	options := []setup.PromptOption{
		{Value: "omitted"},
		{Value: "false", Checked: orchd.Some(unchecked)},
		{Value: "true", Checked: orchd.Some(checked)},
	}
	got := setup.CheckedValues(options)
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
	if _, err := setup.TerminalPrompter(output.New(os.Stdout)).PromptText(context.Background(), "name", nil); err == nil {
		t.Fatal("PromptText ran without a terminal")
	}
	if _, err := setup.TerminalPrompter(output.New(os.Stdout)).PromptMultiselect(context.Background(), "pick", setup.IdOptions([]string{"a"})); err == nil {
		t.Fatal("PromptMultiselect ran without a terminal")
	}
}

func TestPromptFramesShowThePhase(t *testing.T) {
	options := setup.IdOptions([]string{"one", "two"})
	view := tui.AutocompleteView{Query: "", Matches: []int{0, 1}, Cursor: 1, Selected: []string{"two"}}
	active := setup.AutocompleteFrame(tui.Active, "pick", options, view, 1, true)
	if !strings.Contains(active, "pick") || !strings.Contains(active, "two") || strings.Contains(active, "one") {
		t.Fatalf("active frame = %q", active)
	}
	if got := setup.AnsweredFrame(tui.Submitted, "pick", setup.LabelsOf(options, []string{"two"})); !strings.Contains(got, setup.MarkSubmit) || !strings.Contains(got, "two") {
		t.Fatalf("submitted frame = %q", got)
	}
	if got := setup.AnsweredFrame(tui.Cancelled, "pick", ""); !strings.Contains(got, setup.MarkCancel) {
		t.Fatalf("cancelled frame = %q", got)
	}
}

func TestWithSpinnerReturnsWhatTheCallReturns(t *testing.T) {
	got, err := setup.WithSpinner("start", "stop", func() (int, error) { return 7, nil })
	if err != nil || got != 7 {
		t.Fatalf("got %d, err %v", got, err)
	}
	failed := errors.New("failed")
	if _, err := setup.WithSpinner("start", "stop", func() (int, error) { return 0, failed }); !errors.Is(err, failed) {
		t.Fatalf("err = %v", err)
	}
}

func TestLogTextStaysOnTheRail(t *testing.T) {
	got := setup.LogText(setup.MarkInfo, "first\nsecond")
	if !strings.Contains(got, setup.MarkInfo+"  first\n") || !strings.Contains(got, setup.MarkBar+"\x1b[39m  second\n") {
		t.Fatalf("log = %q", got)
	}
}
