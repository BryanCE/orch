package presence

import (
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

// Book owns the presence this orchd holds: the queued history lines and, for each open store, the presence read
// from it and the agents whose program is being swapped.
type Book struct {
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

// NewBook is an empty Book. It reports each failed history flush to reportFailure.
func NewBook(reportFailure func(error)) *Book {
	return &Book{
		reportFailure: reportFailure,
		pending:       map[string][]string{},
		held:          map[*store.Store]*heldPresence{},
		swapping:      map[*store.Store]map[string]struct{}{},
	}
}
