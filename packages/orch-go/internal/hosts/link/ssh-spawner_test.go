package link_test

import (
	"bufio"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"os"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// sshStandInEnv marks the test binary as the stand-in for ssh: TestMain does its work only then.
const sshStandInEnv = "ORCH_LINK_TEST_SSH_STAND_IN"

// TestMain runs the tests, or stands in for ssh when the link's spawner started this binary as one: it prints
// the last argument it was started with, the command ssh would send to the host.
func TestMain(m *testing.M) {
	if os.Getenv(sshStandInEnv) != "1" {
		os.Exit(m.Run())
	}
	fmt.Println(os.Args[len(os.Args)-1])
}

func TestSshSpawnerStartsTheSshCommandTheSettingsName(t *testing.T) {
	t.Setenv(sshStandInEnv, "1")
	links := types.OrchSettingsLinks{SSHCommand: os.Args[0], ConnectTimeoutS: 10, KeepaliveIntervalS: 15, KeepaliveCount: 3}
	serveArgs := []string{"host", "serve"}
	proc, err := link.SSHSpawner(logtest.Discard{})(types.OrchDir(t.TempDir()), types.HostSettings{Dest: "agent@example.test"}, links, serveArgs)
	if err != nil {
		t.Fatal(err)
	}
	sent, err := bufio.NewReader(proc.Stdout()).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if want := "orch " + strings.Join(serveArgs, " ") + "\n"; sent != want {
		t.Fatalf("ssh was started to send %q, want %q", sent, want)
	}
	if code := <-proc.Exited(); code == nil || *code != 0 {
		t.Fatalf("ssh exit code = %v", code)
	}
}
