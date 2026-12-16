package tui

import (
	"errors"
	"os"
	"testing"
)

func TestTerminalCallsAreNotSupportedOnWindows(t *testing.T) {
	if _, err := SetRawMode(os.Stdin); !errors.Is(err, errWindowsTerminal) {
		t.Fatalf("SetRawMode error = %v", err)
	}
	if _, _, err := TerminalSize(os.Stdout); !errors.Is(err, errWindowsTerminal) {
		t.Fatalf("TerminalSize error = %v", err)
	}
	OnResize(func() { t.Fatal("resize ran on Windows") })()
}
