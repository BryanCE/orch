package tui_test

import (
	"errors"
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
)

func TestTerminalCallsAreNotSupportedOnWindows(t *testing.T) {
	if _, err := tui.SetRawMode(os.Stdin); !errors.Is(err, tui.ErrWindowsTerminal) {
		t.Fatalf("SetRawMode error = %v", err)
	}
	if _, _, err := tui.TerminalSize(os.Stdout); !errors.Is(err, tui.ErrWindowsTerminal) {
		t.Fatalf("TerminalSize error = %v", err)
	}
	tui.OnResize(func() { t.Fatal("resize ran on Windows") })()
}
