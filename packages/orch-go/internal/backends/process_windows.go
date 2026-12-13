//go:build windows

package backends

import (
	"os"
	"os/exec"
	"syscall"
)

func configureDetached(command *exec.Cmd, detached bool) {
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
