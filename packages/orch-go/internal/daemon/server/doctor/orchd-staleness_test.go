package doctor_test

import (
	"encoding/json"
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

func alive(int64) bool { return true }

// The lock names the file its hash is of. An orchd that runs that file unchanged is current, whichever
// CLI asks and whichever orchd that CLI would start itself.
func TestAnOrchdThatRunsItsFileUnchangedIsCurrent(t *testing.T) {
	t.Setenv("ORCHD_ENTRYPOINT", filepath.Join(t.TempDir(), "the-orchd-this-cli-starts"))
	orchDir, _, hash := lockedOrchDir(t, "daemon code")
	if got, err := doctor.CheckDaemonStaleness(orchDir, alive); err != nil || got.Status != types.CheckStatusOk || got.Detail != "orchd code is current ("+hash+")" {
		t.Fatalf("CheckDaemonStaleness = %#v, %v", got, err)
	}
	if skew, err := client.ReadDaemonCodeSkew(orchDir); err != nil || skew != nil {
		t.Fatalf("a current orchd has no skew: %#v, %v", skew, err)
	}
}

func TestAnOrchdWhoseFileChangedIsStale(t *testing.T) {
	orchDir, entrypoint, hash := lockedOrchDir(t, "daemon code")
	if err := os.WriteFile(entrypoint, []byte("rebuilt daemon code"), 0o600); err != nil {
		t.Fatal(err)
	}
	skew, err := client.ReadDaemonCodeSkew(orchDir)
	if err != nil || skew == nil || skew.DaemonHash != hash || skew.DiskHash == hash {
		t.Fatalf("a rebuilt file is a skew: %#v, %v", skew, err)
	}
	if got, err := doctor.CheckDaemonStaleness(orchDir, alive); err != nil || got.Status != types.CheckStatusWarn {
		t.Fatalf("CheckDaemonStaleness = %#v, %v", got, err)
	}
}

// A file the lock names that is gone is stale code: an install was removed under a running orchd.
func TestAnOrchdWhoseFileIsGoneIsStale(t *testing.T) {
	orchDir, entrypoint, hash := lockedOrchDir(t, "daemon code")
	if err := os.Remove(entrypoint); err != nil {
		t.Fatal(err)
	}
	skew, err := client.ReadDaemonCodeSkew(orchDir)
	if err != nil || skew == nil || skew.DaemonHash != hash || skew.DiskHash != "missing" {
		t.Fatalf("a removed file is a skew: %#v, %v", skew, err)
	}
}
