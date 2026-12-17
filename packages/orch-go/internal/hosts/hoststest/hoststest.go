// Package hoststest gives tests the host of the machine they run on.
package hoststest

import (
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
)

// Here is the test machine's host, read from its own environment and processes.
func Here(t testing.TB) hosts.Here {
	t.Helper()
	return hosts.Remember(t.Context(), os.Getenv, os.Hostname, run.Exec)
}
