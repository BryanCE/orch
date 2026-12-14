package client

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestProcessParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/client/process.ts") {
		switch call.Fn {
		case "daemonStartRefusal":
			parity.Same(t, call, DaemonStartRefusal(parity.Arg[orchd.DaemonRegistration](t, call, 0)))
		case "unprovenLockRefusal":
			parity.Same(t, call, UnprovenLockRefusal(types.OrchDir(parity.Arg[string](t, call, 0)), parity.Arg[int64](t, call, 1)))
		case "daemonEnv":
			parity.Same(t, call, DaemonEnv(parity.Arg[map[string]*string](t, call, 0), ":"))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func TestDaemonEntrypointHonorsOverride(t *testing.T) {
	getenv := func(key string) string {
		if key == "ORCHD_ENTRYPOINT" {
			return "/custom/orchd"
		}
		return ""
	}
	got, err := DaemonEntrypoint(getenv)
	if err != nil || got != "/custom/orchd" {
		t.Fatalf("DaemonEntrypoint = %q, err = %v, want /custom/orchd", got, err)
	}
}
