package handlers_test

import (
	"context"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSeconds(t *testing.T) {
	cases := map[int64]string{0: "0s", 1499: "1s", 1500: "2s", 61000: "61s"}
	for ms, want := range cases {
		if got := handlers.XSeconds(ms); got != want {
			t.Errorf("seconds(%d) = %q, want %q", ms, got, want)
		}
	}
}

func TestContainsString(t *testing.T) {
	if !handlers.XContainsString([]string{"a", "b"}, "b") || handlers.XContainsString(nil, "a") {
		t.Fatal("containsString is wrong")
	}
}

func TestHeldBy(t *testing.T) {
	process := orchd.HostedProcess{Host: "h", Pid: 4}
	own := handlers.XHeldBy(handlers.LockRequest{Process: process})
	if !own(store.CommandLockRow{HostID: "h", Pid: 4}) || own(store.CommandLockRow{HostID: "h", Pid: 5}) {
		t.Fatal("a row is the caller's only when host, pid and token all match")
	}
}

func TestLockHandlersHaveTheirSignatures(t *testing.T) {
	var _ func(*server.DaemonState, context.Context, *store.Store, *presence.Book, handlers.LockSettings, handlers.LockRequest, bool, handlers.XLockPublish) (wire.CommandLockResult, error) = handlers.LockCommand
	var _ func(context.Context, *store.Store, *server.Waiters, orchd.HostedProcess) (wire.CommandUnlockResult, error) = handlers.UnlockCommand
}

// lockStore opens a store for one test, with the presence book over the same store and the orchd state
// every request of the test shares: its liveness owner and its waiters.
func lockStore(t *testing.T) (*store.Store, *presence.Book, *server.DaemonState) {
	t.Helper()
	dir := t.TempDir()
	handle := storetest.Handle(t, dir)
	liveness := processplace.NewLiveness(processidentity.OSProbe{}, handle)
	state := &server.DaemonState{Wake: server.CreateWakeSignal(), Liveness: liveness, Clock: time.Now}
	return handle.Get(), presence.NewBook(handle, types.OrchDir(dir), liveness, func(error) {}), state
}

func lockSettings(waitMs int64) handlers.LockSettings {
	return handlers.LockSettings{LockedCommands: types.OrchSettingsCommandPolicy{Commands: []string{"bun test", "bun lint"}}, LockWaitMs: waitMs}
}

func noPublish(orchd.NotifyEvent) {}

func testLockCommand(ctx context.Context, db *store.Store, book *presence.Book, state *server.DaemonState, settings handlers.LockSettings, params handlers.LockRequest, hold bool, publish handlers.XLockPublish) (wire.CommandLockResult, error) {
	return handlers.LockCommand(state, ctx, db, book, settings, params, hold, publish)
}

// holderRequest is a `command` request from the live process pid on this host.
func holderRequest(t *testing.T, pid int, command string) handlers.LockRequest {
	t.Helper()
	process, err := processidentity.HostedPid(int64(pid))
	if err != nil {
		t.Fatal(err)
	}
	return handlers.LockRequest{Command: command, Cwd: "/repo", Process: process, WaitingSince: types.Millis(time.Now()), Held: []string{}}
}

// testHolder is the test process, a live `bun test` holder on this host.
func testHolder(t *testing.T) handlers.LockRequest {
	t.Helper()
	return holderRequest(t, os.Getpid(), "bun test")
}

// testCaller is a `bun test` caller on this host whose pid is not the holder's.
func testCaller(t *testing.T) handlers.LockRequest {
	t.Helper()
	process, err := processidentity.HostedHere(2, orchd.Optional[string]{})
	if err != nil {
		t.Fatal(err)
	}
	return handlers.LockRequest{Command: "bun test", Cwd: "/repo", Process: process, WaitingSince: types.Millis(time.Now()), Held: []string{}}
}

// holdLock asks for the lock with hold set, in its own goroutine, and returns the channel of its reply.
func holdLock(ctx context.Context, db *store.Store, book *presence.Book, state *server.DaemonState, settings handlers.LockSettings, params handlers.LockRequest) <-chan lockReply {
	reply := make(chan lockReply, 1)
	go func() {
		result, err := testLockCommand(ctx, db, book, state, settings, params, true, noPublish)
		reply <- lockReply{result: result, err: err}
	}()
	return reply
}

type lockReply struct {
	result wire.CommandLockResult
	err    error
}

func wantRun(t *testing.T, reply lockReply, patterns []string) {
	t.Helper()
	if reply.err != nil {
		t.Fatal(reply.err)
	}
	variant, err := reply.result.Variant()
	if err != nil {
		t.Fatal(err)
	}
	switch run := variant.(type) {
	case orchd.CommandLockResultRun:
		if run.Verdict != orchd.CommandLockResultRunVerdictRun || !slices.Equal(run.Patterns, patterns) {
			t.Fatalf("reply = %+v, want run of %v", run, patterns)
		}
	case orchd.CommandLockResultWait, orchd.CommandLockResultGaveUp:
		t.Fatalf("reply = %+v, want run of %v", variant, patterns)
	}
}

func TestHeldRequestRunsWhenTheHolderUnlocks(t *testing.T) {
	ctx := context.Background()
	db, book, state := lockStore(t)
	settings := lockSettings(180_000)
	holder := testHolder(t)
	if _, err := testLockCommand(ctx, db, book, state, settings, holder, false, noPublish); err != nil {
		t.Fatal(err)
	}
	reply := holdLock(ctx, db, book, state, settings, testCaller(t))
	if _, err := handlers.UnlockCommand(ctx, db, &state.Waits.Lock, holder.Process); err != nil {
		t.Fatal(err)
	}
	wantRun(t, <-reply, []string{"bun test"})
}

func TestHeldRequestFollowsItsBlockingLockToAnotherPattern(t *testing.T) {
	ctx := context.Background()
	db, book, state := lockStore(t)
	settings := lockSettings(180_000)
	// The parent process holds bun lint, the test process holds bun test: a request for both waits on
	// whichever is held, so its blocking pattern can change while it waits.
	lint := holderRequest(t, os.Getppid(), "bun lint")
	if _, err := testLockCommand(ctx, db, book, state, settings, lint, false, noPublish); err != nil {
		t.Fatal(err)
	}
	test := testHolder(t)
	if _, err := testLockCommand(ctx, db, book, state, settings, test, false, noPublish); err != nil {
		t.Fatal(err)
	}
	caller := testCaller(t)
	caller.Command = "bun test && bun lint"
	reply := holdLock(ctx, db, book, state, settings, caller)
	if _, err := handlers.UnlockCommand(ctx, db, &state.Waits.Lock, lint.Process); err != nil {
		t.Fatal(err)
	}
	if _, err := handlers.UnlockCommand(ctx, db, &state.Waits.Lock, test.Process); err != nil {
		t.Fatal(err)
	}
	wantRun(t, <-reply, []string{"bun test", "bun lint"})
}

func TestHeldRequestGivesUpAtASmallLimit(t *testing.T) {
	ctx := context.Background()
	db, book, state := lockStore(t)
	holder := testHolder(t)
	if _, err := testLockCommand(ctx, db, book, state, lockSettings(180_000), holder, false, noPublish); err != nil {
		t.Fatal(err)
	}
	result, err := testLockCommand(ctx, db, book, state, lockSettings(20), testCaller(t), true, noPublish)
	if err != nil {
		t.Fatal(err)
	}
	variant, err := result.Variant()
	if err != nil {
		t.Fatal(err)
	}
	switch gaveUp := variant.(type) {
	case orchd.CommandLockResultGaveUp:
		if gaveUp.Verdict != orchd.GaveUp || gaveUp.Pattern != "bun test" || gaveUp.Holder != fmt.Sprintf("pid %d", os.Getpid()) {
			t.Fatalf("reply = %+v, want gave-up on bun test held by this test", gaveUp)
		}
	case orchd.CommandLockResultRun, orchd.CommandLockResultWait:
		t.Fatalf("reply = %+v, want gave-up on bun test held by this test", variant)
	}
	rows, err := db.SelectCommandLocks(ctx, []string{"bun test"})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Pid != int64(os.Getpid()) {
		t.Fatalf("rows = %+v, want the holder's row alone", rows)
	}
}

func TestHolderThatDiedWakesHeldRequest(t *testing.T) {
	ctx := context.Background()
	db, book, state := lockStore(t)
	settings := lockSettings(180_000)
	holder := testHolder(t)
	if _, err := testLockCommand(ctx, db, book, state, settings, holder, false, noPublish); err != nil {
		t.Fatal(err)
	}
	reply := holdLock(ctx, db, book, state, settings, testCaller(t))
	// The holder dies with its row still held: the row now names a process that is gone.
	gone := "gone"
	if err := db.TakeCommandLocks(ctx, []store.CommandLockRow{{Pattern: "bun test", HostID: holder.Process.Host, Pid: 999_999, StartToken: orchd.Some(gone), Command: "bun test", AcquiredAt: 1}}, []string{"bun test"}); err != nil {
		t.Fatal(err)
	}
	if err := server.ReleaseDeadHolders(ctx, state.Liveness, db, &state.Waits.Lock); err != nil {
		t.Fatal(err)
	}
	wantRun(t, <-reply, []string{"bun test"})
}
