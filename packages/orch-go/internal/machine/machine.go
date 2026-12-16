// Package machine is what one process reads from the machine it runs on. A cmd/ main builds it once
// with FromOS, and everything below receives the one part it reads.
package machine

import (
	"os"
	"time"
)

// Facts is the environment, clock and host name of the running process.
type Facts struct {
	Getenv   func(string) string
	Environ  func() []string
	Now      func() time.Time
	Hostname func() (string, error)
}

// FromOS is the facts of the real machine. Only a cmd/ main calls it.
func FromOS() Facts {
	return Facts{Getenv: os.Getenv, Environ: os.Environ, Now: time.Now, Hostname: os.Hostname}
}
