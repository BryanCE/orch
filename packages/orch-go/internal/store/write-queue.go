package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"
)

// rowWrite is one queued row write. It runs inside the transaction of the drain that lands it, or at once
// inside the unit of work of the context it was queued with.
type rowWrite func(ctx context.Context, q queryer) error

// DrainRecord is one drain of the write queue, as it landed.
type DrainRecord struct {
	Rows      int
	Batched   bool
	ElapsedMs float64
}

// writeQueue holds the row writes that wait for the next drain. Its zero value is ready to use.
type writeQueue struct {
	mu      sync.Mutex
	queued  []rowWrite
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

// target is where a statement made with ctx runs: the unit's transaction, or the database once the queue is
// drained and no other unit is open.
func (c *connection) target(ctx context.Context) (sqlRunner, error) {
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

// queryer is what runs one statement: the store's connection, which joins the unit of work its context
// carries, or the transaction of one drain of the write queue.
type queryer interface {
	Exec(ctx context.Context, query statement) (sql.Result, error)
	Query(ctx context.Context, query statement) (*sql.Rows, error)
	QueryRow(ctx context.Context, query statement) scanRow
}

// execOne runs query through q and answers refusal unless exactly one row changed.
func execOne(ctx context.Context, q queryer, query statement, refusal error) error {
	result, err := q.Exec(ctx, query)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed != 1 {
		return refusal
	}
	return nil
}

func (c *connection) Query(ctx context.Context, query statement) (*sql.Rows, error) {
	target, err := c.target(ctx)
	if err != nil {
		return nil, err
	}
	return target.QueryContext(ctx, query.text, query.args...)
}

func (c *connection) QueryRow(ctx context.Context, query statement) scanRow {
	target, err := c.target(ctx)
	if err != nil {
		return failedScan(err)
	}
	return target.QueryRowContext(ctx, query.text, query.args...).Scan
}

func (c *connection) Exec(ctx context.Context, query statement) (sql.Result, error) {
	target, err := c.target(ctx)
	if err != nil {
		return nil, err
	}
	return target.ExecContext(ctx, query.text, query.args...)
}

func (c *connection) pingContext(ctx context.Context) error { return c.raw.PingContext(ctx) }

// direct runs statements on a database or transaction with no unit of work in between: a drain's
// transaction, or the database while it migrates.
type direct struct{ q sqlRunner }

func (d direct) Exec(ctx context.Context, query statement) (sql.Result, error) {
	return d.q.ExecContext(ctx, query.text, query.args...)
}

func (d direct) Query(ctx context.Context, query statement) (*sql.Rows, error) {
	return d.q.QueryContext(ctx, query.text, query.args...)
}

func (d direct) QueryRow(ctx context.Context, query statement) scanRow {
	return d.q.QueryRowContext(ctx, query.text, query.args...).Scan
}

// newStore wraps an open database as a Store. writable says whether the store was opened for
// writing: only a writable store leaves WAL mode when it closes.
func newStore(db *sql.DB, writable bool, busyTimeout time.Duration, now func() time.Time) *Store {
	s := &Store{writable: writable, busyTimeout: busyTimeout, now: now}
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

// queueWrite queues a row write. It lands with the next drain: before the next statement any
// caller runs on this store, or on the queue's own goroutine, whichever comes first. A failed
// write is reported and dropped; the caller never sees its error. Code that already holds a
// transaction writes through that transaction and does not queue.
func (s *Store) queueWrite(ctx context.Context, write rowWrite) error {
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
		// Queued writes must still drain after the request that queued them ends.
		go s.drainLoop(context.WithoutCancel(ctx))
	})
	select {
	case q.wake <- struct{}{}:
	default:
	}
	return nil
}

// drainLoop lands queued writes soon after they are queued, so a write no read follows still
// reaches the file.
func (s *Store) drainLoop(ctx context.Context) {
	q := &s.writes
	defer close(q.stopped)
	for {
		select {
		case <-q.wake:
			s.DrainWrites(ctx)
		case <-q.stop:
			return
		}
	}
}

// stopDrainLoop ends the queue's goroutine, when queueWrite ever started it.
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
	startedAt := s.now()
	report := failureReporter(failure)
	batched, rollbackErr := s.drainAsBatch(ctx, queued)
	if rollbackErr != nil {
		report(rollbackErr)
	}
	if !batched {
		s.drainOneByOne(ctx, queued, report)
	}
	if drained != nil {
		drained(DrainRecord{Rows: len(queued), Batched: batched, ElapsedMs: float64(s.now().Sub(startedAt).Microseconds()) / 1000})
	}
}

// drainAsBatch lands all the writes in one transaction, or none of them.
// A rollback that fails is returned as rollbackErr.
func (s *Store) drainAsBatch(ctx context.Context, writes []rowWrite) (landed bool, rollbackErr error) {
	tx, err := s.db.raw.BeginTx(ctx, nil)
	if err != nil {
		return false, nil
	}
	for _, write := range writes {
		if err := write(ctx, direct{tx}); err != nil {
			return false, tx.Rollback()
		}
	}
	return tx.Commit() == nil, nil
}

// failureReport is where a failure that no caller can act on goes: the callback that was set, else stderr.
func (s *Store) failureReport() func(error) {
	s.writes.mu.Lock()
	defer s.writes.mu.Unlock()
	return failureReporter(s.writes.failure)
}

// failureReporter is the callback that was set, else one that prints to stderr.
func failureReporter(failure func(error)) func(error) {
	if failure != nil {
		return failure
	}
	return func(err error) { fmt.Fprintln(os.Stderr, "orch: a queued store write failed", err) }
}

// drainOneByOne lands each write in its own transaction, reporting and dropping each failure.
func (s *Store) drainOneByOne(ctx context.Context, writes []rowWrite, failure func(error)) {
	for _, write := range writes {
		if err := s.landOne(ctx, write); err != nil {
			failure(err)
		}
	}
}

func (s *Store) landOne(ctx context.Context, write rowWrite) error {
	tx, err := s.db.raw.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := write(ctx, direct{tx}); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}
