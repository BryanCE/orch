//go:build linux || darwin

package util

import (
	"os"
	"syscall"
	"unsafe"
)

// Winsize is the kernel's terminal size record.
type Winsize struct {
	Rows, Cols uint16
	_, _       uint16 // the pixel size, which the kernel fills and orch never reads
}

// Ioctl makes the ioctl system call on the descriptor fd with the request and argument given, and
// returns the errno as an error when the call fails.
func Ioctl(fd, request, argument uintptr) error {
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, request, argument); errno != 0 {
		return errno
	}
	return nil
}

// IsTerminal reports whether a file is a terminal. A character device is not enough: /dev/null is one, so
// the terminal-size call must also answer.
func IsTerminal(file *os.File) bool {
	if file == nil {
		return false
	}
	info, err := file.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	var size Winsize
	return Ioctl(file.Fd(), syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&size))) == nil
}
