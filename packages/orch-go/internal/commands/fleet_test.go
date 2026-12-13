package commands

import "testing"

func TestFleetSnapshotIsTheFleetResult(t *testing.T) {
	var snapshot FleetSnapshot
	snapshot.Views = nil
	if len(snapshot.Entities) != 0 || len(snapshot.Presence) != 0 {
		t.Fatal("a zero snapshot holds nothing")
	}
}
