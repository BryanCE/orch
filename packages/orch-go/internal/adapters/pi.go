// The pi agent CLI's adapter: pi runs orch's bridge extension and writes pi's session format.
package adapters

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	bridgebundles "github.com/BryanCE/orch/packages/orch-go/internal/bridge-bundles"
	daemonclient "github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	piext "github.com/BryanCE/orch/packages/orch-go/internal/extensions/pi"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	sessionenv "github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"github.com/BryanCE/orch/packages/orch-go/internal/worktrees"
)

// piModelRowColumns is the fewest columns a pi model row has.
const piModelRowColumns = 6

// piDefaultProvider is the provider a pi default model is qualified with when its settings name none.
const piDefaultProvider = "openai-codex"

// piExtension is pi's shipped bundle, built from extensions/pi/.
const piExtension types.ExtensionName = "pi-bridge"

// piModelsArgv asks pi itself which authenticated models it can run.
var piModelsArgv = []string{"--list-models"}

// piLifecycleText is the slash-command pi answers for each lifecycle verb.
var piLifecycleText = map[types.LifecycleVerb]string{
	types.LifecycleVerbReset:   "/new",
	types.LifecycleVerbReload:  "/reload",
	types.LifecycleVerbRestart: "/quit",
}

// piContextSwitches are pi's flags that keep MCP servers and skills out of a worker.
var piContextSwitches = types.ContextSwitches{MCP: []string{"--no-mcp"}, Skills: []string{"--no-skills"}, Lead: []string{}}

var ansiPattern = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]`)
var modelHeaderPattern = regexp.MustCompile(`^provider\s+model\s+context\b`)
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
	if opts.Model != nil && *opts.Model != "" {
		argv = append(argv, flags.model, *opts.Model)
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
func toolPolicyArgv(dropBuiltinTools string, workers *types.WorkerPolicy, tools *string) []string {
	allow := ""
	if tools != nil {
		allow = *tools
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
		if trimmed := strings.TrimSpace(line); trimmed != "" {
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
		columns := strings.Fields(line)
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
func settingsDefaultModel(agentDir string) *string {
	source, ok := util.ReadJSONFile(filepath.Join(agentDir, "settings.json")).(map[string]any)
	if !ok {
		source = map[string]any{}
	}
	model, ok := source["defaultModel"].(string)
	if !ok || model == "" {
		return nil
	}
	provider, ok := source["defaultProvider"].(string)
	if !ok {
		provider = piDefaultProvider
	}
	spec := provider + "/" + model
	return &spec
}

// piLaunchArgv builds one pi launch composition. Worker routes take the policy's tools and context;
// the ordinary interactive form remains the bare harness.
func piLaunchArgv(opts types.SpawnOpts, worker bool, prompt *string, thinking types.ThinkingStrategy) []string {
	argv := []string{"pi"}
	if worker {
		argv = append(argv, toolPolicyArgv("--no-builtin-tools", opts.Workers, opts.Tools)...)
		argv = append(argv, policy.ContextArgv(piContextSwitches, opts)...)
	}
	argv = append(argv, bridgeModelArgv(opts)...)
	if thinking != nil && opts.Thinking != nil {
		argv = append(argv, thinking.LaunchArgs(*opts.Thinking)...)
	}
	if prompt != nil {
		argv = append(argv, *prompt)
	}
	return argv
}

// PiBridgeHarness is the interactive launch a pi-shaped CLI builds. PiBridgeAdapter builds its shared roles on it.
type PiBridgeHarness interface {
	InteractiveArgv(opts types.SpawnOpts) []string
}

// PiBridgeAdapter is the behaviour pi and omp share: both run orch's bridge extension and pi's session format.
// db is the store the adapter reads presence from.
type PiBridgeAdapter struct {
	resumeFlag string
	harness    PiBridgeHarness
	db         *store.Store
}

// Argv builds a terminal launch that continues a pi session: the interactive launch, then the resume flag and the session id.
func (p PiBridgeAdapter) Argv(opts types.SpawnOpts, sessionID string) []string {
	return append(p.harness.InteractiveArgv(opts), p.resumeFlag, sessionID)
}

// Message: the bridge takes messages; nothing to run.
func (PiBridgeAdapter) Message(types.MessageRequest) *types.AdapterCommand { return nil }

// SetModel: the bridge applies model deliveries; nothing to run.
func (PiBridgeAdapter) SetModel(types.ModelRequest) *types.AdapterCommand { return nil }

// LifecycleCmd returns the slash-command text for a lifecycle verb.
func (PiBridgeAdapter) LifecycleCmd(verb types.LifecycleVerb) *types.LifecycleCommand {
	text, ok := piLifecycleText[verb]
	if !ok {
		return nil
	}
	return &types.LifecycleCommand{Text: text}
}

// piPresenceEntry is the presence entry for a key, or nil when the input names no key, as the TypeScript reads none.
func piPresenceEntry(ctx context.Context, db *store.Store, key *string) (*types.PresenceEntry, error) {
	if key == nil || *key == "" {
		return nil, nil
	}
	return presence.PresenceEntry(ctx, db, *key)
}

// DetectState gives the presence state the bridge last wrote for the input's presence key.
func (p PiBridgeAdapter) DetectState(ctx context.Context, input types.StateDetectionInput) (orchd.AgentState, error) {
	entry, err := piPresenceEntry(ctx, p.db, input.Key)
	if err != nil {
		return "", err
	}
	var state any
	if entry != nil && entry.Status != nil {
		state = entry.Status.State
	}
	return agentstate.AgentStateFrom(state), nil
}

// ExtractResult reads results from presence first, then falls back to the last assistant entry of the session file.
func (p PiBridgeAdapter) ExtractResult(ctx context.Context, input types.ResultExtractionInput) (*string, error) {
	entry, err := piPresenceEntry(ctx, p.db, input.Key)
	if err != nil {
		return nil, err
	}
	if entry != nil && entry.Result != nil {
		if text := strings.TrimSpace(*entry.Result); text != "" {
			return &text, nil
		}
	}
	if input.SessionPath == nil || *input.SessionPath == "" {
		return nil, nil
	}
	data := session.ParseSession(input.SessionPath)
	if data.LastAssistant == nil {
		return nil, nil
	}
	text := strings.TrimSpace(*data.LastAssistant)
	return &text, nil
}

// ReadSessionView reads a pi-format session tail and maps it to orch's shared session-view shape.
func (PiBridgeAdapter) ReadSessionView(input types.SessionViewInput) *orchd.SessionView {
	if input.SessionPath == nil || *input.SessionPath == "" {
		return nil
	}
	data := session.ParseSession(input.SessionPath)
	if !data.Exists {
		return nil
	}
	cost := data.Cost
	tokensIn, tokensOut, cacheRead, cacheWrite := data.Tokens.Input, data.Tokens.Output, data.Tokens.CacheRead, data.Tokens.CacheWrite
	turns := float64(data.Turns)
	entries := piViewEntries(data.Entries)
	return &orchd.SessionView{
		Model: data.Model, Provider: data.Provider, Thinking: data.Thinking, Task: data.Task, LastText: data.LastAssistant,
		Cost: &cost, Tokens: &orchd.TokenTotals{Input: &tokensIn, Output: &tokensOut, CacheRead: &cacheRead, CacheWrite: &cacheWrite},
		Turns: &turns, Entries: &entries,
	}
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
		timestamp := stringField(entry, "timestamp")
		if timestamp == nil {
			timestamp = stringField(message, "timestamp")
		}
		switch message.Text("role") {
		case "user":
			text := session.BlockText(message.Get("content"))
			if strings.TrimSpace(text) != "" {
				items = append(items, orchd.SessionViewEntry{Role: orchd.User, Text: &text, Timestamp: timestamp})
			}
		case "assistant":
			text := session.BlockText(message.Get("content"))
			if strings.TrimSpace(text) != "" {
				items = append(items, orchd.SessionViewEntry{Role: orchd.Assistant, Text: &text, Timestamp: timestamp})
				continue
			}
			if blocks := toolCallBlocks(message.Get("content")); len(blocks) > 0 {
				calls := make([]struct {
					Arg  string `json:"arg"`
					Name string `json:"name"`
				}, 0, len(blocks))
				for _, block := range blocks {
					calls = append(calls, struct {
						Arg  string `json:"arg"`
						Name string `json:"name"`
					}{Arg: toolCallArg(block), Name: stringOr(block, "name", "tool")})
				}
				items = append(items, orchd.SessionViewEntry{Role: orchd.Assistant, Timestamp: timestamp, ToolCalls: &calls})
			}
		case "toolResult":
			text := session.BlockText(message.Get("content"))
			tool := stringOr(message, "toolName", "tool")
			var isError *bool
			if value := message.Get("isError"); value != nil && value.Kind == schema.Bool {
				flag := value.Bool
				isError = &flag
			}
			items = append(items, orchd.SessionViewEntry{Role: orchd.Tool, Tool: &tool, Text: &text, IsError: isError, Timestamp: timestamp})
		}
	}
	return items
}

// toolCallBlocks gives the tool-call blocks of an assistant message's content, in order.
func toolCallBlocks(content *schema.Value) []*schema.Value {
	blocks := []*schema.Value{}
	if content == nil || content.Kind != schema.Array {
		return blocks
	}
	for _, item := range content.Items {
		if session.IsToolCallContentBlock(item) {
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

// stringField is the string an object's field holds, or nil when the field is absent or not a string.
func stringField(source *schema.Value, key string) *string {
	field := source.Get(key)
	if field == nil || field.Kind != schema.String {
		return nil
	}
	text := field.Str
	return &text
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
func reinstallCommand(packageRoot string) (string, error) {
	manifest, err := util.PackageManifestAt(packageRoot)
	if err != nil {
		return "", err
	}
	return util.ReinstallCommand(manifest.Name), nil
}

// DiagnoseExtensionLink verifies one shipped bundle is linked into a harness's extension directory and current.
// packageRoot is the installed orch package that ships the bundle.
func DiagnoseExtensionLink(packageRoot, harness, extensionDir string, extension types.ExtensionName) (types.CheckResult, error) {
	id := harness + "-extensions"
	label := harness + " extensions"
	file := string(extension) + ".js"
	source := bridgebundles.ExtensionBundlePath(packageRoot, extension)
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
		fix, err := reinstallCommand(packageRoot)
		if err != nil {
			return types.CheckResult{}, err
		}
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusWarn,
			Detail: fmt.Sprintf("shipped extension bundle is missing from the install: %s; fix: %s", source, fix)}, nil
	}
	stale, fixable := linkState(source, destination)
	if !stale {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusOk, Detail: "bundled " + string(extension) + " extension is current"}, nil
	}
	result := types.CheckResult{ID: id, Label: label, Status: types.CheckStatusFail, Detail: "missing or stale: " + file}
	if fixable {
		description := "Redeploy: " + file
		if extensionDirMissing {
			description = "Create missing extension dir and redeploy: " + file
		}
		result.Fix = &types.FixDescriptor{Description: description, Apply: func() error {
			return InstallExtensionLink(packageRoot, harness, extensionDir, extension, &types.ShimInstallOpts{Copy: boolPtr(deployedAsCopy(destination))})
		}}
	}
	return result, nil
}

// InstallExtensionLink links one prebuilt bundle into a harness's extension directory; it never builds at runtime.
// packageRoot is the installed orch package that ships the bundle.
func InstallExtensionLink(packageRoot, harness, extensionDir string, extension types.ExtensionName, opts *types.ShimInstallOpts) error {
	fmt.Fprintf(os.Stdout, "%s extensions:\n", harness)
	bundle := bridgebundles.ExtensionBundlePath(packageRoot, extension)
	info, err := os.Stat(bundle)
	if err != nil || !info.Mode().IsRegular() {
		fix, err := reinstallCommand(packageRoot)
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
	copied := opts != nil && opts.Copy != nil && *opts.Copy
	if copied {
		if err := worktrees.CopyFile(bundle, destination, info.Mode().Perm()); err != nil {
			return err
		}
	} else if err := os.Symlink(bundle, destination); err != nil {
		return err
	}
	detail := util.ARROW + " " + bundle
	if copied {
		detail = "(copy)"
	}
	fmt.Fprintf(os.Stdout, "  %s %s\n", destination, detail)
	return nil
}

func boolPtr(value bool) *bool { return &value }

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
	fmt.Fprintf(os.Stdout, "Pre-trusted %s in %s\n", resolved, trustFile)
	return nil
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

// piCompactionLaunch is pi's compaction: none at launch, since orch's bridge reads the table each turn and compacts the session itself.
var piCompactionLaunch = shared.LaunchCompaction(func(float64) types.CompactionLaunch { return shared.NoCompaction }, []string{})

// piSessionEnv gives the marker and session-id variables pi exports into every subprocess of an interactive session.
func piSessionEnv() (*string, *string) {
	for _, env := range sessionenv.HarnessSessionEnvs() {
		if env.ID == string(orchd.Pi) {
			return env.Marker, env.SessionID
		}
	}
	return nil, nil
}

// PiAdapter is the pi agent CLI (@earendil-works/pi-coding-agent), driven through orch's pi-bridge extension.
type PiAdapter struct {
	PiBridgeAdapter
	packageRoot string
}

// NewPiAdapter builds pi's adapter. packageRoot is the installed orch package, which ships the bridge bundle.
// db is the store the adapter reads presence from.
func NewPiAdapter(packageRoot string, db *store.Store) *PiAdapter {
	adapter := &PiAdapter{packageRoot: packageRoot}
	adapter.PiBridgeAdapter = PiBridgeAdapter{resumeFlag: "--session", harness: adapter, db: db}
	return adapter
}

// Declared is pi's capabilities as the adapter registry reads them; each role is this adapter.
func (a *PiAdapter) Declared() types.AgentAdapter {
	install := "bun add -g @earendil-works/pi-coding-agent"
	installCommands := types.InstallCommands{orchd.HostOsLinux: install, orchd.HostOsDarwin: install, orchd.HostOsWindows: install}
	marker, sessionID := piSessionEnv()
	return types.AgentAdapter{
		Id:       orchd.Pi,
		Harness:  a,
		Install:  types.Prerequisite{Install: &installCommands, Needs: []string{"bun"}, SignIn: stringPtr("pi auth")},
		Thinking: piThinking{}, WorkerLaunch: a, ModelControl: a, LifecycleControl: a, SessionView: a,
		WorkspaceTrust: a, Shim: a, SettingsFile: nil, DefaultModel: a, Models: a, ModelWarm: a,
		Compaction: piCompactionLaunch,
		Extensions: types.Extensions{{Id: "extension", Bridge: &types.BridgeRole{Takes: []types.BridgeAction{"dispatch", "message", "answer", "model"}, Asks: types.BridgeAskModeTool}}},
		Acp:        nil, Server: nil, Resume: a, CommandGate: true,
		ReadOnly:         types.ReadOnlyRole{Tools: piext.PiTools},
		SessionEnvMarker: marker, SessionIdEnv: sessionID,
	}
}

// InteractiveArgv starts pi directly in an interactive backend session. Worker options use the same
// composition as restricted launches, so tile/spawn cannot silently drop extensions.
func (a *PiAdapter) InteractiveArgv(opts types.SpawnOpts) []string {
	return piLaunchArgv(opts, opts.Workers != nil, nil, piThinking{})
}

// RestrictedInteractiveArgv starts pi as an orch worker: orch's bridge always, plus whatever extensions and tools the worker policy admits.
func (a *PiAdapter) RestrictedInteractiveArgv(opts types.SpawnOpts) []string {
	return piLaunchArgv(opts, true, nil, piThinking{})
}

// HeadlessCmd starts pi with the initial prompt for headless runs.
func (a *PiAdapter) HeadlessCmd(prompt string, opts types.SpawnOpts) []string {
	return piLaunchArgv(opts, opts.Workers != nil, &prompt, piThinking{})
}

// RestrictedHeadlessCmd starts headless pi under the same worker policy as an interactive pi worker.
func (a *PiAdapter) RestrictedHeadlessCmd(prompt string, opts types.SpawnOpts) []string {
	return piLaunchArgv(opts, true, &prompt, piThinking{})
}

// DiagnoseShim verifies the extension link and bundle written by InstallShim.
func (a *PiAdapter) DiagnoseShim(_ types.OrchDir, _ types.OrchSettings, _ types.Logger) (types.CheckResult, error) {
	return DiagnoseExtensionLink(a.packageRoot, string(orchd.Pi), piExtensionDir(os.Getenv), piExtension)
}

// PreTrustWorkspace pre-trusts cwd in pi's trust store, so its first launch there does not block.
func (a *PiAdapter) PreTrustWorkspace(cwd string) error {
	return writeTrustEntry(filepath.Join(piAgentDir(os.Getenv), "trust.json"), cwd)
}

// DefaultModelString reads pi's persisted default model from its agent folder's settings.json.
func (a *PiAdapter) DefaultModelString() *string {
	return settingsDefaultModel(piAgentDir(os.Getenv))
}

// InstallShim links the prebuilt bridge bundle into pi's extension directory.
func (a *PiAdapter) InstallShim(_ types.OrchDir, _ types.OrchSettings, _ types.Logger, opts *types.ShimInstallOpts) error {
	return InstallExtensionLink(a.packageRoot, string(orchd.Pi), piExtensionDir(os.Getenv), piExtension, opts)
}

// ListModels reads pi's model table through the catalogue.
func (a *PiAdapter) ListModels(catalogue types.ModelCatalogue) []orchd.HarnessModel {
	return parsePiModelsOutput(catalogue.Read(string(orchd.Pi), piModelsArgv, nil))
}

// WarmModels starts a background query of pi's model table.
func (a *PiAdapter) WarmModels(ctx context.Context, catalogue types.ModelCatalogue) error {
	return catalogue.Warm(ctx, string(orchd.Pi), piModelsArgv, nil)
}
