// Package shared contains helpers shared by the CLI and orchd.
package shared

import "strings"

// ForegroundProcesses describes an agent's shell and foreground processes.
type ForegroundProcesses struct {
	ShellPID      *int     `json:"shellPid"`
	ForegroundPID *int     `json:"foregroundPid"`
	Processes     []string `json:"processes"`
}

// noForeground is the empty foreground-process report.
var noForeground = ForegroundProcesses{Processes: []string{}}
var shellProcessNames = map[string]bool{"sh": true, "bash": true, "dash": true, "zsh": true, "fish": true, "ksh": true, "mksh": true, "csh": true, "tcsh": true, "elvish": true, "xonsh": true, "nu": true, "pwsh": true, "powershell": true, "cmd": true}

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
	if foreground.ShellPID != nil && foreground.ForegroundPID != nil {
		return *foreground.ShellPID == *foreground.ForegroundPID
	}
	if len(foreground.Processes) == 0 {
		return false
	}
	for _, name := range foreground.Processes {
		if !shellProcessNames[processName(name)] {
			return false
		}
	}
	return true
}
