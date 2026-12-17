// Package machinetest gives tests the facts of the machine they run on.
package machinetest

import (
	"os"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/machine"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
)

// OS is the test machine's real environment, clock and host name.
func OS(t testing.TB) machine.Facts {
	t.Helper()
	return machine.Facts{Start: run.Start, Getenv: os.Getenv, Environ: os.Environ, Now: time.Now, Hostname: os.Hostname}
}
