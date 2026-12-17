package hosts_test

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"slices"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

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
	remote, err := hosts.SpawnRemoteOrch(exec.CommandContext, orchDir, host, links, []string{"host", "serve"})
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
	if _, err := hosts.SpawnRemoteOrch(func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, name, args...)
	}, types.OrchDir("/tmp/orch"), orchd.Host{Dest: "agent@example.test"}, links, []string{"host; rm"}); err == nil {
		t.Fatal("a far command with shell syntax started ssh")
	}
}
