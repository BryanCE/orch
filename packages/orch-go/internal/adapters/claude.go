package adapters

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	stdruntime "runtime"
	"sort"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	claude "github.com/BryanCE/orch/packages/orch-go/internal/extensions/claude"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/runtime"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	sessionenv "github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// ClaudeBin is the executable of Claude Code.
const ClaudeBin = "claude"

// ClaudeCompactWindowEnv is Claude's token count at which a session compacts its conversation.
const ClaudeCompactWindowEnv = "CLAUDE_CODE_AUTO_COMPACT_WINDOW"

// ClaudeAIMCPEnv is Claude's switch for the claude.ai connectors, which `--strict-mcp-config` does not name.
const ClaudeAIMCPEnv = "ENABLE_CLAUDEAI_MCP_SERVERS"

// ClaudeModelsArgv are the arguments of the query that lists Claude's models.
var ClaudeModelsArgv = []string{"-p", "--setting-sources", "", "--no-session-persistence", "--input-format", "stream-json", "--output-format", "stream-json", "--verbose"}

// ClaudeModelsRequest is the stream-json `initialize` control request the model query writes.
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
	contents := string(data)
	return &contents
}

// textOf is the text a value holds, or nil when it holds none, as the TypeScript textValue reads it.
func textOf(value *string) *string {
	if value == nil {
		return nil
	}
	return text.TextValue(*value)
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
		return newObjectValue(), nil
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

// newObjectValue is an empty JSON object.
func newObjectValue() *schema.Value {
	return &schema.Value{Kind: schema.Object, Keys: []string{}, Fields: map[string]*schema.Value{}}
}

// newStringValue is a JSON string.
func newStringValue(value string) *schema.Value {
	return &schema.Value{Kind: schema.String, Str: value}
}

// newBoolValue is a JSON boolean.
func newBoolValue(value bool) *schema.Value {
	return &schema.Value{Kind: schema.Bool, Bool: value}
}

// newArrayValue is a JSON array of the given items.
func newArrayValue(items ...*schema.Value) *schema.Value {
	return &schema.Value{Kind: schema.Array, Items: items}
}

// WithConnectorSwitch installs the worker policy's Claude connector setting.
func WithConnectorSwitch(current *schema.Value, worker types.WorkerPolicy) *schema.Value {
	out := cloneObject(current)
	deleteField(out, "env")
	env := cloneObject(current.Get("env"))
	deleteField(env, ClaudeCompactWindowEnv)
	deleteField(env, ClaudeAIMCPEnv)
	if !worker.InheritMcp {
		env.Set(ClaudeAIMCPEnv, newStringValue("false"))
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
	out := newObjectValue()
	if value != nil && value.Kind == schema.Object {
		for _, key := range value.Keys {
			out.Set(key, value.Fields[key])
		}
	}
	return out
}

// withWorkerPlugin disables orch's plugin in the user's enabled plugins, since workers load the mod through --plugin-dir.
func withWorkerPlugin(current *schema.Value) *schema.Value {
	out := cloneObject(current)
	plugins := cloneObject(current.Get("enabledPlugins"))
	plugins.Set(ClaudePluginID, newBoolValue(false))
	out.Set("enabledPlugins", plugins)
	return out
}

// WithOrchKeys returns worker settings without hooks and with orch's plugin disabled and its connector policy.
func WithOrchKeys(current *schema.Value, settingsValue types.OrchSettings) *schema.Value {
	out := cloneObject(current)
	deleteField(out, "hooks")
	return WithConnectorSwitch(withWorkerPlugin(out), policy.WorkerPolicyFrom(settingsValue))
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

// sameJSON reports whether two values hold the same JSON text.
func sameJSON(a, b *schema.Value) bool {
	return string(schema.Encode(a)) == string(schema.Encode(b))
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

// claudeHookEventsOf builds orch's hook entries, one per Claude hook event, with the runtime the settings declare.
func claudeHooks(getenv func(string) string, root string, orchDir types.OrchDir, settingsValue types.OrchSettings) *schema.Value {
	shim := ClaudeHookShimPath(root)
	runtimeValue := runtime.OrchRuntime(settings.DeclaredRuntime(settingsValue))
	hooks := newObjectValue()
	for _, event := range ClaudeHookEvents {
		command := newObjectValue()
		command.Set("type", newStringValue("command"))
		command.Set("command", newStringValue(ClaudeHookCommand(getenv, shim, event, runtimeValue, orchDir)))
		entry := newObjectValue()
		if matcher, ok := ClaudeHookMatchers[event]; ok {
			entry.Set("matcher", newStringValue(matcher))
		}
		entry.Set("hooks", newArrayValue(command))
		hooks.Set(event, newArrayValue(entry))
	}
	return hooks
}

// claudeModExtension is the mod: it takes each delivery as a prompt, and an agent asks by ending its turn on a question.
var claudeModExtension = types.ExtensionRole{
	Id:        "mod",
	Bridge:    &types.BridgeRole{Takes: []types.BridgeAction{"dispatch", "message", "answer", "abort", "model"}, Asks: types.BridgeAskModeTurn},
	Hooks:     nil,
	Supported: stringPtr(claude.ClaudeModSupported),
}

// claudeHooksExtension is the classic hooks: SessionStart reports the session before any prompt; UserPromptSubmit reports each prompt Claude takes.
var claudeHooksExtension = types.ExtensionRole{
	Id:        "hooks",
	Bridge:    nil,
	Hooks:     &types.HookReportRole{Reports: []types.HookReport{types.HookReportStart, types.HookReportPrompt}},
	Supported: stringPtr(claude.ClaudeHooksSupported),
}

// claudeContextSwitches are Claude's flags that keep MCP servers, skills and its Monitor tool out of a worker.
var claudeContextSwitches = types.ContextSwitches{
	MCP: []string{"--strict-mcp-config"}, Skills: []string{"--disallowedTools=Skill"}, Lead: []string{"--disallowedTools=Monitor"},
}

// claudeLifecycleText is the text a running Claude session takes for each lifecycle verb; it has none for reload or restart.
var claudeLifecycleText = map[types.LifecycleVerb]string{types.LifecycleVerbReset: "/clear"}

// runsHooks reports whether a launch runs the classic hooks extension.
func runsHooks(opts types.SpawnOpts) bool {
	return opts.Extension != nil && *opts.Extension == claudeHooksExtension.Id
}

// claudeInstall is the install file a launch reads, and the function that reads it with the checks its extension needs.
type claudeInstall struct {
	File  string
	Value func() (*schema.Value, error)
}

// launchInstall is the install file a launch under opts reads.
func launchInstall(opts types.SpawnOpts, orchDir types.OrchDir) claudeInstall {
	if !runsHooks(opts) {
		file := ClaudeSettingsPath(orchDir)
		return claudeInstall{File: file, Value: func() (*schema.Value, error) { return installSettingsForLaunch(file) }}
	}
	file := ClaudeHooksSettingsPath(orchDir)
	return claudeInstall{File: file, Value: func() (*schema.Value, error) { return hooksSettingsForLaunch(file) }}
}

// workerSettingsFile is the settings file a launch under worker passes Claude: the install file with the worker's
// connector switch and plugin, named for the digest of its text.
func workerSettingsFile(install claudeInstall, worker types.WorkerPolicy) (string, error) {
	current, err := install.Value()
	if err != nil {
		return "", err
	}
	return WorkerSettingsFile(install.File, withWorkerPlugin(current), worker, types.OrchSettings{})
}

// settingsArgv loads orch's settings into a session orch spawns, and into no other session.
func settingsArgv(opts types.SpawnOpts) ([]string, error) {
	if opts.OrchDir == nil {
		return []string{}, nil
	}
	install := launchInstall(opts, *opts.OrchDir)
	if opts.Workers == nil {
		if runsHooks(opts) {
			if _, err := install.Value(); err != nil {
				return nil, err
			}
		}
		return []string{"--settings", install.File}, nil
	}
	file, err := workerSettingsFile(install, *opts.Workers)
	if err != nil {
		return nil, err
	}
	return []string{"--settings", file}, nil
}

// pluginArgv loads the installed plugin only in the mod sessions orch launches.
func pluginArgv(opts types.SpawnOpts) ([]string, error) {
	if opts.OrchDir == nil || runsHooks(opts) {
		return []string{}, nil
	}
	directory := ClaudePluginDir(*opts.OrchDir)
	mod := filepath.Join(directory, ClaudeModFile)
	if _, err := os.Stat(mod); err != nil {
		return nil, fmt.Errorf("no %s; run orch setup", mod)
	}
	return []string{"--plugin-dir", directory}, nil
}

// readOnlyArgv is Claude's `--tools` for a read-only worker: the tools that read, and the two that write when it has an output directory.
func readOnlyArgv(opts types.SpawnOpts) []string {
	if opts.Workers == nil || opts.Workers.ReadOnly == nil {
		return []string{}
	}
	return []string{"--tools", strings.Join(policy.ReadOnlyTools(claude.ClaudeTools, *opts.Workers.ReadOnly), ",")}
}

// expectedWorkerSettings reads the worker settings file as orch writes it: the user's keys beside orch's values.
func expectedWorkerSettings(settingsPath string, settingsValue types.OrchSettings) (*schema.Value, *schema.Value, error) {
	current, err := installSettingsOrEmpty(settingsPath)
	if err != nil {
		return nil, nil, errors.New(err.Error() + "; fix the JSON by hand, then run orch setup")
	}
	return current, WithOrchKeys(current, settingsValue), nil
}

// expectedHooksSettings is the hooks install file: the mod install file's keys with orch's hook entries.
func expectedHooksSettings(getenv func(string) string, installed *schema.Value, root string, orchDir types.OrchDir, settingsValue types.OrchSettings) *schema.Value {
	out := cloneObject(installed)
	out.Set("hooks", claudeHooks(getenv, root, orchDir, settingsValue))
	return out
}

// syncDerivedFile rewrites a file orch derives whole when its text differs. True when it wrote.
func syncDerivedFile(file string, contents *schema.Value) (bool, error) {
	if old := ReadTextFile(&file); old != nil && *old == settingsText(contents) {
		return false, nil
	}
	if err := WriteWorkerSettings(file, contents); err != nil {
		return false, err
	}
	return true, nil
}

// SyncWorkerSettings rewrites the worker settings, the hooks file and the plugin files when a settings change left them
// behind: the settings path written, or nil.
func SyncWorkerSettings(getenv func(string) string, root string, orchDir types.OrchDir, settingsValue types.OrchSettings) (*string, error) {
	settingsPath := ClaudeSettingsPath(orchDir)
	current, expected, err := expectedWorkerSettings(settingsPath, settingsValue)
	if err != nil {
		return nil, err
	}
	wrote := false
	if !sameJSON(current, expected) {
		if err := WriteWorkerSettings(settingsPath, expected); err != nil {
			return nil, err
		}
		wrote = true
	}
	hooksWrote, err := syncDerivedFile(ClaudeHooksSettingsPath(orchDir), expectedHooksSettings(getenv, expected, root, orchDir, settingsValue))
	if err != nil {
		return nil, err
	}
	wrote = hooksWrote || wrote
	files, err := expectedPluginFiles(root, orchDir, settingsValue)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err == nil {
		pluginWrote, syncErr := syncPluginFiles(orchDir, files)
		if syncErr != nil {
			return nil, syncErr
		}
		wrote = pluginWrote || wrote
	}
	if wrote {
		return &settingsPath, nil
	}
	return nil, nil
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
	for relative, contents := range files {
		file := filepath.Join(ClaudePluginDir(orchDir), relative)
		old, err := os.ReadFile(file)
		if err == nil && string(old) == contents {
			continue
		}
		if err := ThroughTemporary(file, contents, func(tmp string) error { return os.Rename(tmp, file) }); err != nil {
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

// sortedRelativePaths lists the plugin files' relative paths in order, so a check names the same stale file every time.
func sortedRelativePaths(files map[string]string) []string {
	paths := make([]string, 0, len(files))
	for relative := range files {
		paths = append(paths, relative)
	}
	sort.Strings(paths)
	return paths
}

// leadSettingsValue is the user's Claude settings with orch's plugin enabled, keeping the user's valid marketplace and plugin objects.
func leadSettingsValue(current *schema.Value, orchDir types.OrchDir) (*schema.Value, error) {
	var userSettings map[string]any
	if err := json.Unmarshal(schema.Encode(current), &userSettings); err != nil {
		return nil, err
	}
	data, err := json.Marshal(WithLeadPlugin(userSettings, orchDir))
	if err != nil {
		return nil, err
	}
	return schema.Decode(data)
}

// installLeadSettings enables orch's plugin in the user's Claude settings. An unreadable file is reported and left unchanged.
func installLeadSettings(getenv func(string) string, out io.Writer, orchDir types.OrchDir) error {
	file := ClaudeUserSettingsPath(getenv)
	current, err := installSettingsOrEmpty(file)
	if err != nil {
		_, writeErr := fmt.Fprintf(out, "  warning: %s; left %s unchanged\n", err.Error(), file)
		return writeErr
	}
	expected, err := leadSettingsValue(current, orchDir)
	if err != nil {
		return err
	}
	if sameJSON(current, expected) {
		return nil
	}
	return WriteWorkerSettings(file, expected)
}

// logPathValue is a path as a log field.
func logPathValue(path string) types.LogValue {
	data, _ := json.Marshal(path) // a string always marshals
	return types.LogValue(data)
}

// missingFromInstall reports a file the install lacks, with the command that reinstalls orch.
func missingFromInstall(out io.Writer, file, pkgRoot string) error {
	command, err := reinstallCommand(pkgRoot)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "  warning: %s is missing from the install; fix: %s\n", file, command)
	return err
}

// installClaudeExtensions installs both extensions: the worker settings, the hooks settings with the hook shim, and the built plugin.
func installClaudeExtensions(getenv func(string) string, out io.Writer, logger types.Logger, orchDir types.OrchDir, settingsValue types.OrchSettings, pkgRoot string) error {
	settingsPath := ClaudeSettingsPath(orchDir)
	_, expected, err := expectedWorkerSettings(settingsPath, settingsValue)
	if err != nil {
		return err
	}
	if err := WriteWorkerSettings(settingsPath, expected); err != nil {
		return err
	}
	hooksPath := ClaudeHooksSettingsPath(orchDir)
	if err := WriteWorkerSettings(hooksPath, expectedHooksSettings(getenv, expected, pkgRoot, orchDir, settingsValue)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "Claude Code hooks: wrote %s\n", hooksPath); err != nil {
		return err
	}
	shim := ClaudeHookShimPath(pkgRoot)
	if _, err := os.Stat(shim); err != nil {
		logger.Warn("claude.shim-missing", map[string]types.LogValue{"path": logPathValue(shim)}, nil)
		if err := missingFromInstall(out, shim, pkgRoot); err != nil {
			return err
		}
	}
	files, err := expectedPluginFiles(pkgRoot, orchDir, settingsValue)
	if errors.Is(err, os.ErrNotExist) {
		bundle := ClaudeModBundlePath(pkgRoot)
		logger.Warn("claude.mod-missing", map[string]types.LogValue{"path": logPathValue(bundle)}, nil)
		return missingFromInstall(out, bundle, pkgRoot)
	}
	if err != nil {
		return err
	}
	if _, err := syncPluginFiles(orchDir, files); err != nil {
		return err
	}
	marketplace := ClaudeMarketplaceFile(orchDir)
	marketplaceText := ClaudeMarketplaceText()
	if old := ReadTextFile(&marketplace); old == nil || *old != marketplaceText {
		if err := ThroughTemporary(marketplace, marketplaceText, func(temporary string) error { return os.Rename(temporary, marketplace) }); err != nil {
			return err
		}
	}
	if err := installLeadSettings(getenv, out, orchDir); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Claude Code plugin: wrote %s\n", ClaudePluginDir(orchDir))
	return err
}

// DiagnoseClaudeShim checks orch's private Claude settings file, plugin and user settings against what setup would write.
func DiagnoseClaudeShim(getenv func(string) string, root string, orchDir types.OrchDir, settingsValue types.OrchSettings, logger types.Logger) types.CheckResult {
	const id = "claude-plugin"
	const label = "Claude plugin"
	check := func(status types.CheckStatus, detail string) types.CheckResult {
		return types.CheckResult{ID: id, Label: label, Status: status, Detail: detail}
	}
	rewrite := func(detail string) types.CheckResult {
		result := check(types.CheckStatusWarn, detail)
		result.Fix = &types.FixDescriptor{
			Description: "rewrite orch's Claude settings and plugin",
			Apply:       func() error { return installClaudeExtensions(getenv, os.Stdout, logger, orchDir, settingsValue, root) },
		}
		return result
	}
	settingsPath := ClaudeSettingsPath(orchDir)
	fileSettings, err := installSettingsOrEmpty(settingsPath)
	// A file orch cannot parse holds the user's keys too; rewriting it would lose them.
	if err != nil {
		return check(types.CheckStatusFail, err.Error()+"; fix the JSON by hand")
	}
	userPath := ClaudeUserSettingsPath(getenv)
	userSettings, err := installSettingsOrEmpty(userPath)
	if err != nil {
		return check(types.CheckStatusFail, err.Error()+"; fix the JSON by hand")
	}
	files, err := expectedPluginFiles(root, orchDir, settingsValue)
	if err != nil {
		return check(types.CheckStatusWarn, ClaudeModBundlePath(root)+" is missing; fix: run orch setup")
	}
	if !sameJSON(fileSettings, WithOrchKeys(fileSettings, settingsValue)) {
		return rewrite("missing or stale " + settingsPath)
	}
	for _, relative := range sortedRelativePaths(files) {
		file := filepath.Join(ClaudePluginDir(orchDir), relative)
		if old := ReadTextFile(&file); old == nil || *old != files[relative] {
			return rewrite("missing or stale " + file)
		}
	}
	marketplace := ClaudeMarketplaceFile(orchDir)
	if old := ReadTextFile(&marketplace); old == nil || *old != ClaudeMarketplaceText() {
		return rewrite("missing or stale " + marketplace)
	}
	leadExpected, err := leadSettingsValue(userSettings, orchDir)
	if err != nil {
		return check(types.CheckStatusFail, err.Error())
	}
	if !sameJSON(userSettings, leadExpected) {
		return rewrite("missing or stale " + userPath)
	}
	return check(types.CheckStatusOk, "orch's Claude plugin is current ("+ClaudePluginDir(orchDir)+")")
}

// DiagnoseClaudeHooks checks orch's hooks settings file and the hook shim it runs against what setup would write.
func DiagnoseClaudeHooks(getenv func(string) string, root string, orchDir types.OrchDir, settingsValue types.OrchSettings, logger types.Logger) types.CheckResult {
	const id = "claude-hooks"
	const label = "Claude hooks shim"
	check := func(status types.CheckStatus, detail string) types.CheckResult {
		return types.CheckResult{ID: id, Label: label, Status: status, Detail: detail}
	}
	hooksPath := ClaudeHooksSettingsPath(orchDir)
	fileSettings, err := installSettingsOrEmpty(ClaudeSettingsPath(orchDir))
	if err != nil {
		return check(types.CheckStatusFail, err.Error()+"; fix the JSON by hand")
	}
	shim := ClaudeHookShimPath(root)
	if _, err := os.Stat(shim); err != nil {
		return check(types.CheckStatusWarn, shim+" is missing; fix: run orch setup")
	}
	expected := expectedHooksSettings(getenv, WithOrchKeys(fileSettings, settingsValue), root, orchDir, settingsValue)
	if old := ReadTextFile(&hooksPath); old != nil && *old == settingsText(expected) {
		return check(types.CheckStatusOk, "all orch Claude hooks are current ("+shim+")")
	}
	result := check(types.CheckStatusWarn, "missing or stale orch Claude hooks in "+hooksPath)
	result.Fix = &types.FixDescriptor{
		Description: "rewrite orch's Claude settings, hooks and plugin",
		Apply:       func() error { return installClaudeExtensions(getenv, os.Stdout, logger, orchDir, settingsValue, root) },
	}
	return result
}

// PluginRefusal asks the installed Claude whether it loads the plugin at a directory: the reason it does not, or nil when it does.
type PluginRefusal func(string) (*string, error)

// fileErrors is the `errors` list of one file in a `claude plugin validate` report.
func fileErrors(file *schema.Value) []*schema.Value {
	if file == nil || file.Kind != schema.Object {
		return nil
	}
	errs := file.Get("errors")
	if errs == nil || errs.Kind != schema.Array {
		return nil
	}
	return errs.Items
}

// reportedRefusal is the first error of a `claude plugin validate --json` report.
func reportedRefusal(report *schema.Value) *string {
	if report == nil || report.Kind != schema.Object {
		return nil
	}
	success := report.Get("success")
	if success == nil || success.Kind != schema.Bool || success.Bool {
		return nil
	}
	files := []*schema.Value{report.Get("manifest")}
	if contents := report.Get("contents"); contents != nil && contents.Kind == schema.Array {
		files = append(files, contents.Items...)
	}
	for _, file := range files {
		for _, found := range fileErrors(file) {
			if found == nil || found.Kind != schema.Object {
				continue
			}
			if message := found.Get("message"); message != nil && message.Kind == schema.String {
				return &message.Str
			}
		}
	}
	message := "claude plugin validate failed"
	return &message
}

// claudeRefusal asks the installed Claude to validate the plugin, the way it does before a session loads it.
// No Claude on PATH gives nil: the install check reports that.
func claudeRefusal(timeoutMs int64, runner run.Runner) PluginRefusal {
	return func(pluginDir string) (*string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutMs)*time.Millisecond)
		defer cancel()
		stdout, err := runner(ctx, run.Command{Name: ClaudeBin, Args: []string{"plugin", "validate", pluginDir, "--json"}})
		if err != nil && errors.Is(err, exec.ErrNotFound) {
			return nil, nil
		}
		report, parseErr := schema.Decode(stdout)
		if parseErr != nil {
			if err == nil {
				return nil, nil
			}
			message := "claude plugin validate gave no report: " + err.Error()
			return &message, nil
		}
		return reportedRefusal(report), nil
	}
}

// DiagnoseClaudePlugin checks that the plugin files are current and that the installed Claude loads the mod they hold.
func DiagnoseClaudePlugin(getenv func(string) string, root string, orchDir types.OrchDir, settingsValue types.OrchSettings, logger types.Logger, refusal PluginRefusal) types.CheckResult {
	files := DiagnoseClaudeShim(getenv, root, orchDir, settingsValue, logger)
	if files.Status != types.CheckStatusOk {
		return files
	}
	refused, err := refusal(ClaudePluginDir(orchDir))
	// No rewrite fixes this: the mod and the installed Claude disagree on the mods API.
	if err != nil {
		return types.CheckResult{ID: files.ID, Label: files.Label, Status: types.CheckStatusFail, Detail: "the installed Claude does not load the mod of orch: " + err.Error()}
	}
	if refused == nil {
		return files
	}
	return types.CheckResult{ID: files.ID, Label: files.Label, Status: types.CheckStatusFail, Detail: "the installed Claude does not load the mod of orch: " + *refused}
}

// ClaudeAdapter is the Claude Code adapter. The mod or the hook shim reports presence: `idle` at session start and
// after `/clear`, `working` on each prompt, `asking` on a turn ending on a question, and `done`,
// `aborted` or `error` at the turn's end. Both ask orchd to rule on Bash, Edit and Write calls
// through the `tool-gate` RPC.
type ClaudeAdapter struct {
	packageRoot string
	// db is the store reader the presence and result reads go through.
	db *store.Store
}

// NewClaudeAdapter builds Claude's adapter. packageRoot is the installed orch package, which ships the mod and the hook shim;
// db is the store the presence reads go through.
func NewClaudeAdapter(packageRoot string, db *store.Store) *ClaudeAdapter {
	return &ClaudeAdapter{packageRoot: packageRoot, db: db}
}

// presenceOf is the presence entry of the key in the input, or nil when the input names no key.
func (a *ClaudeAdapter) presenceOf(ctx context.Context, key *string) (*types.PresenceEntry, error) {
	if key == nil {
		return nil, nil
	}
	return presence.PresenceEntry(ctx, a.db, *key)
}

// claudeSessionEnv is the session variables Claude Code exports: its marker, its per-session UUID and its pid.
func claudeSessionEnv() (*string, *string, *string) {
	for _, env := range sessionenv.HarnessSessionEnvs() {
		if env.ID == string(orchd.Claude) {
			return env.Marker, env.SessionID, env.SessionPID
		}
	}
	return nil, nil, nil
}

// claudeCompaction is the launch-time compaction point: Claude takes one point per launch.
var claudeCompaction = shared.LaunchCompaction(func(tokens float64) types.CompactionLaunch {
	return types.CompactionLaunch{Env: map[string]string{ClaudeCompactWindowEnv: formatTokens(tokens)}, Args: []string{}}
}, []string{ClaudeCompactWindowEnv})

// Declared is Claude's capabilities as the adapter registry reads them.
func (a *ClaudeAdapter) Declared() types.AgentAdapter {
	marker, sessionID, sessionPID := claudeSessionEnv()
	install := "curl -fsSL https://claude.ai/install.sh | bash"
	installCommands := types.InstallCommands{types.HostOsLinux: install, types.HostOsDarwin: install, types.HostOsWindows: "irm https://claude.ai/install.ps1 | iex"}
	return types.AgentAdapter{
		Id:               orchd.Claude,
		Harness:          a,
		Install:          types.Prerequisite{Install: &installCommands, SignIn: stringPtr("claude auth")},
		PreferredForm:    nil,
		SkillsDir:        stringPtr("~/.claude/skills"),
		Thinking:         a,
		WorkerLaunch:     nil,
		ModelControl:     nil,
		LifecycleControl: a,
		SessionView:      a,
		WorkspaceTrust:   nil,
		Shim:             a,
		SettingsFile:     a,
		DefaultModel:     nil,
		Models:           a,
		ModelWarm:        a,
		Compaction:       claudeCompaction,
		Extensions:       types.Extensions{claudeModExtension, claudeHooksExtension},
		Version:          a,
		Acp:              nil,
		Server:           nil,
		Resume:           a,
		CommandGate:      true,
		ReadOnly:         types.ReadOnlyRole{Tools: claude.ClaudeTools},
		SessionEnvMarker: marker,
		SessionIdEnv:     sessionID,
		SessionPidEnv:    sessionPID,
	}
}

// LaunchArgs is Claude's `--effort` flag for a thinking level.
func (a *ClaudeAdapter) LaunchArgs(level types.ThinkingLevel) []string {
	return []string{"--effort", claude.ClaudeEffortLevels[level]}
}

// Set does nothing: Claude effort is launch-only, and running sessions cannot change it.
func (a *ClaudeAdapter) Set(_ types.ThinkingLevel) {}

// LifecycleCmd returns the slash-command text for a lifecycle verb. `/clear` starts a fresh conversation; the mod then reports it idle.
func (a *ClaudeAdapter) LifecycleCmd(verb types.LifecycleVerb) *types.LifecycleCommand {
	text, ok := claudeLifecycleText[verb]
	if !ok {
		return nil
	}
	return &types.LifecycleCommand{Text: text}
}

// interactiveArgv builds Claude Code's interactive launch command. It fails when the install file a launch reads is missing or malformed.
func (a *ClaudeAdapter) interactiveArgv(opts types.SpawnOpts) ([]string, error) {
	settingsFlags, err := settingsArgv(opts)
	if err != nil {
		return nil, err
	}
	pluginFlags, err := pluginArgv(opts)
	if err != nil {
		return nil, err
	}
	argv := append(shared.BuildInteractiveArgv(ClaudeBin, opts), settingsFlags...)
	argv = append(argv, pluginFlags...)
	argv = append(argv, policy.ContextArgv(claudeContextSwitches, opts)...)
	argv = append(argv, readOnlyArgv(opts)...)
	if opts.Thinking != nil {
		argv = append(argv, a.LaunchArgs(*opts.Thinking)...)
	}
	return argv, nil
}

// InteractiveArgv builds Claude Code's interactive launch command. A launch whose install file is missing or malformed
// panics, as the TypeScript throws: the role returns no error.
func (a *ClaudeAdapter) InteractiveArgv(opts types.SpawnOpts) []string {
	argv, err := a.interactiveArgv(opts)
	if err != nil {
		panic(err)
	}
	return argv
}

// Argv builds a terminal launch that continues a Claude session: the interactive launch, then `--resume` and the session id.
// A launch that fails panics, as InteractiveArgv does.
func (a *ClaudeAdapter) Argv(opts types.SpawnOpts, sessionID string) []string {
	return append(a.InteractiveArgv(opts), "--resume", sessionID)
}

// HeadlessCmd runs Claude Code's print mode for detached workers. A launch that fails panics, as InteractiveArgv does.
func (a *ClaudeAdapter) HeadlessCmd(prompt string, opts types.SpawnOpts) []string {
	settingsFlags, err := settingsArgv(opts)
	if err != nil {
		panic(err)
	}
	pluginFlags, err := pluginArgv(opts)
	if err != nil {
		panic(err)
	}
	flags := append([]string{"-p"}, settingsFlags...)
	flags = append(flags, pluginFlags...)
	flags = append(flags, policy.ContextArgv(claudeContextSwitches, opts)...)
	flags = append(flags, readOnlyArgv(opts)...)
	if opts.Thinking != nil {
		flags = append(flags, a.LaunchArgs(*opts.Thinking)...)
	}
	return shared.BuildHeadlessArgv(ClaudeBin, flags, opts, prompt)
}

// DetectState reads the status reported by Claude's mod or hook shim. A process that signalled or exited non-zero is an error;
// one that exited zero is done.
func (a *ClaudeAdapter) DetectState(ctx context.Context, input types.StateDetectionInput) (orchd.AgentState, error) {
	entry, err := a.presenceOf(ctx, input.Key)
	if err != nil {
		return "", err
	}
	if entry != nil && entry.Status != nil {
		return agentstate.AgentStateFrom(entry.Status.State), nil
	}
	if (input.Signal != nil && *input.Signal != "") || (input.ExitCode != nil && *input.ExitCode != 0) {
		return orchd.AgentStateError, nil
	}
	if input.ExitCode != nil && *input.ExitCode == 0 {
		return orchd.AgentStateDone, nil
	}
	return orchd.AgentStateUnknown, nil
}

// Message is nil: messaging uses the mod's bridge, or keys for the hooks.
func (a *ClaudeAdapter) Message(_ types.MessageRequest) *types.AdapterCommand {
	return nil
}

// ExtractResult prefers the daemon-reported result, then Claude transcript JSONL, then native output.
func (a *ClaudeAdapter) ExtractResult(ctx context.Context, input types.ResultExtractionInput) (*string, error) {
	entry, err := a.presenceOf(ctx, input.Key)
	if err != nil {
		return nil, err
	}
	var result, statusTranscript, statusText *string
	if entry != nil {
		result = entry.Result
		if entry.Status != nil {
			statusTranscript = entry.Status.SessionPath
			statusText = entry.Status.LastText
		}
	}
	if resultText := textOf(result); resultText != nil {
		return resultText, nil
	}
	transcript := input.SessionPath
	if transcript == nil {
		transcript = statusTranscript
	}
	if transcriptText := shared.LastAssistantFromJsonl(ReadTextFile(transcript)); transcriptText != nil {
		return transcriptText, nil
	}
	if outputText := shared.LastAssistantFromJsonl(input.Output); outputText != nil {
		return outputText, nil
	}
	// Claude's print mode normally emits plain final text rather than JSONL.
	if plainOutput := textOf(input.Output); plainOutput != nil {
		return plainOutput, nil
	}
	return textOf(statusText), nil
}

// ReadSessionView reads the transcript tail for the last assistant text; state stays presence-driven.
func (a *ClaudeAdapter) ReadSessionView(input types.SessionViewInput) *orchd.SessionView {
	raw := ReadTextFile(input.SessionPath)
	if raw == nil {
		raw = input.Output
	}
	last := shared.LastAssistantFromJsonl(raw)
	if last == nil {
		return nil
	}
	return &orchd.SessionView{LastText: last}
}

// InstallShim writes orch's private Claude settings file. orch ships no Claude subagent definitions, and skills are
// written once by setup into the configured roots rather than once per adapter.
func (a *ClaudeAdapter) InstallShim(orchDir types.OrchDir, settingsValue types.OrchSettings, logger types.Logger, _ *types.ShimInstallOpts) error {
	return installClaudeExtensions(os.Getenv, os.Stdout, logger, orchDir, settingsValue, a.packageRoot)
}

// DiagnoseShim verifies both extensions InstallShim writes: the hooks first, then the plugin.
func (a *ClaudeAdapter) DiagnoseShim(orchDir types.OrchDir, settingsValue types.OrchSettings, logger types.Logger) (types.CheckResult, error) {
	hooks := DiagnoseClaudeHooks(os.Getenv, a.packageRoot, orchDir, settingsValue, logger)
	if hooks.Status != types.CheckStatusOk {
		return hooks, nil
	}
	refusal := claudeRefusal(settingsValue.Timeouts.AdapterCommandMS, run.Exec)
	plugin := DiagnoseClaudePlugin(os.Getenv, a.packageRoot, orchDir, settingsValue, logger, refusal)
	if plugin.Status != types.CheckStatusOk {
		return plugin, nil
	}
	plugin.Detail = plugin.Detail + "; " + hooks.Detail
	return plugin, nil
}

// Sync rewrites the worker connector switch and the plugin derived from orch's settings, returning the path written or nil.
// A failure panics, as the TypeScript throws, since the role has no error to return.
func (a *ClaudeAdapter) Sync(orchDir types.OrchDir, settingsValue types.OrchSettings) *string {
	path, err := SyncWorkerSettings(os.Getenv, a.packageRoot, orchDir, settingsValue)
	if err != nil {
		panic(err)
	}
	return path
}

// Installed is the installed Claude's version, or nil when it is not installed or does not say.
func (a *ClaudeAdapter) Installed(timeoutMs int64) *string {
	return InstalledBinaryVersion(os.Getenv, ClaudeBin, stdruntime.GOOS, timeoutMs, runClaudeVersion)
}

// claudeHarnessModels converts Claude's model rows to orch's model listing.
func claudeHarnessModels(rows []ClaudeModel) []orchd.HarnessModel {
	models := make([]orchd.HarnessModel, 0, len(rows))
	for _, row := range rows {
		model := orchd.HarnessModel{Spec: row.Spec}
		if row.Label != "" {
			label := row.Label
			model.Label = &label
		}
		if row.Resolved != "" {
			resolved := row.Resolved
			model.Resolved = &resolved
		}
		models = append(models, model)
	}
	return models
}

// ListModels reads Claude's models from the initialize answer of its model query.
func (a *ClaudeAdapter) ListModels(catalogue types.ModelCatalogue) []orchd.HarnessModel {
	request := ClaudeModelsRequest
	return claudeHarnessModels(ParseClaudeModelsOutput(catalogue.Read(ClaudeBin, ClaudeModelsArgv, &request)))
}

// WarmModels refreshes Claude's model listing in the catalogue.
func (a *ClaudeAdapter) WarmModels(ctx context.Context, catalogue types.ModelCatalogue) error {
	request := ClaudeModelsRequest
	return catalogue.Warm(ctx, ClaudeBin, ClaudeModelsArgv, &request)
}
