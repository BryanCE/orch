// Package orca ports packages/orch/src/backends/orca/index.ts: the backend for terminals managed by
// Orca. Every Orca command runs through the ported cli.go.
package orca

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// orcaHandle is the handle owned by one Orca terminal: the runtime-scoped handle string.
type orcaHandle = types.PlacedHandle

// controlCodeOffset is the offset from an uppercase ASCII letter to its control code.
const controlCodeOffset = 96

// supportedOrca is the oldest Orca this integration speaks to.
const supportedOrca = ">=1.4.0"

// installDocsURL is where Orca's install instructions are.
const installDocsURL = "https://github.com/stablyai/orca#install"

// maxSafeInteger is the largest integer a JavaScript number holds exactly: a pid above it is not one.
const maxSafeInteger = 1<<53 - 1

// orcaEnvironmentStamp is the environment stamp every Orca agent is launched with. Orca has no
// environment-specific blocked event to stamp.
var orcaEnvironmentStamp = pointerMap(session.EnvironmentStamp(session.EnvironmentRoles{Labels: false, BlockedEvent: nil}))

// keyBytes are the tmux key names orch sends, as the bytes Orca's pty reads.
var keyBytes = map[string]string{
	"Escape": "\x1b",
	"Enter":  "\r",
	"Tab":    "\t",
	"BSpace": "\x7f",
	"Up":     "\x1b[A",
	"Down":   "\x1b[B",
	"Right":  "\x1b[C",
	"Left":   "\x1b[D",
}

var controlKey = regexp.MustCompile(`^C-([a-z])$`)

// OrcaBackendDeps are the dependencies an OrcaBackend is composed from. Executor, when set, runs the
// Orca commands in place of Runner: the hermetic provider tests inject it. Runner runs Orca and
// Getenv reads the caller's environment. StoreFor opens the orch store of an orch directory for
// capture reads, and OrchDir is the orch directory the backend reads presence for; nil means none is
// set. Now is the clock the Orca CLI's cache reads; nil means the system clock.
type OrcaBackendDeps struct {
	Executor OrcaExecutor
	Runner   run.Runner
	Getenv   func(string) string
	StoreFor func(types.OrchDir) *store.Store
	OrchDir  *types.OrchDir
	Now      func() time.Time
}

// OrcaBackend is the backend for terminals managed by Orca.
type OrcaBackend struct {
	deps OrcaBackendDeps
	cli  OrcaCli

	process     types.ProcessRole[orcaHandle]
	capture     types.CaptureRole
	identity    types.EnvironmentIdentityRole
	versionInfo types.VersionRole
	serverInfo  types.ServerInfoRole
	agentInput  types.AgentInputRole[orcaHandle]
	foreground  types.ForegroundRole[orcaHandle]
	placement   types.PlacementRole[orcaHandle]
	command     types.CommandPlacementRole[orcaHandle]
	inventory   types.PlacementInventoryRole[orcaHandle]
	screen      types.ScreenRole[orcaHandle]
	labeling    types.LabelRole[orcaHandle]
	groupHome   types.GroupHomeRole[orcaHandle]
	groupLayout types.GroupLayoutRole[orcaHandle]
}

var _ types.Backend[orcaHandle] = (*OrcaBackend)(nil)

// NewOrcaBackend composes the Orca backend from its dependencies.
func NewOrcaBackend(deps OrcaBackendDeps) *OrcaBackend {
	b := &OrcaBackend{deps: deps}
	if deps.Executor != nil {
		b.cli = NewOrcaCli(context.Background(), deps.Executor, deps.Now)
	} else {
		b.cli = CreateOrcaCli(context.Background(), deps.Runner, deps.Now)
	}
	// A terminal's process is the shell stamped with its pane key. A failed read of the terminal
	// reports no pid, so the process role answers that the environment reports no process for it.
	b.process = backends.NewLocalProcessRole[orcaHandle](func(handle orcaHandle) *int64 {
		foreground, err := b.foreground.Read(context.Background(), handle)
		if err != nil {
			return nil
		}
		return foreground.ShellPID
	}, backends.LocalProcessDeps{})
	b.capture = presence.CreateBackendCaptureRole("orca", b.orchStore)
	b.identity = orcaIdentity{orca: b}
	b.versionInfo = orcaVersion{orca: b}
	b.serverInfo = orcaServerInfo{orca: b}
	b.agentInput = orcaAgentInput{orca: b}
	b.foreground = orcaForeground{orca: b}
	b.placement = orcaPlacement{orca: b}
	b.command = orcaCommandPlacement{orca: b}
	b.inventory = orcaPlacementInventory{orca: b}
	b.screen = orcaScreen{orca: b}
	b.labeling = orcaLabel{orca: b}
	b.groupHome = orcaGroupHome{orca: b}
	b.groupLayout = orcaGroupLayout{orca: b}
	return b
}

// DefaultOrcaBackend is the process-wide Orca backend the TypeScript module exports: Orca through the
// real runner, the environment given, and no orch directory.
func DefaultOrcaBackend(getenv func(string) string) *OrcaBackend {
	return NewOrcaBackend(OrcaBackendDeps{Runner: run.Exec, Getenv: getenv})
}

// Cli is the Orca CLI the backend drives.
func (b *OrcaBackend) Cli() OrcaCli { return b.cli }

// ID is the backend's id.
func (b *OrcaBackend) ID() types.BackendId { return types.BackendIdOrca }

// Offers is the stdio an Orca agent runs on: a terminal.
func (b *OrcaBackend) Offers() []types.StdioKind {
	return []types.StdioKind{types.StdioKindTerminal}
}

// Install is where to get Orca.
func (b *OrcaBackend) Install() types.Prerequisite {
	url := installDocsURL
	return types.Prerequisite{DocsUrl: &url}
}

// IsAvailable reports whether an Orca binary is on PATH.
func (b *OrcaBackend) IsAvailable(ctx context.Context) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return util.BinaryOnPath(b.getenv(), OrcaBinary(), string(host.HostOsCurrent())), nil
}

// IsInsideSession reports whether the caller runs inside an Orca pane.
func (b *OrcaBackend) IsInsideSession() bool {
	return CallerOrcaPaneKey(b.env()) != nil
}

// Spawn starts the adapter's launch argv in a terminal: a terminal the caller names, the target
// terminal's split, the group's split, or a new one. The launch line is typed into the terminal's
// shell, and a terminal this opened is closed again when that fails.
func (b *OrcaBackend) Spawn(ctx context.Context, adapter types.AgentAdapter, opts types.BackendSpawnOpts) (orcaHandle, error) {
	argv, err := backends.LaunchProgram(adapter, opts)
	if err != nil {
		return "", err
	}
	command := session.ShellCommand(types.ShellDialectPosix, argv)
	cwd := ""
	if opts.Cwd != nil {
		cwd = *opts.Cwd
	} else {
		cwd, err = os.Getwd()
		if err != nil {
			return "", err
		}
	}
	env := authority.AgentLaunchEnv(opts, orcaEnvironmentStamp)
	adopted, isAdopted := placedHandleOf(opts.IntoHandle)
	var handle orcaHandle
	if isAdopted {
		handle = adopted
	} else {
		var target *orcaHandle
		if placed, ok := placedHandleOf(opts.TargetHandle); ok {
			target = &placed
		}
		placed, err := b.placement.Open(ctx, types.PlacementRequest[orcaHandle]{
			Cwd:          cwd,
			Workspace:    opts.Workspace,
			Group:        opts.Group,
			Split:        opts.Split,
			TargetHandle: target,
			Env:          env,
		})
		if err != nil {
			return "", err
		}
		handle = placed.Handle
	}
	// The pane shell is POSIX today; a Windows Orca host is a later adapter decision.
	if err := b.agentInput.Submit(ctx, handle, launchLine(cwd, env, command)); err != nil {
		if !isAdopted {
			_ = b.placement.Close(ctx, handle)
		}
		return "", err
	}
	return handle, nil
}

// Process is the process role over the terminals' own shells.
func (b *OrcaBackend) Process() types.ProcessRole[orcaHandle] { return b.process }

// Capture is the presence capture role for Orca terminals.
func (b *OrcaBackend) Capture() types.CaptureRole { return b.capture }

// Identity is the role that reads the calling agent's identity from the environment.
func (b *OrcaBackend) Identity() *types.EnvironmentIdentityRole { return &b.identity }

// HandleLookup is nil: Orca terminals are directly addressed by their native handle.
func (b *OrcaBackend) HandleLookup() *types.HandleLookupRole[orcaHandle] { return nil }

// LogPruning is nil: Orca keeps no logs orch owns.
func (b *OrcaBackend) LogPruning() *types.LogPruningRole { return nil }

// VersionInfo reports the installed Orca and the oldest one this integration speaks to.
func (b *OrcaBackend) VersionInfo() *types.VersionRole { return &b.versionInfo }

// ServerInfo reports the running Orca server.
func (b *OrcaBackend) ServerInfo() *types.ServerInfoRole { return &b.serverInfo }

// Placement opens and closes terminals.
func (b *OrcaBackend) Placement() *types.PlacementRole[orcaHandle] { return &b.placement }

// CommandPlacement opens terminals that run a command.
func (b *OrcaBackend) CommandPlacement() *types.CommandPlacementRole[orcaHandle] { return &b.command }

// PlacementInventory lists the terminals and the caller's own terminal.
func (b *OrcaBackend) PlacementInventory() *types.PlacementInventoryRole[orcaHandle] {
	return &b.inventory
}

// AgentInput sends input to a terminal.
func (b *OrcaBackend) AgentInput() *types.AgentInputRole[orcaHandle] { return &b.agentInput }

// Foreground reads the shell a terminal runs.
func (b *OrcaBackend) Foreground() *types.ForegroundRole[orcaHandle] { return &b.foreground }

// Relaunching is nil: a shell sits under the harness in its place, so a relaunch is typed at it.
func (b *OrcaBackend) Relaunching() *types.RelaunchRole[orcaHandle] { return nil }

// Screen reads a terminal's screen.
func (b *OrcaBackend) Screen() *types.ScreenRole[orcaHandle] { return &b.screen }

// Zooming is nil: Orca has no zoom role in its terminal CLI.
func (b *OrcaBackend) Zooming() *types.ZoomRole[orcaHandle] { return nil }

// Labeling sets a terminal's title.
func (b *OrcaBackend) Labeling() *types.LabelRole[orcaHandle] { return &b.labeling }

// AgentNaming is nil: Orca has no separate agent name operation.
func (b *OrcaBackend) AgentNaming() *types.AgentNamingRole[orcaHandle] { return nil }

// AgentStatus is nil: Orca exposes no orch presence status key for a terminal.
func (b *OrcaBackend) AgentStatus() *types.AgentStatusRole[orcaHandle] { return nil }

// GroupHome inventories and changes Orca tabs.
func (b *OrcaBackend) GroupHome() *types.GroupHomeRole[orcaHandle] { return &b.groupHome }

// GroupLayout reads a tab's terminals.
func (b *OrcaBackend) GroupLayout() *types.GroupLayoutRole[orcaHandle] { return &b.groupLayout }

// SpaceHome is nil: Orca has no folder-workspace verb on its CLI, so a space has no Orca home.
func (b *OrcaBackend) SpaceHome() *types.SpaceHomeRole[orcaHandle] { return nil }

// getenv reads the caller's environment, or nothing when the backend was given no reader.
func (b *OrcaBackend) getenv() func(string) string {
	if b.deps.Getenv == nil {
		return func(string) string { return "" }
	}
	return b.deps.Getenv
}

// env is the caller's environment as the Orca helpers read it: ORCA_PANE_KEY, when set.
func (b *OrcaBackend) env() shared.PlexerEnv {
	env := shared.PlexerEnv{}
	if value := b.getenv()(OrcaPaneKey); value != "" {
		env[OrcaPaneKey] = value
	}
	return env
}

// orchStore is the orch store of the orch directory the backend was composed with, or nil when no
// orch directory is set.
func (b *OrcaBackend) orchStore() *store.Store {
	if b.deps.OrchDir == nil || b.deps.StoreFor == nil {
		return nil
	}
	return b.deps.StoreFor(*b.deps.OrchDir)
}

// split splits a terminal and returns the new one.
func (b *OrcaBackend) split(handle orcaHandle, split *types.BackendSplit) (orcaHandle, error) {
	direction := "vertical"
	if split != nil && *split == types.BackendSplitRight {
		direction = "horizontal"
	}
	created, err := jsonOf[splitTerminal](b.cli, []string{"terminal", "split", "--terminal", string(handle), "--direction", direction}, terminalSplitSchema)
	if err != nil {
		return "", err
	}
	return orcaHandle(created.Handle), nil
}

// terminal is the listed terminal with the handle. A terminal Orca does not list is gone.
func (b *OrcaBackend) terminal(handle orcaHandle) (OrcaTerminal, error) {
	rows, err := b.cli.Terminals(nil)
	if err != nil {
		return OrcaTerminal{}, err
	}
	for _, row := range rows {
		if row.Handle == string(handle) {
			return row, nil
		}
	}
	return OrcaTerminal{}, control.NewAgentGoneError(string(handle), "orca terminal is not listed")
}

// tabTerminal is the first listed terminal on the tab. A tab Orca does not list is gone.
func (b *OrcaBackend) tabTerminal(tab string) (OrcaTerminal, error) {
	rows, err := b.cli.Terminals(nil)
	if err != nil {
		return OrcaTerminal{}, err
	}
	for _, row := range rows {
		if row.TabID == tab {
			return row, nil
		}
	}
	return OrcaTerminal{}, control.NewAgentGoneError(tab, "orca tab is not listed")
}

// terminalsOnTab is every listed terminal on the tab.
func (b *OrcaBackend) terminalsOnTab(tab string) ([]OrcaTerminal, error) {
	rows, err := b.cli.Terminals(nil)
	if err != nil {
		return nil, err
	}
	onTab := make([]OrcaTerminal, 0, len(rows))
	for _, row := range rows {
		if row.TabID == tab {
			onTab = append(onTab, row)
		}
	}
	return onTab, nil
}

// splitTerminal is the answer of terminal split.
type splitTerminal struct {
	Handle string
}

// createdTerminal is the answer of terminal create.
type createdTerminal struct {
	Handle string
	TabID  string
}

// readTerminal is the answer of terminal read.
type readTerminal struct {
	Tail []string
}

// jsonOf runs an Orca read command and returns its answer as the schema's type.
func jsonOf[T any](cli OrcaCli, args []string, schema OrcaSchema) (T, error) {
	var zero T
	value, err := cli.JSON(args, schema)
	if err != nil {
		return zero, err
	}
	typed, ok := value.(T)
	if !ok {
		return zero, fmt.Errorf("orca %s answered an unexpected shape", strings.Join(args, " "))
	}
	return typed, nil
}

// recordOf decodes a JSON object.
func recordOf(raw json.RawMessage) (map[string]json.RawMessage, error) {
	var record map[string]json.RawMessage
	if err := json.Unmarshal(raw, &record); err != nil || record == nil {
		return nil, errors.New("expected object")
	}
	return record, nil
}

// stringOf reads a string field of a JSON object.
func stringOf(record map[string]json.RawMessage, name string) (string, error) {
	var value string
	if err := json.Unmarshal(record[name], &value); err != nil {
		return "", fmt.Errorf("%s: expected string", name)
	}
	return value, nil
}

// terminalCreateSchema is the shape terminal create answers: a handle and a tab id.
func terminalCreateSchema(raw json.RawMessage) (any, error) {
	record, err := recordOf(raw)
	if err != nil {
		return nil, err
	}
	handle, err := stringOf(record, "handle")
	if err != nil {
		return nil, err
	}
	tabID, err := stringOf(record, "tabId")
	if err != nil {
		return nil, err
	}
	return createdTerminal{Handle: handle, TabID: tabID}, nil
}

// terminalSplitSchema is the shape terminal split answers: a handle.
func terminalSplitSchema(raw json.RawMessage) (any, error) {
	record, err := recordOf(raw)
	if err != nil {
		return nil, err
	}
	handle, err := stringOf(record, "handle")
	if err != nil {
		return nil, err
	}
	return splitTerminal{Handle: handle}, nil
}

// terminalReadSchema is the shape terminal read answers: the tail lines of the screen.
func terminalReadSchema(raw json.RawMessage) (any, error) {
	record, err := recordOf(raw)
	if err != nil {
		return nil, err
	}
	var tail []string
	if err := json.Unmarshal(record["tail"], &tail); err != nil || tail == nil {
		return nil, errors.New("tail: expected array")
	}
	return readTerminal{Tail: tail}, nil
}

// worktreeSelector names the worktree a terminal opens in: by id when the workspace is known, else by path.
func worktreeSelector(workspace *string, cwd string) string {
	if workspace == nil {
		return "path:" + cwd
	}
	return "id:" + *workspace
}

// reportGoneHandle reports an Orca error that says the handle is gone as an agent gone error.
func reportGoneHandle(handle orcaHandle, err error) error {
	var commandError *OrcaCommandError
	if errors.As(err, &commandError) && commandError.Code != nil {
		if _, gone := GoneHandleCodes[*commandError.Code]; gone {
			return control.NewAgentGoneError(string(handle), "orca reports "+*commandError.Code)
		}
	}
	return err
}

// launchLine is the line typed into a terminal's shell. A terminal opens where Orca says, and a split
// where its parent sits, so the line itself goes to the agent's directory.
func launchLine(cwd string, env map[string]string, command string) string {
	names := make([]string, 0, len(env))
	for name := range env {
		names = append(names, name)
	}
	sort.Strings(names)
	parts := []string{"cd", util.ShellQuote(cwd), "&&", "env"}
	for _, name := range names {
		parts = append(parts, name+"="+util.ShellQuote(env[name]))
	}
	parts = append(parts, command)
	return strings.Join(parts, " ")
}

// keyBytesOf is the bytes Orca's pty reads for a key name: a named key, a control letter, or the key itself.
func keyBytesOf(key string) string {
	if named, ok := keyBytes[key]; ok {
		return named
	}
	if match := controlKey.FindStringSubmatch(key); match != nil {
		return string(rune(int(match[1][0]) - controlCodeOffset))
	}
	return key
}

// placedHandleOf returns the handle as an Orca terminal when it is one.
func placedHandleOf(handle *types.BackendHandle) (orcaHandle, bool) {
	if handle == nil {
		return "", false
	}
	placed, ok := (*handle).(types.PlacedHandle)
	return placed, ok
}

// pointerMap copies a map of strings into a map of pointers, the shape the launch environment takes.
func pointerMap(values map[string]string) map[string]*string {
	result := make(map[string]*string, len(values))
	for key, value := range values {
		v := value
		result[key] = &v
	}
	return result
}

// groupFromRows describes one Orca tab from the terminals on it.
func groupFromRows(rows []OrcaTerminal) (orchd.BackendGroup, error) {
	if len(rows) == 0 {
		return orchd.BackendGroup{}, errors.New("orca tab has no terminals")
	}
	first := rows[0]
	workspace := first.WorktreeID
	count := float64(len(rows))
	return orchd.BackendGroup{
		Id:             first.TabID,
		Label:          first.Title,
		Workspace:      &workspace,
		Focused:        false,
		Number:         nil,
		PlacementCount: &count,
		Status:         nil,
	}, nil
}

// orcaIdentity reads the calling agent's identity: the explicit orch id, once the caller is in an Orca pane.
type orcaIdentity struct{ orca *OrcaBackend }

// Current returns the id orch minted for the caller, or nil when the caller is not in an Orca pane or
// the id is not one orch minted.
func (r orcaIdentity) Current(id *string) *types.AgentId {
	if CallerOrcaPaneKey(r.orca.env()) == nil || id == nil || !shared.IsAgentId(*id) {
		return nil
	}
	agent := types.AgentId(*id)
	return &agent
}

// orcaVersion reports the installed Orca and the oldest one supported.
type orcaVersion struct{ orca *OrcaBackend }

// Installed is the installed Orca's version, or nil when it reports none.
func (r orcaVersion) Installed(ctx context.Context) (*string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return r.orca.cli.Version(), nil
}

// Supported is the version range this integration speaks to.
func (r orcaVersion) Supported() string { return supportedOrca }

// orcaServerInfo reports the running Orca server.
type orcaServerInfo struct{ orca *OrcaBackend }

// Running is the running server's version, or nil when Orca is not running.
func (r orcaServerInfo) Running(ctx context.Context) (*types.ServerReport, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	status, err := r.orca.cli.ServerStatus()
	if err != nil {
		return nil, err
	}
	if !status.Running {
		return nil, nil
	}
	return &types.ServerReport{Version: status.Version, Compatible: nil}, nil
}

// orcaAgentInput types text and keys into a terminal.
type orcaAgentInput struct{ orca *OrcaBackend }

// Shell is the posix dialect: an Orca terminal runs a POSIX shell.
func (r orcaAgentInput) Shell() types.ShellDialect { return types.ShellDialectPosix }

// Submit types the text into the terminal and presses Enter.
func (r orcaAgentInput) Submit(ctx context.Context, handle orcaHandle, text string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	err := r.orca.cli.Ack([]string{"terminal", "send", "--terminal", string(handle), "--text", text, "--enter"}, nil, &OrcaInputRetry)
	return reportGoneHandle(handle, err)
}

// SendKeys sends the keys to the terminal: a lone Ctrl-C interrupts it, and any other keys are typed as their bytes.
func (r orcaAgentInput) SendKeys(ctx context.Context, handle orcaHandle, keys []string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(keys) == 1 && keys[0] == "C-c" {
		err := r.orca.cli.Ack([]string{"terminal", "send", "--terminal", string(handle), "--interrupt"}, nil, &OrcaInputRetry)
		return reportGoneHandle(handle, err)
	}
	var text strings.Builder
	for _, key := range keys {
		text.WriteString(keyBytesOf(key))
	}
	err := r.orca.cli.Ack([]string{"terminal", "send", "--terminal", string(handle), "--text", text.String()}, nil, &OrcaInputRetry)
	return reportGoneHandle(handle, err)
}

// Focus switches to the terminal.
func (r orcaAgentInput) Focus(ctx context.Context, handle orcaHandle) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	err := r.orca.cli.Ack([]string{"terminal", "switch", "--terminal", string(handle)}, nil, nil)
	return reportGoneHandle(handle, err)
}

// orcaForeground reads the shell a terminal runs.
type orcaForeground struct{ orca *OrcaBackend }

// Read returns the terminal's shell pid, found by the pane key stamped on it.
func (r orcaForeground) Read(ctx context.Context, handle orcaHandle) (types.ForegroundProcesses, error) {
	if err := ctx.Err(); err != nil {
		return types.ForegroundProcesses{}, err
	}
	row, err := r.orca.terminal(handle)
	if err != nil {
		return types.ForegroundProcesses{}, err
	}
	var shellPID *int64
	if pid := processidentity.PidStampedWith(OrcaPaneKey, row.TabID+":"+row.LeafID); pid != nil && *pid > 0 && int64(*pid) <= maxSafeInteger {
		value := int64(*pid)
		shellPID = &value
	}
	return types.ForegroundProcesses{ShellPID: shellPID, ForegroundPID: nil, Processes: []string{}}, nil
}

// orcaPlacement opens and closes single terminals.
type orcaPlacement struct{ orca *OrcaBackend }

// Open splits the target terminal, or a terminal on the group's tab, or creates a terminal.
func (r orcaPlacement) Open(ctx context.Context, request types.PlacementRequest[orcaHandle]) (types.Placement[orcaHandle], error) {
	if err := ctx.Err(); err != nil {
		return types.Placement[orcaHandle]{}, err
	}
	if request.TargetHandle != nil {
		handle, err := r.orca.split(*request.TargetHandle, request.Split)
		if err != nil {
			return types.Placement[orcaHandle]{}, err
		}
		return types.Placement[orcaHandle]{Handle: handle}, nil
	}
	if request.Group != nil {
		row, err := r.orca.tabTerminal(*request.Group)
		if err != nil {
			return types.Placement[orcaHandle]{}, err
		}
		handle, err := r.orca.split(orcaHandle(row.Handle), request.Split)
		if err != nil {
			return types.Placement[orcaHandle]{}, err
		}
		return types.Placement[orcaHandle]{Handle: handle}, nil
	}
	// Orca has no create-time env flag; spawn types env assignments into the shell.
	created, err := jsonOf[createdTerminal](r.orca.cli, []string{"terminal", "create", "--worktree", worktreeSelector(request.Workspace, request.Cwd)}, terminalCreateSchema)
	if err != nil {
		return types.Placement[orcaHandle]{}, err
	}
	return types.Placement[orcaHandle]{Handle: orcaHandle(created.Handle)}, nil
}

// Close closes the terminal, as a best effort.
func (r orcaPlacement) Close(ctx context.Context, handle orcaHandle) error {
	_ = r.orca.cli.Ack([]string{"terminal", "close", "--terminal", string(handle)}, nil, nil)
	return nil
}

// orcaCommandPlacement opens terminals that run a command. Orca opens no terminal with a command, so
// the line is typed into its shell the way an agent's launch is. A terminal this opened is closed
// again when that fails.
type orcaCommandPlacement struct{ orca *OrcaBackend }

// Open types the command into the given terminal, or into a newly placed one.
func (r orcaCommandPlacement) Open(ctx context.Context, request types.CommandPlacementRequest[orcaHandle]) (types.Placement[orcaHandle], error) {
	var handle orcaHandle
	adopted := request.IntoHandle != nil
	if adopted {
		handle = *request.IntoHandle
	} else {
		placed, err := r.orca.placement.Open(ctx, request.PlacementRequest)
		if err != nil {
			return types.Placement[orcaHandle]{}, err
		}
		handle = placed.Handle
	}
	if err := r.orca.agentInput.Submit(ctx, handle, launchLine(request.Cwd, request.Env, util.ShellLine(request.Command))); err != nil {
		if !adopted {
			_ = r.orca.placement.Close(ctx, handle)
		}
		return types.Placement[orcaHandle]{}, err
	}
	return types.Placement[orcaHandle]{Handle: handle}, nil
}

// orcaPlacementInventory lists the terminals and the caller's own terminal.
type orcaPlacementInventory struct{ orca *OrcaBackend }

// Current is the caller's own terminal, or nil when the caller is not in one.
func (r orcaPlacementInventory) Current(ctx context.Context) (*types.PlacementCoordinate, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	row := CurrentOrcaTerminal(r.orca.cli, r.orca.env())
	if row == nil {
		return nil, nil
	}
	workspace, group := row.WorktreeID, row.TabID
	return &types.PlacementCoordinate{Handle: orcaHandle(row.Handle), Workspace: &workspace, Group: &group}, nil
}

// List is every terminal with its workspace, tab and title.
func (r orcaPlacementInventory) List(ctx context.Context) ([]types.BackendTarget[orcaHandle], error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rows, err := r.orca.cli.Terminals(nil)
	if err != nil {
		return nil, err
	}
	// Orca rows carry no orch presence key, so status cannot be resolved here.
	targets := make([]types.BackendTarget[orcaHandle], 0, len(rows))
	for _, terminal := range rows {
		workspace, group := terminal.WorktreeID, terminal.TabID
		targets = append(targets, types.BackendTarget[orcaHandle]{
			Handle:      orcaHandle(terminal.Handle),
			Workspace:   &workspace,
			Group:       &group,
			GroupLabel:  terminal.Title,
			Name:        terminal.Title,
			Agent:       nil,
			Focused:     false,
			Status:      nil,
			SessionPath: nil,
		})
	}
	return targets, nil
}

// CoordinateOf is the worktree owning the terminal, or nil when Orca does not list it.
func (r orcaPlacementInventory) CoordinateOf(ctx context.Context, handle orcaHandle) (*string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rows, err := r.orca.cli.Terminals(nil)
	if err != nil {
		return nil, err
	}
	for _, terminal := range rows {
		if terminal.Handle == string(handle) {
			workspace := terminal.WorktreeID
			return &workspace, nil
		}
	}
	return nil, nil
}

// orcaScreen reads a terminal's last visible lines.
type orcaScreen struct{ orca *OrcaBackend }

// Read returns the last lines of the terminal's screen.
func (r orcaScreen) Read(ctx context.Context, handle orcaHandle, lines int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	result, err := jsonOf[readTerminal](r.orca.cli, []string{"terminal", "read", "--terminal", string(handle), "--screen"}, terminalReadSchema)
	if err != nil {
		return "", err
	}
	if lines <= 0 {
		return "", nil
	}
	tail := result.Tail
	if lines < len(tail) {
		tail = tail[len(tail)-lines:]
	}
	return strings.Join(tail, "\n"), nil
}

// orcaLabel sets a terminal's title.
type orcaLabel struct{ orca *OrcaBackend }

// SetLabel renames the terminal.
func (r orcaLabel) SetLabel(ctx context.Context, handle orcaHandle, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return r.orca.cli.Ack([]string{"terminal", "rename", "--terminal", string(handle), "--title", name}, nil, nil)
}

// orcaGroupHome inventories and changes Orca tabs, which are the groups here.
type orcaGroupHome struct{ orca *OrcaBackend }

// List is every tab that holds a terminal, in the order each tab first appears.
func (r orcaGroupHome) List(ctx context.Context) ([]orchd.BackendGroup, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rows, err := r.orca.cli.Terminals(nil)
	if err != nil {
		return nil, err
	}
	order := []string{}
	groups := map[string][]OrcaTerminal{}
	for _, row := range rows {
		if _, seen := groups[row.TabID]; !seen {
			order = append(order, row.TabID)
		}
		groups[row.TabID] = append(groups[row.TabID], row)
	}
	result := make([]orchd.BackendGroup, 0, len(order))
	for _, tab := range order {
		group, err := groupFromRows(groups[tab])
		if err != nil {
			return nil, err
		}
		result = append(result, group)
	}
	return result, nil
}

// Create opens a terminal on a new tab, which is the tab's root place.
func (r orcaGroupHome) Create(ctx context.Context, request types.CreateGroupRequest) (types.CreatedGroup[orcaHandle], error) {
	if err := ctx.Err(); err != nil {
		return types.CreatedGroup[orcaHandle]{}, err
	}
	args := []string{"terminal", "create", "--worktree", worktreeSelector(request.Workspace, request.Cwd)}
	if request.Label != nil && *request.Label != "" {
		args = append(args, "--title", *request.Label)
	}
	created, err := jsonOf[createdTerminal](r.orca.cli, args, terminalCreateSchema)
	if err != nil {
		return types.CreatedGroup[orcaHandle]{}, err
	}
	rows, err := r.orca.terminalsOnTab(created.TabID)
	if err != nil {
		return types.CreatedGroup[orcaHandle]{}, err
	}
	group, err := groupFromRows(rows)
	if err != nil {
		return types.CreatedGroup[orcaHandle]{}, err
	}
	return types.CreatedGroup[orcaHandle]{Group: group, RootHandle: orcaHandle(created.Handle)}, nil
}

// Rename retitles the first terminal of the tab.
func (r orcaGroupHome) Rename(ctx context.Context, coordinate string, label string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	row, err := r.orca.tabTerminal(coordinate)
	if err != nil {
		return err
	}
	return r.orca.cli.Ack([]string{"terminal", "rename", "--terminal", row.Handle, "--title", label}, nil, nil)
}

// Close closes the tab.
func (r orcaGroupHome) Close(ctx context.Context, coordinate string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return r.orca.cli.Ack([]string{"terminal", "close", "--tab", coordinate}, nil, nil)
}

// Focus switches to the first terminal of the tab.
func (r orcaGroupHome) Focus(ctx context.Context, coordinate string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	row, err := r.orca.tabTerminal(coordinate)
	if err != nil {
		return err
	}
	return r.orca.cli.Ack([]string{"terminal", "switch", "--terminal", row.Handle}, nil, nil)
}

// Move always fails: Orca cannot move a terminal between tabs.
func (r orcaGroupHome) Move(_ context.Context, _ types.MoveRequest[orcaHandle]) error {
	return errors.New("orca cannot move a terminal between tabs")
}

// orcaGroupLayout reads a tab's terminals.
type orcaGroupLayout struct{ orca *OrcaBackend }

// Read returns every terminal of the tab. Orca reports no cell geometry over the CLI, so equal rects
// keep the tiling planner honest about count only. A tab with no terminals is an error.
func (r orcaGroupLayout) Read(ctx context.Context, group string) (types.BackendGroupLayout[orcaHandle], error) {
	if err := ctx.Err(); err != nil {
		return types.BackendGroupLayout[orcaHandle]{}, err
	}
	rows, err := r.orca.terminalsOnTab(group)
	if err != nil {
		return types.BackendGroupLayout[orcaHandle]{}, err
	}
	if len(rows) == 0 {
		return types.BackendGroupLayout[orcaHandle]{}, fmt.Errorf("no terminals on tab %s", group)
	}
	placements := make([]struct {
		Handle orcaHandle        `json:"handle"`
		Rect   types.BackendRect `json:"rect"`
	}, 0, len(rows))
	for index, row := range rows {
		placements = append(placements, struct {
			Handle orcaHandle        `json:"handle"`
			Rect   types.BackendRect `json:"rect"`
		}{
			Handle: orcaHandle(row.Handle),
			Rect:   types.BackendRect{Width: 1, Height: 1, X: 0, Y: float64(index)},
		})
	}
	return types.BackendGroupLayout[orcaHandle]{Group: group, Placements: placements}, nil
}
