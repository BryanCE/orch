package store

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestCommandLockRowsParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/command-lock-rows.ts", dir)
	s, err := Open(context.Background(), dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range calls {
		switch call.Fn {
		case "selectCommandLocks":
			got, err := s.SelectCommandLocks(context.Background(), parity.Arg[[]string](t, call, 0))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "lockHolder":
			var row CommandLockRow
			if err := json.Unmarshal(call.Args[0], &row); err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, LockHolder(row))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	goDir := t.TempDir()
	gs, err := Open(context.Background(), goDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	first := "token-a"
	rows := []CommandLockRow{{Pattern: "*.ts", HostID: "host-a", Pid: 101, StartToken: orchd.Some(first), Command: "test", AcquiredAt: 10}, {Pattern: "*.go", HostID: "host-b", Pid: 202, Command: "vet", AcquiredAt: 20}}
	if err := gs.TakeCommandLocks(context.Background(), rows, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := gs.ReleaseCommandLocks(context.Background(), orchd.HostedProcess{Host: orchd.HostId("host-b"), Pid: 202}); err != nil {
		t.Fatal(err)
	}
	if err := gs.Close(); err != nil {
		t.Fatal(err)
	}
	other := parity.Calls(t, "scripts/parity/store/command-lock-rows.ts", goDir, "--read-only")
	compareStoreCalls(t, calls, other)
}

func TestReleaseCommandLocksReturnsItsPatterns(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, t.TempDir(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	token := "token-a"
	if err := db.TakeCommandLocks(ctx, []CommandLockRow{
		{Pattern: "*.ts", HostID: "host-a", Pid: 101, StartToken: orchd.Some(token), Command: "test", AcquiredAt: 10},
		{Pattern: "*.go", HostID: "host-a", Pid: 101, StartToken: orchd.Some(token), Command: "vet", AcquiredAt: 10},
		{Pattern: "*.md", HostID: "host-b", Pid: 202, Command: "lint", AcquiredAt: 20},
	}, nil); err != nil {
		t.Fatal(err)
	}
	released, err := db.ReleaseCommandLocks(ctx, orchd.HostedProcess{Host: orchd.HostId("host-a"), Pid: 101, StartToken: orchd.Some(token)})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(released)
	if want := []string{"*.go", "*.ts"}; !slices.Equal(released, want) {
		t.Fatalf("ReleaseCommandLocks = %v, want %v", released, want)
	}
	left, err := db.SelectAllCommandLocks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 1 || left[0].Pattern != "*.md" {
		t.Fatalf("rows left after release = %+v, want only *.md", left)
	}
}
