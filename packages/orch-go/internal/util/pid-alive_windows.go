package util

import "syscall"

// processQueryLimitedInformation is the access right that reads a process's exit code.
const processQueryLimitedInformation = 0x1000

// stillActive is the exit code Windows reports for a process that has not exited.
const stillActive = 259

// PIDAlive reports whether the process exists and has not exited.
func PIDAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	handle, err := syscall.OpenProcess(processQueryLimitedInformation, false, uint32(pid))
	if err != nil {
		return false
	}
	var code uint32
	alive := syscall.GetExitCodeProcess(handle, &code) == nil && code == stillActive
	if err := syscall.CloseHandle(handle); err != nil {
		return false
	}
	return alive
}
