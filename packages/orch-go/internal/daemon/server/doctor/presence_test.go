package doctor_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCheckMalformedPresenceRecords(t *testing.T) {
	root := types.OrchDir(t.TempDir())
	result, err := doctor.CheckMalformedPresenceRecords(root)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != types.CheckStatusOk || result.Detail != "no presence records" || result.IgnoredRecords == nil {
		t.Fatalf("missing root result = %#v", result)
	}

	badDir := filepath.Join(string(root), "agents", "not-an-agent")
	if err := os.MkdirAll(badDir, 0o700); err != nil {
		t.Fatal(err)
	}
	result, err = doctor.CheckMalformedPresenceRecords(root)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != types.CheckStatusFail || len(result.IgnoredRecords) != 1 || result.Fix == nil {
		t.Fatalf("malformed result = %#v", result)
	}
	if err := result.Apply(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(badDir); !os.IsNotExist(err) {
		t.Fatalf("fix did not remove malformed directory: %v", err)
	}
}

func TestPresenceDoctorParity(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/doctor/presence.ts", dir)
	handle := storetest.Handle(t, dir)
	db := handle.Get()
	for _, call := range calls {
		switch call.Fn {
		case "CheckMalformedPresenceRecords":
			got, err := doctor.CheckMalformedPresenceRecords(types.OrchDir(parity.Arg[string](t, call, 0)))
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "CheckUnscopedTasks":
			now := time.UnixMilli(int64(parity.Arg[float64](t, call, 0)))
			parity.Same(t, call, doctor.CheckUnscopedTasks(ctx, db, now))
		case "CheckDeadAgents":
			now := time.UnixMilli(int64(parity.Arg[float64](t, call, 0)))
			got, err := doctor.CheckDeadAgents(ctx, db, presence.NewBook(handle, types.OrchDir(dir), processplace.NewLiveness(testprobe.Process{}, handle), func(error) {}), now)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func TestPresenceDoctorEmptyStore(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	handle := storetest.Handle(t, dir)
	db := handle.Get()
	now := time.UnixMilli(2_000_000_000_000)
	unscoped := doctor.CheckUnscopedTasks(ctx, db, now)
	if unscoped.Status != types.CheckStatusOk || unscoped.Detail != "no unscoped tasks" {
		t.Fatalf("unscoped result = %#v", unscoped)
	}
	dead, err := doctor.CheckDeadAgents(ctx, db, presence.NewBook(handle, types.OrchDir(dir), processplace.NewLiveness(testprobe.Process{}, handle), func(error) {}), now)
	if err != nil {
		t.Fatal(err)
	}
	if dead.Status != types.CheckStatusOk || dead.Detail != "no dead agents in the store" {
		t.Fatalf("dead result = %#v", dead)
	}
}

func TestHumanAge(t *testing.T) {
	cases := []struct {
		ms   float64
		want string
	}{
		{-1, "unknown"}, {math.NaN(), "unknown"}, {999, "0s ago"}, {60_000, "1m ago"},
		{3_600_000, "1h ago"}, {86_400_000, "1d ago"},
	}
	for _, test := range cases {
		if got := doctor.HumanAge(test.ms); got != test.want {
			t.Errorf("humanAge(%v) = %q, want %q", test.ms, got, test.want)
		}
	}
}
