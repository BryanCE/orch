package entities_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// censusBackend is a backend that answers one list of panes and counts how often it is asked.
type censusBackend struct {
	// The roles the census never reads fail the test that calls them, through the embedded base.
	unexpectedBackend
	id      types.BackendId
	targets []types.BackendTarget[types.BackendHandle]
	failure error
	listed  int
}

func (b *censusBackend) ID() types.BackendId { return b.id }

func (b *censusBackend) RunningProcess(context.Context, string) (types.LocalProcess, error) {
	return types.LocalProcess{}, nil
}

func (b *censusBackend) IsAvailable(context.Context) (bool, error) { return true, nil }

func (b *censusBackend) IsInsideSession() bool { return false }

func (b *censusBackend) HasGroupHome() bool { return false }

func (b *censusBackend) Inventory(context.Context) ([]types.BackendTarget[types.BackendHandle], bool, error) {
	b.listed++
	return b.targets, true, b.failure
}

func (*censusBackend) Placed() (types.Backend[types.PlacedHandle], bool) { return nil, false }

func (*censusBackend) Headless() (types.Backend[types.HeadlessHandle], bool) { return nil, false }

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

func TestEnabledBackends(t *testing.T) {
	on := &censusBackend{unexpectedBackend: unexpectedBackend{t: t}, id: "census-enabled"}
	off := &censusBackend{unexpectedBackend: unexpectedBackend{t: t}, id: "census-disabled"}
	census := entities.NewCensus(registry.NewRegistryOf(on, off))
	got := census.EnabledBackends(censusSettings("census-enabled"))
	if len(got) != 1 || got[0].ID() != "census-enabled" {
		t.Fatalf("EnabledBackends = %v", got)
	}
	if len(census.EnabledBackends(censusSettings())) != 0 {
		t.Fatal("no enabled backends still named one")
	}
}

func TestHeldCensusListsOncePerPlexerInUse(t *testing.T) {
	pane := types.BackendTarget[types.BackendHandle]{Handle: types.PlacedHandle("%1"), Focused: true}
	used := &censusBackend{unexpectedBackend: unexpectedBackend{t: t}, id: "census-used", targets: []types.BackendTarget[types.BackendHandle]{pane}}
	idle := &censusBackend{unexpectedBackend: unexpectedBackend{t: t}, id: "census-idle"}
	owner := entities.NewCensus(registry.NewRegistryOf(used, idle))

	settings := censusSettings("census-used", "census-idle")
	defaultBackend := types.BackendId("census-used")
	settings.Defaults.Backend = orchd.Some(defaultBackend)

	census, err := owner.HeldCensus(context.Background(), nil, settings, map[string]orchd.AgentView{})
	if err != nil {
		t.Fatal(err)
	}
	if _, listedIdle := census["census-idle"]; listedIdle || idle.listed != 0 {
		t.Fatal("a plexer nothing uses was asked")
	}
	if got, found := census["census-used"]["%1"]; !found || !got.Focused {
		t.Fatalf("census = %v", census)
	}

	if _, err := owner.HeldCensus(context.Background(), nil, settings, nil); err != nil {
		t.Fatal(err)
	}
	if used.listed != 1 {
		t.Fatalf("the plexer was asked %d times, want once", used.listed)
	}

	owner.ClearHeld()
	if _, err := owner.HeldCensus(context.Background(), nil, settings, nil); err != nil {
		t.Fatal(err)
	}
	if used.listed != 2 {
		t.Fatalf("after the held answers were dropped the plexer was asked %d times, want twice", used.listed)
	}
}

func TestHeldCensusAsksAPlexerALiveAgentSitsIn(t *testing.T) {
	sitting := &censusBackend{unexpectedBackend: unexpectedBackend{t: t}, id: "census-sitting"}
	gone := &censusBackend{unexpectedBackend: unexpectedBackend{t: t}, id: "census-gone"}
	owner := entities.NewCensus(registry.NewRegistryOf(sitting, gone))
	views := map[string]orchd.AgentView{
		"live":  censusView(t, `{"endedAt":null,"environment":{"plexer":"census-sitting"}}`),
		"ended": censusView(t, `{"endedAt":5,"environment":{"plexer":"census-gone"}}`),
	}
	census, err := owner.HeldCensus(context.Background(), nil, censusSettings("census-sitting", "census-gone"), views)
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
	broken := &censusBackend{unexpectedBackend: unexpectedBackend{t: t}, id: "census-broken", failure: errors.New("boom")}
	owner := entities.NewCensus(registry.NewRegistryOf(broken))
	settings := censusSettings("census-broken")
	defaultBackend := types.BackendId("census-broken")
	settings.Defaults.Backend = orchd.Some(defaultBackend)
	_, err := owner.HeldCensus(context.Background(), nil, settings, nil)
	if err == nil || err.Error() != "census-broken did not list its panes: boom. Run: orch doctor" {
		t.Fatalf("error = %v", err)
	}
}
