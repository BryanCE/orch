package backends_test

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestProcessParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/backends/process.ts") {
		switch call.Fn {
		case "placedShellPid":
			pid, err := backends.PlacedShellPid(struct{}{}, func(struct{}) (int64, error) { return 42, nil })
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
	if !backends.IsOwnProcess(int64(os.Getpid())) {
		t.Fatal("current process must be own")
	}
	if err := backends.SignalOtherProcess(types.LocalProcess{ProcessInstance: types.ProcessInstance{Pid: int64(os.Getpid())}}, "SIGTERM", backends.SignalOsProcess); err == nil {
		t.Fatal("expected own-process signal rejection")
	}
}

// fakeOS is an operating system whose answers the test sets.
type fakeOS struct {
	alive    *bool
	token    *string
	spawned  types.StartedProcess
	signaled *string
}

func (f fakeOS) IsAlive(int64) bool { return *f.alive }
func (f fakeOS) StartToken(int64) orchd.Optional[string] {
	return orchd.Some(*f.token)
}
func (f fakeOS) Spawn(types.StartRequest) (types.StartedProcess, error) {
	return f.spawned, nil
}
func (f fakeOS) Signal(_ types.LocalProcess, signal string) error { *f.signaled = signal; return nil }

func TestLocalProcessRoleUsesInjectedDependencies(t *testing.T) {
	alive := true
	token := "one"
	spawned := types.StartedProcess{LocalProcess: types.LocalProcess{ProcessInstance: types.ProcessInstance{Pid: 3}}, StartToken: token}
	var signaled string
	role := backends.NewLocalProcessRole(func(handle int) orchd.Optional[int64] { return orchd.Some(int64(handle)) }, fakeOS{
		alive: &alive, token: &token, spawned: spawned, signaled: &signaled,
	})
	ctx := context.Background()
	started, err := role.Start(ctx, types.StartRequest{Argv: []string{"fake"}})
	if err != nil || started.StartToken != token {
		t.Fatalf("start=%#v err=%v", started, err)
	}
	process := types.LocalProcess{ProcessInstance: types.ProcessInstance{Pid: 2, StartToken: orchd.Some(token)}}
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
	_, err := backends.PlacedShellPid("handle", func(string) (int64, error) { return 0, errors.New("missing") })
	if err == nil {
		t.Fatal("expected foreground failure")
	}
}

var _ = os.Interrupt
