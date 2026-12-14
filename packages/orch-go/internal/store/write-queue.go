package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"sync"
	"time"
)

// RowWrite is one queued row write. It runs inside the transaction of the drain that lands it, or at once
// inside the unit of work of the context it was queued with.
type RowWrite func(ctx context.Context, q queryer) error

// DrainRecord is one drain of the write queue, as it landed.
type DrainRecord struct {
	Rows      int
	Batched   bool
	ElapsedMs float64
}

// writeQueue holds the row writes that wait for the next drain. Its zero value is ready to use.
type writeQueue struct {
	mu      sync.Mutex
	queued  []RowWrite
	failure func(error)
	drained func(DrainRecord)

	// draining lets one drain run at a time, so queued writes land in the order they were queued.
	draining sync.Mutex

	start   sync.Once
	wake    chan struct{}
	stop    chan struct{}
	stopped chan struct{}
}

// connection is the store's database handle. A statement made with the context of an open unit of work runs
// on that unit's transaction. Any other statement waits for the open unit to end, lands the queued writes,
// and then runs on the database, so a read sees every write queued before it, as each read through the
// TypeScript orm() does.
type connection struct {
	raw   *sql.DB
	store *Store
}

// rowScanner is the one row a query returned.
type rowScanner interface {
	Scan(dest ...any) error
}

// failedRow is a row that could not be read, and answers err when it is scanned.
type failedRow struct{ err error }

func (r failedRow) Scan(...any) error { return r.err }

// target is where a statement made with ctx runs: the unit's transaction, or the database once the queue is
// drained and no other unit is open.
func (c *connection) target(ctx context.Context) (querier, error) {
	if open := c.store.unitOf(ctx); open != nil {
		if open.isEnded() {
			return nil, errUnitEnded
		}
		return open.tx, nil
	}
	if err := c.store.waitForUnit(ctx); err != nil {
		return nil, err
	}
	c.store.DrainWrites(ctx)
	return c.raw, nil
}

// querier is the statement set that both a *sql.DB and a *sql.Tx have.
type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func (c *connection) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	target, err := c.target(ctx)
	if err != nil {
		return nil, err
	}
	return target.QueryContext(ctx, query, args...)
}

func (c *connection) QueryRowContext(ctx context.Context, query string, args ...any) rowScanner {
	target, err := c.target(ctx)
	if err != nil {
		return failedRow{err}
	}
	return target.QueryRowContext(ctx, query, args...)
}

func (c *connection) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	target, err := c.target(ctx)
	if err != nil {
		return nil, err
	}
	return target.ExecContext(ctx, query, args...)
}

func (c *connection) PingContext(ctx context.Context) error { return c.raw.PingContext(ctx) }

// direct runs statements on a database or transaction with no unit of work in between: a drain's
// transaction, or the database while it migrates.
type direct struct{ q querier }

func (d direct) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return d.q.ExecContext(ctx, query, args...)
}

func (d direct) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return d.q.QueryContext(ctx, query, args...)
}

func (d direct) QueryRowContext(ctx context.Context, query string, args ...any) rowScanner {
	return d.q.QueryRowContext(ctx, query, args...)
}

// newStore wraps an open database as a Store. writable says whether the store was opened for
// writing: only a writable store leaves WAL mode when it closes.
func newStore(db *sql.DB, writable bool, busyTimeout time.Duration) *Store {
	s := &Store{writable: writable, busyTimeout: busyTimeout}
	s.db = &connection{raw: db, store: s}
	return s
}

// ReportWriteFailures sets what a queued write that failed is reported to. Without one, the
// failure is printed to standard error.
func (s *Store) ReportWriteFailures(report func(error)) {
	s.writes.mu.Lock()
	s.writes.failure = report
	s.writes.mu.Unlock()
}

// ReportDrains sets what each drain of the write queue is reported to.
func (s *Store) ReportDrains(report func(DrainRecord)) {
	s.writes.mu.Lock()
	s.writes.drained = report
	s.writes.mu.Unlock()
}

// QueueWrite queues a row write. It lands with the next drain: before the next statement any
// caller runs on this store, or on the queue's own goroutine, whichever comes first. A failed
// write is reported and dropped; the caller never sees its error. Code that already holds a
// transaction writes through that transaction and does not queue.
func (s *Store) QueueWrite(ctx context.Context, write RowWrite) error {
	if s.unitOf(ctx) != nil {
		return write(ctx, s.db)
	}
	q := &s.writes
	q.mu.Lock()
	q.queued = append(q.queued, write)
	q.mu.Unlock()
	q.start.Do(func() {
		q.wake = make(chan struct{}, 1)
		q.stop = make(chan struct{})
		q.stopped = make(chan struct{})
		go s.drainLoop()
	})
	select {
	case q.wake <- struct{}{}:
	default:
	}
	return nil
}

// drainLoop lands queued writes soon after they are queued, so a write no read follows still
// reaches the file.
func (s *Store) drainLoop() {
	q := &s.writes
	defer close(q.stopped)
	for {
		select {
		case <-q.wake:
			s.DrainWrites(context.Background())
		case <-q.stop:
			return
		}
	}
}

// stopDrainLoop ends the queue's goroutine, when QueueWrite ever started it.
func (s *Store) stopDrainLoop() {
	q := &s.writes
	started := true
	q.start.Do(func() { started = false })
	if !started {
		return
	}
	close(q.stop)
	<-q.stopped
}

// DrainWrites lands every queued write. It tries them as one transaction; when that fails it
// lands them one at a time, so one bad write does not take the others with it.
func (s *Store) DrainWrites(ctx context.Context) {
	q := &s.writes
	q.draining.Lock()
	defer q.draining.Unlock()
	q.mu.Lock()
	queued, failure, drained := q.queued, q.failure, q.drained
	q.queued = nil
	q.mu.Unlock()
	if len(queued) == 0 {
		return
	}
	startedAt := time.Now()
	batched := s.drainAsBatch(ctx, queued)
	if !batched {
		s.drainOneByOne(ctx, queued, failure)
	}
	if drained != nil {
		drained(DrainRecord{Rows: len(queued), Batched: batched, ElapsedMs: float64(time.Since(startedAt).Microseconds()) / 1000})
	}
}

// drainAsBatch lands all the writes in one transaction, or none of them.
func (s *Store) drainAsBatch(ctx context.Context, writes []RowWrite) bool {
	tx, err := s.db.raw.BeginTx(ctx, nil)
	if err != nil {
		return false
	}
	for _, write := range writes {
		if err := write(ctx, direct{tx}); err != nil {
			_ = tx.Rollback()
			return false
		}
	}
	return tx.Commit() == nil
}

// drainOneByOne lands each write in its own transaction, reporting and dropping each failure.
func (s *Store) drainOneByOne(ctx context.Context, writes []RowWrite, failure func(error)) {
	if failure == nil {
		failure = func(err error) { fmt.Fprintln(os.Stderr, "orch: a queued store write failed", err) }
	}
	for _, write := range writes {
		if err := s.landOne(ctx, write); err != nil {
			failure(err)
		}
	}
}

func (s *Store) landOne(ctx context.Context, write RowWrite) error {
	tx, err := s.db.raw.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := write(ctx, direct{tx}); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
