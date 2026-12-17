package entities_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// fakeRegistered is a registered backend that holds nothing.
type fakeRegistered struct {
	// The roles the inventory never reads fail the test that calls them, through the embedded base.
	unexpectedBackend
	id types.BackendId
}

func (f fakeRegistered) ID() types.BackendId { return f.id }

func (fakeRegistered) RunningProcess(context.Context, string) (types.LocalProcess, error) {
	return types.LocalProcess{}, nil
}

func (fakeRegistered) IsAvailable(context.Context) (bool, error) { return true, nil }

func (fakeRegistered) IsInsideSession() bool { return false }

func (fakeRegistered) HasGroupHome() bool { return false }

func (fakeRegistered) Inventory(context.Context) ([]types.BackendTarget[types.BackendHandle], bool, error) {
	return nil, false, nil
}

func (fakeRegistered) Placed() (types.Backend[types.PlacedHandle], bool) { return nil, false }

func (fakeRegistered) Headless() (types.Backend[types.HeadlessHandle], bool) { return nil, false }

func TestNaturalPaneOrder(t *testing.T) {
	cases := []struct {
		id     string
		group  string
		number float64
	}{
		{"w1:p12", "w1", 12},
		{"w1:3", "w1", 3},
		{"a:b:7", "a:b", 7},
		{"plain", "plain", 0},
		{"", "", 0},
		{"w1:p", "w1:p", 0},
		{"fenêtre:p4", "fenêtre", 4},
	}
	for _, c := range cases {
		group, number := entities.NaturalPaneOrder(c.id)
		if group != c.group || number != c.number {
			t.Errorf("NaturalPaneOrder(%q) = %q %v, want %q %v", c.id, group, number, c.group, c.number)
		}
	}
}

func TestSortEntitiesOrdersPanesNaturallyThenPresenceOnly(t *testing.T) {
	unsorted := []orchd.Entity{
		{Key: "zeta", PresenceOnly: true},
		{Key: "k10", PaneId: orchd.Some("w1:p10")},
		{Key: "k2", PaneId: orchd.Some("w1:p2")},
		{Key: "alpha", PresenceOnly: true},
		{Key: "b1", PaneId: orchd.Some("b:p1")},
		{Key: "nopane"},
	}
	var keys []string
	for _, entity := range entities.SortEntities(unsorted) {
		keys = append(keys, entity.Key)
	}
	want := []string{"b1", "nopane", "k2", "k10", "alpha", "zeta"}
	if len(keys) != len(want) {
		t.Fatalf("keys = %v", keys)
	}
	for index := range want {
		if keys[index] != want[index] {
			t.Fatalf("keys = %v, want %v", keys, want)
		}
	}
	if len(entities.SortEntities(nil)) != 0 {
		t.Fatal("sorting nothing gave something")
	}
}

func TestUtf16LessCountsCodeUnits(t *testing.T) {
	if !entities.UTF16Less("\U0001F600", "￿") {
		t.Fatal("an astral character must sort before U+FFFF in UTF-16 order")
	}
	if entities.UTF16Less("b", "a") || entities.UTF16Less("a", "a") || !entities.UTF16Less("a", "ab") {
		t.Fatal("plain order is wrong")
	}
}

func TestConfirmedHandle(t *testing.T) {
	census := entities.CensusSnapshot{"tmux": {"%1": types.BackendTarget[types.BackendHandle]{Handle: types.PlacedHandle("%1")}}}
	plexer := "tmux"
	other := "herdr"
	listed, gone := "%1", "%9"
	if got := entities.ConfirmedHandle(census, orchd.Some(plexer), orchd.Optional[string]{}); got.Set {
		t.Fatalf("no handle gave %v", got.Value)
	}
	if got := entities.ConfirmedHandle(census, orchd.Optional[string]{}, orchd.Some(listed)); !got.Set || got.Value != "%1" {
		t.Fatal("an agent with no plexer lost its handle")
	}
	if got := entities.ConfirmedHandle(census, orchd.Some(other), orchd.Some(gone)); !got.Set || got.Value != "%9" {
		t.Fatal("a plexer that did not answer took the handle away")
	}
	if got := entities.ConfirmedHandle(census, orchd.Some(plexer), orchd.Some(listed)); !got.Set || got.Value != "%1" {
		t.Fatal("a listed handle was taken away")
	}
	if got := entities.ConfirmedHandle(census, orchd.Some(plexer), orchd.Some(gone)); got.Set {
		t.Fatalf("an unlisted handle stayed: %v", got.Value)
	}
}

func TestHandleString(t *testing.T) {
	if entities.HandleString(types.PlacedHandle("%4")) != "%4" {
		t.Fatal("a placed handle is its coordinate")
	}
	if entities.HandleString(types.HeadlessHandle{PID: 1, Key: "k"}) != "1:k" {
		t.Fatal("a headless handle is its pid and key")
	}
}

func inventoryView(id, name string, plexer, handle orchd.Optional[string]) orchd.AgentView {
	view := orchd.AgentView{Id: id, Name: name, HarnessId: "claude"}
	view.Environment.Plexer = plexer
	view.Environment.Handle = handle
	view.Environment.Host = orchd.HostIdentity{Id: "h1", Name: "box"}
	return view
}

func TestEntitiesFromStoreListsAgentsNobodyElseSurfaced(t *testing.T) {
	plexer, handle := "tmux", "%5"
	first, second := inventoryView("a1", "first", orchd.Some(plexer), orchd.Some(handle)), inventoryView("a2", "second", orchd.Optional[string]{}, orchd.Optional[string]{})
	f := entities.NewFleet(entities.FleetFixture{
		Views:        map[string]orchd.AgentView{"a1": first, "a2": second},
		Order:        []orchd.AgentView{first, second},
		Presence:     map[string]orchd.PresenceEntry{},
		PresenceByID: map[string]orchd.PresenceEntry{},
		Census:       entities.CensusSnapshot{"tmux": {}},
	})
	found := entities.EntitiesFromStore(f, []orchd.Entity{{Key: "a2"}})
	if len(found) != 1 || found[0].Key != "a1" || !found[0].Managed || !found[0].PresenceOnly {
		t.Fatalf("found = %+v", found)
	}
	if found[0].PaneId.Set {
		t.Fatal("a handle the plexer did not list stayed")
	}
	if found[0].Host.Id != "h1" || !found[0].Name.Set || found[0].Name.Value != "first" {
		t.Fatalf("host or name wrong: %+v", found[0])
	}
}

func TestPresenceOnlyEntityOfAKnownAgent(t *testing.T) {
	plexer, handle := "tmux", "%5"
	view := inventoryView("a1", "first", orchd.Some(plexer), orchd.Some(handle))
	view.Environment.Space = orchd.Some("alpha")
	entry := orchd.PresenceEntry{Key: "a1", Liveness: "alive", Status: &orchd.AgentStatusRow{AgentId: "a1", State: "working", SessionPath: orchd.Some("/s")}}
	f := entities.NewFleet(entities.FleetFixture{
		Views:  map[string]orchd.AgentView{"a1": view},
		Census: entities.CensusSnapshot{"tmux": {"%5": {}}},
	})
	entity, err := entities.PresenceOnlyEntity(hoststest.Here(t), entry, f)
	if err != nil {
		t.Fatal(err)
	}
	assertPresenceOnlyFields(t, entity)
}

func assertPresenceOnlyFields(t *testing.T, entity orchd.Entity) {
	t.Helper()
	if !entity.PresenceOnly || !entity.Managed || entity.Ended || entity.Key != "a1" {
		t.Fatalf("entity = %+v", entity)
	}
	assertPresenceAgentFields(t, entity)
	assertPresencePlaceFields(t, entity)
}

func assertPresenceAgentFields(t *testing.T, entity orchd.Entity) {
	t.Helper()
	if !entity.Agent.Set || entity.Agent.Value != "claude" || !entity.SessionPath.Set || entity.SessionPath.Value != "/s" {
		t.Fatalf("agent or session path wrong: %+v", entity)
	}
}

func assertPresencePlaceFields(t *testing.T, entity orchd.Entity) {
	t.Helper()
	if !entity.PaneId.Set || entity.PaneId.Value != "%5" || !entity.Space.Set || entity.Space.Value != "alpha" {
		t.Fatalf("pane or space wrong: %+v", entity)
	}
}

func TestEntityFromBackendTargetJoinsThePaneToItsAgent(t *testing.T) {
	plexer, handle := "tmux", "%5"
	view := inventoryView("a1", "first", orchd.Some(plexer), orchd.Some(handle))
	entry := orchd.PresenceEntry{Key: "a1", Liveness: "alive", Status: &orchd.AgentStatusRow{AgentId: "a1", State: "idle"}}
	presences := map[string]orchd.PresenceEntry{"a1": entry}
	f := entities.NewFleet(entities.FleetFixture{
		Views:        map[string]orchd.AgentView{"a1": view},
		Order:        []orchd.AgentView{view},
		Presence:     presences,
		PresenceByID: presences,
	})
	target := types.BackendTarget[types.BackendHandle]{Handle: types.PlacedHandle("%5"), GroupLabel: orchd.Some("tab"), Agent: orchd.Some("claude"), Focused: true}
	used := map[string]struct{}{}
	byHandle := entities.HandlesByKey(f, fakeRegistered{unexpectedBackend: unexpectedBackend{t: t}, id: "tmux"})
	if byHandle["%5"] != shared.AddressOf(view, presences) {
		t.Fatalf("HandlesByKey = %v", byHandle)
	}
	entity, err := entities.EntityFromBackendTarget(hoststest.Here(t), fakeRegistered{unexpectedBackend: unexpectedBackend{t: t}, id: "tmux"}, target, byHandle, f, used)
	if err != nil {
		t.Fatal(err)
	}
	assertJoinedBackendEntity(t, entity)
	if _, marked := used["a1"]; !marked {
		t.Fatal("the presence the pane used was not marked")
	}
}

func assertJoinedBackendEntity(t *testing.T, entity orchd.Entity) {
	t.Helper()
	if entity.Key != "a1" || !entity.PaneId.Set || entity.PaneId.Value != "%5" || !entity.Managed || !entity.Focused {
		t.Fatalf("entity = %+v", entity)
	}
	if !entity.Backend.Set || entity.Backend.Value != "tmux" || !entity.BackendStatus.Set || entity.BackendStatus.Value != "idle" {
		t.Fatalf("backend fields wrong: %+v", entity)
	}
}

func TestBuildEntitiesOverAnEmptyStore(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	handle := storetest.Handle(t, dir)
	built, err := entities.BuildEntities(ctx, hoststest.Here(t), handle.Get(), presence.NewBook(handle, types.OrchDir(dir), processplace.NewLiveness(hoststest.Here(t), testprobe.Process{}, handle), func(error) {}), types.OrchSettings{}, entities.NewCensus(registry.NewRegistryOf()), entities.BuildEntitiesOptions{SkipBackends: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(built) != 0 {
		t.Fatalf("entities = %+v", built)
	}
}
