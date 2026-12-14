//go:build windows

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
		command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
	}
}

func signalValue(signal string) os.Signal {
	if signal == "SIGKILL" || signal == "SIGTERM" {
		return os.Kill
	}
	return os.Interrupt
}
