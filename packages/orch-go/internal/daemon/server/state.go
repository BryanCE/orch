package server

import (
	"context"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// HeldPtys is every PTY this orchd holds, as each of its users reaches them.
type HeldPtys interface {
	types.PtyHolder
	types.HeldPtysByPid
	types.PtyScreens
}

// DaemonState is what one running orchd holds. The fields above Mu are set once, before any
// goroutine reads the state. The fields below it change while orchd runs and are read and written
// with Mu held.
type DaemonState struct {
	Boot      Boot
	Services  types.DaemonServices
	Directory types.OrchDir
	// Store is the store connection orchd holds for its whole life. The TypeScript side finds it
	// by Directory; a Go function reads it with Store.Get().
	Store *store.Handle
	// Work ends when orchd stops its work, and StopWork ends it: the TypeScript workController.
	Work     context.Context
	StopWork context.CancelFunc
	Wake     *WakeSignal
	// Hosts is the SSH links to every host settings names.
	Hosts *link.HostLinks
	// Receipts is what this orchd answered to requests linked hosts sent to be done once.
	Receipts *Receipts
	// Held is the PTY of every agent this orchd runs as an interactive session.
	Held HeldPtys
	// Pipes starts the programs orchd runs on pipes: an agent in the `acp` form, and the doctor's probes.
	Pipes types.PipesProvider
	// Root is the directory the orch package is installed in. Adapters, bridge bundles and grant
	// guards are found under it.
	Root string
	// Capacity is the fleet's held capacity, cached until the store refreshes an agent.
	Capacity *CapacityCache
	// Questions wakes whoever waits on an agent's question.
	Questions *QuestionWaiters

	Mu sync.Mutex
	// Server is nil until orchd listens.
	Server types.RpcServer
	// WorkLoop is closed when the work loop returns, and nil before the loop starts.
	WorkLoop        <-chan struct{}
	WorkLoopRunning bool
	// OutboxDrain ticks the outbox drain, and is nil before the drain starts.
	OutboxDrain *time.Ticker
	// LivenessTick is nil before the liveness check starts.
	LivenessTick  interface{ Stop() }
	LoopWatchdog  LoopWatchdog
	SettingsWatch types.SettingsWatch
	FatalLogged   bool
}

// PackageRoot is the directory the orch package is installed in.
func (s *DaemonState) PackageRoot() string { return s.Root }

// QuestionsChanged wakes everyone who waits on a question of this agent.
func QuestionsChanged(state *DaemonState, agentID string) {
	state.Questions.QuestionsChanged(agentID)
}
