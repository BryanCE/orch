// Package testprobe supplies deterministic process probes for tests.
package testprobe

type Process struct{}

func (Process) IsAlive(int) bool              { return false }
func (Process) StartToken(int) (string, bool) { return "", false }
