package store_test

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func openUnitStore(t *testing.T, busy time.Duration) *store.Store {
	t.Helper()
	s, err := store.Open(t.Context(), t.TempDir(), busy)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func harnessNamed(ctx context.Context, s *store.Store, id string) (bool, error) {
	_, found, err := store.QueryRow(ctx, s.DB(), store.Stmt("SELECT name FROM harnesses WHERE id = ?", id), store.ScanValue[string])
	return found, err
}

func within(t *testing.T, run func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); run() }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("a store call did not return: it waits on a unit of work that waits on it")
	}
}

func TestUnitReadsItsOwnUncommittedWrite(t *testing.T) {
	s := openUnitStore(t, time.Second)
	within(t, func() {
		err := s.Atomically(t.Context(), func(ctx context.Context) error {
			if err := s.EnsureHarness(ctx, "h1", "h1", nil); err != nil {
				return err
			}
			found, err := harnessNamed(ctx, s, "h1")
			if err != nil || !found {
				t.Errorf("the unit does not see its own write: found %v, err %v", found, err)
			}
			return nil
		})
		if err != nil {
			t.Error(err)
		}
	})
	if found, err := harnessNamed(t.Context(), s, "h1"); err != nil || !found {
		t.Errorf("the committed write is gone: found %v, err %v", found, err)
	}
}

func TestUnitContextAfterTheBodyReturnedFails(t *testing.T) {
	s := openUnitStore(t, time.Second)
	var kept context.Context
	if err := s.Atomically(t.Context(), func(ctx context.Context) error { kept = ctx; return nil }); err != nil {
		t.Fatal(err)
	}
	if err := s.EnsureHarness(kept, "late", "late", nil); !errors.Is(err, store.ErrUnitEnded) {
		t.Errorf("a call with an ended unit's context got %v, want errUnitEnded", err)
	}
}

func TestUnitRollsBackOnAnError(t *testing.T) {
	s := openUnitStore(t, time.Second)
	boom := errors.New("boom")
	err := s.Atomically(t.Context(), func(ctx context.Context) error {
		if err := s.EnsureHarness(ctx, "gone", "gone", nil); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("got %v, want boom", err)
	}
	if found, _ := harnessNamed(t.Context(), s, "gone"); found {
		t.Error("a rolled back write is visible")
	}
}

func TestUnitRollsBackOnAPanic(t *testing.T) {
	s := openUnitStore(t, time.Second)
	func() {
		defer func() { _ = recover() }()
		_ = s.Atomically(t.Context(), func(ctx context.Context) error {
			_ = s.EnsureHarness(ctx, "panicked", "panicked", nil)
			panic("boom")
		})
	}()
	if found, _ := harnessNamed(t.Context(), s, "panicked"); found {
		t.Error("a write of a panicked unit is visible")
	}
	if err := s.EnsureHarness(t.Context(), "after", "after", nil); err != nil {
		t.Errorf("the store stays held after a panic: %v", err)
	}
}

func TestNestedUnitIsASavepoint(t *testing.T) {
	s := openUnitStore(t, time.Second)
	boom := errors.New("boom")
	err := s.Atomically(t.Context(), func(ctx context.Context) error {
		if err := s.EnsureHarness(ctx, "outer", "outer", nil); err != nil {
			return err
		}
		inner := s.Atomically(ctx, func(ctx context.Context) error {
			if err := s.EnsureHarness(ctx, "inner", "inner", nil); err != nil {
				return err
			}
			return boom
		})
		if !errors.Is(inner, boom) {
			t.Errorf("the inner unit returned %v, want boom", inner)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found, _ := harnessNamed(t.Context(), s, "outer"); !found {
		t.Error("the outer write is gone")
	}
	if found, _ := harnessNamed(t.Context(), s, "inner"); found {
		t.Error("the failed inner unit's write is visible")
	}
}

func TestCallWithTheOuterContextFailsAndTheUnitStillCommits(t *testing.T) {
	s := openUnitStore(t, 200*time.Millisecond)
	outer := t.Context()
	readWithOuter := func() error {
		_, err := harnessNamed(outer, s, "kept")
		return err
	}
	err := s.Atomically(outer, func(ctx context.Context) error {
		if err := s.EnsureHarness(ctx, "kept", "kept", nil); err != nil {
			return err
		}
		started := time.Now()
		readErr := readWithOuter()
		if !errors.Is(readErr, store.ErrWaitedOnUnit) {
			t.Errorf("a read with the outer context got %v, want errWaitedOnUnit", readErr)
		}
		if time.Since(started) > 5*time.Second {
			t.Error("the read waited past the busy timeout")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found, _ := harnessNamed(outer, s, "kept"); !found {
		t.Error("the unit did not commit")
	}
}

func TestGoroutineWaitsForAShortUnit(t *testing.T) {
	s := openUnitStore(t, 5*time.Second)
	entered, release := make(chan struct{}), make(chan struct{})
	finished := make(chan error, 1)
	go func() {
		finished <- s.Atomically(t.Context(), func(ctx context.Context) error {
			if err := s.EnsureHarness(ctx, "short", "short", nil); err != nil {
				return err
			}
			close(entered)
			<-release
			return nil
		})
	}()
	<-entered
	seen := make(chan bool, 1)
	go func() {
		found, err := harnessNamed(t.Context(), s, "short")
		seen <- found && err == nil
	}()
	time.Sleep(100 * time.Millisecond)
	close(release)
	if err := <-finished; err != nil {
		t.Fatal(err)
	}
	select {
	case ok := <-seen:
		if !ok {
			t.Error("the waiting read did not see the committed write")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the waiting read never returned")
	}
}

func TestAfterUnitRunsAfterTheCommitAndNeverAfterARollback(t *testing.T) {
	s := openUnitStore(t, time.Second)
	ran := 0
	count := func(context.Context) error { ran++; return nil }
	_ = s.Atomically(t.Context(), func(ctx context.Context) error {
		_ = s.AfterUnit(ctx, count)
		if ran != 0 {
			t.Error("the hook ran before the commit")
		}
		return nil
	})
	if ran != 1 {
		t.Errorf("the hook ran %d times after a commit, want 1", ran)
	}
	_ = s.Atomically(t.Context(), func(ctx context.Context) error {
		_ = s.AfterUnit(ctx, count)
		return errors.New("boom")
	})
	if ran != 1 {
		t.Errorf("the hook ran for a rolled back unit: %d", ran)
	}
}

func addAgent(ctx context.Context, t *testing.T, s *store.Store, id types.AgentId) {
	t.Helper()
	if _, err := s.InsertAgent(ctx, types.AgentInput{ID: id, HarnessID: "pi", Host: testHostIdentity(), Cwd: "/tmp", Name: string(id), CreatedAt: 2}); err != nil {
		t.Fatal(err)
	}
}

func cacheStore(t *testing.T) *store.Store {
	t.Helper()
	s := openUnitStore(t, 5*time.Second)
	ctx := t.Context()
	if err := s.EnsureHost(ctx, testHostIdentity(), 1); err != nil {
		t.Fatal(err)
	}
	if err := s.EnsureHarness(ctx, "pi", "pi", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AgentViews(ctx); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAgentCacheInsideAUnitSeesTheUnitsWrite(t *testing.T) {
	s := cacheStore(t)
	within(t, func() {
		err := s.Atomically(t.Context(), func(ctx context.Context) error {
			addAgent(ctx, t, s, "in-unit")
			view, err := s.AgentView(ctx, "in-unit")
			if err != nil || view == nil {
				t.Errorf("the cache inside the unit does not hold the agent it wrote: %v, %v", view, err)
			}
			return nil
		})
		if err != nil {
			t.Error(err)
		}
	})
	if view, _ := s.AgentView(t.Context(), "in-unit"); view == nil {
		t.Error("the committed agent is not in the cache")
	}
}

func TestAgentCacheOutsideTheUnitSeesTheOldEntryUntilTheCommit(t *testing.T) {
	s := cacheStore(t)
	written, release := make(chan struct{}), make(chan struct{})
	finished := make(chan error, 1)
	go func() {
		finished <- s.Atomically(t.Context(), func(ctx context.Context) error {
			addAgent(ctx, t, s, "pending")
			close(written)
			<-release
			return nil
		})
	}()
	<-written
	within(t, func() {
		if view, err := s.AgentView(t.Context(), "pending"); err != nil || view != nil {
			t.Errorf("a reader outside the unit sees the uncommitted entry: %v, %v", view, err)
		}
	})
	close(release)
	if err := <-finished; err != nil {
		t.Fatal(err)
	}
	if view, _ := s.AgentView(t.Context(), "pending"); view == nil {
		t.Error("the cache lacks the agent after the commit")
	}
}

func TestAgentCacheHoldsTheCommittedStateAfterARollback(t *testing.T) {
	s := cacheStore(t)
	_ = s.Atomically(t.Context(), func(ctx context.Context) error {
		addAgent(ctx, t, s, "rolled-back")
		return errors.New("boom")
	})
	if view, _ := s.AgentView(t.Context(), "rolled-back"); view != nil {
		t.Error("the cache holds an agent whose unit rolled back")
	}
}

func TestAgentCacheDropsTheWriteOfAFailedSavepoint(t *testing.T) {
	s := cacheStore(t)
	err := s.Atomically(t.Context(), func(ctx context.Context) error {
		addAgent(ctx, t, s, "kept")
		_ = s.Atomically(ctx, func(ctx context.Context) error {
			addAgent(ctx, t, s, "dropped")
			return errors.New("boom")
		})
		if view, _ := s.AgentView(ctx, "dropped"); view != nil {
			t.Error("the unit's cache holds the agent of a failed savepoint")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if view, _ := s.AgentView(t.Context(), "kept"); view == nil {
		t.Error("the cache lacks the agent of the committed unit")
	}
}
