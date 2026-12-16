package util

import (
	"os"
	"syscall"
)

// IsTerminal reports whether a file is a console. A character device is not enough: NUL is one, so the
// console itself must answer.
func IsTerminal(file *os.File) bool {
	if file == nil {
		return false
	}
	var mode uint32
	return syscall.GetConsoleMode(syscall.Handle(file.Fd()), &mode) == nil
}
