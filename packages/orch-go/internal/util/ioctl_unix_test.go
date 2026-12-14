//go:build linux || darwin

package util

import (
	"os"
	"testing"
)

func TestIsTerminalRefusesNilAndDevNull(t *testing.T) {
	if IsTerminal(nil) {
		t.Fatal("IsTerminal(nil) = true")
	}
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = devNull.Close() })
	if IsTerminal(devNull) {
		t.Fatal("IsTerminal(/dev/null) = true")
	}
}
