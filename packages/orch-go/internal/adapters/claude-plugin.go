package adapters

import (
	"encoding/json"
	"path/filepath"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const ClaudePluginID = "orch@orch"
const ClaudeModFile = "hooks/register.js"

// ClaudeSettingsPath returns orch-owned Claude settings passed only to sessions orch launches.
func ClaudeSettingsPath(orchDir types.OrchDir) string {
	return filepath.Join(string(orchDir), "claude", "settings.json")
}

// ClaudeWorkerSettingsPath returns an install settings file with one launch's policy beside it, named for its digest.
func ClaudeWorkerSettingsPath(install, digest string) string {
	extension := filepath.Ext(install)
	base := strings.TrimSuffix(filepath.Base(install), extension)
	return filepath.Join(filepath.Dir(install), base+"."+digest+extension)
}

// ClaudePluginDir returns the directory `--plugin-dir` names.
func ClaudePluginDir(orchDir types.OrchDir) string {
	return filepath.Join(string(orchDir), "claude", "plugin")
}

// ClaudeMarketplaceDir returns the directory containing Claude's marketplace configuration.
func ClaudeMarketplaceDir(orchDir types.OrchDir) string {
	return filepath.Dir(ClaudePluginDir(orchDir))
}

// ClaudeMarketplaceFile returns the marketplace manifest path.
func ClaudeMarketplaceFile(orchDir types.OrchDir) string {
	return filepath.Join(ClaudeMarketplaceDir(orchDir), ".claude-plugin", "marketplace.json")
}

// ClaudeMarketplaceText returns the marketplace manifest text.
func ClaudeMarketplaceText() string {
	value := map[string]any{"name": "orch", "owner": map[string]string{"name": "orch"}, "plugins": []any{map[string]string{"name": "orch", "source": "./plugin"}}}
	data, _ := json.MarshalIndent(value, "", "  ")
	return string(data) + "\n"
}

// ClaudeUserSettingsPath returns Claude's user settings path.
func ClaudeUserSettingsPath(getenv func(string) string) string {
	return shared.ExpandHome(getenv, "~/.claude/settings.json")
}

// WithLeadPlugin enables orch's plugin while preserving valid existing marketplace and plugin objects.
func WithLeadPlugin(userSettings map[string]any, orchDir types.OrchDir) map[string]any {
	out := make(map[string]any, len(userSettings)+2)
	for key, value := range userSettings {
		out[key] = value
	}
	marketplaces, ok := userSettings["extraKnownMarketplaces"].(map[string]any)
	if !ok {
		marketplaces = map[string]any{}
	}
	plugins, ok := userSettings["enabledPlugins"].(map[string]any)
	if !ok {
		plugins = map[string]any{}
	}
	newMarketplaces := make(map[string]any, len(marketplaces)+1)
	for k, v := range marketplaces {
		newMarketplaces[k] = v
	}
	newPlugins := make(map[string]any, len(plugins)+1)
	for k, v := range plugins {
		newPlugins[k] = v
	}
	newMarketplaces["orch"] = map[string]any{"source": map[string]any{"source": "directory", "path": ClaudeMarketplaceDir(orchDir)}}
	newPlugins[ClaudePluginID] = true
	out["extraKnownMarketplaces"], out["enabledPlugins"] = newMarketplaces, newPlugins
	return out
}

// ClaudeModBundlePath returns the built mod inside a package root.
func ClaudeModBundlePath(root string) string {
	return filepath.Join(root, "dist", "extensions", "claude-mod.js")
}

// ClaudePluginFiles returns Claude's plugin files, with paths relative to the plugin directory.
func ClaudePluginFiles(orchDir types.OrchDir, settings types.OrchSettings, version, mod string) map[string]string {
	runtime := client.DaemonRuntimeFiles(orchDir)
	userConfig := map[string]any{
		"socket":             map[string]any{"type": "string", "title": "Daemon socket", "description": "The socket used to reach orchd.", "default": runtime.Socket},
		"port_file":          map[string]any{"type": "string", "title": "Daemon port file", "description": "The file holding orchd's loopback port.", "default": runtime.Port},
		"token_file":         map[string]any{"type": "string", "title": "Daemon token file", "description": "The file holding orchd's loopback token.", "default": runtime.Token},
		"retry_ms":           map[string]any{"type": "number", "title": "Reconnect delay", "description": "Milliseconds between attempts to reconnect to orchd.", "default": settings.Daemon.BridgeReconnectMS},
		"report_timeout_ms":  map[string]any{"type": "number", "title": "Report timeout", "description": "Milliseconds to wait for orchd to accept a report.", "default": settings.Daemon.ReportTimeoutMS},
		"request_timeout_ms": map[string]any{"type": "number", "title": "Request timeout", "description": "Milliseconds to wait for orchd to answer a request.", "default": settings.Daemon.RequestTimeoutMS},
		"event_batch_ms":     map[string]any{"type": "number", "title": "Event batch delay", "description": "Milliseconds the session's events gather before one report carries them to orchd.", "default": settings.Daemon.HarnessEventBatchMS},
		"event_chars":        map[string]any{"type": "number", "title": "Event summary length", "description": "Characters of one event's summary sent to orchd.", "default": settings.Daemon.HarnessEventChars},
	}
	manifest := map[string]any{"name": "orch", "version": version, "description": "Reports this session to orch and applies what orch delivers", "userConfig": userConfig}
	hooks := map[string]any{"description": "orch's hooks module", "modules": []string{"./register.js"}}
	return map[string]string{".claude-plugin/plugin.json": jsonText(manifest), "hooks/hooks.json": jsonText(hooks), ClaudeModFile: mod}
}

func jsonText(value any) string {
	data, _ := json.MarshalIndent(value, "", "  ")
	return string(data) + "\n"
}
