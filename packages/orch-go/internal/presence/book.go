package presence

import (
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// Book owns the presence this orchd holds: the queued history lines and, for each open store, the presence read
// from it and the agents whose program is being swapped.
type Book struct {
	handle        *store.Handle
	orchDir       types.OrchDir
	liveness      *processplace.Liveness
	reportFailure func(error)

	historyMu sync.Mutex
	pending   map[string][]string

	// heldMu guards held and swapping. It is never held across a store call, because a store call can refresh an
	// agent and so reach the listeners, which take it.
	heldMu sync.Mutex
	// held is the presence each open store holds, once it has been read.
	held map[*store.Store]*heldPresence
	// swapping is the agents here whose program is being swapped for a new one, by store. The old process is gone
	// by design and the new one is not recorded yet, so nothing may read the agent as dead.
	swapping map[*store.Store]map[string]struct{}
}

// NewBook is an empty Book over the agent records of one orch dir: handle is its store, and its history lines
// go under orchDir. It reports each failed history flush to reportFailure.
func NewBook(handle *store.Handle, orchDir types.OrchDir, liveness *processplace.Liveness, reportFailure func(error)) *Book {
	return &Book{
		handle:        handle,
		orchDir:       orchDir,
		liveness:      liveness,
		reportFailure: reportFailure,
		pending:       map[string][]string{},
		held:          map[*store.Store]*heldPresence{},
		swapping:      map[*store.Store]map[string]struct{}{},
	}
}

// Here is the host whose agents this book holds.
func (book *Book) Here() hosts.Here { return book.liveness.Here() }

// db is the store the Book reads: the handle's open one.
func (book *Book) db() *store.Store { return book.handle.Get() }
