package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"testing"
)

func TestFleetSnapshotIsTheFleetResult(t *testing.T) {
	var snapshot commands.FleetSnapshot
	snapshot.Views = nil
	if len(snapshot.Entities) != 0 || len(snapshot.Presence) != 0 {
		t.Fatal("a zero snapshot holds nothing")
	}
}
