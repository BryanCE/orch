package doctor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// The staleness check hashes the orchd binary a daemon start runs, the one the lock's code hash came
// from. Hashing the orch binary reads every fresh daemon as stale.
func TestOrchdStalenessHashesTheDaemonEntrypoint(t *testing.T) {
	dir := t.TempDir()
	entrypoint := filepath.Join(dir, "orchd.js")
	if err := os.WriteFile(entrypoint, []byte("daemon code"), 0o600); err != nil {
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
	record, err := json.Marshal(orchd.LockRecord{Pid: int64(os.Getpid()), CodeHash: hash, StartedAt: "2026-01-01T00:00:00.000Z"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(client.DaemonRuntimeFiles(orchDir).Lock, record, 0o600); err != nil {
		t.Fatal(err)
	}
	services := DoctorContext{
		Getenv: func(name string) string {
			if name == "ORCHD_ENTRYPOINT" {
				return entrypoint
			}
			return ""
		},
		Alive: func(int64) bool { return true },
	}
	got, err := checkOrchdStaleness(orchDir, services)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != types.CheckStatusOk || got.Detail != "orchd code is current ("+hash+")" {
		t.Fatalf("checkOrchdStaleness = %#v", got)
	}
}
