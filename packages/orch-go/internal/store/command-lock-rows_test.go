package store

import (
	"context"
	"encoding/json"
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
	rows := []CommandLockRow{{Pattern: "*.ts", HostID: "host-a", Pid: 101, StartToken: &first, Command: "test", AcquiredAt: 10}, {Pattern: "*.go", HostID: "host-b", Pid: 202, Command: "vet", AcquiredAt: 20}}
	if err := gs.TakeCommandLocks(context.Background(), rows, nil); err != nil {
		t.Fatal(err)
	}
	if err := gs.ReleaseCommandLocks(context.Background(), orchd.HostedProcess{Host: orchd.HostId("host-b"), Pid: 202}); err != nil {
		t.Fatal(err)
	}
	if err := gs.Close(); err != nil {
		t.Fatal(err)
	}
	other := parity.Calls(t, "scripts/parity/store/command-lock-rows.ts", goDir, "--read-only")
	compareStoreCalls(t, calls, other)
}
