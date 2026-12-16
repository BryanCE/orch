// The pi agent CLI's adapter: pi runs orch's bridge extension and writes pi's session format.
package adapters

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	daemonclient "github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	sessionenv "github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// piModelRowColumns is the fewest columns a pi model row has.
const piModelRowColumns = 6

// piDefaultProvider is the provider a pi default model is qualified with when its settings name none.
const piDefaultProvider = "openai-codex"

// piExtension is pi's shipped bundle, built from extensions/pi/.
const piExtension types.ExtensionName = "pi-bridge"

// modelsArgv asks pi itself which authenticated models it can run.
func (a *piAdapter) modelsArgv() []string { return []string{"--list-models"} }

// piLifecycleText is the slash-command pi answers for each lifecycle verb.
func piLifecycleText(verb types.LifecycleVerb) (string, bool) {
	switch verb {
	case types.LifecycleVerbReset:
		return "/new", true
	case types.LifecycleVerbReload:
		return "/reload", true
	case types.LifecycleVerbRestart:
		return "/quit", true
	}
	return "", false
}

var ansiPattern = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]`)
var modelHeaderPattern = regexp.MustCompile(`^provider[` + js.SpaceClass + `]+model[` + js.SpaceClass + `]+context\b`)
var modelProviderPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// piAgentDir is pi's own config root, and the files under it orch reads or writes.
func piAgentDir(getenv func(string) string) string {
	return util.ToolDir(getenv, "PI_CODING_AGENT_DIR", ".pi", "agent")
}

func piExtensionDir(getenv func(string) string) string {
	return filepath.Join(piAgentDir(getenv), "extensions")
}

// modelFlags are the two flags a pi-shaped CLI spells its model tokens with.
type modelFlags struct {
	model string
	cycle string
}

// modelSelectionArgv gives the tokens that pick a launch model and, when configured, hand the harness the quicklist its
// own picker cycles. Each harness names its two flags; the quicklist is one comma-separated argument. It is never a gate.
func modelSelectionArgv(flags modelFlags, opts types.SpawnOpts) []string {
	argv := []string{}
	if opts.Model.Set && opts.Model.Value != "" {
		argv = append(argv, flags.model, opts.Model.Value)
	}
	patterns := ""
	if len(opts.PreferredModels) > 0 {
		patterns = strings.Join(opts.PreferredModels, ",")
	}
	if patterns != "" {
		argv = append(argv, flags.cycle, patterns)
	}
	return argv
}

// toolPolicyArgv gives the tool-gating flags for one worker: unrestricted unless the policy names an allowlist.
// dropBuiltinTools is the harness's own spelling of "built-ins off, extension tools on".
func toolPolicyArgv(dropBuiltinTools string, workers *types.WorkerPolicy, tools orchd.Optional[string]) []string {
	allow := ""
	if tools.Set {
		allow = tools.Value
	} else if workers != nil && len(workers.AllowTools) > 0 {
		allow = strings.Join(workers.AllowTools, ",")
	}
	argv := []string{}
	if workers != nil && !workers.BuiltinTools {
		argv = append(argv, dropBuiltinTools)
	}
	if allow != "" {
		argv = append(argv, "--tools", allow)
	}
	return argv
}

// bridgeModelArgv gives the model tokens of a pi-shaped CLI: `--model` selects the session's model, `--models` fills its Ctrl+P cycle.
func bridgeModelArgv(opts types.SpawnOpts) []string {
	return modelSelectionArgv(modelFlags{model: "--model", cycle: "--models"}, opts)
}

// parsePiModelsOutput parses pi's supported `--list-models` table into orch's provider/id vocabulary.
// pi exposes its built-in and authenticated custom registry through this CLI command rather than a stable models file.
func parsePiModelsOutput(output string) []orchd.HarnessModel {
	var lines []string
	for _, line := range strings.Split(ansiPattern.ReplaceAllString(output, ""), "\n") {
		if trimmed := js.Trim(line); trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	header := -1
	for index, line := range lines {
		if modelHeaderPattern.MatchString(line) {
			header = index
			break
		}
	}
	models := []orchd.HarnessModel{}
	if header < 0 {
		return models
	}
	seen := map[string]bool{}
	for _, line := range lines[header+1:] {
		columns := js.Fields(line)
		if len(columns) < piModelRowColumns || !modelProviderPattern.MatchString(columns[0]) {
			continue
		}
		spec := columns[0] + "/" + columns[1]
		if seen[spec] {
			continue
		}
		seen[spec] = true
		models = append(models, orchd.HarnessModel{Spec: spec})
	}
	return models
}

// settingsDefaultModel gives the `provider/model` a pi-flavour build launches on, or nothing when it names no model of its own.
func settingsDefaultModel(agentDir string) orchd.Optional[string] {
	raw, err := os.ReadFile(filepath.Join(agentDir, "settings.json"))
	if err != nil {
		return orchd.Optional[string]{}
	}
	settings, err := decodeLoose[struct {
		DefaultModel    string          `json:"defaultModel"`
		DefaultProvider json.RawMessage `json:"defaultProvider"`
	}](raw)
	if err != nil || settings.DefaultModel == "" {
		return orchd.Optional[string]{}
	}
	provider := piDefaultProvider
	if len(settings.DefaultProvider) > 0 && settings.DefaultProvider[0] == '"' {
		if decoded, decodeErr := decodeLoose[string](settings.DefaultProvider); decodeErr == nil {
			provider = decoded
		}
	}
	return orchd.Some(provider + "/" + settings.DefaultModel)
}

// piLaunchArgv builds one pi launch composition. Worker routes take the policy's tools and context;
// the ordinary interactive form remains the bare harness.
func piLaunchArgv(opts types.SpawnOpts, worker bool, prompt *string) []string {
	argv := []string{"pi"}
	if worker {
		argv = append(argv, toolPolicyArgv("--no-builtin-tools", opts.Workers, opts.Tools)...)
		argv = append(argv, policy.ContextArgv(types.ContextSwitches{MCP: []string{"--no-mcp"}, Skills: []string{"--no-skills"}, Lead: []string{}}, opts)...)
	}
	argv = append(argv, bridgeModelArgv(opts)...)
	if opts.Thinking.Set {
		argv = append(argv, piThinking{}.LaunchArgs(opts.Thinking.Value)...)
	}
	if prompt != nil {
		argv = append(argv, *prompt)
	}
	return argv
}

// piBridgeHarness is the interactive launch a pi-shaped CLI builds. PiBridgeAdapter builds its shared roles on it.
type piBridgeHarness interface {
	InteractiveArgv(opts types.SpawnOpts) ([]string, error)
}

// PiBridgeAdapter is the behaviour pi and omp share: both run orch's bridge extension and pi's session format.
// book is the presence the adapter reads.
type PiBridgeAdapter struct {
	resumeFlag string
	harness    piBridgeHarness
	book       *presence.Book
}

// Argv builds a terminal launch that continues a pi session: the interactive launch, then the resume flag and the session id.
func (p PiBridgeAdapter) Argv(opts types.SpawnOpts, sessionID types.SessionId) ([]string, error) {
	argv, err := p.harness.InteractiveArgv(opts)
	if err != nil {
		return nil, err
	}
	return append(argv, p.resumeFlag, string(sessionID)), nil
}

// Message: the bridge takes messages; nothing to run.
func (PiBridgeAdapter) Message(types.MessageRequest) *types.AdapterCommand { return nil }

// SetModel: the bridge applies model deliveries; nothing to run.
func (PiBridgeAdapter) SetModel(types.ModelRequest) *types.AdapterCommand { return nil }

// LifecycleCmd returns the slash-command text for a lifecycle verb.
func (PiBridgeAdapter) LifecycleCmd(verb types.LifecycleVerb) *types.LifecycleCommand {
	text, ok := piLifecycleText(verb)
	if !ok {
		return nil
	}
	return &types.LifecycleCommand{Text: text}
}

// piPresenceEntry is the presence entry for a key, or nil when the input names no key, as the TypeScript reads none.
func piPresenceEntry(ctx context.Context, book *presence.Book, key orchd.Optional[string]) (*types.PresenceEntry, error) {
	if !key.Set || key.Value == "" {
		return nil, nil
	}
	return book.PresenceEntry(ctx, types.AgentId(key.Value))
}

// DetectState gives the presence state the bridge last wrote for the input's presence key.
func (p PiBridgeAdapter) DetectState(ctx context.Context, input types.StateDetectionInput) (orchd.AgentState, error) {
	entry, err := piPresenceEntry(ctx, p.book, input.Key)
	if err != nil {
		return "", err
	}
	if entry == nil || entry.Status == nil {
		return orchd.AgentStateUnknown, nil
	}
	return agentstate.ParseAgentState(entry.Status.State), nil
}

// ExtractResult reads results from presence first, then falls back to the last assistant entry of the session file.
func (p PiBridgeAdapter) ExtractResult(ctx context.Context, input types.ResultExtractionInput) (orchd.Optional[string], error) {
	entry, err := piPresenceEntry(ctx, p.book, input.Key)
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	if entry != nil && entry.Result.Set {
		if text := js.Trim(entry.Result.Value); text != "" {
			return orchd.Some(text), nil
		}
	}
	if !input.SessionPath.Set || input.SessionPath.Value == "" {
		return orchd.Optional[string]{}, nil
	}
	data := parseSession(input.SessionPath)
	return orchd.Maybe(js.Trim(data.LastAssistant.Value), data.LastAssistant.Set), nil
}

// ReadSessionView reads a pi-format session tail and maps it to orch's shared session-view shape.
func (PiBridgeAdapter) ReadSessionView(input types.SessionViewInput) *orchd.SessionView {
	if !input.SessionPath.Set || input.SessionPath.Value == "" {
		return nil
	}
	data := parseSession(input.SessionPath)
	if !data.Exists {
		return nil
	}
	cost := data.Cost
	tokensIn, tokensOut, cacheRead, cacheWrite := data.Tokens.Input, data.Tokens.Output, data.Tokens.CacheRead, data.Tokens.CacheWrite
	turns := float64(data.Turns)
	view := orchd.SessionView{
		Cost: orchd.Some(cost), Tokens: &orchd.TokenTotals{Input: orchd.Some(tokensIn), Output: orchd.Some(tokensOut), CacheRead: orchd.Some(cacheRead), CacheWrite: orchd.Some(cacheWrite)},
		Turns: orchd.Some(turns), Entries: piViewEntries(data.Entries),
	}
	if data.Model.Set {
		view.Model = data.Model.Value
	}
	if data.Provider.Set {
		view.Provider = data.Provider.Value
	}
	if data.Thinking.Set {
		view.Thinking = data.Thinking.Value
	}
	if data.Task.Set {
		view.Task = data.Task.Value
	}
	if data.LastAssistant.Set {
		view.LastText = data.LastAssistant.Value
	}
	return &view
}

// piViewEntries maps pi's parsed session entries to the shared per-turn view shape, keeping only
// content-bearing turns (text, tool calls, or tool results) so `orch tail`'s last-N semantics count rendered rows.
func piViewEntries(entries []*schema.Value) []orchd.SessionViewEntry {
	items := []orchd.SessionViewEntry{}
	for _, entry := range entries {
		if entry.Text("type") != "message" {
			continue
		}
		message := entry.Get("message")
		if message == nil || message.Kind != schema.Object {
			continue
		}
		if item, ok := piViewEntry(message, stringOr(entry, "timestamp", "")); ok {
			items = append(items, item)
		}
	}
	return items
}

// piViewEntry is the view row of one message, absent for a turn with nothing to show.
func piViewEntry(message *schema.Value, timestamp string) (orchd.SessionViewEntry, bool) {
	switch message.Text("role") {
	case "user":
		text := blockText(message.Get("content"))
		return orchd.SessionViewEntry{Role: orchd.User, Text: text, Timestamp: timestamp}, js.Trim(text) != ""
	case "assistant":
		return piAssistantEntry(message, timestamp)
	case "toolResult":
		var isError orchd.Optional[bool]
		if value := message.Get("isError"); value != nil && value.Kind == schema.Bool {
			isError = orchd.Some(value.Bool)
		}
		text := blockText(message.Get("content"))
		return orchd.SessionViewEntry{Role: orchd.Tool, Tool: stringOr(message, "toolName", "tool"), Text: text, IsError: isError, Timestamp: timestamp}, true
	}
	return orchd.SessionViewEntry{}, false
}

// piAssistantEntry is an assistant turn's text, else its tool calls, absent when it has neither.
func piAssistantEntry(message *schema.Value, timestamp string) (orchd.SessionViewEntry, bool) {
	if text := blockText(message.Get("content")); js.Trim(text) != "" {
		return orchd.SessionViewEntry{Role: orchd.Assistant, Text: text, Timestamp: timestamp}, true
	}
	blocks := toolCallBlocks(message.Get("content"))
	if len(blocks) == 0 {
		return orchd.SessionViewEntry{}, false
	}
	calls := make([]orchd.SessionToolCall, 0, len(blocks))
	for _, block := range blocks {
		calls = append(calls, orchd.SessionToolCall{Arg: toolCallArg(block), Name: stringOr(block, "name", "tool")})
	}
	return orchd.SessionViewEntry{Role: orchd.Assistant, Timestamp: timestamp, ToolCalls: calls}, true
}

// toolCallBlocks gives the tool-call blocks of an assistant message's content, in order.
func toolCallBlocks(content *schema.Value) []*schema.Value {
	blocks := []*schema.Value{}
	if content == nil || content.Kind != schema.Array {
		return blocks
	}
	for _, item := range content.Items {
		if isToolCallContentBlock(item) {
			blocks = append(blocks, item)
		}
	}
	return blocks
}

// toolCallArg picks the most descriptive argument value from a pi tool-call block. An absent or null value is
// skipped; a string is taken as it is and anything else as its JSON. When none of the names is set, the first
// argument in the order the call gives its arguments is taken as name=value.
func toolCallArg(block *schema.Value) string {
	args := block.Get("arguments")
	if args == nil || args.Kind != schema.Object {
		return ""
	}
	for _, key := range []string{"command", "path", "file", "filePath", "subject", "query", "pattern", "action"} {
		value := args.Get(key)
		if value == nil || value.Kind == schema.Null {
			continue
		}
		if value.Kind == schema.String {
			return value.Str
		}
		return string(schema.Encode(value))
	}
	if len(args.Keys) == 0 {
		return ""
	}
	return args.Keys[0] + "=" + schema.StringOf(args.Get(args.Keys[0]))
}

// stringOr is the string an object's field holds, or fallback when the field is absent or not a string.
func stringOr(source *schema.Value, key, fallback string) string {
	if field := source.Get(key); field != nil && field.Kind == schema.String {
		return field.Str
	}
	return fallback
}

// linkState reports whether a linked bundle is out of date, and whether redeploying would repair it.
func linkState(source, destination string) (stale, fixable bool) {
	sourcePath, err := filepath.EvalSymlinks(source)
	if err != nil {
		return true, true
	}
	stale, fixable, err = compareLink(source, sourcePath, destination)
	if err != nil {
		return true, errors.Is(err, fs.ErrNotExist)
	}
	return stale, fixable
}

// compareLink compares the destination with the shipped bundle. A symlink is current when it resolves to the bundle;
// a copy is current when its code hash matches the bundle's.
func compareLink(source, sourcePath, destination string) (bool, bool, error) {
	info, err := os.Lstat(destination)
	if err != nil {
		return false, false, err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		linkedPath, err := filepath.EvalSymlinks(destination)
		if err != nil {
			return false, false, err
		}
		linked := linkedPath == sourcePath
		return !linked, !linked, nil
	}
	// A copy deployment (no symlink support) goes stale on every orch update; re-copying the shipped bundle is exactly the repair.
	destinationHash, err := daemonclient.ComputeCodeHash(destination)
	if err != nil {
		return false, false, err
	}
	sourceHash, err := daemonclient.ComputeCodeHash(source)
	if err != nil {
		return false, false, err
	}
	copied := destinationHash != sourceHash
	return copied, copied, nil
}

// deployedAsCopy reports whether a deployed artifact is a real file, which keeps copy mode on redeploy.
func deployedAsCopy(destination string) bool {
	info, err := os.Lstat(destination)
	if err != nil {
		return false
	}
	return info.Mode()&fs.ModeSymlink == 0
}

// reinstallCommand is the command that puts a missing shipped file back, naming the installed package.
func reinstallCommand() (string, error) {
	manifest, err := util.PackageManifestAt()
	if err != nil {
		return "", err
	}
	return util.ReinstallCommand(manifest.Name), nil
}

// diagnoseExtensionLink verifies one shipped bundle is linked into a harness's extension directory and current.
// packageRoot is the installed orch package that ships the bundle.
func diagnoseExtensionLink(packageRoot, harness, extensionDir string, extension types.ExtensionName) (types.CheckResult, error) {
	id := harness + "-extensions"
	label := harness + " extensions"
	file := string(extension) + ".js"
	source := extensionBundlePath(packageRoot, extension)
	destination := filepath.Join(extensionDir, file)

	bundleMissing := false
	if info, err := os.Stat(source); err != nil || !info.Mode().IsRegular() {
		bundleMissing = true
	}
	extensionDirMissing := false
	if _, err := os.Lstat(extensionDir); err != nil {
		extensionDirMissing = errors.Is(err, fs.ErrNotExist)
	}
	if bundleMissing {
		fix, err := reinstallCommand()
		if err != nil {
			return types.CheckResult{}, err
		}
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusWarn, Detail: fmt.Sprintf("shipped extension bundle is missing from the install: %s; fix: %s", source, fix)}}, nil
	}
	stale, fixable := linkState(source, destination)
	if !stale {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: "bundled " + string(extension) + " extension is current"}}, nil
	}
	result := types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusFail, Detail: "missing or stale: " + file}}
	if fixable {
		description := "Redeploy: " + file
		if extensionDirMissing {
			description = "Create missing extension dir and redeploy: " + file
		}
		result.Fix = &orchd.CheckFix{Description: description}
		result.Apply = func() error {
			return installExtensionLink(packageRoot, harness, extensionDir, extension, &types.ShimInstallOpts{Copy: orchd.Some(deployedAsCopy(destination))})
		}
	}
	return result, nil
}

// installExtensionLink links one prebuilt bundle into a harness's extension directory; it never builds at runtime.
// packageRoot is the installed orch package that ships the bundle.
func installExtensionLink(packageRoot, harness, extensionDir string, extension types.ExtensionName, opts *types.ShimInstallOpts) error {
	if _, err := fmt.Fprintf(os.Stdout, "%s extensions:\n", harness); err != nil {
		return err
	}
	bundle := extensionBundlePath(packageRoot, extension)
	info, err := os.Stat(bundle)
	if err != nil || !info.Mode().IsRegular() {
		fix, err := reinstallCommand()
		if err != nil {
			return err
		}
		return fmt.Errorf("shipped extension bundle is missing from the install: %s; fix: %s", bundle, fix)
	}
	destination := filepath.Join(extensionDir, string(extension)+".js")
	if err := os.MkdirAll(extensionDir, 0o777); err != nil {
		return err
	}
	if err := os.RemoveAll(destination); err != nil {
		return err
	}
	detail, err := placeBundle(bundle, destination, info.Mode().Perm(), opts != nil && opts.Copy.Set && opts.Copy.Value)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(os.Stdout, "  %s %s\n", destination, detail)
	return err
}

// placeBundle copies the bundle to destination, or links it there, and says which it did.
func placeBundle(bundle, destination string, mode os.FileMode, copied bool) (string, error) {
	if copied {
		return "(copy)", util.CopyFile(bundle, destination, mode)
	}
	linkCopied, err := util.LinkOrCopy(bundle, destination)
	if linkCopied {
		return "(copy)", err
	}
	return util.ARROW + " " + bundle, err
}

// writeTrustEntry pre-approves a workspace in a harness's trust store so its first launch does not block.
func writeTrustEntry(trustFile, cwd string) error {
	resolved, err := filepath.Abs(cwd)
	if err != nil {
		return err
	}
	trust := trustRecord(trustFile)
	if trusted := trust.Get(resolved); trusted != nil && trusted.Kind == schema.Bool && trusted.Bool {
		return nil
	}
	trust.Set(resolved, &schema.Value{Kind: schema.Bool, Bool: true})
	if err := os.MkdirAll(filepath.Dir(trustFile), 0o777); err != nil {
		return err
	}
	if err := os.WriteFile(trustFile, append(schema.EncodeIndented(trust, "  "), '\n'), 0o666); err != nil {
		return err
	}
	_, err = fmt.Fprintf(os.Stdout, "Pre-trusted %s in %s\n", resolved, trustFile)
	return err
}

// trustRecord reads a harness's trust store as an object that keeps its keys in order. A file that is
// absent, unreadable or not an object is an empty store.
func trustRecord(trustFile string) *schema.Value {
	if data, err := os.ReadFile(trustFile); err == nil {
		if value, err := schema.Decode(data); err == nil && value.Kind == schema.Object {
			return value
		}
	}
	return &schema.Value{Kind: schema.Object, Fields: map[string]*schema.Value{}}
}

// piThinking is pi's launch-time thinking control.
type piThinking struct{}

// LaunchArgs gives the flag pi takes for launch-time thinking effort.
func (piThinking) LaunchArgs(level types.ThinkingLevel) []string {
	return []string{"--thinking", string(level)}
}

// Set: running-session changes are delivered by the pi bridge's control plane.
func (piThinking) Set(types.ThinkingLevel) {}

// piSessionEnv gives the marker and session-id variables pi exports into every subprocess of an interactive session.
func piSessionEnv() (marker, sessionID orchd.Optional[string]) {
	for _, env := range sessionenv.HarnessSessionEnvs() {
		if env.ID == orchd.Pi {
			return env.Marker, env.SessionID
		}
	}
	return orchd.Optional[string]{}, orchd.Optional[string]{}
}

// piAdapter is the pi agent CLI (@earendil-works/pi-coding-agent), driven through orch's pi-bridge extension.
type piAdapter struct {
	PiBridgeAdapter
	packageRoot string
}

func (*piAdapter) tools() types.ToolVocabulary {
	return types.ToolVocabulary{Reads: []string{"read", "grep", "find", "ls"}, Writes: []string{"edit", "write"}, PathField: "path", Shells: []string{"bash", "powershell"}}
}

// newPiAdapter builds pi's adapter. packageRoot is the installed orch package, which ships the bridge bundle.
// book is the presence the adapter reads.
func newPiAdapter(packageRoot string, book *presence.Book) *piAdapter {
	adapter := &piAdapter{packageRoot: packageRoot}
	adapter.PiBridgeAdapter = PiBridgeAdapter{resumeFlag: "--session", harness: adapter, book: book}
	return adapter
}

// declared is pi's capabilities as the adapter registry reads them; each role is this adapter.
func (a *piAdapter) declared() types.AgentAdapter {
	install := "bun add -g @earendil-works/pi-coding-agent"
	installCommands := types.InstallCommands{types.HostOsLinux: install, types.HostOsDarwin: install, types.HostOsWindows: install}
	marker, sessionID := piSessionEnv()
	return types.AgentAdapter{
		Id:       orchd.Pi,
		Harness:  a,
		Install:  types.Prerequisite{Install: &installCommands, Needs: []string{"bun"}, SignIn: orchd.Some("pi auth")},
		Thinking: piThinking{}, WorkerLaunch: a, ModelControl: a, LifecycleControl: a, SessionView: a,
		WorkspaceTrust: a, Shim: a, DefaultModel: a, Models: a, ModelWarm: a,
		// No compaction at launch: orch's bridge reads the table each turn and compacts the session itself.
		Compaction: shared.LaunchCompaction(func(float64) types.CompactionLaunch {
			return types.CompactionLaunch{Env: map[string]string{}, Args: []string{}}
		}, []string{}),
		Extensions: types.Extensions{{Id: "extension", Bridge: &types.BridgeRole{Takes: []types.BridgeAction{"dispatch", "message", "answer", "model"}, Asks: types.BridgeAskModeTool}}},
		Resume:     a, CommandGate: true,
		ReadOnly:         types.ReadOnlyRole{Tools: a.tools()},
		SessionEnvMarker: marker, SessionIdEnv: sessionID,
	}
}

// InteractiveArgv starts pi directly in an interactive backend session. Worker options use the same
// composition as restricted launches, so tile/spawn cannot silently drop extensions.
func (a *piAdapter) InteractiveArgv(opts types.SpawnOpts) ([]string, error) {
	return piLaunchArgv(opts, opts.Workers != nil, nil), nil
}

// RestrictedInteractiveArgv starts pi as an orch worker: orch's bridge always, plus whatever extensions and tools the worker policy admits.
func (a *piAdapter) RestrictedInteractiveArgv(opts types.SpawnOpts) ([]string, error) {
	return piLaunchArgv(opts, true, nil), nil
}

// HeadlessCmd starts pi with the initial prompt for headless runs.
func (a *piAdapter) HeadlessCmd(prompt string, opts types.SpawnOpts) ([]string, error) {
	return piLaunchArgv(opts, opts.Workers != nil, &prompt), nil
}

// RestrictedHeadlessCmd starts headless pi under the same worker policy as an interactive pi worker.
func (a *piAdapter) RestrictedHeadlessCmd(prompt string, opts types.SpawnOpts) ([]string, error) {
	return piLaunchArgv(opts, true, &prompt), nil
}

// DiagnoseShim verifies the extension link and bundle written by InstallShim.
func (a *piAdapter) DiagnoseShim(_ types.OrchDir, _ types.OrchSettings, _ types.Logger) (types.CheckResult, error) {
	return diagnoseExtensionLink(a.packageRoot, string(orchd.Pi), piExtensionDir(os.Getenv), piExtension)
}

// PreTrustWorkspace pre-trusts cwd in pi's trust store, so its first launch there does not block.
func (a *piAdapter) PreTrustWorkspace(cwd string) error {
	return writeTrustEntry(filepath.Join(piAgentDir(os.Getenv), "trust.json"), cwd)
}

// DefaultModelString reads pi's persisted default model from its agent folder's settings.json.
func (a *piAdapter) DefaultModelString() orchd.Optional[string] {
	return settingsDefaultModel(piAgentDir(os.Getenv))
}

// InstallShim links the prebuilt bridge bundle into pi's extension directory.
func (a *piAdapter) InstallShim(_ types.OrchDir, _ types.OrchSettings, _ types.Logger, opts *types.ShimInstallOpts) error {
	return installExtensionLink(a.packageRoot, string(orchd.Pi), piExtensionDir(os.Getenv), piExtension, opts)
}

// ListModels reads pi's model table through the catalogue.
func (a *piAdapter) ListModels(catalogue types.ModelCatalogue) []orchd.HarnessModel {
	return parsePiModelsOutput(catalogue.Read(string(orchd.Pi), a.modelsArgv(), orchd.Optional[string]{}))
}

// WarmModels starts a background query of pi's model table.
func (a *piAdapter) WarmModels(ctx context.Context, catalogue types.ModelCatalogue) error {
	return catalogue.Warm(ctx, string(orchd.Pi), a.modelsArgv(), orchd.Optional[string]{})
}
