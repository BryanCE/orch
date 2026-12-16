package commands_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
)

func TestFleetSnapshotIsTheFleetResult(t *testing.T) {
	var snapshot commands.FleetSnapshot
	snapshot.Views = nil
	if len(snapshot.Entities) != 0 || len(snapshot.Presence) != 0 {
		t.Fatal("a zero snapshot holds nothing")
	}
}
