package processidentity

import "syscall"

// ProcessIsAlive reports whether the OS says the process is alive.
func ProcessIsAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}
