//go:build !windows

package util

import "syscall"

// PIDAlive reports whether the process exists and has not exited. A zombie has exited: it keeps its
// pid until its parent reaps it.
func PIDAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	if err := syscall.Kill(pid, 0); err != nil {
		// EPERM means the process exists but belongs to another user.
		return err == syscall.EPERM
	}
	fields, ok := LinuxStatFields(pid)
	return !ok || len(fields) == 0 || fields[0] != "Z"
}
