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
	userConfig := pluginUserConfig{
		Socket:           pluginOption{"string", "Daemon socket", "The socket used to reach orchd.", runtime.Socket},
		PortFile:         pluginOption{"string", "Daemon port file", "The file holding orchd's loopback port.", runtime.Port},
		TokenFile:        pluginOption{"string", "Daemon token file", "The file holding orchd's loopback token.", runtime.Token},
		RetryMS:          pluginOption{"number", "Reconnect delay", "Milliseconds between attempts to reconnect to orchd.", settings.Daemon.BridgeReconnectMS},
		ReportTimeoutMS:  pluginOption{"number", "Report timeout", "Milliseconds to wait for orchd to accept a report.", settings.Daemon.ReportTimeoutMS},
		RequestTimeoutMS: pluginOption{"number", "Request timeout", "Milliseconds to wait for orchd to answer a request.", settings.Daemon.RequestTimeoutMS},
		EventBatchMS:     pluginOption{"number", "Event batch delay", "Milliseconds the session's events gather before one report carries them to orchd.", settings.Daemon.HarnessEventBatchMS},
		EventChars:       pluginOption{"number", "Event summary length", "Characters of one event's summary sent to orchd.", settings.Daemon.HarnessEventChars},
		ReportTextChars:  pluginOption{"number", "Report text length", "Characters of a report's text or a question sent to orchd.", settings.Daemon.ReportTextChars},
	}
	manifest := pluginManifest{Name: "orch", Version: version, Description: "Reports this session to orch and applies what orch delivers", UserConfig: userConfig}
	hooks := map[string]any{"description": "orch's hooks module", "modules": []string{"./register.js"}}
	return map[string]string{".claude-plugin/plugin.json": jsonText(manifest), "hooks/hooks.json": jsonText(hooks), ClaudeModFile: mod}
}

// pluginOption is one userConfig entry, its keys in the order the TypeScript writes them.
type pluginOption struct {
	Type        string `json:"type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Default     any    `json:"default"`
}

// pluginUserConfig holds the userConfig entries in the order the TypeScript writes them.
type pluginUserConfig struct {
	Socket           pluginOption `json:"socket"`
	PortFile         pluginOption `json:"port_file"`
	TokenFile        pluginOption `json:"token_file"`
	RetryMS          pluginOption `json:"retry_ms"`
	ReportTimeoutMS  pluginOption `json:"report_timeout_ms"`
	RequestTimeoutMS pluginOption `json:"request_timeout_ms"`
	EventBatchMS     pluginOption `json:"event_batch_ms"`
	EventChars       pluginOption `json:"event_chars"`
	ReportTextChars  pluginOption `json:"report_text_chars"`
}

// pluginManifest is plugin.json, its keys in the order the TypeScript writes them.
type pluginManifest struct {
	Name        string           `json:"name"`
	Version     string           `json:"version"`
	Description string           `json:"description"`
	UserConfig  pluginUserConfig `json:"userConfig"`
}

func jsonText(value any) string {
	data, _ := json.MarshalIndent(value, "", "  ")
	return string(data) + "\n"
}
