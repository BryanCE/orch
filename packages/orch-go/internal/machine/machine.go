// Package machine is what one process reads from the machine it runs on. A cmd/ main builds the
// Facts once from the os and time packages, and everything below receives the one part it reads.
package machine

import "time"

// Facts is the environment, clock and host name of the running process.
type Facts struct {
	Getenv   func(string) string
	Environ  func() []string
	Now      func() time.Time
	Hostname func() (string, error)
}
