package shell

import (
	"bytes"
	"errors"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
)

type lineupWriterFailure struct{}

func (lineupWriterFailure) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestWriteLineupScreen(t *testing.T) {
	var output bytes.Buffer
	if err := writeLineupScreen(&output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != tui.ClearScreen {
		t.Fatalf("screen output = %q, want %q", got, tui.ClearScreen)
	}
	if err := writeLineupScreen(lineupWriterFailure{}); err == nil || err.Error() != "write failed" {
		t.Fatalf("screen write error = %v", err)
	}
}
