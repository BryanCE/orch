// Package shared contains helpers shared by the CLI and orchd.
package shared

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"strings"
)

// ForegroundProcesses describes an agent's shell and foreground processes.
type ForegroundProcesses struct {
	ShellPID      orchd.Optional[int] `json:"shellPid"`
	ForegroundPID orchd.Optional[int] `json:"foregroundPid"`
	Processes     []string            `json:"processes"`
}

func isShellProcess(name string) bool {
	switch name {
	case "sh", "bash", "dash", "zsh", "fish", "ksh", "mksh", "csh", "tcsh", "elvish", "xonsh", "nu", "pwsh", "powershell", "cmd":
		return true
	default:
		return false
	}
}

func processName(name string) string {
	parts := strings.FieldsFunc(name, func(r rune) bool { return r == '/' || r == '\\' })
	if len(parts) > 0 {
		name = parts[len(parts)-1]
	}
	name = strings.TrimLeft(name, "-")
	name = strings.ToLower(name)
	return strings.TrimSuffix(name, ".exe")
}

// AtShellPrompt is true while the agent's own shell owns the terminal.
func AtShellPrompt(foreground ForegroundProcesses) bool {
	if foreground.ShellPID.Set && foreground.ForegroundPID.Set {
		return foreground.ShellPID.Value == foreground.ForegroundPID.Value
	}
	if len(foreground.Processes) == 0 {
		return false
	}
	for _, name := range foreground.Processes {
		if !isShellProcess(processName(name)) {
			return false
		}
	}
	return true
}
