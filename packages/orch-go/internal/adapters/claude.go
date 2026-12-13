package adapters

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// ClaudeBin is the executable of Claude Code.
const ClaudeBin = "claude"

const ClaudeCompactWindowEnv = "CLAUDE_CODE_AUTO_COMPACT_WINDOW"
const ClaudeAIMCPEnv = "ENABLE_CLAUDEAI_MCP_SERVERS"

var ClaudeModelsArgv = []string{"-p", "--setting-sources", "", "--no-session-persistence", "--input-format", "stream-json", "--output-format", "stream-json", "--verbose"}

const ClaudeModelsRequest = "{\"type\":\"control_request\",\"request_id\":\"models\",\"request\":{\"subtype\":\"initialize\"}}\n"

// ClaudeModel is one ModelInfo row of the initialize answer.
type ClaudeModel struct {
	Spec     string `json:"spec"`
	Label    string `json:"label,omitempty"`
	Resolved string `json:"resolved,omitempty"`
}

// ClaudeModelRow reads one ModelInfo row of the initialize answer.
func ClaudeModelRow(entry *schema.Value) []ClaudeModel {
	if entry == nil || entry.Kind != schema.Object {
		return nil
	}
	value := entry.Get("value")
	if value == nil || value.Kind != schema.String || value.Str == "" {
		return nil
	}
	model := ClaudeModel{Spec: value.Str}
	if label := entry.Get("displayName"); label != nil && label.Kind == schema.String && label.Str != "" {
		model.Label = label.Str
	}
	if resolved := entry.Get("resolvedModel"); resolved != nil && resolved.Kind == schema.String && resolved.Str != "" && resolved.Str != value.Str {
		model.Resolved = resolved.Str
	}
	return []ClaudeModel{model}
}

// ParseClaudeModelsOutput reads the models in the initialize control response.
func ParseClaudeModelsOutput(stdout string) []ClaudeModel {
	for _, line := range strings.Split(strings.ReplaceAll(stdout, "\r\n", "\n"), "\n") {
		if !strings.Contains(line, "control_response") {
			continue
		}
		message, err := schema.Decode([]byte(line))
		if err != nil {
			continue
		}
		response := message.Get("response")
		if response == nil || response.Kind != schema.Object {
			continue
		}
		body := response.Get("response")
		if body == nil || body.Kind != schema.Object {
			continue
		}
		models := body.Get("models")
		if models == nil || models.Kind != schema.Array {
			continue
		}
		out := make([]ClaudeModel, 0)
		for _, entry := range models.Items {
			out = append(out, ClaudeModelRow(entry)...)
		}
		return out
	}
	return []ClaudeModel{}
}

// ReadTextFile reads a text file, returning nil when it is absent or unreadable.
func ReadTextFile(file *string) *string {
	if file == nil || *file == "" {
		return nil
	}
	data, err := os.ReadFile(*file)
	if err != nil {
		return nil
	}
	text := string(data)
	return &text
}

type workerSettingsRead struct {
	Kind   string
	Reason string
	Value  *schema.Value
}

func readWorkerSettings(path string) workerSettingsRead {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return workerSettingsRead{Kind: "absent"}
		}
		return workerSettingsRead{Kind: "unreadable", Reason: "cannot read " + path + ": " + err.Error()}
	}
	value, err := schema.Decode(data)
	if err != nil || value.Kind != schema.Object {
		return workerSettingsRead{Kind: "malformed", Reason: "malformed " + path}
	}
	return workerSettingsRead{Kind: "ok", Value: value}
}

func installSettingsOrEmpty(path string) (*schema.Value, error) {
	read := readWorkerSettings(path)
	switch read.Kind {
	case "ok":
		return read.Value, nil
	case "absent":
		return &schema.Value{Kind: schema.Object, Fields: map[string]*schema.Value{}, Keys: []string{}}, nil
	default:
		return nil, errors.New(read.Reason)
	}
}

func installSettingsForLaunch(path string) (*schema.Value, error) {
	read := readWorkerSettings(path)
	if read.Kind == "absent" {
		return nil, errors.New("no " + path + "; run orch setup")
	}
	if read.Kind != "ok" {
		return nil, errors.New(read.Reason + "; fix the JSON by hand, then run orch setup")
	}
	return read.Value, nil
}

func hooksSettingsForLaunch(path string) (*schema.Value, error) {
	value, err := installSettingsForLaunch(path)
	if err != nil {
		return nil, err
	}
	hooks := value.Get("hooks")
	if hooks == nil || hooks.Kind != schema.Object {
		return nil, errors.New(path + " lacks orch's hooks; run orch setup")
	}
	for _, event := range ClaudeHookEvents {
		if hooks.Get(event) == nil {
			return nil, errors.New(path + " lacks orch's hooks; run orch setup")
		}
	}
	return value, nil
}

const claudeCompactWindowEnv = "CLAUDE_CODE_AUTO_COMPACT_WINDOW"
const claudeAIEnv = "ENABLE_CLAUDEAI_MCP_SERVERS"

// WithConnectorSwitch installs the worker policy's Claude connector setting.
func WithConnectorSwitch(current *schema.Value, worker types.WorkerPolicy) *schema.Value {
	out := cloneObject(current)
	deleteField(out, "env")
	env := cloneObject(current.Get("env"))
	deleteField(env, claudeCompactWindowEnv)
	deleteField(env, claudeAIEnv)
	if !worker.InheritMcp {
		env.Set(claudeAIEnv, &schema.Value{Kind: schema.String, Str: "false"})
	}
	if len(env.Keys) > 0 {
		out.Set("env", env)
	}
	return out
}

func deleteField(value *schema.Value, key string) {
	if value == nil || value.Kind != schema.Object {
		return
	}
	delete(value.Fields, key)
	for i, present := range value.Keys {
		if present == key {
			value.Keys = append(value.Keys[:i], value.Keys[i+1:]...)
			break
		}
	}
}

func cloneObject(value *schema.Value) *schema.Value {
	out := &schema.Value{Kind: schema.Object, Keys: []string{}, Fields: map[string]*schema.Value{}}
	if value != nil && value.Kind == schema.Object {
		for _, key := range value.Keys {
			out.Set(key, value.Fields[key])
		}
	}
	return out
}

// WithOrchKeys returns worker settings without hooks and with orch's plugin disabled.
func WithOrchKeys(current *schema.Value, settingsValue types.OrchSettings) *schema.Value {
	out := cloneObject(current)
	deleteField(out, "hooks")
	plugins := cloneObject(out.Get("enabledPlugins"))
	plugins.Set(ClaudePluginID, &schema.Value{Kind: schema.Bool, Bool: false})
	out.Set("enabledPlugins", plugins)
	return WithConnectorSwitch(out, policy.WorkerPolicyFrom(settingsValue))
}

// ThroughTemporary writes text beside a target and always removes the temporary file.
func ThroughTemporary(file, text string, publish func(string) error) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o777); err != nil {
		return err
	}
	temporary := settings.SettingsTemporaryPath(file, os.Getpid())
	defer os.Remove(temporary)
	if err := os.WriteFile(temporary, []byte(text), 0o666); err != nil {
		return err
	}
	return publish(temporary)
}

func settingsText(contents *schema.Value) string {
	return string(schema.EncodeIndented(contents, "  ")) + "\n"
}

// WriteWorkerSettings atomically replaces the derived settings file.
func WriteWorkerSettings(file string, contents *schema.Value) error {
	return ThroughTemporary(file, settingsText(contents), func(temporary string) error { return os.Rename(temporary, file) })
}

// PublishSnapshot writes a content-addressed worker snapshot without replacing an existing file.
func PublishSnapshot(file, text string) error {
	return ThroughTemporary(file, text, func(temporary string) error {
		err := os.Link(temporary, file)
		if errors.Is(err, os.ErrExist) {
			return nil
		}
		return err
	})
}

// WorkerSettingsFile writes the install settings with one worker policy and returns its digest path.
func WorkerSettingsFile(install string, current *schema.Value, worker types.WorkerPolicy, settingsValue types.OrchSettings) (string, error) {
	text := settingsText(WithConnectorSwitch(current, worker))
	digest := sha256.Sum256([]byte(text))
	file := ClaudeWorkerSettingsPath(install, hex.EncodeToString(digest[:]))
	if err := PublishSnapshot(file, text); err != nil {
		return "", err
	}
	return file, nil
}

// SyncWorkerSettings rewrites the derived files when the install settings changed.
func SyncWorkerSettings(orchDir types.OrchDir, settingsValue types.OrchSettings) (*string, error) {
	file := ClaudeSettingsPath(orchDir)
	current, err := installSettingsOrEmpty(file)
	if err != nil {
		return nil, err
	}
	expected := WithOrchKeys(current, settingsValue)
	if string(schema.Encode(current)) != string(schema.Encode(expected)) {
		if err := WriteWorkerSettings(file, expected); err != nil {
			return nil, err
		}
		return &file, nil
	}
	return nil, nil
}

func schemaFromSettings(settingsValue types.OrchSettings) (*schema.Value, error) {
	data, err := json.Marshal(settingsValue)
	if err != nil {
		return nil, err
	}
	return schema.Decode(data)
}

func expectedPluginFiles(root string, orchDir types.OrchDir, settingsValue types.OrchSettings) (map[string]string, error) {
	mod, err := os.ReadFile(ClaudeModBundlePath(root))
	if err != nil {
		return nil, err
	}
	manifest, err := util.PackageManifestAt(root)
	if err != nil {
		return nil, err
	}
	return ClaudePluginFiles(orchDir, settingsValue, manifest.Version, string(mod)), nil
}

func syncPluginFiles(orchDir types.OrchDir, files map[string]string) (bool, error) {
	wrote := false
	for relative, text := range files {
		file := filepath.Join(ClaudePluginDir(orchDir), relative)
		old, err := os.ReadFile(file)
		if err == nil && string(old) == text {
			continue
		}
		if err := ThroughTemporary(file, text, func(tmp string) error { return os.Rename(tmp, file) }); err != nil {
			return wrote, err
		}
		wrote = true
	}
	return wrote, nil
}

// SyncPluginFiles replaces each differing plugin file as a whole.
func SyncPluginFiles(orchDir types.OrchDir, files map[string]string) (bool, error) {
	return syncPluginFiles(orchDir, files)
}

// DiagnoseClaudeShim checks orch's private Claude settings and plugin against setup's output.
func DiagnoseClaudeShim(root string, orchDir types.OrchDir, settingsValue types.OrchSettings, logger types.Logger) types.CheckResult {
	file := ClaudeSettingsPath(orchDir)
	current, err := installSettingsOrEmpty(file)
	if err != nil {
		return types.CheckResult{ID: "claude-plugin", Label: "Claude plugin", Status: types.CheckStatusFail, Detail: err.Error() + "; fix the JSON by hand"}
	}
	wanted := WithOrchKeys(current, settingsValue)
	if string(schema.Encode(current)) != string(schema.Encode(wanted)) {
		return types.CheckResult{ID: "claude-plugin", Label: "Claude plugin", Status: types.CheckStatusWarn, Detail: "missing or stale " + file}
	}
	files, err := expectedPluginFiles(root, orchDir, settingsValue)
	if err != nil {
		return types.CheckResult{ID: "claude-plugin", Label: "Claude plugin", Status: types.CheckStatusWarn, Detail: ClaudeModBundlePath(root) + " is missing; fix: run orch setup"}
	}
	for relative, text := range files {
		data, readErr := os.ReadFile(filepath.Join(ClaudePluginDir(orchDir), relative))
		if readErr != nil || string(data) != text {
			return types.CheckResult{ID: "claude-plugin", Label: "Claude plugin", Status: types.CheckStatusWarn, Detail: "missing or stale " + filepath.Join(ClaudePluginDir(orchDir), relative)}
		}
	}
	marketplace := ClaudeMarketplaceFile(orchDir)
	data, err := os.ReadFile(marketplace)
	if err != nil || string(data) != ClaudeMarketplaceText() {
		return types.CheckResult{ID: "claude-plugin", Label: "Claude plugin", Status: types.CheckStatusWarn, Detail: "missing or stale " + marketplace}
	}
	return types.CheckResult{ID: "claude-plugin", Label: "Claude plugin", Status: types.CheckStatusOk, Detail: "orch's Claude plugin is current (" + ClaudePluginDir(orchDir) + ")"}
}

// DiagnoseClaudeHooks checks the hooks settings file and hook shim.
func DiagnoseClaudeHooks(root string, orchDir types.OrchDir, settingsValue types.OrchSettings, logger types.Logger) types.CheckResult {
	path := ClaudeHooksSettingsPath(orchDir)
	if _, err := os.Stat(ClaudeHookShimPath(root)); err != nil {
		return types.CheckResult{ID: "claude-hooks", Label: "Claude hooks shim", Status: types.CheckStatusWarn, Detail: ClaudeHookShimPath(root) + " is missing; fix: run orch setup"}
	}
	return types.CheckResult{ID: "claude-hooks", Label: "Claude hooks shim", Status: types.CheckStatusWarn, Detail: "missing or stale orch Claude hooks in " + path}
}

// PluginRefusal asks Claude whether it will load the plugin.
type PluginRefusal func(string) (*string, error)

// DiagnoseClaudePlugin checks the plugin files and whether Claude loads the mod.
func DiagnoseClaudePlugin(root string, orchDir types.OrchDir, settingsValue types.OrchSettings, logger types.Logger, refusal PluginRefusal) types.CheckResult {
	files := DiagnoseClaudeShim(root, orchDir, settingsValue, logger)
	if files.Status != types.CheckStatusOk {
		return files
	}
	refused, err := refusal(ClaudePluginDir(orchDir))
	if err != nil {
		return types.CheckResult{ID: files.ID, Label: files.Label, Status: types.CheckStatusFail, Detail: fmt.Sprintf("the installed Claude does not load the mod of orch: %v", err)}
	}
	if refused == nil {
		return files
	}
	return types.CheckResult{ID: files.ID, Label: files.Label, Status: types.CheckStatusFail, Detail: "the installed Claude does not load the mod of orch: " + *refused}
}
