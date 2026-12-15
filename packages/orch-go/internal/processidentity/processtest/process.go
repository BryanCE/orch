// Package processtest holds process probes for tests.
package processtest

// Process reports no process as alive.
type Process struct{}

func (Process) IsAlive(int) bool              { return false }
func (Process) StartToken(int) (string, bool) { return "", false }
