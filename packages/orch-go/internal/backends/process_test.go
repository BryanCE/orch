package backends

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestProcessParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/process.ts") {
		switch call.Fn {
		case "placedShellPid":
			pid, err := PlacedShellPid(struct{}{}, func(struct{}) (int64, error) { return 42, nil })
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, pid)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func TestOwnProcessAndSignalGuard(t *testing.T) {
	if !IsOwnProcess(int64(os.Getpid())) {
		t.Fatal("current process must be own")
	}
	if err := SignalOtherProcess(types.LocalProcess{ProcessInstance: types.ProcessInstance{Pid: int64(os.Getpid())}}, "SIGTERM", nil); err == nil {
		t.Fatal("expected own-process signal rejection")
	}
}

func TestLocalProcessRoleUsesInjectedDependencies(t *testing.T) {
	alive := true
	token := "one"
	spawned := types.StartedProcess{LocalProcess: types.LocalProcess{ProcessInstance: types.ProcessInstance{Pid: 3}, Brand: "LocalProcess"}, StartToken: token}
	var signaled string
	role := NewLocalProcessRole(func(handle int) *int64 { pid := int64(handle); return &pid }, LocalProcessDeps{
		IsAlive: func(int64) bool { return alive }, StartToken: func(int64) *string { return &token },
		Spawn:  func(types.StartRequest) (types.StartedProcess, error) { return spawned, nil },
		Signal: func(_ types.LocalProcess, signal string) error { signaled = signal; return nil },
	})
	ctx := context.Background()
	started, err := role.Start(ctx, types.StartRequest{Argv: []string{"fake"}})
	if err != nil || started.StartToken != token {
		t.Fatalf("start=%#v err=%v", started, err)
	}
	process := types.LocalProcess{ProcessInstance: types.ProcessInstance{Pid: 2, StartToken: &token}, Brand: "LocalProcess"}
	if state, err := role.State(ctx, process); err != nil || state != types.ProcessStateAlive {
		t.Fatalf("state=%s err=%v", state, err)
	}
	if err := role.Kill(ctx, process, "SIGTERM"); err != nil || signaled != "SIGTERM" {
		t.Fatalf("signal=%s err=%v", signaled, err)
	}
	alive = false
	if state, err := role.State(ctx, process); err != nil || state != types.ProcessStateDead {
		t.Fatalf("state=%s err=%v", state, err)
	}
	if err := role.Kill(ctx, process, "SIGTERM"); err == nil {
		t.Fatal("expected dead-process rejection")
	}
	if _, err := role.Running(ctx, 0); err != nil {
		t.Fatal(err)
	}
}

func TestPlacedShellPidPropagatesFailure(t *testing.T) {
	_, err := PlacedShellPid("handle", func(string) (int64, error) { return 0, errors.New("missing") })
	if err == nil {
		t.Fatal("expected foreground failure")
	}
}

var _ = os.Interrupt
