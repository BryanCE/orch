package server_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"os"
	"sort"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
)

const commandLockHoldersScript = "scripts/parity/daemon/server/command-lock-holders.ts"

// The patterns the script seeds. The live holder's pattern belongs to the bun process that ran the script, which has
// exited by the time this test reads anything, so the Go side compares only the dead holder.
const liveHolderPattern = "live-holder"

const deadHolderPattern = "dead-holder"

// goneHolderPid is a pid no process holds, the dead holder the script seeds.
const goneHolderPid int64 = 999_999

// TestCommandLockHoldersParity runs the TypeScript script over a fresh store and compares each Go function with the call
// it recorded.
func TestCommandLockHoldersParity(t *testing.T) {
	ctx := t.Context()
	own, err := processidentity.HostedPid(int64(os.Getpid()))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	calls := parity.Calls(t, commandLockHoldersScript, dir)

	// The store the script wrote, opened the way the store tests open one. The script released the dead holder's lock
	// before it printed, so the store must not hold that lock now.
	written, err := store.Open(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := written.Close(); err != nil {
			t.Error(err)
		}
	}()
	rows, err := written.SelectAllCommandLocks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.Pattern == deadHolderPattern {
			t.Errorf("the store still holds the lock of the dead holder %q", deadHolderPattern)
		}
	}

	for _, call := range calls {
		checkCommandLockHolderCall(t, call, own)
	}
}

func checkCommandLockHolderCall(t *testing.T, call parity.Call, own orchd.HostedProcess) {
	t.Helper()
	switch call.Fn {
	case "holderIsDead":
		checkHolderIsDeadCall(t, call, own)
	case "releaseDeadHolders":
		parity.Same(t, call, releaseLeftLocked(t, own))
	default:
		t.Fatalf("unknown parity function %q", call.Fn)
	}
}

func checkHolderIsDeadCall(t *testing.T, call parity.Call, own orchd.HostedProcess) {
	t.Helper()
	pattern := parity.Arg[string](t, call, 0)
	if pattern != deadHolderPattern {
		return
	}
	// The row is built here, not read from the store, because the script's release already deleted it.
	dead, err := server.HolderIsDead(processplace.NewLiveness(processidentity.OSProbe{}, nil), nil, store.CommandLockRow{
		Pattern:    pattern,
		HostID:     own.Host,
		Pid:        goneHolderPid,
		Command:    "test",
		AcquiredAt: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	parity.Same(t, call, dead)
}

// releaseLeftLocked seeds two locks in a store of its own, this test process as the live holder and pid 999999 as the
// dead one, runs ReleaseDeadHolders, and returns the patterns still locked, sorted. The live holder is seeded here, not
// read from the script's store, because the script's bun process has exited by the time the Go side runs.
func releaseLeftLocked(t *testing.T, live orchd.HostedProcess) []string {
	t.Helper()
	ctx := t.Context()
	handle := storetest.Handle(t, t.TempDir())
	seeded := handle.Get()
	if err := seeded.TakeCommandLocks(ctx, []store.CommandLockRow{
		{Pattern: liveHolderPattern, HostID: live.Host, Pid: live.Pid, StartToken: live.StartToken, Command: "test", AcquiredAt: 1},
		{Pattern: deadHolderPattern, HostID: live.Host, Pid: goneHolderPid, Command: "test", AcquiredAt: 2},
	}, nil); err != nil {
		t.Fatal(err)
	}
	if err := server.ReleaseDeadHolders(ctx, processplace.NewLiveness(processidentity.OSProbe{}, handle), seeded, &server.Waiters{}); err != nil {
		t.Fatal(err)
	}
	rows, err := seeded.SelectAllCommandLocks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	patterns := []string{}
	for _, row := range rows {
		patterns = append(patterns, row.Pattern)
	}
	sort.Strings(patterns)
	return patterns
}
