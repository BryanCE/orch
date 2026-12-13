package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"sync"
	"time"
)

// RowWrite is one queued row write. It runs inside the transaction of the drain that lands it.
type RowWrite func(ctx context.Context, tx *sql.Tx) error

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

// connection is the store's database handle. Every statement through it lands the queued writes
// first, so a read sees every write queued before it, as each read through the TypeScript orm()
// does.
type connection struct {
	raw   *sql.DB
	drain func(ctx context.Context)
}

func (c *connection) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	c.drain(ctx)
	return c.raw.QueryContext(ctx, query, args...)
}

func (c *connection) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	c.drain(ctx)
	return c.raw.QueryRowContext(ctx, query, args...)
}

func (c *connection) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	c.drain(ctx)
	return c.raw.ExecContext(ctx, query, args...)
}

func (c *connection) PingContext(ctx context.Context) error { return c.raw.PingContext(ctx) }

func (c *connection) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	c.drain(ctx)
	return c.raw.BeginTx(ctx, opts)
}

// newStore wraps an open database as a Store. writable says whether the store was opened for
// writing: only a writable store leaves WAL mode when it closes.
func newStore(db *sql.DB, writable bool) *Store {
	s := &Store{writable: writable}
	s.db = &connection{raw: db, drain: s.DrainWrites}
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
func (s *Store) QueueWrite(write RowWrite) {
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
		if err := write(ctx, tx); err != nil {
			rollback(tx)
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
	if err := write(ctx, tx); err != nil {
		rollback(tx)
		return err
	}
	return tx.Commit()
}
