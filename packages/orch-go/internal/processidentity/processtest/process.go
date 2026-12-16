// Package processtest holds process probes for tests.
package processtest

import "context"

// Process reports no process as alive.
type Process struct{}

func (Process) IsAlive(int) bool                               { return false }
func (Process) StartToken(context.Context, int) (string, bool) { return "", false }
