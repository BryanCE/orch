package registry_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/headless"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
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

func ids(all []registry.Backend) []string {
	names := make([]string, 0, len(all))
	for _, backend := range all {
		names = append(names, string(backend.ID()))
	}
	return names
}

func TestNewRegistryOwnsTheHerdrNotifier(t *testing.T) {
	r := registry.NewRegistry(context.Background(), hoststest.Here(t), func(string) string { return "" }, os.Environ, run.Start, time.Now, func() float64 { return 0.5 }, nil, nil, func() {}, func(types.ToolExecRecord) {}, logtest.Discard{})
	for _, notifier := range r.Notifiers() {
		if notifier.Id() == "herdr" {
			return
		}
	}
	t.Fatal("the registry does not own the herdr notifier")
}

func TestNewRegistryOfKeepsOrderAndReplaces(t *testing.T) {
	r := registry.NewRegistryOf(
		registry.WrapPlaced(fakeBackend{id: "alpha"}),
		registry.WrapPlaced(fakeBackend{id: "beta"}),
		registry.WrapPlaced(fakeBackend{id: "alpha", inside: true}),
	)
	if got := strings.Join(ids(r.AllBackends()), ","); got != "alpha,beta" {
		t.Fatalf("order = %s", got)
	}
	found, ok := r.GetBackend(types.BackendId("alpha"))
	if !ok || !found.IsInsideSession() {
		t.Fatalf("alpha was not replaced: %v %v", found, ok)
	}
	if _, ok := r.GetBackend(types.BackendId("gamma")); ok {
		t.Fatal("found a backend nobody registered")
	}
}

func TestDetectBackends(t *testing.T) {
	r := registry.NewRegistryOf(
		registry.WrapPlaced(fakeBackend{id: "alpha", available: true, inside: true}),
		registry.WrapPlaced(fakeBackend{id: "beta"}),
	)
	detections, err := r.DetectBackends(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if detections["alpha"] != (registry.BackendDetection{Detected: true, InsideSession: true}) || detections["beta"] != (registry.BackendDetection{}) {
		t.Fatalf("detections = %v", detections)
	}
}

func TestResolveBackend(t *testing.T) {
	r := registry.NewRegistryOf(
		registry.WrapPlaced(fakeBackend{id: "alpha", available: false, group: true}),
		registry.WrapPlaced(fakeBackend{id: "beta", available: true, group: false}),
		registry.WrapPlaced(fakeBackend{id: "gamma", available: true, group: true}),
	)
	ctx := context.Background()
	explicit, configured := "beta", "alpha"

	chosen, err := r.ResolveBackend(ctx, registry.ResolveBackendOptions{Explicit: explicit, Configured: orchd.Some(configured)})
	if err != nil || chosen.ID() != "beta" {
		t.Fatalf("explicit: %v %v", chosen, err)
	}
	chosen, err = r.ResolveBackend(ctx, registry.ResolveBackendOptions{Configured: orchd.Some(configured)})
	if err != nil || chosen.ID() != "alpha" {
		t.Fatalf("configured: %v %v", chosen, err)
	}
	chosen, err = r.ResolveBackend(ctx, registry.ResolveBackendOptions{})
	if err != nil || chosen.ID() != "gamma" {
		t.Fatalf("probed: %v %v", chosen, err)
	}
	missing := `no"such`
	_, err = r.ResolveBackend(ctx, registry.ResolveBackendOptions{Explicit: missing})
	if err == nil || err.Error() != `Unknown backend "no\"such". Supported backends: alpha, beta, gamma` {
		t.Fatalf("unknown: %v", err)
	}
}

func TestResolveBackendFallsBackToHeadless(t *testing.T) {
	r := registry.NewRegistryOf(
		registry.WrapPlaced(fakeBackend{id: "alpha", available: false, group: true}),
		registry.WrapHeadless(headless.NewHeadlessBackend(hoststest.Here(t), nil, func(error) {}, os.Environ, time.Now, run.Start)),
	)
	chosen, err := r.ResolveBackend(context.Background(), registry.ResolveBackendOptions{})
	if err != nil || chosen.ID() != types.BackendIdHeadless {
		t.Fatalf("fallback: %v %v", chosen, err)
	}
}

func TestWrapHasGroupHomeAndInventory(t *testing.T) {
	grouped := registry.WrapPlaced(fakeBackend{id: "alpha", group: true})
	if !grouped.HasGroupHome() {
		t.Fatal("a backend with a group home reports none")
	}
	bare := registry.WrapPlaced(fakeBackend{id: "beta"})
	if bare.HasGroupHome() {
		t.Fatal("a backend with no group home reports one")
	}
	targets, present, err := bare.Inventory(context.Background())
	if err != nil || present || targets != nil {
		t.Fatalf("inventory = %v %v %v", targets, present, err)
	}
	if _, ok := bare.Placed(); !ok {
		t.Fatal("a placed backend reports no placed view")
	}
	if _, ok := bare.Headless(); ok {
		t.Fatal("a placed backend reports a headless view")
	}
}

// Roles is each capability this backend has beyond spawning.
func (f fakeBackend) Roles() types.BackendRoles[types.PlacedHandle] {
	return types.BackendRoles[types.PlacedHandle]{
		PlacementInventory: f.PlacementInventory(),
		GroupHome:          f.GroupHome(),
	}
}
