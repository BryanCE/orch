package registry

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/headless"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/held"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/orca"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/tmux"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// Backend is one registered backend as the registry holds it. A backend is generic over its own handle
// type, so the registry keeps it behind the calls a caller makes without knowing that type, and Placed
// and Headless give back the typed backend to a caller that needs its own handle type.
type Backend interface {
	// The backend with its handle erased to types.BackendHandle: every role takes and gives the erased handle.
	types.Backend[types.BackendHandle]
	// RunningProcess is the running process of the pane a handle names.
	RunningProcess(ctx context.Context, handle string) (types.LocalProcess, error)
	// HasGroupHome reports whether the backend can hold a group: a backend with no group home takes no fleet.
	HasGroupHome() bool
	// Inventory lists the panes the backend's placement inventory holds, and reports false when the backend has none.
	Inventory(ctx context.Context) ([]types.BackendTarget[types.BackendHandle], bool, error)
	// Placed is the backend typed over the placed handle, and false when its handle is another.
	Placed() (types.Backend[types.PlacedHandle], bool)
	// Headless is the backend typed over the headless handle, and false when its handle is another.
	Headless() (types.Backend[types.HeadlessHandle], bool)
}

// registered is a typed backend behind the registry's Backend.
type registered[Handle types.BackendHandle] struct {
	backend  types.Backend[Handle]
	of       convert[Handle]
	named    func(string) (Handle, error)
	placed   types.Backend[types.PlacedHandle]
	headless types.Backend[types.HeadlessHandle]
}

func (r registered[Handle]) ID() types.BackendId { return r.backend.ID() }

func (r registered[Handle]) IsAvailable(ctx context.Context) (bool, error) {
	return r.backend.IsAvailable(ctx)
}

func (r registered[Handle]) IsInsideSession() bool { return r.backend.IsInsideSession() }

func (r registered[Handle]) HasGroupHome() bool {
	role := r.backend.Roles().GroupHome
	return role != nil && *role != nil
}

func (r registered[Handle]) Inventory(ctx context.Context) ([]types.BackendTarget[types.BackendHandle], bool, error) {
	role := r.backend.Roles().PlacementInventory
	if role == nil || *role == nil {
		return nil, false, nil
	}
	listed, err := (*role).List(ctx)
	if err != nil {
		return nil, true, err
	}
	return eraseTargets(listed), true, nil
}

func (r registered[Handle]) Placed() (types.Backend[types.PlacedHandle], bool) {
	return r.placed, r.placed != nil
}

func (r registered[Handle]) Headless() (types.Backend[types.HeadlessHandle], bool) {
	return r.headless, r.headless != nil
}

// AgentBackend is the backend as the agent-facing contract, with every role taking the erased handle.
func AgentBackend(_ context.Context, backend Backend) (types.Backend[types.BackendHandle], error) {
	if backend == nil {
		return nil, fmt.Errorf("no backend to drive an agent through")
	}
	return backend, nil
}

// wrapPlaced puts a plexer backend, typed over the placed handle, behind the registry's Backend.
func wrapPlaced(backend types.Backend[types.PlacedHandle]) *registeredBackend {
	return &registeredBackend{Backend: registered[types.PlacedHandle]{backend: backend, of: placedOf, named: placedNamed, placed: backend}}
}

// wrapHeadless puts the headless backend behind the registry's Backend.
func wrapHeadless(backend types.Backend[types.HeadlessHandle]) *registeredBackend {
	return &registeredBackend{Backend: registered[types.HeadlessHandle]{backend: backend, of: headlessOf, named: headlessNamed, headless: backend}}
}

// Backend validates and returns the requested registered backend.
func (r *Registry) Backend(id types.BackendId) (*registeredBackend, error) {
	return r.validateBackend(string(id))
}

// Registry holds the backends one orchd composed, in the order it composed them, and the pane HUD of
// each plexer among them.
type registeredBackend struct {
	Backend
}

type Registry struct {
	mu       sync.Mutex
	order    []string
	backends map[string]*registeredBackend
	huds     []paneHudProvider
	observe  func(types.ToolExecRecord)
	notifier types.Notifier
}

// NewRegistryOf holds the given backends in order. A later backend with the id of an earlier one replaces
// it and keeps its place.
func NewRegistryOf(backends ...Backend) *Registry {
	r := &Registry{backends: map[string]*registeredBackend{}}
	for _, backend := range backends {
		id := string(backend.ID())
		if _, known := r.backends[id]; !known {
			r.order = append(r.order, id)
		}
		r.backends[id] = &registeredBackend{Backend: backend}
	}
	return r
}

// NewRegistry composes herdr, headless, tmux, orca and held, in that order. getenv reads the environment,
// now is the clock and random supplies random values. records is what orchd keeps about its agents: headless records its agents through
// it. ptys is the PTYs orchd holds, headlessExit runs when a headless child exits, and observeToolExec is
// told of every attempt to run a plexer CLI. logger takes what a headless child's exit and the HUD report. Every function is required.
func NewRegistry(ctx context.Context, thisHost hosts.Here, getenv func(string) string, environ func() []string, start func(context.Context, string, ...string) *exec.Cmd, now func() time.Time, random func() float64, records *types.AgentRecords, ptys types.HeldPtysByPid, headlessExit func(), observeToolExec func(types.ToolExecRecord), logger types.Logger) *Registry {
	herdrBackend := herdr.NewHerdrBackend(ctx, getenv, now, observeToolExec)
	orcaBackend := orca.NewOrcaBackend(ctx, getenv, now, observeToolExec)
	r := NewRegistryOf(
		wrapPlaced(herdrBackend),
		wrapHeadless(headless.NewHeadlessBackend(thisHost, records, func(exitErr error) {
			if exitErr != nil {
				logger.Debug("headless.child-exited", orchlog.Err(exitErr))
			}
			headlessExit()
		}, environ, now, start)),
		wrapPlaced(tmux.NewTmuxBackend(getenv, now, observeToolExec)),
		wrapPlaced(orcaBackend),
		wrapPlaced(held.NewHeldBackend(ptys, environ, start)),
	)
	r.huds = paneHudProviders(herdr.NewHerdrHud(ctx, environ, now, random, observeToolExec, logger), orca.NewOrcaHud(orcaBackend))
	r.observe = observeToolExec
	r.notifier = herdrBackend.Notifier()
	return r
}

// Notifiers are the notifiers the composed backends own.
func (r *Registry) Notifiers() []types.Notifier {
	if r.notifier == nil {
		return nil
	}
	return []types.Notifier{r.notifier}
}

// GetBackend finds a backend by id.
func (r *Registry) GetBackend(id types.BackendId) (*registeredBackend, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	backend, found := r.backends[string(id)]
	return backend, found
}

// GetBackendOffering finds a registered backend that offers the given stdio kind.
func (r *Registry) GetBackendOffering(stdio types.StdioKind) (*registeredBackend, bool) {
	for _, backend := range r.AllBackends() {
		for _, offer := range backend.Offers() {
			if offer == stdio {
				return r.GetBackend(backend.ID())
			}
		}
	}
	return nil, false
}

// AllBackends returns all registered backends in registration order.
func (r *Registry) AllBackends() []Backend {
	r.mu.Lock()
	defer r.mu.Unlock()
	all := make([]Backend, 0, len(r.order))
	for _, id := range r.order {
		all = append(all, r.backends[id])
	}
	return all
}

// backendDetection is what probing one backend found.
type backendDetection struct {
	Detected      bool `json:"detected"`
	InsideSession bool `json:"insideSession"`
}

// detectBackends probes every registered backend without selecting one.
func (r *Registry) detectBackends(ctx context.Context) (map[string]backendDetection, error) {
	all := r.AllBackends()
	detections := make(map[string]backendDetection, len(all))
	for _, backend := range all {
		available, err := backend.IsAvailable(ctx)
		if err != nil {
			return nil, err
		}
		detections[string(backend.ID())] = backendDetection{Detected: available, InsideSession: backend.IsInsideSession()}
	}
	return detections, nil
}

func (r *Registry) supportedIds() string {
	all := r.AllBackends()
	ids := make([]string, 0, len(all))
	for _, backend := range all {
		ids = append(ids, string(backend.ID()))
	}
	return strings.Join(ids, ", ")
}

func (r *Registry) validateBackend(id string) (*registeredBackend, error) {
	backend, found := r.GetBackend(types.BackendId(id))
	if !found {
		return nil, fmt.Errorf("Unknown backend %s. Supported backends: %s", js.Quote(id), r.supportedIds())
	}
	return backend, nil
}

// ResolveBackendOptions names the backends a caller selected: an explicit one, and a configured one.
type ResolveBackendOptions struct {
	Explicit   string
	Configured orchd.Optional[string]
}

// ResolveBackend resolves an explicitly selected, configured, or capability-probed backend.
func (r *Registry) ResolveBackend(ctx context.Context, opts ResolveBackendOptions) (*registeredBackend, error) {
	if opts.Explicit != "" {
		return r.validateBackend(opts.Explicit)
	}
	if opts.Configured.Set {
		return r.validateBackend(opts.Configured.Value)
	}
	// WHERE THE CALLER SITS IS ENVIRONMENT (Rule 11) and never decides what orch
	// can drive. Asking IsInsideSession here silently downgraded every spawn to
	// headless whenever the terminal was not itself inside a plexer: the caller
	// asked for a fleet it could watch and got agents with no place to appear.
	// Availability is the question: can this environment take an agent at all.
	for _, backend := range r.AllBackends() {
		if !backend.HasGroupHome() {
			continue
		}
		available, err := backend.IsAvailable(ctx)
		if err != nil {
			return nil, err
		}
		if available {
			return r.validateBackend(string(backend.ID()))
		}
	}
	return r.Backend(types.BackendIdHeadless)
}
