package registry

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/headless"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/held"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/orca"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/tmux"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// Backend is one registered backend as the registry holds it. A backend is generic over its own handle
// type, so the registry keeps it behind the calls a caller makes without knowing that type, and Unwrap
// gives back the typed backend a caller that does know it asserts to.
type Backend interface {
	// The backend with its handle erased to types.BackendHandle: every role takes and gives the erased handle.
	types.Backend[types.BackendHandle]
	// RunningProcess is the running process of the pane a handle names.
	RunningProcess(ctx context.Context, handle string) (types.LocalProcess, error)
	// HasGroupHome reports whether the backend can hold a group: a backend with no group home takes no fleet.
	HasGroupHome() bool
	// Inventory lists the panes the backend's placement inventory holds, and reports false when the backend has none.
	Inventory(ctx context.Context) ([]types.BackendTarget[types.BackendHandle], bool, error)
	// Unwrap returns the typed backend the registry was given.
	Unwrap() any
}

// registered is a typed backend behind the registry's Backend.
type registered[Handle types.BackendHandle] struct {
	backend types.Backend[Handle]
}

func (r registered[Handle]) ID() types.BackendId { return r.backend.ID() }

func (r registered[Handle]) IsAvailable(ctx context.Context) (bool, error) {
	return r.backend.IsAvailable(ctx)
}

func (r registered[Handle]) IsInsideSession() bool { return r.backend.IsInsideSession() }

func (r registered[Handle]) HasGroupHome() bool {
	role := r.backend.GroupHome()
	return role != nil && *role != nil
}

func (r registered[Handle]) Inventory(ctx context.Context) ([]types.BackendTarget[types.BackendHandle], bool, error) {
	role := r.backend.PlacementInventory()
	if role == nil || *role == nil {
		return nil, false, nil
	}
	listed, err := (*role).List(ctx)
	if err != nil {
		return nil, true, err
	}
	return eraseTargets(listed), true, nil
}

func (r registered[Handle]) Unwrap() any { return r.backend }

// AgentBackend is the backend as the agent-facing contract, with every role taking the erased handle.
func AgentBackend(_ context.Context, backend Backend) (types.Backend[types.BackendHandle], error) {
	if backend == nil {
		return nil, fmt.Errorf("no backend to drive an agent through")
	}
	return backend, nil
}

// Wrap puts a typed backend behind the registry's Backend.
func Wrap[Handle types.BackendHandle](backend types.Backend[Handle]) Backend {
	return registered[Handle]{backend: backend}
}

// HeadlessBackend is the environment that places an agent nowhere, which a daemon-owned launch runs on.
// Exported here so core reaches it through this boundary instead of reaching into a backend.
func (r *Registry) HeadlessBackend() (Backend, error) {
	return r.validateBackend(string(types.BackendIdHeadless))
}

// HeldBackend is the environment orchd runs an agent in when it holds that agent's process.
func (r *Registry) HeldBackend() (Backend, error) {
	return r.validateBackend(string(types.BackendIdHeld))
}

// LogPathOf is the path of the log a headless agent writes.
var LogPathOf = headless.LogPathOf

// HeldProgram is the program a held agent runs.
type HeldProgram = held.HeldProgram

// HeldRecording is what recording a held agent wrote.
type HeldRecording = held.HeldRecording

// HeldAgentEnv is the environment a held agent runs with.
var HeldAgentEnv = held.HeldAgentEnv

// HeldCwd is the directory a held agent runs in.
var HeldCwd = held.HeldCwd

// HeldKeyOf is the key of a held agent.
var HeldKeyOf = held.HeldKeyOf

// heldLaunchEnv is the environment a held launch starts with.
var heldLaunchEnv = held.HeldLaunchEnv

// RecordHeld records a held agent.
var RecordHeld = held.RecordHeld

// StartHeldAgent starts a held agent.
var StartHeldAgent = held.StartHeldAgent

// Registry holds the backends one orchd composed, in the order it composed them, and the pane HUD of
// each plexer among them.
type Registry struct {
	mu       sync.Mutex
	order    []string
	backends map[string]Backend
	huds     []paneHudProvider
	observe  func(types.ToolExecRecord)
	notifier types.Notifier
}

// NewRegistryOf holds the given backends in order. A later backend with the id of an earlier one replaces
// it and keeps its place.
func NewRegistryOf(backends ...Backend) *Registry {
	r := &Registry{backends: map[string]Backend{}}
	for _, backend := range backends {
		id := string(backend.ID())
		if _, known := r.backends[id]; !known {
			r.order = append(r.order, id)
		}
		r.backends[id] = backend
	}
	return r
}

// NewRegistry composes herdr, headless, tmux, orca and held, in that order. records is what orchd keeps
// about its agents: headless records its agents through it. ptys is the PTYs orchd holds, headlessExit
// runs when a headless child exits, and observeToolExec is told of every attempt to run a plexer CLI.
func NewRegistry(ctx context.Context, getenv func(string) string, records types.AgentRecords, ptys types.HeldPtysByPid, headlessExit func(), observeToolExec func(types.ToolExecRecord)) *Registry {
	herdrBackend := herdr.DefaultHerdrBackend(ctx, getenv, observeToolExec)
	orcaBackend := orca.DefaultOrcaBackend(getenv, observeToolExec)
	r := NewRegistryOf(
		Wrap(herdrBackend),
		Wrap(headless.NewHeadlessBackend(headless.HeadlessBackendDeps{Records: records, OnExit: headlessExit})),
		Wrap(tmux.DefaultTmuxBackend(getenv, observeToolExec)),
		Wrap(orcaBackend),
		Wrap(held.NewHeldBackend(ptys)),
	)
	r.huds = paneHudProviders(herdr.DefaultHerdrHud(observeToolExec), orca.NewOrcaHud(orcaBackend))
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
func (r *Registry) GetBackend(id types.BackendId) (Backend, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	backend, found := r.backends[string(id)]
	return backend, found
}

// GetBackendOffering finds a registered backend that offers the given stdio kind.
func (r *Registry) GetBackendOffering(stdio types.StdioKind) (Backend, bool) {
	for _, backend := range r.AllBackends() {
		for _, offer := range backend.Offers() {
			if offer == stdio {
				return backend, true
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

func (r *Registry) validateBackend(id string) (Backend, error) {
	backend, found := r.GetBackend(types.BackendId(id))
	if !found {
		return nil, fmt.Errorf("Unknown backend %s. Supported backends: %s", orchjson.Quote(id), r.supportedIds())
	}
	return backend, nil
}

// ResolveBackendOptions names the backends a caller selected: an explicit one, and a configured one.
type ResolveBackendOptions struct {
	Explicit   *string
	Configured *string
}

// ResolveBackend resolves an explicitly selected, configured, or capability-probed backend.
func (r *Registry) ResolveBackend(ctx context.Context, opts ResolveBackendOptions) (Backend, error) {
	if opts.Explicit != nil {
		return r.validateBackend(*opts.Explicit)
	}
	if opts.Configured != nil {
		return r.validateBackend(*opts.Configured)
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
			return backend, nil
		}
	}
	return r.HeadlessBackend()
}
