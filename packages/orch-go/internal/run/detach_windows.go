//go:build windows

package run

import (
	"os/exec"
	"syscall"
)

// Detach makes command start in its own process group, so it outlives its parent's.
func Detach(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
}
