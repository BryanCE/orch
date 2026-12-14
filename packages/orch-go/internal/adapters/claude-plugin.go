package adapters

import (
	"encoding/json"
	"maps"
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

type marketplaceEntry struct {
	Name string `json:"name"`
}

type marketplacePlugin struct {
	Name   string `json:"name"`
	Source string `json:"source"`
}

type marketplaceManifest struct {
	Name    string              `json:"name"`
	Owner   marketplaceEntry    `json:"owner"`
	Plugins []marketplacePlugin `json:"plugins"`
}

// ClaudeMarketplaceText returns the marketplace manifest text.
func ClaudeMarketplaceText() string {
	return jsonText(marketplaceManifest{Name: "orch", Owner: marketplaceEntry{Name: "orch"}, Plugins: []marketplacePlugin{{Name: "orch", Source: "./plugin"}}})
}

// ClaudeUserSettingsPath returns Claude's user settings path.
func ClaudeUserSettingsPath(getenv func(string) string) string {
	return shared.ExpandHome(getenv, "~/.claude/settings.json")
}

// UserSettings is Claude's user settings file: orch reads two keys and every other key passes through as written.
type UserSettings map[string]json.RawMessage

type directoryMarketplace struct {
	Source struct {
		Source string `json:"source"`
		Path   string `json:"path"`
	} `json:"source"`
}

func objectAt(settings UserSettings, key string) map[string]json.RawMessage {
	entries, err := decodeLoose[map[string]json.RawMessage](settings[key])
	if err != nil || entries == nil {
		return map[string]json.RawMessage{}
	}
	return entries
}

func rawJSON[T directoryMarketplace | bool | string | int64 | map[string]json.RawMessage](value T) json.RawMessage {
	encoded, _ := json.Marshal(value) // a struct, bool or string always marshals
	return encoded
}

// WithLeadPlugin enables orch's plugin while preserving valid existing marketplace and plugin objects.
func WithLeadPlugin(userSettings UserSettings, orchDir types.OrchDir) UserSettings {
	out := maps.Clone(userSettings)
	if out == nil {
		out = UserSettings{}
	}
	marketplaces, plugins := objectAt(userSettings, "extraKnownMarketplaces"), objectAt(userSettings, "enabledPlugins")
	var marketplace directoryMarketplace
	marketplace.Source.Source, marketplace.Source.Path = "directory", ClaudeMarketplaceDir(orchDir)
	marketplaces["orch"] = rawJSON(marketplace)
	plugins[ClaudePluginID] = rawJSON(true)
	out["extraKnownMarketplaces"], out["enabledPlugins"] = rawJSON(marketplaces), rawJSON(plugins)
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
		Socket:           textOption("Daemon socket", "The socket used to reach orchd.", runtime.Socket),
		PortFile:         textOption("Daemon port file", "The file holding orchd's loopback port.", runtime.Port),
		TokenFile:        textOption("Daemon token file", "The file holding orchd's loopback token.", runtime.Token),
		RetryMS:          numberOption("Reconnect delay", "Milliseconds between attempts to reconnect to orchd.", settings.Daemon.BridgeReconnectMS),
		ReportTimeoutMS:  numberOption("Report timeout", "Milliseconds to wait for orchd to accept a report.", settings.Daemon.ReportTimeoutMS),
		RequestTimeoutMS: numberOption("Request timeout", "Milliseconds to wait for orchd to answer a request.", settings.Daemon.RequestTimeoutMS),
		EventBatchMS:     numberOption("Event batch delay", "Milliseconds the session's events gather before one report carries them to orchd.", settings.Daemon.HarnessEventBatchMS),
		EventChars:       numberOption("Event summary length", "Characters of one event's summary sent to orchd.", settings.Daemon.HarnessEventChars),
		ReportTextChars:  numberOption("Report text length", "Characters of a report's text or a question sent to orchd.", settings.Daemon.ReportTextChars),
	}
	manifest := pluginManifest{Name: "orch", Version: version, Description: "Reports this session to orch and applies what orch delivers", UserConfig: userConfig}
	hooks := hooksManifest{Description: "orch's hooks module", Modules: []string{"./register.js"}}
	return map[string]string{".claude-plugin/plugin.json": jsonText(manifest), "hooks/hooks.json": jsonText(hooks), ClaudeModFile: mod}
}

type hooksManifest struct {
	Description string   `json:"description"`
	Modules     []string `json:"modules"`
}

// pluginOption is one userConfig entry, its keys in the order the TypeScript writes them.
type pluginOption struct {
	Type        string          `json:"type"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Default     json.RawMessage `json:"default"`
}

func textOption(title, description, fallback string) pluginOption {
	return pluginOption{Type: "string", Title: title, Description: description, Default: rawJSON(fallback)}
}

func numberOption(title, description string, fallback int64) pluginOption {
	return pluginOption{Type: "number", Title: title, Description: description, Default: rawJSON(fallback)}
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

// jsonFile is a file orch writes as indented JSON.
type jsonFile interface{ jsonFile() }

func (marketplaceManifest) jsonFile() {}
func (pluginManifest) jsonFile()      {}
func (hooksManifest) jsonFile()       {}

func jsonText(value jsonFile) string {
	data, _ := json.MarshalIndent(value, "", "  ")
	return string(data) + "\n"
}
