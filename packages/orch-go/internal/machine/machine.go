// Package machine is what one process reads from the machine it runs on. A cmd/ main builds the
// Facts once from the os and time packages, and everything below receives the one part it reads.
package machine

import (
	"context"
	"os"
	"os/exec"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/run"
)

// Facts is the environment, clock and host name of the running process.
type Facts struct {
	Start    func(context.Context, string, ...string) *exec.Cmd
	Getenv   func(string) string
	Environ  func() []string
	Now      func() time.Time
	Hostname func() (string, error)
}

// FromOS builds the process's machine facts once at its root.
func FromOS() Facts {
	return Facts{Start: run.Start, Getenv: os.Getenv, Environ: os.Environ, Now: time.Now, Hostname: os.Hostname}
}
