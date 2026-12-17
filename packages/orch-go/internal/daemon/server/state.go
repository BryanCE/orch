package server

import (
	"context"
	"os/exec"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/machine"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify/sinks"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// DaemonState is what one running orchd holds. The fields above Mu are set once, before any
// goroutine reads the state. The fields below it change while orchd runs and are read and written
// with Mu held.
type DaemonState struct {
	Start     func(context.Context, string, ...string) *exec.Cmd
	Boot      Boot
	Services  types.DaemonServices
	Directory types.OrchDir
	// Registry declares the settings orchd serves.
	Registry *settings.Registry
	// Clock is the one time source of this orchd. StartDaemon sets it; every site reads it from here.
	Clock func() time.Time
	// Getenv reads the process environment for this daemon.
	Getenv func(string) string
	// Environ lists the process environment for this daemon.
	Environ func() []string
	// Hostname returns the machine host name for this daemon.
	Hostname func() (string, error)
	// Here is this daemon's host, read once.
	Here hosts.Here
	// Store is the store connection orchd holds for its whole life. The TypeScript side finds it
	// by Directory; a Go function reads it with Store.Get().
	Store *store.Handle
	// Work ends when orchd stops its work, and StopWork ends it: the TypeScript workController.
	Work     context.Context
	StopWork context.CancelFunc
	Wake     *wakeSignal
	// outboxInFlight is the outbox rows a delivery attempt of this orchd holds now.
	outboxInFlight inFlight
	// Links is the link each attached bridge holds.
	Links links.Held
	// Sessions is the session orchd holds for each agent it runs over a session link.
	Sessions heldSessions
	// waits holds the requests that wait on a change open, until it comes.
	Waits waits
	// Hosts is the SSH links to every host settings names.
	Hosts *link.HostLinks
	// Receipts is what this orchd answered to requests linked hosts sent to be done once.
	Receipts *Receipts
	// Held is the PTY of every agent this orchd runs as an interactive session.
	Held *ptyHold
	// Pipes starts the programs orchd runs on pipes: an agent in the `acp` form, and the doctor's probes.
	Pipes types.PipesProvider
	// Root is the directory the orch package is installed in. Adapters, bridge bundles and grant
	// guards are found under it.
	Root string
	// Capacity is the fleet's held capacity, cached until the store refreshes an agent.
	Capacity *capacityCache
	// statusCache keeps linked-host environment facts for offline rows.
	StatusCache *statusCache
	// Census owns the backend inventories held for this daemon.
	Census *entities.Census
	// fleet is the fleet status orchd answers `orch status` with.
	Fleet *fleet
	// Liveness answers whether an agent or a recorded process is alive, wherever it runs.
	Liveness *processplace.Liveness
	// Probe observes process instances on this host.
	Probe processidentity.InstanceProbe
	// Notifiers owns the backend notifiers registered for this daemon.
	Notifiers *sinks.Notifiers
	// Backends holds the backends this orchd composed.
	Backends *registry.Registry
	// Control holds the prompts orchd typed into agents and the callers waiting on control outcomes.
	Control *control.Prompts
	// Presence holds every agent's presence and queued history lines.
	Presence *presence.Book
	// events owns event publication sequence and deduplication state.
	Events *events
	// statusLog owns the last rows written to status history.
	StatusLog *statusLog

	Mu sync.Mutex
	// Server is nil until orchd listens.
	Server types.RpcServer
	// WorkLoop is closed when the work loop returns, and nil before the loop starts.
	WorkLoop        <-chan struct{}
	WorkLoopRunning bool
	// LivenessTick is nil before the liveness check starts.
	// Pass runs a liveness pass now, for a death orchd sees itself; the interval runs the same pass.
	LivenessTick interface {
		Stop()
		Pass()
	}
	FatalLogged bool
}

// PackageRoot is the directory the orch package is installed in.
func (s *DaemonState) PackageRoot() string { return s.Root }

// Records is what orchd keeps about its agents, as a backend reads and writes it.
func (state *DaemonState) Records() *types.AgentRecords {
	return state.Presence.Records()
}

// Facts is this orchd's machine: its environment, clock and host name.
func (state *DaemonState) Facts() machine.Facts {
	return machine.Facts{Start: state.Start, Getenv: state.Getenv, Environ: state.Environ, Now: state.Clock, Hostname: state.Hostname}
}
