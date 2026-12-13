package hosts

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSshParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/hosts/ssh.ts") {
		switch call.Fn {
		case "remoteOrchCommand":
			got, err := RemoteOrchCommand(parity.Arg[HostSettings](t, call, 0), parity.Arg[[]string](t, call, 1))
			if err != nil {
				parity.Same(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		case "sshArgv":
			got, err := SshArgv(parity.Arg[types.OrchDir](t, call, 0), parity.Arg[HostSettings](t, call, 1), parity.Arg[LinkSshSettings](t, call, 2), parity.Arg[[]string](t, call, 3))
			if err != nil {
				parity.Same(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		case "authorizedKeysLine":
			got, err := AuthorizedKeysLine(parity.Arg[HostSettings](t, call, 0), parity.Arg[string](t, call, 1), parity.Arg[types.HostId](t, call, 2))
			if err != nil {
				parity.Same(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		case "LOGIN_SHELL_SLOT":
			parity.Same(t, call, LoginShellSlot)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

func TestSpawnRemoteOrchRecordsCommand(t *testing.T) {
	recorder := &run.Recorder{}
	links := LinkSshSettings{SshCommand: "ssh", ConnectTimeoutS: 10, KeepaliveIntervalS: 15, KeepaliveCount: 3}
	_, err := SpawnRemoteOrch(context.Background(), types.OrchDir("/tmp/orch"), HostSettings{Dest: "agent@example.test"}, links, []string{"host", "status"}, recorder.Run)
	if err != nil {
		t.Fatal(err)
	}
	if len(recorder.Calls) != 1 || recorder.Calls[0].Name != "ssh" {
		t.Fatalf("commands = %#v", recorder.Calls)
	}
	want, err := SshArgv(types.OrchDir("/tmp/orch"), HostSettings{Dest: "agent@example.test"}, links, []string{"host", "status"})
	if err != nil {
		t.Fatal(err)
	}
	if len(recorder.Calls[0].Args) != len(want) {
		t.Fatalf("args = %#v, want %#v", recorder.Calls[0].Args, want)
	}
	for i := range want {
		if recorder.Calls[0].Args[i] != want[i] {
			t.Fatalf("args = %#v, want %#v", recorder.Calls[0].Args, want)
		}
	}
}
