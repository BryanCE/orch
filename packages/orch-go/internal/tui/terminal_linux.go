package tui

import "syscall"

// The ioctls Linux reads and sets a terminal's attributes with, from <asm-generic/ioctls.h>.
const (
	ioctlGetTermios = syscall.TCGETS
	ioctlSetTermios = syscall.TCSETS
)
