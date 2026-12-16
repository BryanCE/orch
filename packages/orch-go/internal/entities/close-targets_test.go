package entities_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestPresenceByID(t *testing.T) {
	entries := map[string]types.PresenceEntry{
		"agent-a": {Key: "agent-a", Liveness: "alive"},
		"agent-b": {Key: "agent-b", Liveness: "dead"},
	}
	got := entities.PresenceByID(entries)
	if len(got) != 2 || got["agent-a"].Liveness != "alive" || got["agent-b"].Liveness != "dead" {
		t.Fatalf("presenceByID() = %#v", got)
	}
}

func TestTargetPlaceKeepsOptionalAxes(t *testing.T) {
	backendID, handle := "herdr", "pane-1"
	place := entities.TargetPlace{BackendID: orchd.Some(backendID), Handle: orchd.Some(handle)}
	if !place.BackendID.Set || place.BackendID.Value != "herdr" || !place.Handle.Set || place.Handle.Value != "pane-1" || place.Recorded != nil {
		t.Fatalf("TargetPlace = %#v", place)
	}
}
