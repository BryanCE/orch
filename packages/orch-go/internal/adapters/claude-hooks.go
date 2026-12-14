package adapters

import (
	"path/filepath"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// eachClaudeHookEvent visits every Claude hook event orch registers its shim under, and stops at the first error.
func eachClaudeHookEvent(visit func(event string) error) error {
	for _, event := range []string{"SessionStart", "UserPromptSubmit", "Stop", "StopFailure", "Notification", "PreToolUse"} {
		if err := visit(event); err != nil {
			return err
		}
	}
	return nil
}

// claudeHookMatcher is the match an event's shim runs on; an event with none runs on every occurrence.
func claudeHookMatcher(event string) (string, bool) {
	switch event {
	case "PreToolUse":
		return "Bash|PowerShell|Edit|Write", true
	case "Notification":
		return "permission_prompt|elicitation_dialog|elicitation_url_dialog", true
	}
	return "", false
}

// ClaudeHooksSettingsPath returns the settings file a hooks launch reads.
func ClaudeHooksSettingsPath(orchDir types.OrchDir) string {
	return filepath.Join(string(orchDir), "claude", "settings.hooks.json")
}

// ClaudeHookCommand builds the exact settings.json command for one orch Claude hook event: the hook binary
// followed by the event name.
func ClaudeHookCommand(event string) (string, error) {
	binary, err := util.Sibling(util.BinaryClaudeHook)
	if err != nil {
		return "", err
	}
	return util.ShellLine([]string{binary, event}), nil
}
