package server_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"slices"
	"testing"
)

func TestCommandNamesListEveryRegisteredCommand(t *testing.T) {
	names, err := (&server.DaemonState{}).CommandNames()
	if err != nil {
		t.Fatal(err)
	}
	if len(names) == 0 {
		t.Fatal("no command names")
	}
	for _, expected := range []string{"status", "doctor"} {
		if !slices.Contains(names, expected) {
			t.Fatalf("%q is missing from %v", expected, names)
		}
	}
}
