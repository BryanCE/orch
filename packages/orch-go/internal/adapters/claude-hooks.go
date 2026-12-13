package adapters

import (
	"path/filepath"

	"github.com/BryanCE/orch/packages/orch-go/internal/runtimes"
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

// ClaudeHooksSettingsPath returns the settings file a hooks launch reads.
func ClaudeHooksSettingsPath(orchDir types.OrchDir) string {
	return filepath.Join(string(orchDir), "claude", "settings.hooks.json")
}

// ClaudeHookShimPath returns the built hook shim inside a package root.
func ClaudeHookShimPath(root string) string {
	return filepath.Join(root, "dist", "scripts", "claude-hooks.js")
}

// ClaudeHookCommand builds the exact settings.json command for one orch Claude hook event.
func ClaudeHookCommand(getenv func(string) string, shim string, event string, runtime runtimes.OrchRuntime, orchDir types.OrchDir) string {
	transcriptRoot := util.ToolDir(getenv, "CLAUDE_CONFIG_DIR", ".claude")
	argv := runtimes.RuntimeArgv(runtime, shim, []string{event}, types.ShimScope{OrchDir: orchDir, ReadOnly: []string{transcriptRoot}})
	return util.ShellLine(argv)
}
