//go:build linux || darwin

package backends

import (
	"os"
	"syscall"
)

func signalValue(signal string) os.Signal {
	switch signal {
	case "SIGTERM":
		return syscall.SIGTERM
	case "SIGINT":
		return syscall.SIGINT
	case "SIGKILL":
		return syscall.SIGKILL
	case "SIGQUIT":
		return syscall.SIGQUIT
	case "SIGHUP":
		return syscall.SIGHUP
	default:
		return syscall.Signal(0)
	}
}
