package entities

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// censusBackend is a backend that answers one list of panes and counts how often it is asked.
type censusBackend struct {
	types.Backend[types.BackendHandle]
	id      types.BackendId
	targets []types.BackendTarget[types.BackendHandle]
	failure error
	listed  int
}

func (b *censusBackend) ID() types.BackendId { return b.id }

func (b *censusBackend) PlacementInventory() *types.PlacementInventoryRole[types.BackendHandle] {
	var inventory types.PlacementInventoryRole[types.BackendHandle] = censusInventory{backend: b}
	return &inventory
}

type censusInventory struct{ backend *censusBackend }

func (i censusInventory) Current(context.Context) (*types.PlacementCoordinate, error) {
	return nil, nil
}

func (i censusInventory) List(context.Context) ([]types.BackendTarget[types.BackendHandle], error) {
	i.backend.listed++
	return i.backend.targets, i.backend.failure
}

func (i censusInventory) CoordinateOf(context.Context, types.BackendHandle) (*string, error) {
	return nil, nil
}

func censusView(t *testing.T, encoded string) orchd.AgentView {
	t.Helper()
	var view orchd.AgentView
	if err := json.Unmarshal([]byte(encoded), &view); err != nil {
		t.Fatal(err)
	}
	return view
}

func censusSettings(enabled ...types.BackendId) types.OrchSettings {
	var settings types.OrchSettings
	settings.Enabled.Backends = enabled
	return settings
}

func TestHandleString(t *testing.T) {
	if got := HandleString(types.PlacedHandle("%12")); got != "%12" {
		t.Fatalf("placed handle = %q", got)
	}
	if got := HandleString(types.HeadlessHandle{PID: 7, Key: "agent-1"}); got != "7:agent-1" {
		t.Fatalf("headless handle = %q", got)
	}
}

func TestEnabledBackends(t *testing.T) {
	on := &censusBackend{id: "census-enabled"}
	off := &censusBackend{id: "census-disabled"}
	registry.RegisterBackend(on)
	registry.RegisterBackend(off)
	got := EnabledBackends(censusSettings("census-enabled"))
	if len(got) != 1 || got[0].ID() != "census-enabled" {
		t.Fatalf("EnabledBackends = %v", got)
	}
	if len(EnabledBackends(censusSettings())) != 0 {
		t.Fatal("no enabled backends still named one")
	}
}

func TestHeldCensusListsOncePerPlexerInUse(t *testing.T) {
	clearHeld()
	pane := types.BackendTarget[types.BackendHandle]{Handle: types.PlacedHandle("%1"), Focused: true}
	used := &censusBackend{id: "census-used", targets: []types.BackendTarget[types.BackendHandle]{pane}}
	idle := &censusBackend{id: "census-idle"}
	registry.RegisterBackend(used)
	registry.RegisterBackend(idle)

	settings := censusSettings("census-used", "census-idle")
	defaultBackend := types.BackendId("census-used")
	settings.Defaults.Backend = &defaultBackend

	census, err := HeldCensus(context.Background(), nil, settings, map[string]orchd.AgentView{})
	if err != nil {
		t.Fatal(err)
	}
	if _, listedIdle := census["census-idle"]; listedIdle || idle.listed != 0 {
		t.Fatal("a plexer nothing uses was asked")
	}
	if got, found := census["census-used"]["%1"]; !found || !got.Focused {
		t.Fatalf("census = %v", census)
	}

	if _, err := HeldCensus(context.Background(), nil, settings, nil); err != nil {
		t.Fatal(err)
	}
	if used.listed != 1 {
		t.Fatalf("the plexer was asked %d times, want once", used.listed)
	}

	clearHeld()
	if _, err := HeldCensus(context.Background(), nil, settings, nil); err != nil {
		t.Fatal(err)
	}
	if used.listed != 2 {
		t.Fatalf("after the held answers were dropped the plexer was asked %d times, want twice", used.listed)
	}
}

func TestHeldCensusAsksAPlexerALiveAgentSitsIn(t *testing.T) {
	clearHeld()
	sitting := &censusBackend{id: "census-sitting"}
	gone := &censusBackend{id: "census-gone"}
	registry.RegisterBackend(sitting)
	registry.RegisterBackend(gone)
	views := map[string]orchd.AgentView{
		"live":  censusView(t, `{"endedAt":null,"environment":{"plexer":"census-sitting"}}`),
		"ended": censusView(t, `{"endedAt":5,"environment":{"plexer":"census-gone"}}`),
	}
	census, err := HeldCensus(context.Background(), nil, censusSettings("census-sitting", "census-gone"), views)
	if err != nil {
		t.Fatal(err)
	}
	if _, found := census["census-sitting"]; !found {
		t.Fatalf("the plexer a live agent sits in was not asked: %v", census)
	}
	if _, found := census["census-gone"]; found {
		t.Fatal("the plexer only an ended agent sat in was asked")
	}
}

func TestHeldCensusNamesAPlexerThatCannotList(t *testing.T) {
	clearHeld()
	broken := &censusBackend{id: "census-broken", failure: errors.New("boom")}
	registry.RegisterBackend(broken)
	settings := censusSettings("census-broken")
	defaultBackend := types.BackendId("census-broken")
	settings.Defaults.Backend = &defaultBackend
	_, err := HeldCensus(context.Background(), nil, settings, nil)
	if err == nil || err.Error() != "census-broken did not list its panes: boom. Run: orch doctor" {
		t.Fatalf("error = %v", err)
	}
}
