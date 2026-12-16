package server_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

// bootFacts is what both orchds state about the file they run: that the boot names it, and its hash.
type bootFacts struct {
	NamesItsFile bool   `json:"namesItsFile"`
	CodeHash     string `json:"codeHash"`
}

func TestBootParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/boot.ts", dir)
	entrypoint := filepath.Join(dir, "orchd")
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "boot":
				boot, err := server.BootState(entrypoint, time.Now())
				parity.SameResult(t, call, bootFacts{NamesItsFile: server.EntrypointOf(boot) == entrypoint, CodeHash: boot.CodeHash}, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
