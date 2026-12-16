package hosts_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"io"
	"os"
	"slices"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSshParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/hosts/ssh.ts") {
		switch call.Fn {
		case "remoteOrchCommand":
			got, err := hosts.RemoteOrchCommand(parity.Arg[orchd.Host](t, call, 0), parity.Arg[[]string](t, call, 1))
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		case "sshArgv":
			got, err := hosts.SshArgv(parity.Arg[types.OrchDir](t, call, 0), parity.Arg[orchd.Host](t, call, 1), parity.Arg[hosts.LinkSshSettings](t, call, 2), parity.Arg[[]string](t, call, 3))
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		case "authorizedKeysLine":
			got, err := hosts.AuthorizedKeysLine(parity.Arg[orchd.Host](t, call, 0), parity.Arg[string](t, call, 1), parity.Arg[orchd.HostId](t, call, 2))
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		case "LOGIN_SHELL_SLOT":
			parity.Same(t, call, hosts.LoginShellSlot)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

// fakeSshEnv marks the test binary as the stand-in for ssh: TestMain does its work only then.
const fakeSshEnv = "ORCH_HOSTS_TEST_FAKE_SSH"

// TestMain runs the tests, or stands in for ssh when SpawnRemoteOrch started this binary as one: it prints the
// arguments it was started with as one JSON line and then copies its standard input to its standard error.
func TestMain(m *testing.M) {
	if os.Getenv(fakeSshEnv) != "1" {
		os.Exit(m.Run())
	}
	if err := json.NewEncoder(os.Stdout).Encode(os.Args[1:]); err != nil {
		os.Exit(1)
	}
	if _, err := io.Copy(os.Stderr, os.Stdin); err != nil {
		os.Exit(1)
	}
}

func TestSpawnRemoteOrchStartsTheSshCommandWithItsPipesHeld(t *testing.T) {
	t.Setenv(fakeSshEnv, "1")
	orchDir, host := types.OrchDir("/tmp/orch"), orchd.Host{Dest: "agent@example.test"}
	links := hosts.LinkSshSettings{SshCommand: os.Args[0], ConnectTimeoutS: 10, KeepaliveIntervalS: 15, KeepaliveCount: 3}
	remote, err := hosts.SpawnRemoteOrch(orchDir, host, links, []string{"host", "serve"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(remote.Stdin, "sent\n"); err != nil {
		t.Fatal(err)
	}
	if err := remote.Stdin.Close(); err != nil {
		t.Fatal(err)
	}
	printed, err := io.ReadAll(remote.Stdout)
	if err != nil {
		t.Fatal(err)
	}
	echoed, err := io.ReadAll(remote.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	if err := remote.Command.Wait(); err != nil {
		t.Fatal(err)
	}
	var started []string
	if err := json.Unmarshal(printed, &started); err != nil {
		t.Fatalf("ssh printed %q: %v", printed, err)
	}
	want, err := hosts.SshArgv(orchDir, host, links, []string{"host", "serve"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(started, want) {
		t.Fatalf("ssh started with %#v, want %#v", started, want)
	}
	if string(echoed) != "sent\n" {
		t.Fatalf("ssh read %q on its standard input", echoed)
	}
}

func TestSpawnRemoteOrchRefusesAFarCommandThatIsNotPlainWords(t *testing.T) {
	links := hosts.LinkSshSettings{SshCommand: os.Args[0]}
	if _, err := hosts.SpawnRemoteOrch(types.OrchDir("/tmp/orch"), orchd.Host{Dest: "agent@example.test"}, links, []string{"host; rm"}); err == nil {
		t.Fatal("a far command with shell syntax started ssh")
	}
}
