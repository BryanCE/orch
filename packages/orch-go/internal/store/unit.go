package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"
)

// A unit of work is one transaction that every store call made with its context joins, as the TypeScript
// withTransaction does for every call made inside its body. A call made with any other context does not
// join: it waits for the unit to end, for at most the store's busy timeout, and then fails.

var (
	// errUnitEnded is what a call with the context of a unit that already committed or rolled back gets.
	errUnitEnded = errors.New("store call used the context of a unit of work that already ended")
	// errWaitedOnUnit is what a call that carries no unit gets when a unit stayed open past the busy timeout.
	errWaitedOnUnit = errors.New("store call waited on an open unit of work: pass the unit's ctx")
)

type unitKey struct{}

// unit is the open transaction of one outermost Atomically, and what must wait for its commit.
type unit struct {
	store *Store
	tx    *sql.Tx

	mu    sync.Mutex
	ended bool
	depth int
	// after is what runs once the outermost unit has committed: listeners that tell the outside world.
	after []func(context.Context) error
	// facts is the unit's own copy of the agent cache, or nil while the unit has refreshed no agent. The
	// store's fleet lock guards it. The commit makes it the store's cache; a rollback drops it.
	facts *fleetFacts
}

// unitOf is the unit of this store that ctx carries, or nil.
func (s *Store) unitOf(ctx context.Context) *unit {
	switch open := ctx.Value(unitKey{}).(type) {
	case *unit:
		if open.store == s {
			return open
		}
	}
	return nil
}

func (u *unit) isEnded() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.ended
}

func (u *unit) end() {
	u.mu.Lock()
	u.ended = true
	u.mu.Unlock()
}

// afterCommit queues run for after the outermost unit commits; an error it returns joins the error of Atomically.
func (u *unit) afterCommit(run func(context.Context) error) {
	u.mu.Lock()
	u.after = append(u.after, run)
	u.mu.Unlock()
}

// Atomically runs run in one transaction. Every store call run makes with the context it is given joins
// the transaction. It lands the queued writes first, commits when run returns nil, and rolls back when run
// returns an error or panics. A call inside a unit is a savepoint: a failed inner run undoes its own writes
// and returns its error, and the outer run decides what that means for itself.
func (s *Store) Atomically(ctx context.Context, run func(ctx context.Context) error) (err error) {
	if open := s.unitOf(ctx); open != nil {
		return open.nested(ctx, run)
	}
	s.DrainWrites(ctx)
	release, err := s.holdUnit(ctx)
	if err != nil {
		return err
	}
	defer release()
	tx, err := s.db.raw.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	open := &unit{store: s, tx: tx}
	committed := false
	defer func() {
		if !committed {
			open.end()
			err = errors.Join(err, tx.Rollback())
		}
	}()
	if err := run(context.WithValue(ctx, unitKey{}, open)); err != nil {
		return err
	}
	open.end()
	if err := tx.Commit(); err != nil {
		return err
	}
	committed = true
	s.adoptFleet(open)
	release()
	for _, run := range open.after {
		err = errors.Join(err, run(ctx))
	}
	return err
}

// nested runs run as a savepoint of the open unit.
func (u *unit) nested(ctx context.Context, run func(ctx context.Context) error) (err error) {
	if u.isEnded() {
		return errUnitEnded
	}
	u.mu.Lock()
	u.depth++
	name := fmt.Sprintf("nested_%d", u.depth)
	queued := len(u.after)
	u.mu.Unlock()
	saved := u.keepFleet()
	if _, err := u.tx.ExecContext(ctx, "SAVEPOINT "+name); err != nil {
		return err
	}
	released := false
	defer func() {
		u.mu.Lock()
		u.depth--
		u.mu.Unlock()
		if !released {
			u.mu.Lock()
			u.after = u.after[:queued]
			u.mu.Unlock()
			u.restoreFleet(saved)
			_, rollbackErr := u.tx.ExecContext(ctx, "ROLLBACK TO "+name)
			_, releaseErr := u.tx.ExecContext(ctx, "RELEASE "+name)
			err = errors.Join(err, rollbackErr, releaseErr)
		}
	}()
	if err := run(ctx); err != nil {
		return err
	}
	if _, err := u.tx.ExecContext(ctx, "RELEASE "+name); err != nil {
		return err
	}
	released = true
	return nil
}

// holdUnit makes this the one open outermost unit of the store. A second one waits for the first, for at
// most the busy timeout. The function it returns ends the hold, and may be called more than once.
func (s *Store) holdUnit(ctx context.Context) (func(), error) {
	for {
		s.unitMu.Lock()
		if s.unitEnd == nil {
			ended := make(chan struct{})
			s.unitEnd = ended
			s.unitMu.Unlock()
			var once sync.Once
			return func() {
				once.Do(func() {
					s.unitMu.Lock()
					s.unitEnd = nil
					s.unitMu.Unlock()
					close(ended)
				})
			}, nil
		}
		ended := s.unitEnd
		s.unitMu.Unlock()
		if err := s.waitFor(ctx, ended); err != nil {
			return nil, err
		}
	}
}

// waitForUnit returns once no unit of work is open on the store, or errWaitedOnUnit after the busy timeout.
func (s *Store) waitForUnit(ctx context.Context) error {
	s.unitMu.Lock()
	ended := s.unitEnd
	s.unitMu.Unlock()
	if ended == nil {
		return nil
	}
	return s.waitFor(ctx, ended)
}

func (s *Store) waitFor(ctx context.Context, ended <-chan struct{}) error {
	timer := time.NewTimer(s.busyTimeout)
	defer timer.Stop()
	select {
	case <-ended:
		return nil
	case <-timer.C:
		return errWaitedOnUnit
	case <-ctx.Done():
		return ctx.Err()
	}
}

// afterUnit runs run now when ctx carries no unit, and after the outermost unit commits when it does.
// A unit that rolls back never runs it.
func (s *Store) afterUnit(ctx context.Context, run func(ctx context.Context) error) error {
	open := s.unitOf(ctx)
	if open == nil {
		return run(ctx)
	}
	open.afterCommit(run)
	return nil
}

// ownFleet is the unit's copy of the agent cache, made from shared the first time the unit changes it. It is
// nil while neither the unit nor the store holds a fleet. The caller holds the fleet lock.
func (u *unit) ownFleet(shared *fleetFacts) *fleetFacts {
	if u.facts == nil && shared != nil {
		u.facts = shared.clone()
	}
	return u.facts
}

// keepFleet is the unit's cache as a savepoint begins, and from then on the unit changes a copy of it.
func (u *unit) keepFleet() *fleetFacts {
	u.store.fleet.mu.Lock()
	defer u.store.fleet.mu.Unlock()
	saved := u.facts
	if saved != nil {
		u.facts = saved.clone()
	}
	return saved
}

// restoreFleet puts back the cache keepFleet returned, when a savepoint rolls back.
func (u *unit) restoreFleet(saved *fleetFacts) {
	u.store.fleet.mu.Lock()
	u.facts = saved
	u.store.fleet.mu.Unlock()
}

// adoptFleet makes the unit's cache the store's, once the unit has committed.
func (s *Store) adoptFleet(open *unit) {
	s.fleet.mu.Lock()
	defer s.fleet.mu.Unlock()
	if open.facts != nil {
		s.fleet.facts = open.facts
	}
}
