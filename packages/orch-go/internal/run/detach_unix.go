//go:build linux || darwin

package run

import (
	"os/exec"
	"syscall"
)

// Detach makes command start in its own session, so it outlives its parent's process group.
func Detach(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}
