package tui

import "syscall"

// The ioctls macOS reads and sets a terminal's attributes with, from <sys/ttycom.h>.
const (
	ioctlGetTermios = syscall.TIOCGETA
	ioctlSetTermios = syscall.TIOCSETA
)
