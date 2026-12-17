package doctor_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// lockedOrchDir is an orch dir whose lock says a live orchd runs the code file, with the hash the file
// had when the lock was written.
func lockedOrchDir(t *testing.T, code string) (types.OrchDir, string, string) {
	t.Helper()
	dir := t.TempDir()
	entrypoint := filepath.Join(dir, "orchd-of-either-language")
	if err := os.WriteFile(entrypoint, []byte(code), 0o600); err != nil {
		t.Fatal(err)
	}
	hash, err := client.ComputeCodeHash(entrypoint)
	if err != nil {
		t.Fatal(err)
	}
	orchDir := types.OrchDir(filepath.Join(dir, "orch"))
	if err := os.MkdirAll(string(orchDir), 0o700); err != nil {
		t.Fatal(err)
	}
	record, err := json.Marshal(orchd.LockRecord{Pid: int64(os.Getpid()), CodeHash: hash, Entrypoint: entrypoint, StartedAt: "2026-01-01T00:00:00.000Z"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(client.DaemonRuntimeFiles(orchDir).Lock, record, 0o600); err != nil {
		t.Fatal(err)
	}
	return orchDir, entrypoint, hash
}

// The lock names the file its hash is of. An orchd that runs that file unchanged is current, whichever
// CLI asks and whichever orchd that CLI would start itself.
func TestAnOrchdThatRunsItsFileUnchangedIsCurrent(t *testing.T) {
	t.Setenv("ORCHD_ENTRYPOINT", filepath.Join(t.TempDir(), "the-orchd-this-cli-starts"))
	orchDir, _, hash := lockedOrchDir(t, "daemon code")
	if got, err := doctor.CheckDaemonStaleness(t.Context(), orchDir); err != nil || got.Status != types.CheckStatusOk || got.Detail != "orchd code is current ("+hash+")" {
		t.Fatalf("CheckDaemonStaleness = %#v, %v", got, err)
	}
	if code, err := client.ReadDaemonCode(t.Context(), orchDir); err != nil || code.State() != client.DaemonCodeCurrent || code.Running() != hash {
		t.Fatalf("a current orchd runs the code its file holds: %#v, %v", code, err)
	}
}

func TestAnOrchdWhoseFileChangedIsStale(t *testing.T) {
	orchDir, entrypoint, hash := lockedOrchDir(t, "daemon code")
	if err := os.WriteFile(entrypoint, []byte("rebuilt daemon code"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, err := client.ReadDaemonCode(t.Context(), orchDir)
	if err != nil || code.State() != client.DaemonCodeStale || code.Running() != hash || code.Disk() == hash {
		t.Fatalf("a rebuilt file is stale code: %#v, %v", code, err)
	}
	if got, err := doctor.CheckDaemonStaleness(t.Context(), orchDir); err != nil || got.Status != types.CheckStatusWarn {
		t.Fatalf("CheckDaemonStaleness = %#v, %v", got, err)
	}
}

// A file the lock names that is gone has no hash to compare: the read fails, naming the file and the fix.
func TestAnOrchdWhoseFileIsGoneIsAnError(t *testing.T) {
	orchDir, entrypoint, _ := lockedOrchDir(t, "daemon code")
	if err := os.Remove(entrypoint); err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("orchd (pid %d) runs %s, which is gone; fix: orch daemon reload", os.Getpid(), entrypoint)
	if _, err := client.ReadDaemonCode(t.Context(), orchDir); err == nil || err.Error() != want {
		t.Fatalf("ReadDaemonCode error = %v, want %q", err, want)
	}
	if _, err := doctor.CheckDaemonStaleness(t.Context(), orchDir); err == nil || err.Error() != want {
		t.Fatalf("CheckDaemonStaleness error = %v, want %q", err, want)
	}
}
