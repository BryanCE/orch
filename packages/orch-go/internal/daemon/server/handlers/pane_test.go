package handlers_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// noInventoryBackend is a backend that lists no placements.
type noInventoryBackend struct {
	types.Backend[types.PlacedHandle]
}

func (b noInventoryBackend) PlacementInventory() *types.PlacementInventoryRole[types.PlacedHandle] {
	return nil
}

func TestPaneHereRefusesAnUnknownAction(t *testing.T) {
	var action orchd.PaneAction
	if err := json.Unmarshal([]byte(`{"kind":"nope"}`), &action); err != nil {
		t.Fatal(err)
	}
	_, err := handlers.PaneHere(context.Background(), nil, types.HereAgent{}, action)
	if err == nil || err.Error() != "unknown pane action nope" {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestGroupOfWithoutInventory(t *testing.T) {
	group, err := handlers.XGroupOf(context.Background(), noInventoryBackend{}, types.PlacedHandle("h"))
	if err != nil || group.Set {
		t.Fatalf("a backend with no inventory has no group, got %v %v", group, err)
	}
}

func TestPaneNeedValues(t *testing.T) {
	if handlers.PaneNeedInput != "input" || handlers.PaneNeedPane != "pane" {
		t.Fatal("pane needs changed")
	}
}

// Roles is each capability this backend has beyond spawning.
func (b noInventoryBackend) Roles() types.BackendRoles[types.PlacedHandle] {
	return types.BackendRoles[types.PlacedHandle]{
		PlacementInventory: b.PlacementInventory(),
	}
}
