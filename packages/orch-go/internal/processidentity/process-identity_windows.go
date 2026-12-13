package processidentity

import "strconv"

// ProcessIsAlive reports whether Windows can find the process.
func ProcessIsAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	_, ok := readProcessField("powershell", "-NoProfile", "-NonInteractive", "-Command", "(Get-Process -Id "+strconv.Itoa(pid)+").Id")
	return ok
}
