package registry

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/headless"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/held"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/herdr"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/orca"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/tmux"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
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
	targets := make([]types.BackendTarget[types.BackendHandle], 0, len(listed))
	for _, target := range listed {
		targets = append(targets, types.BackendTarget[types.BackendHandle]{
			Handle: target.Handle, Workspace: target.Workspace, Group: target.Group, GroupLabel: target.GroupLabel,
			Name: target.Name, Agent: target.Agent, Focused: target.Focused, Status: target.Status, SessionPath: target.SessionPath,
		})
	}
	return targets, true, nil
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

// The environment that places an agent nowhere, which a daemon-owned launch runs on. Exported here so core
// reaches it through this boundary instead of reaching into a backend.
// HeadlessBackend is the environment that places an agent nowhere.
var HeadlessBackend = Wrap(headless.DefaultHeadlessBackend())

// LogPathOf is the path of the log a headless agent writes.
var LogPathOf = headless.LogPathOf

// HeldProgram is the program a held agent runs.
type HeldProgram = held.HeldProgram

// HeldRecording is what recording a held agent wrote.
type HeldRecording = held.HeldRecording

// HeldBackend is the environment orchd runs an agent in when it holds that agent's process.
var HeldBackend = Wrap(held.SharedHeldBackend)

// BindHeldPtys binds the pseudo-terminals of the held agents.
var BindHeldPtys = held.BindHeldPtys

// HeldAgentEnv is the environment a held agent runs with.
var HeldAgentEnv = held.HeldAgentEnv

// HeldCwd is the directory a held agent runs in.
var HeldCwd = held.HeldCwd

// HeldKeyOf is the key of a held agent.
var HeldKeyOf = held.HeldKeyOf

// HeldLaunchEnv is the environment a held launch starts with.
var HeldLaunchEnv = held.HeldLaunchEnv

// RecordHeld records a held agent.
var RecordHeld = held.RecordHeld

// StartHeldAgent starts a held agent.
var StartHeldAgent = held.StartHeldAgent

var mu sync.Mutex

var order []string

var backends = map[string]Backend{}

// RegisterBackend registers a backend by its stable id. Later registrations replace earlier ones, and a
// replaced backend keeps its place in the order. Registration is the composition seam: a provider is
// selected by registering it, never by mutating an already-registered one.
func RegisterBackend(backend Backend) {
	mu.Lock()
	defer mu.Unlock()
	id := string(backend.ID())
	if _, known := backends[id]; !known {
		order = append(order, id)
	}
	backends[id] = backend
}

// GetBackend finds a backend by id.
func GetBackend(id string) (Backend, bool) {
	mu.Lock()
	defer mu.Unlock()
	backend, found := backends[id]
	return backend, found
}

// AllBackends returns all registered backends in registration order.
func AllBackends() []Backend {
	mu.Lock()
	defer mu.Unlock()
	all := make([]Backend, 0, len(order))
	for _, id := range order {
		all = append(all, backends[id])
	}
	return all
}

// BackendDetection is what probing one backend found.
type BackendDetection struct {
	Detected      bool `json:"detected"`
	InsideSession bool `json:"insideSession"`
}

// DetectBackends probes every registered backend without selecting one.
func DetectBackends(ctx context.Context) (map[string]BackendDetection, error) {
	all := AllBackends()
	detections := make(map[string]BackendDetection, len(all))
	for _, backend := range all {
		available, err := backend.IsAvailable(ctx)
		if err != nil {
			return nil, err
		}
		detections[string(backend.ID())] = BackendDetection{Detected: available, InsideSession: backend.IsInsideSession()}
	}
	return detections, nil
}

func supportedIds() string {
	all := AllBackends()
	ids := make([]string, 0, len(all))
	for _, backend := range all {
		ids = append(ids, string(backend.ID()))
	}
	return strings.Join(ids, ", ")
}

// jsonQuote writes a string as JSON.stringify does: quoted, with no HTML escaping.
func jsonQuote(value string) string {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return `""`
	}
	return strings.TrimSuffix(out.String(), "\n")
}

func validateBackend(id string) (Backend, error) {
	backend, found := GetBackend(id)
	if !found {
		return nil, fmt.Errorf("Unknown backend %s. Supported backends: %s", jsonQuote(id), supportedIds())
	}
	return backend, nil
}

// ResolveBackendOptions names the backends a caller selected: an explicit one, and a configured one.
type ResolveBackendOptions struct {
	Explicit   *string
	Configured *string
}

// ResolveBackend resolves an explicitly selected, configured, or capability-probed backend.
func ResolveBackend(ctx context.Context, opts ResolveBackendOptions) (Backend, error) {
	if opts.Explicit != nil {
		return validateBackend(*opts.Explicit)
	}
	if opts.Configured != nil {
		return validateBackend(*opts.Configured)
	}
	// WHERE THE CALLER SITS IS ENVIRONMENT (Rule 11) and never decides what orch
	// can drive. Asking IsInsideSession here silently downgraded every spawn to
	// headless whenever the terminal was not itself inside a plexer: the caller
	// asked for a fleet it could watch and got agents with no place to appear.
	// Availability is the question: can this environment take an agent at all.
	for _, backend := range AllBackends() {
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
	return HeadlessBackend, nil
}

// RegisterDefaultBackends registers herdr, headless, tmux, orca and held, in that order.
func RegisterDefaultBackends(ctx context.Context, getenv func(string) string, storeFor func(types.OrchDir) *store.Store) {
	RegisterBackend(Wrap(herdr.DefaultHerdrBackend(ctx, getenv, storeFor)))
	RegisterBackend(HeadlessBackend)
	RegisterBackend(Wrap(tmux.DefaultTmuxBackend(getenv)))
	RegisterBackend(Wrap(orca.DefaultOrcaBackend(getenv)))
	RegisterBackend(HeldBackend)
}
