//go:build linux || darwin

package backends

import (
	"os"
	"os/exec"
	"syscall"
)

// ConfigureDetached makes command start in its own session when detached is set, so it outlives its parent's
// process group.
func ConfigureDetached(command *exec.Cmd, detached bool) {
	if detached {
		command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	}
}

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
