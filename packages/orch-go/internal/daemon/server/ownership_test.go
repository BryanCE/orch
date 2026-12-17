package server_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/machine/machinetest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestAcquireExclusiveFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "lock")
	if err := os.WriteFile(file, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	calls := 0
	acquired, blocked, err := server.AcquireExclusiveFile(file, "new", func() (bool, error) {
		calls++
		return true, nil
	})
	if err != nil || !acquired || blocked || calls != 1 {
		t.Fatalf("acquired=%v blocked=%v calls=%d err=%v", acquired, blocked, calls, err)
	}
	content, err := os.ReadFile(file)
	if err != nil || string(content) != "new" {
		t.Fatalf("content=%q err=%v", content, err)
	}
}

func TestNewDaemonOwnerIsThisMachinesOwn(t *testing.T) {
	facts := machinetest.OS(t)
	owner := server.NewDaemonOwner(t.Context(), testprobe.Process{}, facts, facts.Start)
	if owner.Pid != int64(os.Getpid()) || owner.Executable == "" || owner.HostOS == "" {
		t.Fatalf("owner = %+v", owner)
	}
	if owner.Getenv == nil || owner.StartToken == nil || owner.Start == nil || owner.Exit == nil {
		t.Fatalf("a machine value is missing: %+v", owner)
	}
	if len(owner.Args) != len(os.Args)-1 || len(owner.Environment) != len(os.Environ()) {
		t.Fatalf("args %v environment %d", owner.Args, len(owner.Environment))
	}
}

// testBoot is the boot of an orchd that runs a code file in the test's temp dir.
func testBoot(t *testing.T) server.Boot {
	t.Helper()
	entrypoint := filepath.Join(t.TempDir(), "orchd")
	if err := os.WriteFile(entrypoint, []byte("daemon code"), 0o600); err != nil {
		t.Fatal(err)
	}
	boot, err := server.BootState(entrypoint, time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	return boot
}

// The lock states the boot: the file this orchd runs, its hash and its start time.
func TestAcquireDaemonLock(t *testing.T) {
	dir := types.OrchDir(t.TempDir())
	owner := server.DaemonOwner{
		Pid:        123,
		StartToken: func(context.Context, int) (string, bool) { return "start", true },
		LockHolderIsLive: func(context.Context, types.OrchDir) bool {
			return false
		},
	}
	boot := testBoot(t)
	acquired, err := owner.AcquireLock(t.Context(), dir, boot)
	if err != nil || !acquired {
		t.Fatalf("acquired=%v err=%v", acquired, err)
	}
	data, err := os.ReadFile(client.DaemonRuntimeFiles(dir).Lock)
	if err != nil {
		t.Fatal(err)
	}
	var record orchd.LockRecord
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatal(err)
	}
	want := orchd.LockRecord{Pid: owner.Pid, CodeHash: boot.CodeHash, Entrypoint: server.EntrypointOf(boot), StartedAt: "2025-01-02T03:04:05Z", StartToken: record.StartToken}
	if !reflect.DeepEqual(record, want) || record.StartToken != "start" {
		t.Fatalf("unexpected lock record: %+v", record)
	}
}

func TestAcquireDaemonLockOmitsUnknownStartToken(t *testing.T) {
	dir := types.OrchDir(t.TempDir())
	owner := server.DaemonOwner{
		Pid:              123,
		StartToken:       func(context.Context, int) (string, bool) { return "", false },
		LockHolderIsLive: func(context.Context, types.OrchDir) bool { return false },
	}
	acquired, err := owner.AcquireLock(t.Context(), dir, testBoot(t))
	if err != nil || !acquired {
		t.Fatalf("acquired=%v err=%v", acquired, err)
	}
	data, err := os.ReadFile(client.DaemonRuntimeFiles(dir).Lock)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if _, present := fields["startToken"]; present {
		t.Fatalf("the lock record has a startToken key when the OS reports none: %s", data)
	}
}

// writeReexecRegistration lays down the lock file and the registration a running daemon holds, and returns the
// discovery directory the registration lives in.
func writeReexecRegistration(t *testing.T, root string, dir types.OrchDir, token string) string {
	t.Helper()
	if err := os.MkdirAll(string(dir), 0o700); err != nil {
		t.Fatal(err)
	}
	runtimeFiles := client.DaemonRuntimeFiles(dir)
	if err := os.WriteFile(runtimeFiles.Lock, []byte("lock"), 0o600); err != nil {
		t.Fatal(err)
	}
	discovery := filepath.Join(root, "discovery")
	if err := os.MkdirAll(discovery, 0o700); err != nil {
		t.Fatal(err)
	}
	registration := orchd.DaemonRegistration{OrchDir: string(dir), OsSide: orchd.HostOsLinux, Pid: 123, StartToken: token, Socket: runtimeFiles.Socket, Token: runtimeFiles.Token, Port: runtimeFiles.Port}
	data, err := json.Marshal(registration)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(discovery, orchd.DaemonFilesRegistration), data, 0o600); err != nil {
		t.Fatal(err)
	}
	return discovery
}

// assertReexecCleared fails unless the lock file and the registration are both gone.
func assertReexecCleared(t *testing.T, lock string, registration string) {
	t.Helper()
	if _, err := os.Stat(lock); !os.IsNotExist(err) {
		t.Fatalf("lock still exists before start: %v", err)
	}
	if _, err := os.Stat(registration); !os.IsNotExist(err) {
		t.Fatalf("registration still exists before start: %v", err)
	}
}

func TestReexecSelfReleasesBeforeStartingAndExiting(t *testing.T) {
	root := t.TempDir()
	dir := types.OrchDir(filepath.Join(root, "orch"))
	token := "start"
	discovery := writeReexecRegistration(t, root, dir, token)
	lock := client.DaemonRuntimeFiles(dir).Lock
	var order []string
	owner := server.DaemonOwner{
		Getenv: func(key string) string {
			if key == "ORCH_DAEMON_DISCOVERY_DIR" {
				return discovery
			}
			return ""
		},
		HostOS: "linux", Pid: 123,
		StartToken:  func(context.Context, int) (string, bool) { return token, true },
		ProcessLive: func(context.Context, types.LocalProcess) bool { return true },
		Executable:  "/bin/orchd",
		Args:        []string{"--serve"},
		Environment: []string{"A=B"},
		Start: func(executable string, args []string, env []string) error {
			assertReexecCleared(t, lock, filepath.Join(discovery, orchd.DaemonFilesRegistration))
			if executable != "/bin/orchd" || !reflect.DeepEqual(args, []string{"--serve"}) || !reflect.DeepEqual(env, []string{"A=B"}) {
				t.Fatalf("start arguments: %q %v %v", executable, args, env)
			}
			order = append(order, "start")
			return nil
		},
		Exit: func(code int) {
			order = append(order, "exit")
			if code != 0 {
				t.Errorf("exit code %d", code)
			}
		},
	}
	if err := owner.ReexecSelf(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(order, []string{"start", "exit"}) {
		t.Fatalf("order %v", order)
	}
}
