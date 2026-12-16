//go:build linux || darwin

package util_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"os"
	"testing"
)

func TestIsTerminalRefusesNilAndDevNull(t *testing.T) {
	if util.IsTerminal(nil) {
		t.Fatal("IsTerminal(nil) = true")
	}
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := devNull.Close(); err != nil {
			t.Errorf("close /dev/null: %v", err)
		}
	})
	if util.IsTerminal(devNull) {
		t.Fatal("IsTerminal(/dev/null) = true")
	}
}
