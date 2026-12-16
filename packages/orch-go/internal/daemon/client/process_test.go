package client_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func TestReadDaemonLockChecksEveryField(t *testing.T) {
	// %[1]d is this process's pid, which is alive, so only the fields decide.
	for _, test := range []struct {
		name string
		body string
		ok   bool
	}{
		{"valid without a start token", `{"pid":%[1]d,"codeHash":"abc","entrypoint":"/orchd","startedAt":"2026-01-01T00:00:00.000Z"}`, true},
		{"start token that is another instance", `{"pid":%[1]d,"codeHash":"abc","entrypoint":"/orchd","startedAt":"2026-01-01T00:00:00.000Z","startToken":"not-this-process"}`, false},
		{"missing codeHash", `{"pid":%[1]d,"entrypoint":"/orchd","startedAt":"2026-01-01T00:00:00.000Z"}`, false},
		{"startedAt that is not a string", `{"pid":%[1]d,"codeHash":"abc","entrypoint":"/orchd","startedAt":5}`, false},
		{"start token that is null", `{"pid":%[1]d,"codeHash":"abc","entrypoint":"/orchd","startedAt":"2026-01-01T00:00:00.000Z","startToken":null}`, false},
		{"missing entrypoint", `{"pid":%[1]d,"codeHash":"abc","startedAt":"2026-01-01T00:00:00.000Z"}`, false},
		{"pid zero", `{"pid":0,"codeHash":"abc","entrypoint":"/orchd","startedAt":"2026-01-01T00:00:00.000Z"}`, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := types.OrchDir(t.TempDir())
			if err := os.WriteFile(client.DaemonRuntimeFiles(dir).Lock, []byte(fmt.Sprintf(test.body, os.Getpid())+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if got := client.ReadDaemonLock(t.Context(), dir) != nil; got != test.ok {
				t.Fatalf("ReadDaemonLock accepted the lock = %v, want %v", got, test.ok)
			}
		})
	}
}

func TestLockHolderIsLive(t *testing.T) {
	for _, test := range []struct {
		name string
		body string
		want bool
	}{
		{"live pid without a start token", `{"pid":%[1]d,"codeHash":"abc","entrypoint":"/orchd","startedAt":"2026-01-01T00:00:00.000Z"}`, true},
		{"live pid with another instance's start token", `{"pid":%[1]d,"codeHash":"abc","entrypoint":"/orchd","startedAt":"2026-01-01T00:00:00.000Z","startToken":"not-this-process"}`, false},
		{"dead pid", `{"pid":999999999,"codeHash":"abc","entrypoint":"/orchd","startedAt":"2026-01-01T00:00:00.000Z"}`, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := types.OrchDir(t.TempDir())
			if err := os.WriteFile(client.DaemonRuntimeFiles(dir).Lock, []byte(fmt.Sprintf(test.body, os.Getpid())+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if got := client.LockHolderIsLive(t.Context(), dir); got != test.want {
				t.Fatalf("LockHolderIsLive = %v, want %v", got, test.want)
			}
		})
	}
}

func TestReadDaemonRegistrationChecksEveryField(t *testing.T) {
	for _, test := range []struct {
		name string
		body string
		ok   bool
	}{
		{"valid", `{"orchDir":"/tmp/store","pid":42,"startToken":"start","osSide":"linux","socket":"/tmp/orch.sock","token":"secret","port":"1234"}`, true},
		{"pid zero", `{"orchDir":"/tmp/store","pid":0,"startToken":"start","osSide":"linux","socket":"/tmp/orch.sock","token":"secret","port":"1234"}`, false},
		{"pid above the safe integer range", `{"orchDir":"/tmp/store","pid":9007199254740992,"startToken":"start","osSide":"linux","socket":"/tmp/orch.sock","token":"secret","port":"1234"}`, false},
		{"empty port", `{"orchDir":"/tmp/store","pid":42,"startToken":"start","osSide":"linux","socket":"/tmp/orch.sock","token":"secret","port":""}`, false},
		{"unknown os side", `{"orchDir":"/tmp/store","pid":42,"startToken":"start","osSide":"bsd","socket":"/tmp/orch.sock","token":"secret","port":"1234"}`, false},
		{"missing token", `{"orchDir":"/tmp/store","pid":42,"startToken":"start","osSide":"linux","socket":"/tmp/orch.sock","port":"1234"}`, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, orchd.DaemonFilesRegistration), []byte(test.body+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			getenv := func(name string) string {
				if name == "ORCH_DAEMON_DISCOVERY_DIR" {
					return dir
				}
				return ""
			}
			if got := client.ReadDaemonRegistration(getenv, "linux", "", "") != nil; got != test.ok {
				t.Fatalf("ReadDaemonRegistration accepted the registration = %v, want %v", got, test.ok)
			}
		})
	}
}

func TestDaemonEntrypointHonorsOverride(t *testing.T) {
	getenv := func(key string) string {
		if key == "ORCHD_ENTRYPOINT" {
			return "/custom/orchd"
		}
		return ""
	}
	got, err := client.DaemonEntrypoint(getenv)
	if err != nil || got != "/custom/orchd" {
		t.Fatalf("DaemonEntrypoint = %q, err = %v, want /custom/orchd", got, err)
	}
}

func TestDaemonEntrypointFallsBackToTheSibling(t *testing.T) {
	dir := t.TempDir()
	restore := util.RunAs(filepath.Join(dir, string(util.BinaryOrch)))
	t.Cleanup(restore)
	getenv := func(string) string { return "" }
	got, err := client.DaemonEntrypoint(getenv)
	if want := filepath.Join(dir, string(util.BinaryOrchd)); err != nil || got != want {
		t.Fatalf("DaemonEntrypoint = %q, err = %v, want %q", got, err, want)
	}
}
