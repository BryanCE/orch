package adapters

import (
	"path/filepath"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// ClaudeHookEvents is every Claude hook event orch registers its shim under.
var ClaudeHookEvents = []string{"SessionStart", "UserPromptSubmit", "Stop", "StopFailure", "Notification", "PreToolUse"}

// ClaudeHookMatchers are the events whose shim runs only on a match.
var ClaudeHookMatchers = map[string]string{
	"PreToolUse":   "Bash|PowerShell|Edit|Write",
	"Notification": "permission_prompt|elicitation_dialog|elicitation_url_dialog",
}

// siblingBinary finds a Go binary beside the running executable. It is a variable so a test can name the
// binary a Go test process cannot find beside itself.
var siblingBinary = util.Sibling

// ClaudeHooksSettingsPath returns the settings file a hooks launch reads.
func ClaudeHooksSettingsPath(orchDir types.OrchDir) string {
	return filepath.Join(string(orchDir), "claude", "settings.hooks.json")
}

// ClaudeHookShimPath returns the path of the Claude hook command, orch-claude-hook, beside the running executable.
func ClaudeHookShimPath() (string, error) {
	return siblingBinary(util.BinaryClaudeHook)
}

// ClaudeHookCommand builds the exact settings.json command for one orch Claude hook event: the hook binary
// followed by the event name.
func ClaudeHookCommand(event string) (string, error) {
	binary, err := ClaudeHookShimPath()
	if err != nil {
		return "", err
	}
	return util.ShellLine([]string{binary, event}), nil
}
