package entities

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestPresenceByID(t *testing.T) {
	entries := map[string]types.PresenceEntry{
		"agent-a": {Key: "agent-a", Liveness: "alive"},
		"agent-b": {Key: "agent-b", Liveness: "dead"},
	}
	got := presenceByID(entries)
	if len(got) != 2 || got["agent-a"].Liveness != "alive" || got["agent-b"].Liveness != "dead" {
		t.Fatalf("presenceByID() = %#v", got)
	}
}

func TestTargetPlaceKeepsOptionalAxes(t *testing.T) {
	backendID, handle := "herdr", "pane-1"
	place := TargetPlace{BackendID: &backendID, Handle: &handle}
	if place.BackendID == nil || *place.BackendID != "herdr" || place.Handle == nil || *place.Handle != "pane-1" || place.Recorded != nil {
		t.Fatalf("TargetPlace = %#v", place)
	}
}
