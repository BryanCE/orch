package processidentity

import "syscall"

// ProcessIsAlive reports whether the OS says the process is alive, excluding Linux zombies.
func ProcessIsAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	if err := syscall.Kill(pid, 0); err != nil && err != syscall.EPERM {
		return false
	}
	fields, ok := LinuxStatFields(pid)
	return !ok || len(fields) == 0 || fields[0] != "Z"
}
