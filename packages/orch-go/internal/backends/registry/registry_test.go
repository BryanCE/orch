package registry

import (
	"context"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/headless"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify/sinks"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type fakeGroupHome struct {
	types.GroupHomeRole[types.PlacedHandle]
}

type fakeBackend struct {
	types.Backend[types.PlacedHandle]
	id        types.BackendId
	available bool
	inside    bool
	group     bool
}

func (f fakeBackend) ID() types.BackendId { return f.id }

func (f fakeBackend) IsAvailable(context.Context) (bool, error) { return f.available, nil }

func (f fakeBackend) IsInsideSession() bool { return f.inside }

func (f fakeBackend) PlacementInventory() *types.PlacementInventoryRole[types.PlacedHandle] {
	return nil
}

func (f fakeBackend) GroupHome() *types.GroupHomeRole[types.PlacedHandle] {
	if !f.group {
		return nil
	}
	role := types.GroupHomeRole[types.PlacedHandle](fakeGroupHome{})
	return &role
}

// isolate empties the registry for one test and puts it back afterwards.
func isolate(t *testing.T) {
	t.Helper()
	mu.Lock()
	savedOrder, savedBackends := order, backends
	order, backends = nil, map[string]Backend{}
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		order, backends = savedOrder, savedBackends
		mu.Unlock()
	})
}

func ids(all []Backend) []string {
	names := make([]string, 0, len(all))
	for _, backend := range all {
		names = append(names, string(backend.ID()))
	}
	return names
}

func TestRegisterDefaultBackendsRegistersHerdrNotifier(t *testing.T) {
	isolate(t)
	RegisterDefaultBackends(context.Background(), func(string) string { return "" }, nil)
	for _, notifier := range sinks.CreateBuiltinNotifiers(nil, nil, nil, nil, nil, nil) {
		if notifier.Id() == "herdr" {
			return
		}
	}
	t.Fatal("herdr notifier is not registered")
}

func TestRegisterBackendKeepsOrderAndReplaces(t *testing.T) {
	isolate(t)
	RegisterBackend(Wrap[types.PlacedHandle](fakeBackend{id: "alpha"}))
	RegisterBackend(Wrap[types.PlacedHandle](fakeBackend{id: "beta"}))
	RegisterBackend(Wrap[types.PlacedHandle](fakeBackend{id: "alpha", inside: true}))
	if got := strings.Join(ids(AllBackends()), ","); got != "alpha,beta" {
		t.Fatalf("order = %s", got)
	}
	found, ok := GetBackend(types.BackendId("alpha"))
	if !ok || !found.IsInsideSession() {
		t.Fatalf("alpha was not replaced: %v %v", found, ok)
	}
	if _, ok := GetBackend(types.BackendId("gamma")); ok {
		t.Fatal("found a backend nobody registered")
	}
}

func TestDetectBackends(t *testing.T) {
	isolate(t)
	RegisterBackend(Wrap[types.PlacedHandle](fakeBackend{id: "alpha", available: true, inside: true}))
	RegisterBackend(Wrap[types.PlacedHandle](fakeBackend{id: "beta"}))
	detections, err := detectBackends(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if detections["alpha"] != (backendDetection{Detected: true, InsideSession: true}) || detections["beta"] != (backendDetection{}) {
		t.Fatalf("detections = %v", detections)
	}
}

func TestResolveBackend(t *testing.T) {
	isolate(t)
	RegisterBackend(Wrap[types.PlacedHandle](fakeBackend{id: "alpha", available: false, group: true}))
	RegisterBackend(Wrap[types.PlacedHandle](fakeBackend{id: "beta", available: true, group: false}))
	RegisterBackend(Wrap[types.PlacedHandle](fakeBackend{id: "gamma", available: true, group: true}))
	ctx := context.Background()
	explicit, configured := "beta", "alpha"

	chosen, err := ResolveBackend(ctx, ResolveBackendOptions{Explicit: &explicit, Configured: &configured})
	if err != nil || chosen.ID() != "beta" {
		t.Fatalf("explicit: %v %v", chosen, err)
	}
	chosen, err = ResolveBackend(ctx, ResolveBackendOptions{Configured: &configured})
	if err != nil || chosen.ID() != "alpha" {
		t.Fatalf("configured: %v %v", chosen, err)
	}
	chosen, err = ResolveBackend(ctx, ResolveBackendOptions{})
	if err != nil || chosen.ID() != "gamma" {
		t.Fatalf("probed: %v %v", chosen, err)
	}
	missing := `no"such`
	_, err = ResolveBackend(ctx, ResolveBackendOptions{Explicit: &missing})
	if err == nil || err.Error() != `Unknown backend "no\"such". Supported backends: alpha, beta, gamma` {
		t.Fatalf("unknown: %v", err)
	}
}

func TestResolveBackendFallsBackToHeadless(t *testing.T) {
	isolate(t)
	RegisterBackend(Wrap[types.PlacedHandle](fakeBackend{id: "alpha", available: false, group: true}))
	RegisterBackend(Wrap(headless.NewHeadlessBackend(headless.HeadlessBackendDeps{})))
	chosen, err := ResolveBackend(context.Background(), ResolveBackendOptions{})
	if err != nil || chosen.ID() != types.BackendIdHeadless {
		t.Fatalf("fallback: %v %v", chosen, err)
	}
}

func TestWrapHasGroupHomeAndInventory(t *testing.T) {
	grouped := Wrap[types.PlacedHandle](fakeBackend{id: "alpha", group: true})
	if !grouped.HasGroupHome() {
		t.Fatal("a backend with a group home reports none")
	}
	bare := Wrap[types.PlacedHandle](fakeBackend{id: "beta"})
	if bare.HasGroupHome() {
		t.Fatal("a backend with no group home reports one")
	}
	targets, present, err := bare.Inventory(context.Background())
	if err != nil || present || targets != nil {
		t.Fatalf("inventory = %v %v %v", targets, present, err)
	}
	if _, ok := bare.Unwrap().(fakeBackend); !ok {
		t.Fatalf("unwrap = %T", bare.Unwrap())
	}
}
