package adapters

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	stdruntime "runtime"
	"slices"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	claude "github.com/BryanCE/orch/packages/orch-go/internal/extensions/claude"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	sessionenv "github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// claudeBin is the executable of Claude Code.
const claudeBin = "claude"

// claudeCompactWindowEnv is Claude's token count at which a session compacts its conversation.
const claudeCompactWindowEnv = "CLAUDE_CODE_AUTO_COMPACT_WINDOW"

// claudeAIMCPEnv is Claude's switch for the claude.ai connectors, which `--strict-mcp-config` does not name.
const claudeAIMCPEnv = "ENABLE_CLAUDEAI_MCP_SERVERS"

// modelsArgv are the arguments of the query that lists Claude's models.
func (a *claudeAdapter) modelsArgv() []string {
	return []string{"-p", "--setting-sources", "", "--no-session-persistence", "--input-format", "stream-json", "--output-format", "stream-json", "--verbose"}
}

// claudeModelsRequest is the stream-json `initialize` control request the model query writes.
const claudeModelsRequest = "{\"type\":\"control_request\",\"request_id\":\"models\",\"request\":{\"subtype\":\"initialize\"}}\n"

type claudeModelInfo struct {
	Value         string `json:"value"`
	DisplayName   string `json:"displayName"`
	ResolvedModel string `json:"resolvedModel"`
}

type claudeInitializeReply struct {
	Response struct {
		Response struct {
			Models []claudeModelInfo `json:"models"`
		} `json:"response"`
	} `json:"response"`
}

func (info claudeModelInfo) row() []orchd.HarnessModel {
	if info.Value == "" {
		return nil
	}
	model := orchd.HarnessModel{Spec: info.Value}
	if info.DisplayName != "" {
		model.Label = info.DisplayName
	}
	if info.ResolvedModel != "" && info.ResolvedModel != info.Value {
		model.Resolved = info.ResolvedModel
	}
	return []orchd.HarnessModel{model}
}

// parseClaudeModelsOutput reads the models in the initialize control response.
func parseClaudeModelsOutput(stdout string) []orchd.HarnessModel {
	for _, line := range strings.Split(strings.ReplaceAll(stdout, "\r\n", "\n"), "\n") {
		if !strings.Contains(line, "control_response") {
			continue
		}
		reply, err := decodeLoose[claudeInitializeReply]([]byte(line))
		if err != nil || reply.Response.Response.Models == nil {
			continue
		}
		out := make([]orchd.HarnessModel, 0)
		for _, entry := range reply.Response.Response.Models {
			out = append(out, entry.row()...)
		}
		return out
	}
	return []orchd.HarnessModel{}
}

// textOf is the text a value holds, absent when it holds none, as the TypeScript textValue reads it.
func textOf(value orchd.Optional[string]) orchd.Optional[string] {
	if !value.Set {
		return value
	}
	return orchd.NonEmpty(js.Trim(value.Value))
}

type workerSettingsRead struct {
	kind   string
	reason string
	Value  *schema.Value
}

func readWorkerSettings(path string) workerSettingsRead {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return workerSettingsRead{kind: "absent"}
		}
		return workerSettingsRead{kind: "unreadable", reason: "cannot read " + path + ": " + err.Error()}
	}
	value, err := schema.Decode(data)
	if err != nil || value.Kind != schema.Object {
		return workerSettingsRead{kind: "malformed", reason: "malformed " + path}
	}
	return workerSettingsRead{kind: "ok", Value: value}
}

func installSettingsOrEmpty(path string) (*schema.Value, error) {
	read := readWorkerSettings(path)
	switch read.kind {
	case "ok":
		return read.Value, nil
	case "absent":
		return newObjectValue(), nil
	default:
		return nil, errors.New(read.reason)
	}
}

func installSettingsForLaunch(path string) (*schema.Value, error) {
	read := readWorkerSettings(path)
	if read.kind == "absent" {
		return nil, errors.New("no " + path + "; run orch setup")
	}
	if read.kind != "ok" {
		return nil, errors.New(read.reason + "; fix the JSON by hand, then run orch setup")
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
	err = eachClaudeHookEvent(func(event string) error {
		if hooks.Get(event) == nil {
			return errors.New(path + " lacks orch's hooks; run orch setup")
		}
		return nil
	})
	if err != nil {
		return nil, err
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

// withConnectorSwitch installs the worker policy's Claude connector setting.
func withConnectorSwitch(current *schema.Value, worker types.WorkerPolicy) *schema.Value {
	out := cloneObject(current)
	util.RemoveObjectField(out, "env")
	env := cloneObject(current.Get("env"))
	util.RemoveObjectField(env, claudeCompactWindowEnv)
	util.RemoveObjectField(env, claudeAIMCPEnv)
	if !worker.InheritMcp {
		env.Set(claudeAIMCPEnv, newStringValue("false"))
	}
	if len(env.Keys) > 0 {
		out.Set("env", env)
	}
	return out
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
	plugins.Set(claudePluginID, newBoolValue(false))
	out.Set("enabledPlugins", plugins)
	return out
}

// withOrchKeys returns worker settings without hooks and with orch's plugin disabled and its connector policy.
func withOrchKeys(current *schema.Value, settingsValue types.OrchSettings) *schema.Value {
	out := cloneObject(current)
	util.RemoveObjectField(out, "hooks")
	return withConnectorSwitch(withWorkerPlugin(out), policy.WorkerPolicyFrom(settingsValue))
}

// throughTemporary writes text beside a target and always removes the temporary file.
func throughTemporary(file, text string, publish func(string) error) (err error) {
	if err := os.MkdirAll(filepath.Dir(file), 0o777); err != nil {
		return err
	}
	temporary := settings.SettingsTemporaryPath(file, os.Getpid())
	defer func() {
		removeErr := os.Remove(temporary)
		if errors.Is(removeErr, os.ErrNotExist) {
			removeErr = nil
		}
		err = errors.Join(err, removeErr)
	}()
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

// writeWorkerSettings atomically replaces the derived settings file.
func writeWorkerSettings(file string, contents *schema.Value) error {
	return throughTemporary(file, settingsText(contents), func(temporary string) error { return util.ReplaceFile(temporary, file) })
}

// publishSnapshot writes a content-addressed worker snapshot without replacing an existing file.
func publishSnapshot(file, text string) error {
	return throughTemporary(file, text, func(temporary string) error {
		err := os.Link(temporary, file)
		if errors.Is(err, os.ErrExist) {
			return nil
		}
		return err
	})
}

// publishWorkerSettings writes the install settings with one worker policy and returns its digest path.
func publishWorkerSettings(install string, current *schema.Value, worker types.WorkerPolicy, settingsValue types.OrchSettings) (string, error) {
	text := settingsText(withConnectorSwitch(current, worker))
	digest := sha256.Sum256([]byte(text))
	file := claudeWorkerSettingsPath(install, hex.EncodeToString(digest[:]))
	if err := publishSnapshot(file, text); err != nil {
		return "", err
	}
	return file, nil
}

// claudeHooks builds orch's hook entries, one per Claude hook event, each running the hook binary with its event name.
func claudeHooks() (*schema.Value, error) {
	hooks := newObjectValue()
	err := eachClaudeHookEvent(func(event string) error {
		commandLine, err := claudeHookCommand(event)
		if err != nil {
			return err
		}
		command := newObjectValue()
		command.Set("type", newStringValue("command"))
		command.Set("command", newStringValue(commandLine))
		entry := newObjectValue()
		if matcher, ok := claudeHookMatcher(event); ok {
			entry.Set("matcher", newStringValue(matcher))
		}
		entry.Set("hooks", newArrayValue(command))
		hooks.Set(event, newArrayValue(entry))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return hooks, nil
}

// claudeHooksExtensionId names the classic hooks extension: SessionStart reports the session before any prompt; UserPromptSubmit reports each prompt Claude takes.
const claudeHooksExtensionId = "hooks"

// claudeLifecycleText is the text a running Claude session takes for each lifecycle verb; it has none for reload or restart.
func claudeLifecycleText(verb types.LifecycleVerb) (string, bool) {
	switch verb {
	case types.LifecycleVerbReset:
		return "/clear", true
	case types.LifecycleVerbReload, types.LifecycleVerbRestart:
		return "", false
	}
	return "", false
}

// runsHooks reports whether a launch runs the classic hooks extension.
func runsHooks(opts types.SpawnOpts) bool {
	return opts.Extension.Set && opts.Extension.Value == claudeHooksExtensionId
}

// claudeInstall is the install file a launch reads, and the function that reads it with the checks its extension needs.
type claudeInstall struct {
	File  string
	value func() (*schema.Value, error)
}

// launchInstall is the install file a launch under opts reads.
func launchInstall(opts types.SpawnOpts, orchDir types.OrchDir) claudeInstall {
	if !runsHooks(opts) {
		file := claudeSettingsPath(orchDir)
		return claudeInstall{File: file, value: func() (*schema.Value, error) { return installSettingsForLaunch(file) }}
	}
	file := claudeHooksSettingsPath(orchDir)
	return claudeInstall{File: file, value: func() (*schema.Value, error) { return hooksSettingsForLaunch(file) }}
}

// workerSettingsFile is the settings file a launch under worker passes Claude: the install file with the worker's
// connector switch and plugin, named for the digest of its text.
func workerSettingsFile(install claudeInstall, worker types.WorkerPolicy) (string, error) {
	current, err := install.value()
	if err != nil {
		return "", err
	}
	return publishWorkerSettings(install.File, withWorkerPlugin(current), worker, types.OrchSettings{})
}

// settingsArgv loads orch's settings into a session orch spawns, and into no other session.
func settingsArgv(opts types.SpawnOpts) ([]string, error) {
	if !opts.OrchDir.Set {
		return []string{}, nil
	}
	install := launchInstall(opts, opts.OrchDir.Value)
	if opts.Workers == nil {
		if runsHooks(opts) {
			if _, err := install.value(); err != nil {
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
	if !opts.OrchDir.Set || runsHooks(opts) {
		return []string{}, nil
	}
	directory := claudePluginDir(opts.OrchDir.Value)
	mod := filepath.Join(directory, claudeModFile)
	if _, err := os.Stat(mod); err != nil {
		return nil, fmt.Errorf("no %s; run orch setup", mod)
	}
	return []string{"--plugin-dir", directory}, nil
}

// readOnlyArgv is Claude's `--tools` for a read-only worker: the tools that read, and the two that write when it has an output directory.
func readOnlyArgv(opts types.SpawnOpts, tools types.ToolVocabulary) []string {
	if opts.Workers == nil || opts.Workers.ReadOnly == nil {
		return []string{}
	}
	return []string{"--tools", strings.Join(policy.ReadOnlyTools(tools, *opts.Workers.ReadOnly), ",")}
}

// expectedWorkerSettings reads the worker settings file as orch writes it: the user's keys beside orch's values.
func expectedWorkerSettings(settingsPath string, settingsValue types.OrchSettings) (*schema.Value, *schema.Value, error) {
	current, err := installSettingsOrEmpty(settingsPath)
	if err != nil {
		return nil, nil, errors.New(err.Error() + "; fix the JSON by hand, then run orch setup")
	}
	return current, withOrchKeys(current, settingsValue), nil
}

// expectedHooksSettings is the hooks install file: the mod install file's keys with orch's hook entries.
func expectedHooksSettings(installed *schema.Value) (*schema.Value, error) {
	hooks, err := claudeHooks()
	if err != nil {
		return nil, err
	}
	out := cloneObject(installed)
	out.Set("hooks", hooks)
	return out, nil
}

// syncDerivedFile rewrites a file orch derives whole when its text differs. True when it wrote.
func syncDerivedFile(file string, contents *schema.Value) (bool, error) {
	if old := shared.FileText(orchd.Some(file)); old.Set && old.Value == settingsText(contents) {
		return false, nil
	}
	if err := writeWorkerSettings(file, contents); err != nil {
		return false, err
	}
	return true, nil
}

// syncWorkerSettings rewrites the worker settings, the hooks file and the plugin files when a settings change left them
// behind: the settings path written, or nil.
func syncWorkerSettings(root string, orchDir types.OrchDir, settingsValue types.OrchSettings) (*string, error) {
	settingsPath := claudeSettingsPath(orchDir)
	current, expected, err := expectedWorkerSettings(settingsPath, settingsValue)
	if err != nil {
		return nil, err
	}
	wrote := false
	if !sameJSON(current, expected) {
		if err := writeWorkerSettings(settingsPath, expected); err != nil {
			return nil, err
		}
		wrote = true
	}
	expectedHooks, err := expectedHooksSettings(expected)
	if err != nil {
		return nil, err
	}
	hooksWrote, err := syncDerivedFile(claudeHooksSettingsPath(orchDir), expectedHooks)
	if err != nil {
		return nil, err
	}
	wrote = hooksWrote || wrote
	pluginWrote, err := syncBuiltPlugin(root, orchDir, settingsValue)
	if err != nil {
		return nil, err
	}
	wrote = pluginWrote || wrote
	if wrote {
		return &settingsPath, nil
	}
	return nil, nil
}

// syncBuiltPlugin rewrites the plugin files that differ from the built plugin, and reports whether it
// wrote any. A plugin that was never built has nothing to sync.
func syncBuiltPlugin(root string, orchDir types.OrchDir, settingsValue types.OrchSettings) (bool, error) {
	files, err := expectedPluginFiles(root, orchDir, settingsValue)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return syncPluginFiles(orchDir, files)
}

func expectedPluginFiles(root string, orchDir types.OrchDir, settingsValue types.OrchSettings) (map[string]string, error) {
	mod, err := os.ReadFile(claudeModBundlePath(root))
	if err != nil {
		return nil, err
	}
	manifest, err := util.PackageManifestAt()
	if err != nil {
		return nil, err
	}
	return claudePluginFiles(orchDir, settingsValue, manifest.Version, string(mod)), nil
}

// syncPluginFiles replaces each differing plugin file as a whole.
func syncPluginFiles(orchDir types.OrchDir, files map[string]string) (bool, error) {
	wrote := false
	for relative, contents := range files {
		file := filepath.Join(claudePluginDir(orchDir), relative)
		old, err := os.ReadFile(file)
		if err == nil && string(old) == contents {
			continue
		}
		if err := throughTemporary(file, contents, func(tmp string) error { return util.ReplaceFile(tmp, file) }); err != nil {
			return wrote, err
		}
		wrote = true
	}
	return wrote, nil
}

// sortedRelativePaths lists the plugin files' relative paths in order, so a check names the same stale file every time.
func sortedRelativePaths(files map[string]string) []string {
	return slices.Sorted(maps.Keys(files))
}

// leadSettingsValue is the user's Claude settings with orch's plugin enabled, keeping the user's valid marketplace and plugin objects.
func leadSettingsValue(current *schema.Value, orchDir types.OrchDir) (*schema.Value, error) {
	var userSettings claudeUserSettings
	if err := json.Unmarshal(schema.Encode(current), &userSettings); err != nil {
		return nil, err
	}
	data, err := json.Marshal(withLeadPlugin(userSettings, orchDir))
	if err != nil {
		return nil, err
	}
	return schema.Decode(data)
}

// installLeadSettings enables orch's plugin in the user's Claude settings. An unreadable file is reported and left unchanged.
func installLeadSettings(getenv func(string) string, out io.Writer, orchDir types.OrchDir) error {
	file := claudeUserSettingsPath(getenv)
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
	return writeWorkerSettings(file, expected)
}

// missingFromInstall reports a file the install lacks, with the command that reinstalls orch.
// warnMissingFromInstall logs the event and tells the user a file is missing from the install.
func warnMissingFromInstall(out io.Writer, logger types.Logger, event string, file string) error {
	logger.Warn(event, orchlog.Text("path", file))
	return missingFromInstall(out, file)
}

func missingFromInstall(out io.Writer, file string) error {
	command, err := reinstallCommand()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "  warning: %s is missing from the install; fix: %s\n", file, command)
	return err
}

// writeClaudeSettings writes the worker settings and the hooks settings derived from them.
func writeClaudeSettings(out io.Writer, orchDir types.OrchDir, settingsValue types.OrchSettings) error {
	settingsPath := claudeSettingsPath(orchDir)
	_, expected, err := expectedWorkerSettings(settingsPath, settingsValue)
	if err != nil {
		return err
	}
	if err := writeWorkerSettings(settingsPath, expected); err != nil {
		return err
	}
	hooksPath := claudeHooksSettingsPath(orchDir)
	hooks, err := expectedHooksSettings(expected)
	if err != nil {
		return err
	}
	if err := writeWorkerSettings(hooksPath, hooks); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Claude Code hooks: wrote %s\n", hooksPath)
	return err
}

// warnIfShimMissing warns when the install has no Claude hook shim beside the binary.
func warnIfShimMissing(out io.Writer, logger types.Logger) error {
	shim, err := util.Sibling(util.BinaryClaudeHook)
	if err != nil {
		return err
	}
	if _, err := os.Stat(shim); err != nil {
		return warnMissingFromInstall(out, logger, "claude.shim-missing", shim)
	}
	return nil
}

// writeMarketplace writes the plugin marketplace file when it differs from orch's.
func writeMarketplace(orchDir types.OrchDir) error {
	marketplace := claudeMarketplaceFile(orchDir)
	if old := shared.FileText(orchd.Some(marketplace)); old.Set && old.Value == claudeMarketplaceText {
		return nil
	}
	return throughTemporary(marketplace, claudeMarketplaceText, func(temporary string) error { return util.ReplaceFile(temporary, marketplace) })
}

// installClaudeExtensions installs both extensions: the worker settings, the hooks settings with the hook shim, and the built plugin.
func installClaudeExtensions(getenv func(string) string, out io.Writer, logger types.Logger, orchDir types.OrchDir, settingsValue types.OrchSettings, pkgRoot string) error {
	if err := writeClaudeSettings(out, orchDir, settingsValue); err != nil {
		return err
	}
	if err := warnIfShimMissing(out, logger); err != nil {
		return err
	}
	files, err := expectedPluginFiles(pkgRoot, orchDir, settingsValue)
	if errors.Is(err, os.ErrNotExist) {
		return warnMissingFromInstall(out, logger, "claude.mod-missing", claudeModBundlePath(pkgRoot))
	}
	if err != nil {
		return err
	}
	if _, err := syncPluginFiles(orchDir, files); err != nil {
		return err
	}
	if err := writeMarketplace(orchDir); err != nil {
		return err
	}
	if err := installLeadSettings(getenv, out, orchDir); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Claude Code plugin: wrote %s\n", claudePluginDir(orchDir))
	return err
}

func claudeDiagnostic(id, label string, status types.CheckStatus, detail string) types.CheckResult {
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: status, Detail: detail}}
}

func claudeDiagnosticCheck(id, label string) func(types.CheckStatus, string) types.CheckResult {
	return func(status types.CheckStatus, detail string) types.CheckResult {
		return claudeDiagnostic(id, label, status, detail)
	}
}

// diagnoseClaudeShim checks orch's private Claude settings file, plugin and user settings against what setup would write.
func diagnoseClaudeShim(getenv func(string) string, root string, orchDir types.OrchDir, settingsValue types.OrchSettings, logger types.Logger) types.CheckResult {
	check := claudeDiagnosticCheck("claude-plugin", "Claude plugin")
	rewrite := func(detail string) types.CheckResult {
		result := check(types.CheckStatusWarn, detail)
		result.Fix = &orchd.CheckFix{Description: "rewrite orch's Claude settings and plugin"}
		result.Apply = func() error { return installClaudeExtensions(getenv, os.Stdout, logger, orchDir, settingsValue, root) }
		return result
	}
	settingsPath := claudeSettingsPath(orchDir)
	fileSettings, err := installSettingsOrEmpty(settingsPath)
	// A file orch cannot parse holds the user's keys too; rewriting it would lose them.
	if err != nil {
		return check(types.CheckStatusFail, err.Error()+"; fix the JSON by hand")
	}
	userPath := claudeUserSettingsPath(getenv)
	userSettings, err := installSettingsOrEmpty(userPath)
	if err != nil {
		return check(types.CheckStatusFail, err.Error()+"; fix the JSON by hand")
	}
	files, err := expectedPluginFiles(root, orchDir, settingsValue)
	if err != nil {
		return check(types.CheckStatusWarn, claudeModBundlePath(root)+" is missing; fix: run orch setup")
	}
	if !sameJSON(fileSettings, withOrchKeys(fileSettings, settingsValue)) {
		return rewrite("missing or stale " + settingsPath)
	}
	for _, relative := range sortedRelativePaths(files) {
		file := filepath.Join(claudePluginDir(orchDir), relative)
		if old := shared.FileText(orchd.Some(file)); !old.Set || old.Value != files[relative] {
			return rewrite("missing or stale " + file)
		}
	}
	marketplace := claudeMarketplaceFile(orchDir)
	if old := shared.FileText(orchd.Some(marketplace)); !old.Set || old.Value != claudeMarketplaceText {
		return rewrite("missing or stale " + marketplace)
	}
	leadExpected, err := leadSettingsValue(userSettings, orchDir)
	if err != nil {
		return check(types.CheckStatusFail, err.Error())
	}
	if !sameJSON(userSettings, leadExpected) {
		return rewrite("missing or stale " + userPath)
	}
	return check(types.CheckStatusOk, "orch's Claude plugin is current ("+claudePluginDir(orchDir)+")")
}

// diagnoseClaudeHooks checks orch's hooks settings file and the hook shim it runs against what setup would write.
func diagnoseClaudeHooks(getenv func(string) string, root string, orchDir types.OrchDir, settingsValue types.OrchSettings, logger types.Logger) types.CheckResult {
	check := claudeDiagnosticCheck("claude-hooks", "Claude hooks shim")
	hooksPath := claudeHooksSettingsPath(orchDir)
	fileSettings, err := installSettingsOrEmpty(claudeSettingsPath(orchDir))
	if err != nil {
		return check(types.CheckStatusFail, err.Error()+"; fix the JSON by hand")
	}
	shim, err := util.Sibling(util.BinaryClaudeHook)
	if err != nil {
		return check(types.CheckStatusFail, err.Error())
	}
	if _, err := os.Stat(shim); err != nil {
		return check(types.CheckStatusWarn, shim+" is missing; fix: run orch setup")
	}
	expected, err := expectedHooksSettings(withOrchKeys(fileSettings, settingsValue))
	if err != nil {
		return check(types.CheckStatusFail, err.Error())
	}
	if old := shared.FileText(orchd.Some(hooksPath)); old.Set && old.Value == settingsText(expected) {
		return check(types.CheckStatusOk, "all orch Claude hooks are current ("+shim+")")
	}
	result := check(types.CheckStatusWarn, "missing or stale orch Claude hooks in "+hooksPath)
	result.Fix = &orchd.CheckFix{Description: "rewrite orch's Claude settings, hooks and plugin"}
	result.Apply = func() error { return installClaudeExtensions(getenv, os.Stdout, logger, orchDir, settingsValue, root) }
	return result
}

// pluginRefusal asks the installed Claude whether it loads the plugin at a directory: the reason it does not, or nil when it does.
type pluginRefusal func(context.Context, string) (*string, error)

type validateFile struct {
	Errors []struct {
		Message types.Null[string] `json:"message"`
	} `json:"errors"`
}

type validateReport struct {
	Success  types.Null[bool] `json:"success"`
	Manifest validateFile     `json:"manifest"`
	Contents []validateFile   `json:"contents"`
}

// reportedRefusal is the first error of a `claude plugin validate --json` report.
func reportedRefusal(report validateReport) *string {
	if !report.Success.Set || report.Success.Value {
		return nil
	}
	for _, file := range append([]validateFile{report.Manifest}, report.Contents...) {
		for _, found := range file.Errors {
			if found.Message.Set {
				return &found.Message.Value
			}
		}
	}
	message := "claude plugin validate failed"
	return &message
}

// claudeRefusal asks the installed Claude to validate the plugin, the way it does before a session loads it.
// No Claude on PATH gives nil: the install check reports that.
func claudeRefusal(timeoutMs int64, runner run.Runner) pluginRefusal {
	return func(ctx context.Context, pluginDir string) (*string, error) {
		ctx, cancel := context.WithTimeout(ctx, time.Duration(timeoutMs)*time.Millisecond)
		defer cancel()
		stdout, err := runner(ctx, run.Command{Name: claudeBin, Args: []string{"plugin", "validate", pluginDir, "--json"}})
		if err != nil && errors.Is(err, exec.ErrNotFound) {
			return nil, nil
		}
		report, parseErr := decodeLoose[validateReport](stdout)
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

// diagnoseClaudePlugin checks that the plugin files are current and that the installed Claude loads the mod they hold.
func diagnoseClaudePlugin(ctx context.Context, getenv func(string) string, root string, orchDir types.OrchDir, settingsValue types.OrchSettings, logger types.Logger, refusal pluginRefusal) types.CheckResult {
	files := diagnoseClaudeShim(getenv, root, orchDir, settingsValue, logger)
	if files.Status != types.CheckStatusOk {
		return files
	}
	refused, err := refusal(ctx, claudePluginDir(orchDir))
	// No rewrite fixes this: the mod and the installed Claude disagree on the mods API.
	if err != nil {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: files.Id, Label: files.Label, Status: types.CheckStatusFail, Detail: "the installed Claude does not load the mod of orch: " + err.Error()}}
	}
	if refused == nil {
		return files
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: files.Id, Label: files.Label, Status: types.CheckStatusFail, Detail: "the installed Claude does not load the mod of orch: " + *refused}}
}

// claudeAdapter is the Claude Code adapter. The mod or the hook shim reports presence: `idle` at session start and
// after `/clear`, `working` on each prompt, `asking` on a turn ending on a question, and `done`,
// `aborted` or `error` at the turn's end. Both ask orchd to rule on Bash, Edit and Write calls
// through the `tool-gate` RPC.
type claudeAdapter struct {
	packageRoot string
	// book is the presence the presence and result reads go through.
	book *presence.Book
}

// newClaudeAdapter builds Claude's adapter. packageRoot is the installed orch package, which ships the mod and the hook shim;
// book is the presence its reads go through.
func newClaudeAdapter(packageRoot string, book *presence.Book) *claudeAdapter {
	return &claudeAdapter{packageRoot: packageRoot, book: book}
}

// presenceOf is the presence entry of the key in the input, or nil when the input names no key.
func (a *claudeAdapter) presenceOf(ctx context.Context, key orchd.Optional[string]) (*types.PresenceEntry, error) {
	if !key.Set {
		return nil, nil
	}
	return a.book.PresenceEntry(ctx, types.AgentId(key.Value))
}

// claudeSessionEnv is the session variables Claude Code exports: its marker, its per-session UUID and its pid.
func claudeSessionEnv() (marker, sessionID, sessionPID orchd.Optional[string]) {
	for _, env := range sessionenv.HarnessSessionEnvs() {
		if env.ID == orchd.Claude {
			return env.Marker, env.SessionID, env.SessionPID
		}
	}
	return orchd.Optional[string]{}, orchd.Optional[string]{}, orchd.Optional[string]{}
}

// declared is Claude's capabilities as the adapter registry reads them.
func (a *claudeAdapter) declared() types.AgentAdapter {
	marker, sessionID, sessionPID := claudeSessionEnv()
	install := "curl -fsSL https://claude.ai/install.sh | bash"
	installCommands := types.InstallCommands{types.HostOsLinux: install, types.HostOsDarwin: install, types.HostOsWindows: "irm https://claude.ai/install.ps1 | iex"}
	return types.AgentAdapter{
		Id:               orchd.Claude,
		Harness:          a,
		Install:          types.Prerequisite{Install: &installCommands, SignIn: orchd.Some("claude auth")},
		SkillsDir:        orchd.Some("~/.claude/skills"),
		Thinking:         a,
		LifecycleControl: a,
		SessionView:      a,
		Shim:             a,
		SettingsFile:     a,
		Models:           a,
		ModelWarm:        a,
		// Claude takes one compaction point per launch.
		Compaction: shared.LaunchCompaction(func(tokens float64) types.CompactionLaunch {
			return types.CompactionLaunch{Env: map[string]string{claudeCompactWindowEnv: js.Number(tokens)}, Args: []string{}}
		}, []string{claudeCompactWindowEnv}),
		Extensions: types.Extensions{
			{
				Id:        "mod",
				Bridge:    &types.BridgeRole{Takes: []types.BridgeAction{"dispatch", "message", "answer", "abort", "model"}, Asks: types.BridgeAskModeTurn},
				Supported: orchd.Some(claude.ClaudeModSupported),
			},
			{
				Id:        claudeHooksExtensionId,
				Hooks:     &types.HookReportRole{Reports: []types.HookReport{types.HookReportStart, types.HookReportPrompt}},
				Supported: orchd.Some(claude.ClaudeHooksSupported),
			},
		},
		Version:     a,
		Resume:      a,
		CommandGate: true,
		ReadOnly: types.ReadOnlyRole{Tools: types.ToolVocabulary{
			Reads: claude.ToolClassRead.Names(), Writes: claude.ToolClassWrite.Names(),
			PathField: claude.PathField, Shells: claude.ToolClassShell.Names(),
		}},
		SessionEnvMarker: marker,
		SessionIdEnv:     sessionID,
		SessionPidEnv:    sessionPID,
	}
}

// LaunchArgs is Claude's `--effort` flag for a thinking level.
func (a *claudeAdapter) LaunchArgs(level types.ThinkingLevel) []string {
	effort, ok := claude.EffortOf(level)
	if !ok {
		return []string{}
	}
	return []string{"--effort", effort}
}

// Set does nothing: Claude effort is launch-only, and running sessions cannot change it.
func (a *claudeAdapter) Set(_ types.ThinkingLevel) {}

// LifecycleCmd returns the slash-command text for a lifecycle verb. `/clear` starts a fresh conversation; the mod then reports it idle.
func (a *claudeAdapter) LifecycleCmd(verb types.LifecycleVerb) *types.LifecycleCommand {
	text, ok := claudeLifecycleText(verb)
	if !ok {
		return nil
	}
	return &types.LifecycleCommand{Text: text}
}

func (a *claudeAdapter) claudeArgv(opts types.SpawnOpts, headless bool, prompt string) ([]string, error) {
	flags, err := claudeLaunchFlags(a, opts)
	if err != nil {
		return nil, err
	}
	if headless {
		return shared.BuildHeadlessArgv(claudeBin, append([]string{"-p"}, flags...), opts, prompt), nil
	}
	return append(shared.BuildInteractiveArgv(claudeBin, opts), flags...), nil
}

func claudeLaunchFlags(a *claudeAdapter, opts types.SpawnOpts) ([]string, error) {
	settingsFlags, err := settingsArgv(opts)
	if err != nil {
		return nil, err
	}
	pluginFlags, err := pluginArgv(opts)
	if err != nil {
		return nil, err
	}
	flags := append(settingsFlags, pluginFlags...)
	flags = append(flags, policy.ContextArgv(types.ContextSwitches{MCP: []string{"--strict-mcp-config"}, Skills: []string{"--disallowedTools=Skill"}, Lead: []string{"--disallowedTools=Monitor"}}, opts)...)
	flags = append(flags, readOnlyArgv(opts, a.declared().ReadOnly.Tools)...)
	if opts.Thinking.Set {
		flags = append(flags, a.LaunchArgs(opts.Thinking.Value)...)
	}
	return flags, nil
}

// InteractiveArgv builds Claude Code's interactive launch command. A launch whose install file is missing or malformed returns the error.
func (a *claudeAdapter) InteractiveArgv(opts types.SpawnOpts) ([]string, error) {
	return a.claudeArgv(opts, false, "")
}

// Argv builds a terminal launch that continues a Claude session: the interactive launch, then `--resume` and the session id.
func (a *claudeAdapter) Argv(opts types.SpawnOpts, sessionID types.SessionId) ([]string, error) {
	argv, err := a.InteractiveArgv(opts)
	if err != nil {
		return nil, err
	}
	return append(argv, "--resume", string(sessionID)), nil
}

// HeadlessCmd runs Claude Code's print mode for detached workers.
func (a *claudeAdapter) HeadlessCmd(prompt string, opts types.SpawnOpts) ([]string, error) {
	return a.claudeArgv(opts, true, prompt)
}

// DetectState reads the status reported by Claude's mod or hook shim. A process that signalled or exited non-zero is an error;
// one that exited zero is done.
func (a *claudeAdapter) DetectState(ctx context.Context, input types.StateDetectionInput) (orchd.AgentState, error) {
	entry, err := a.presenceOf(ctx, input.Key)
	if err != nil {
		return "", err
	}
	if entry != nil && entry.Status != nil {
		return agentstate.ParseAgentState(entry.Status.State), nil
	}
	if state, ok := shared.ExitedState(input.ExitCode, input.Signal); ok {
		return state, nil
	}
	return orchd.AgentStateUnknown, nil
}

// Message is nil: messaging uses the mod's bridge, or keys for the hooks.
func (a *claudeAdapter) Message(_ types.MessageRequest) *types.AdapterCommand {
	return nil
}

// ExtractResult prefers the daemon-reported result, then Claude transcript JSONL, then native output.
func (a *claudeAdapter) ExtractResult(ctx context.Context, input types.ResultExtractionInput) (orchd.Optional[string], error) {
	entry, err := a.presenceOf(ctx, input.Key)
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	var result, statusTranscript, statusText orchd.Optional[string]
	if entry != nil {
		result = entry.Result
		if entry.Status != nil {
			statusTranscript = entry.Status.SessionPath
			statusText = entry.Status.LastText
		}
	}
	if resultText := textOf(result); resultText.Set {
		return resultText, nil
	}
	transcript := input.SessionPath
	if !transcript.Set {
		transcript = statusTranscript
	}
	if transcriptText := shared.LastAssistantFromJsonl(shared.FileText(transcript)); transcriptText.Set {
		return transcriptText, nil
	}
	if outputText := shared.LastAssistantFromJsonl(input.Output); outputText.Set {
		return outputText, nil
	}
	// Claude's print mode normally emits plain final text rather than JSONL.
	if plainOutput := textOf(input.Output); plainOutput.Set {
		return plainOutput, nil
	}
	return textOf(statusText), nil
}

// ReadSessionView reads the transcript tail for the last assistant text; state stays presence-driven.
func (a *claudeAdapter) ReadSessionView(input types.SessionViewInput) *orchd.SessionView {
	raw := shared.FileText(input.SessionPath)
	if !raw.Set {
		raw = input.Output
	}
	last := shared.LastAssistantFromJsonl(raw)
	if !last.Set {
		return nil
	}
	return &orchd.SessionView{LastText: last.Value}
}

// InstallShim writes orch's private Claude settings file. orch ships no Claude subagent definitions, and skills are
// written once by setup into the configured roots rather than once per adapter.
func (a *claudeAdapter) InstallShim(orchDir types.OrchDir, settingsValue types.OrchSettings, logger types.Logger, _ *types.ShimInstallOpts) error {
	return installClaudeExtensions(os.Getenv, os.Stdout, logger, orchDir, settingsValue, a.packageRoot)
}

// DiagnoseShim verifies both extensions InstallShim writes: the hooks first, then the plugin.
func (a *claudeAdapter) DiagnoseShim(ctx context.Context, orchDir types.OrchDir, settingsValue types.OrchSettings, logger types.Logger) (types.CheckResult, error) {
	hooks := diagnoseClaudeHooks(os.Getenv, a.packageRoot, orchDir, settingsValue, logger)
	if hooks.Status != types.CheckStatusOk {
		return hooks, nil
	}
	refusal := claudeRefusal(settingsValue.Timeouts.AdapterCommandMS, run.Exec)
	plugin := diagnoseClaudePlugin(ctx, os.Getenv, a.packageRoot, orchDir, settingsValue, logger, refusal)
	if plugin.Status != types.CheckStatusOk {
		return plugin, nil
	}
	plugin.Detail = plugin.Detail + "; " + hooks.Detail
	return plugin, nil
}

// Sync rewrites the worker connector switch and the plugin derived from orch's settings, returning the path written or nil.
func (a *claudeAdapter) Sync(orchDir types.OrchDir, settingsValue types.OrchSettings) (*string, error) {
	return syncWorkerSettings(a.packageRoot, orchDir, settingsValue)
}

// Installed is the installed Claude's version, absent when it is not installed or does not say.
func (a *claudeAdapter) Installed(ctx context.Context, timeoutMs int64) orchd.Optional[string] {
	return installedBinaryVersion(ctx, os.Getenv, claudeBin, stdruntime.GOOS, timeoutMs, runClaudeVersion)
}

// ListModels reads Claude's models from the initialize answer of its model query.
func (a *claudeAdapter) ListModels(catalogue types.ModelCatalogue) []orchd.HarnessModel {
	request := claudeModelsRequest
	return parseClaudeModelsOutput(catalogue.Read(claudeBin, a.modelsArgv(), orchd.Some(request)))
}

// WarmModels refreshes Claude's model listing in the catalogue.
func (a *claudeAdapter) WarmModels(ctx context.Context, catalogue types.ModelCatalogue) error {
	request := claudeModelsRequest
	return catalogue.Warm(ctx, claudeBin, a.modelsArgv(), orchd.Some(request))
}
