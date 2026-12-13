// Package tmux ports packages/orch/src/backends/tmux/index.ts: the backend for panes managed by a
// tmux server. Every tmux command runs through the ported cli.go with the runner it is given.
package tmux

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/config"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// tmuxHandle is the handle one tmux pane is addressed by.
type tmuxHandle = types.PlacedHandle

// installDocsURL is where tmux's install instructions are.
const installDocsURL = "https://github.com/tmux/tmux/wiki/Installing"

// maxSafeInteger is the largest integer a JavaScript number holds exactly: a pid above it is not one.
const maxSafeInteger = 1<<53 - 1

// tmuxEnvironmentStamp is the environment stamp every tmux agent is launched with. tmux has panes
// but orch composes no HUD role for them yet: nothing to read, nothing to relay.
var tmuxEnvironmentStamp = pointerMap(session.EnvironmentStamp(session.EnvironmentRoles{Labels: false, BlockedEvent: nil}))

// TmuxBackendDeps are the dependencies a TmuxBackend is composed from. Runner runs tmux and Getenv
// reads the caller's environment. StoreFor opens the orch store of an orch directory for presence
// reads, and OrchDir is the orch directory the backend reads presence for; nil means none is set.
// HomeExec, when set, runs the home commands in place of tmux: the hermetic provider tests inject it.
type TmuxBackendDeps struct {
	Runner   run.Runner
	Getenv   func(string) string
	StoreFor func(types.OrchDir) *store.Store
	OrchDir  *types.OrchDir
	HomeExec func(ctx context.Context, args []string) (string, error)
}

// TmuxBackend is the backend for panes managed by a tmux session.
type TmuxBackend struct {
	deps TmuxBackendDeps

	process     types.ProcessRole[tmuxHandle]
	capture     types.CaptureRole
	identity    types.EnvironmentIdentityRole
	agentInput  types.AgentInputRole[tmuxHandle]
	foreground  types.ForegroundRole[tmuxHandle]
	placement   types.PlacementRole[tmuxHandle]
	command     types.CommandPlacementRole[tmuxHandle]
	inventory   types.PlacementInventoryRole[tmuxHandle]
	screen      types.ScreenRole[tmuxHandle]
	labeling    types.LabelRole[tmuxHandle]
	agentNaming types.AgentNamingRole[tmuxHandle]
	agentStatus types.AgentStatusRole[tmuxHandle]
	groupHome   types.GroupHomeRole[tmuxHandle]
	groupLayout types.GroupLayoutRole[tmuxHandle]
	spaceHome   types.SpaceHomeRole[tmuxHandle]
}

var _ types.Backend[tmuxHandle] = (*TmuxBackend)(nil)

// NewTmuxBackend composes the tmux backend from its dependencies.
func NewTmuxBackend(deps TmuxBackendDeps) *TmuxBackend {
	b := &TmuxBackend{deps: deps}
	// A pane's process is its own shell. A failed read of the pane reports no pid, so the process
	// role answers that the environment reports no process for the handle.
	b.process = backends.NewLocalProcessRole[tmuxHandle](func(handle tmuxHandle) *int64 {
		foreground, err := b.readForeground(context.Background(), handle)
		if err != nil {
			return nil
		}
		return foreground.ShellPID
	}, backends.LocalProcessDeps{})
	b.capture = presence.CreateBackendCaptureRole("tmux", b.orchStore)
	b.identity = tmuxIdentity{tmux: b}
	b.agentInput = tmuxAgentInput{tmux: b}
	b.foreground = tmuxForeground{tmux: b}
	b.placement = tmuxPlacement{tmux: b}
	b.command = tmuxCommandPlacement{tmux: b}
	b.inventory = tmuxPlacementInventory{tmux: b}
	b.screen = tmuxScreen{tmux: b}
	b.labeling = tmuxLabel{tmux: b}
	b.agentNaming = tmuxAgentNaming{tmux: b}
	b.agentStatus = tmuxAgentStatus{tmux: b}
	b.groupHome = tmuxGroupHome{tmux: b}
	b.groupLayout = tmuxGroupLayout{tmux: b}
	b.spaceHome = tmuxSpaceHome{tmux: b}
	return b
}

// DefaultTmuxBackend is the process-wide tmux backend the TypeScript module exports: tmux through the
// real runner, the environment given, and no orch directory.
func DefaultTmuxBackend(getenv func(string) string) *TmuxBackend {
	return NewTmuxBackend(TmuxBackendDeps{Runner: run.Exec, Getenv: getenv})
}

// ID is the backend's id.
func (b *TmuxBackend) ID() types.BackendId { return types.BackendIdTmux }

// Offers is the stdio a tmux agent runs on: a terminal.
func (b *TmuxBackend) Offers() []types.StdioKind {
	return []types.StdioKind{types.StdioKindTerminal}
}

// Install is where to get tmux.
func (b *TmuxBackend) Install() types.Prerequisite {
	url := installDocsURL
	return types.Prerequisite{DocsUrl: &url}
}

// IsAvailable reports whether a tmux binary is on PATH.
func (b *TmuxBackend) IsAvailable(ctx context.Context) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return util.BinaryOnPath(b.deps.Getenv, "tmux", string(host.HostOsCurrent())), nil
}

// IsInsideSession reports whether the caller runs inside a tmux session.
func (b *TmuxBackend) IsInsideSession() bool {
	return InsideTmux(b.env())
}

// Spawn starts the adapter's launch argv in a new pane, in the target pane or group when one is
// given, and stamps the pane with the agent's key and adapter.
func (b *TmuxBackend) Spawn(ctx context.Context, adapter types.AgentAdapter, opts types.BackendSpawnOpts) (tmuxHandle, error) {
	if !b.IsInsideSession() {
		return "", errors.New("tmux spawn requires running inside a tmux session")
	}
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
	envArgs := tmuxEnvArgs(authority.AgentLaunchEnv(opts, tmuxEnvironmentStamp))

	// A planned target pane wins over the group: `-t <window>` splits whatever pane happens to be
	// active there, which makes placement depend on focus.
	splitTarget := ""
	if opts.Group != nil {
		splitTarget = *opts.Group
	}
	if target, ok := placedHandleOf(opts.TargetHandle); ok {
		splitTarget = string(target)
	}

	var handle tmuxHandle
	if into, ok := placedHandleOf(opts.IntoHandle); ok {
		handle, err = b.runInPane(ctx, into, cwd, envArgs, command)
	} else if splitTarget != "" {
		handle, err = b.placeInGroup(ctx, splitTarget, opts.Split, cwd, envArgs, command)
	} else {
		handle, err = b.placeInNewWindow(ctx, cwd, envArgs, command)
	}
	if err != nil {
		return "", err
	}

	b.best(ctx, []string{"set-option", "-p", "-t", string(handle), "@orch_agent_key", valueOf(opts.Key)})
	b.best(ctx, []string{"set-option", "-p", "-t", string(handle), "@orch_agent", string(adapter.Id)})
	return handle, nil
}

// Process is the process role over the panes' own shells.
func (b *TmuxBackend) Process() types.ProcessRole[tmuxHandle] { return b.process }

// Capture is the presence capture role for tmux panes.
func (b *TmuxBackend) Capture() types.CaptureRole { return b.capture }

// Identity is the role that reads the calling agent's identity from the environment.
func (b *TmuxBackend) Identity() *types.EnvironmentIdentityRole { return &b.identity }

// HandleLookup is nil: a pane is addressed by its own handle here.
func (b *TmuxBackend) HandleLookup() *types.HandleLookupRole[tmuxHandle] { return nil }

// LogPruning is nil: tmux keeps no logs orch owns.
func (b *TmuxBackend) LogPruning() *types.LogPruningRole { return nil }

// VersionInfo is nil: tmux reports no orch integration version of its own.
func (b *TmuxBackend) VersionInfo() *types.VersionRole { return nil }

// ServerInfo is nil: tmux reports no client/server compatibility fact to read.
func (b *TmuxBackend) ServerInfo() *types.ServerInfoRole { return nil }

// Placement opens and closes panes.
func (b *TmuxBackend) Placement() *types.PlacementRole[tmuxHandle] { return &b.placement }

// CommandPlacement opens panes that run a command.
func (b *TmuxBackend) CommandPlacement() *types.CommandPlacementRole[tmuxHandle] { return &b.command }

// PlacementInventory lists the orch panes and the caller's own pane.
func (b *TmuxBackend) PlacementInventory() *types.PlacementInventoryRole[tmuxHandle] {
	return &b.inventory
}

// AgentInput sends input to a pane.
func (b *TmuxBackend) AgentInput() *types.AgentInputRole[tmuxHandle] { return &b.agentInput }

// Foreground reads the processes a pane runs.
func (b *TmuxBackend) Foreground() *types.ForegroundRole[tmuxHandle] { return &b.foreground }

// Relaunching is nil: a shell sits under the harness in its place, so a relaunch is typed at it.
func (b *TmuxBackend) Relaunching() *types.RelaunchRole[tmuxHandle] { return nil }

// Screen reads a pane's screen.
func (b *TmuxBackend) Screen() *types.ScreenRole[tmuxHandle] { return &b.screen }

// Zooming is nil: tmux panes have no zoom role here.
func (b *TmuxBackend) Zooming() *types.ZoomRole[tmuxHandle] { return nil }

// Labeling sets a pane's border label.
func (b *TmuxBackend) Labeling() *types.LabelRole[tmuxHandle] { return &b.labeling }

// AgentNaming renames the agent shown for a pane.
func (b *TmuxBackend) AgentNaming() *types.AgentNamingRole[tmuxHandle] { return &b.agentNaming }

// AgentStatus waits for an agent's presence status.
func (b *TmuxBackend) AgentStatus() *types.AgentStatusRole[tmuxHandle] { return &b.agentStatus }

// GroupHome inventories and changes tmux windows.
func (b *TmuxBackend) GroupHome() *types.GroupHomeRole[tmuxHandle] { return &b.groupHome }

// GroupLayout reads a window's pane geometry.
func (b *TmuxBackend) GroupLayout() *types.GroupLayoutRole[tmuxHandle] { return &b.groupLayout }

// SpaceHome inventories and changes tmux sessions.
func (b *TmuxBackend) SpaceHome() *types.SpaceHomeRole[tmuxHandle] { return &b.spaceHome }

// env is the caller's environment as the tmux helpers read it: TMUX and TMUX_PANE, when set.
func (b *TmuxBackend) env() map[string]string {
	env := map[string]string{}
	for _, name := range []string{"TMUX", "TMUX_PANE"} {
		if value := b.deps.Getenv(name); value != "" {
			env[name] = value
		}
	}
	return env
}

// orchStore is the orch store of the orch directory the backend was composed with, or nil when no
// orch directory is set.
func (b *TmuxBackend) orchStore() *store.Store {
	if b.deps.OrchDir == nil || b.deps.StoreFor == nil {
		return nil
	}
	return b.deps.StoreFor(*b.deps.OrchDir)
}

// home runs a home command, which is HomeExec when the backend was given one and tmux otherwise.
func (b *TmuxBackend) home(ctx context.Context, args []string) (string, error) {
	if b.deps.HomeExec != nil {
		return b.deps.HomeExec(ctx, args)
	}
	return ExecTmux(ctx, b.deps.Runner, args)
}

// exec runs tmux and lets a failure return as an error.
func (b *TmuxBackend) exec(ctx context.Context, args []string) (string, error) {
	return ExecTmux(ctx, b.deps.Runner, args)
}

// best runs tmux and returns nil on any failure.
func (b *TmuxBackend) best(ctx context.Context, args []string) *string {
	return BestEffortTmux(ctx, b.deps.Runner, args)
}

// sessionOf resolves the session owning a pane, or "" when tmux does not answer.
func (b *TmuxBackend) sessionOf(ctx context.Context, pane string) string {
	return trimmedOrEmpty(b.best(ctx, []string{"display-message", "-p", "-t", pane, "#{session_name}"}))
}

// agentKeyOf resolves the orch presence key stamped on a pane, or "" when it has none.
func (b *TmuxBackend) agentKeyOf(ctx context.Context, pane string) string {
	return trimmedOrEmpty(b.best(ctx, []string{"display-message", "-p", "-t", pane, "#{@orch_agent_key}"}))
}

// statusForAgentKey is the state of the agent's latest presence row, or nil when there is none.
func (b *TmuxBackend) statusForAgentKey(ctx context.Context, key string) (*string, error) {
	db := b.orchStore()
	if key == "" || db == nil {
		return nil, nil
	}
	row, err := db.SelectAgentStatus(ctx, key)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, nil
	}
	state := row.State
	return &state, nil
}

// awaitStatus blocks until the pane's presence status reports the status, or the timeout passes.
func (b *TmuxBackend) awaitStatus(ctx context.Context, handle tmuxHandle, status string, timeoutMs int64) (bool, error) {
	key := b.agentKeyOf(ctx, string(handle))
	if key == "" {
		return false, nil
	}
	db := b.orchStore()
	if db == nil {
		return false, nil
	}
	deadline := time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	poll := time.Duration(config.PlexerTimeouts.StatusPollMs) * time.Millisecond
	for {
		row, err := db.SelectAgentStatus(ctx, key)
		if err != nil {
			return false, err
		}
		if row != nil && row.State == status {
			return true, nil
		}
		if !time.Now().Before(deadline) {
			return false, nil
		}
		timer := time.NewTimer(poll)
		select {
		case <-ctx.Done():
			timer.Stop()
			return false, ctx.Err()
		case <-timer.C:
		}
	}
}

// readForeground reads a pane's shell pid and the command its pane runs.
func (b *TmuxBackend) readForeground(ctx context.Context, handle tmuxHandle) (types.ForegroundProcesses, error) {
	pidText, err := b.exec(ctx, []string{"display-message", "-p", "-t", string(handle), "#{pane_pid}"})
	if err != nil {
		return types.ForegroundProcesses{}, err
	}
	current, err := b.exec(ctx, []string{"display-message", "-p", "-t", string(handle), "#{pane_current_command}"})
	if err != nil {
		return types.ForegroundProcesses{}, err
	}
	var shellPID *int64
	if pid, parseErr := strconv.ParseInt(strings.TrimSpace(pidText), 10, 64); parseErr == nil && pid > 0 && pid <= maxSafeInteger {
		shellPID = &pid
	}
	processes := make([]string, 0)
	if name := strings.TrimSpace(current); name != "" {
		processes = append(processes, name)
	}
	return types.ForegroundProcesses{ShellPID: shellPID, ForegroundPID: nil, Processes: processes}, nil
}

// placeInGroup splits the target pane to place a new pane running the command.
func (b *TmuxBackend) placeInGroup(ctx context.Context, target string, split *types.BackendSplit, cwd string, envArgs []string, command string) (tmuxHandle, error) {
	args := []string{"split-window", "-t", target, splitFlag(isRight(split)), "-P", "-F", "#{pane_id}", "-c", cwd}
	args = append(args, envArgs...)
	args = append(args, "--", "bash", "-lc", command)
	return requirePaneHandle(b.best(ctx, args), "split-window")
}

// placeInNewWindow opens a fresh window whose pane runs the command.
func (b *TmuxBackend) placeInNewWindow(ctx context.Context, cwd string, envArgs []string, command string) (tmuxHandle, error) {
	args := []string{"new-window", "-P", "-F", "#{pane_id}", "-c", cwd}
	args = append(args, envArgs...)
	args = append(args, "--", "bash", "-lc", command)
	return requirePaneHandle(b.best(ctx, args), "new-window")
}

// runInPane replaces a pane's shell with the command, so a window's own pane becomes the agent's
// rather than a second pane opened beside it and the first left to be closed.
func (b *TmuxBackend) runInPane(ctx context.Context, handle tmuxHandle, cwd string, envArgs []string, command string) (tmuxHandle, error) {
	target := string(handle)
	args := []string{"respawn-pane", "-k", "-t", target, "-c", cwd}
	args = append(args, envArgs...)
	args = append(args, "--", "bash", "-lc", command)
	if b.best(ctx, args) == nil {
		return "", fmt.Errorf("tmux could not start the agent in pane %s", target)
	}
	return handle, nil
}

// sessionNames lists every session name. No server running holds no sessions.
func (b *TmuxBackend) sessionNames(ctx context.Context) ([]string, error) {
	output, err := b.home(ctx, []string{"list-sessions", "-F", "#{session_name}"})
	if err != nil {
		if NoTmuxServer(err) {
			return []string{}, nil
		}
		return nil, err
	}
	names := []string{}
	for _, line := range strings.Split(output, "\n") {
		if name := strings.TrimSpace(line); name != "" {
			names = append(names, name)
		}
	}
	return names, nil
}

// tmuxIdentity reads the calling agent's identity: the explicit orch id, once the caller is in a pane.
type tmuxIdentity struct{ tmux *TmuxBackend }

// Current returns the id orch minted for the caller, or nil when the caller is not in a tmux pane or
// the id is not one orch minted.
func (r tmuxIdentity) Current(id *string) *types.AgentId {
	if CallerTmuxPane(r.tmux.env()) == nil || id == nil || !shared.IsAgentId(*id) {
		return nil
	}
	agent := types.AgentId(*id)
	return &agent
}

// tmuxAgentInput types text and keys into a pane.
type tmuxAgentInput struct{ tmux *TmuxBackend }

// Shell is the posix dialect: a tmux pane runs bash.
func (r tmuxAgentInput) Shell() types.ShellDialect { return types.ShellDialectPosix }

// Submit types the text into the pane and presses Enter.
func (r tmuxAgentInput) Submit(ctx context.Context, handle tmuxHandle, text string) error {
	if r.tmux.best(ctx, []string{"send-keys", "-t", string(handle), "--", text}) == nil ||
		r.tmux.best(ctx, []string{"send-keys", "-t", string(handle), "--", "Enter"}) == nil {
		return fmt.Errorf("tmux failed to submit text to %s", handle)
	}
	return nil
}

// SendKeys sends the keys to the pane.
func (r tmuxAgentInput) SendKeys(ctx context.Context, handle tmuxHandle, keys []string) error {
	args := []string{"send-keys", "-t", string(handle), "--"}
	args = append(args, keys...)
	if r.tmux.best(ctx, args) == nil {
		return fmt.Errorf("tmux failed to send keys to %s", handle)
	}
	return nil
}

// Focus selects the pane's window and then the pane.
func (r tmuxAgentInput) Focus(ctx context.Context, handle tmuxHandle) error {
	if r.tmux.best(ctx, []string{"select-window", "-t", string(handle)}) == nil ||
		r.tmux.best(ctx, []string{"select-pane", "-t", string(handle)}) == nil {
		return fmt.Errorf("tmux failed to focus %s", handle)
	}
	return nil
}

// tmuxForeground reads the processes a pane runs.
type tmuxForeground struct{ tmux *TmuxBackend }

// Read returns the pane's shell pid and the command it runs.
func (r tmuxForeground) Read(ctx context.Context, handle tmuxHandle) (types.ForegroundProcesses, error) {
	return r.tmux.readForeground(ctx, handle)
}

// tmuxPlacement opens and closes single panes.
type tmuxPlacement struct{ tmux *TmuxBackend }

// Open splits the target pane, or the group, and returns the new pane.
func (r tmuxPlacement) Open(ctx context.Context, request types.PlacementRequest[tmuxHandle]) (types.Placement[tmuxHandle], error) {
	target := placementTarget(request.TargetHandle, request.Group)
	if target == "" {
		return types.Placement[tmuxHandle]{}, errors.New("tmux pane placement requires a target pane or group")
	}
	args := []string{"split-window", "-t", target, splitFlag(isRight(request.Split)), "-P", "-F", "#{pane_id}", "-c", request.Cwd}
	args = append(args, tmuxEnvArgs(request.Env)...)
	args = append(args, "--", "bash")
	handle, err := requirePaneHandle(r.tmux.best(ctx, args), "split-window")
	if err != nil {
		return types.Placement[tmuxHandle]{}, err
	}
	return types.Placement[tmuxHandle]{Handle: handle}, nil
}

// Close kills the pane. An empty handle has nothing to close.
func (r tmuxPlacement) Close(ctx context.Context, handle tmuxHandle) error {
	if handle == "" {
		return nil
	}
	r.tmux.best(ctx, []string{"kill-pane", "-t", string(handle)})
	return nil
}

// tmuxCommandPlacement opens panes that run a command under a login shell, as an agent's pane runs
// its harness: the pane closes when the command ends.
type tmuxCommandPlacement struct{ tmux *TmuxBackend }

// Open runs the command in the given pane, or in a new pane in the target or a new window.
func (r tmuxCommandPlacement) Open(ctx context.Context, request types.CommandPlacementRequest[tmuxHandle]) (types.Placement[tmuxHandle], error) {
	envArgs := tmuxEnvArgs(request.Env)
	line := util.ShellLine(request.Command)
	if request.IntoHandle != nil {
		handle, err := r.tmux.runInPane(ctx, *request.IntoHandle, request.Cwd, envArgs, line)
		if err != nil {
			return types.Placement[tmuxHandle]{}, err
		}
		return types.Placement[tmuxHandle]{Handle: handle}, nil
	}
	var handle tmuxHandle
	var err error
	if target := placementTarget(request.TargetHandle, request.Group); target != "" {
		handle, err = r.tmux.placeInGroup(ctx, target, request.Split, request.Cwd, envArgs, line)
	} else {
		handle, err = r.tmux.placeInNewWindow(ctx, request.Cwd, envArgs, line)
	}
	if err != nil {
		return types.Placement[tmuxHandle]{}, err
	}
	return types.Placement[tmuxHandle]{Handle: handle}, nil
}

// tmuxPlacementInventory lists the orch panes and the caller's own pane.
type tmuxPlacementInventory struct{ tmux *TmuxBackend }

// Current is the caller's own pane, or nil when the caller is not in one.
func (r tmuxPlacementInventory) Current(ctx context.Context) (*types.PlacementCoordinate, error) {
	handle := CallerTmuxPane(r.tmux.env())
	if handle == nil {
		return nil, nil
	}
	workspace := r.tmux.sessionOf(ctx, *handle)
	return &types.PlacementCoordinate{Handle: tmuxHandle(*handle), Workspace: &workspace, Group: nil}, nil
}

// List is every orch pane with its workspace, group, name and presence status.
func (r tmuxPlacementInventory) List(ctx context.Context) ([]types.BackendTarget[tmuxHandle], error) {
	panes := OrchPanes(ctx, r.tmux.deps.Runner)
	targets := make([]types.BackendTarget[tmuxHandle], 0, len(panes))
	for _, pane := range panes {
		status, err := r.tmux.statusForAgentKey(ctx, pane.AgentKey)
		if err != nil {
			return nil, err
		}
		name := pane.AgentName
		if name == "" {
			name = pane.PaneTitle
		}
		targets = append(targets, types.BackendTarget[tmuxHandle]{
			Handle:     tmuxHandle(pane.PaneID),
			Workspace:  nonEmpty(pane.Session),
			Group:      nonEmpty(pane.WindowID),
			GroupLabel: nonEmpty(pane.WindowName),
			Name:       nonEmpty(name),
			Agent:      nonEmpty(pane.Agent),
			Focused:    pane.PaneActive && pane.WindowActive && pane.SessionAttached,
			Status:     status,
		})
	}
	return targets, nil
}

// CoordinateOf is the session owning the pane, or nil when there is none.
func (r tmuxPlacementInventory) CoordinateOf(ctx context.Context, handle tmuxHandle) (*string, error) {
	return nonEmpty(r.tmux.sessionOf(ctx, string(handle))), nil
}

// tmuxScreen reads a pane's last visible lines.
type tmuxScreen struct{ tmux *TmuxBackend }

// Read returns the last lines of the pane's screen.
func (r tmuxScreen) Read(ctx context.Context, handle tmuxHandle, lines int) (string, error) {
	return r.tmux.exec(ctx, []string{"capture-pane", "-p", "-t", string(handle), "-S", fmt.Sprintf("-%d", lines)})
}

// tmuxLabel sets a pane's border label.
type tmuxLabel struct{ tmux *TmuxBackend }

// SetLabel sets the pane's title.
func (r tmuxLabel) SetLabel(ctx context.Context, handle tmuxHandle, name string) error {
	if r.tmux.best(ctx, []string{"select-pane", "-t", string(handle), "-T", name}) == nil {
		return fmt.Errorf("tmux failed to rename pane %s", handle)
	}
	return nil
}

// tmuxAgentNaming sets the agent shown for a pane, as the @orch_agent_name pane option.
type tmuxAgentNaming struct{ tmux *TmuxBackend }

// RenameAgent sets the pane's agent name.
func (r tmuxAgentNaming) RenameAgent(ctx context.Context, handle tmuxHandle, name string) error {
	if r.tmux.best(ctx, []string{"set-option", "-p", "-t", string(handle), "@orch_agent_name", name}) == nil {
		return fmt.Errorf("tmux failed to rename agent %s", handle)
	}
	return nil
}

// tmuxAgentStatus waits for a pane's agent status.
type tmuxAgentStatus struct{ tmux *TmuxBackend }

// Wait blocks until the pane's agent reports the status, and fails when the timeout passes first.
func (r tmuxAgentStatus) Wait(ctx context.Context, handle tmuxHandle, status string, timeoutMs int64) error {
	reached, err := r.tmux.awaitStatus(ctx, handle, status, timeoutMs)
	if err != nil {
		return err
	}
	if !reached {
		return fmt.Errorf("wait for %s %s \"%s\" timed out", handle, util.ARROW, status)
	}
	return nil
}

// tmuxGroupHome inventories and changes tmux windows, which are the groups here.
type tmuxGroupHome struct{ tmux *TmuxBackend }

// List is every window that holds an orch pane.
func (r tmuxGroupHome) List(ctx context.Context) ([]orchd.BackendGroup, error) {
	order, byWindow := groupPanesBy(OrchPanes(ctx, r.tmux.deps.Runner), func(pane TmuxPane) string { return pane.WindowID })
	groups := make([]orchd.BackendGroup, 0, len(order))
	for _, windowID := range order {
		groups = append(groups, groupFromWindowPanes(windowID, byWindow[windowID]))
	}
	return groups, nil
}

// Create opens a window whose first pane is the root place.
func (r tmuxGroupHome) Create(ctx context.Context, request types.CreateGroupRequest) (types.CreatedGroup[tmuxHandle], error) {
	args := []string{"new-window", "-P", "-F", "#{window_id}\t#{window_index}\t#{pane_id}"}
	// No workspace given means tmux picks its own current session; orch never invents one to pass (E10).
	if request.Workspace != nil {
		args = append(args, "-t", *request.Workspace)
	}
	args = append(args, "-c", request.Cwd)
	if request.Label != nil && *request.Label != "" {
		args = append(args, "-n", *request.Label)
	}
	args = append(args, tmuxEnvArgs(request.Env)...)
	output, err := r.tmux.exec(ctx, args)
	if err != nil {
		return types.CreatedGroup[tmuxHandle]{}, err
	}
	parts := strings.Split(strings.TrimSpace(output), "\t")
	windowID, paneID := field(parts, 0), field(parts, 2)
	if windowID == "" || paneID == "" {
		return types.CreatedGroup[tmuxHandle]{}, errors.New("tmux new-window returned no window/pane id")
	}
	var number *float64
	if len(parts) > 1 {
		number = numberOf(parts[1])
	}
	group := orchd.BackendGroup{Id: windowID, Label: request.Label, Workspace: request.Workspace, Focused: false, Number: number, PlacementCount: floatPointer(1), Status: nil}
	return types.CreatedGroup[tmuxHandle]{Group: group, RootHandle: tmuxHandle(paneID)}, nil
}

// Rename renames the window.
func (r tmuxGroupHome) Rename(ctx context.Context, coordinate string, label string) error {
	_, err := r.tmux.exec(ctx, []string{"rename-window", "-t", coordinate, label})
	return err
}

// Close kills the window.
func (r tmuxGroupHome) Close(ctx context.Context, coordinate string) error {
	_, err := r.tmux.exec(ctx, []string{"kill-window", "-t", coordinate})
	return err
}

// Focus selects the window.
func (r tmuxGroupHome) Focus(ctx context.Context, coordinate string) error {
	_, err := r.tmux.exec(ctx, []string{"select-window", "-t", coordinate})
	return err
}

// Move breaks the pane out into its own window when it has no group, else joins it to the group's pane.
func (r tmuxGroupHome) Move(ctx context.Context, request types.MoveRequest[tmuxHandle]) error {
	if request.Group == nil {
		args := []string{"break-pane", "-d", "-s", string(request.Handle)}
		if request.Label != nil && *request.Label != "" {
			args = append(args, "-n", *request.Label)
		}
		_, err := r.tmux.exec(ctx, args)
		return err
	}
	target := *request.Group
	if request.TargetHandle != nil {
		target = string(*request.TargetHandle)
	}
	if request.Against != nil {
		target = string(*request.Against)
	}
	_, err := r.tmux.exec(ctx, []string{"join-pane", splitFlag(request.Split == types.BackendSplitRight), "-s", string(request.Handle), "-t", target})
	return err
}

// tmuxGroupLayout reads a window's pane geometry.
type tmuxGroupLayout struct{ tmux *TmuxBackend }

// Read returns every pane of the window with its geometry. A window with no panes is an error.
func (r tmuxGroupLayout) Read(ctx context.Context, coordinate string) (types.BackendGroupLayout[tmuxHandle], error) {
	panes, err := WindowPaneRects(ctx, r.tmux.deps.Runner, coordinate)
	if err != nil {
		return types.BackendGroupLayout[tmuxHandle]{}, err
	}
	if len(panes) == 0 {
		return types.BackendGroupLayout[tmuxHandle]{}, fmt.Errorf("no panes on window %s", coordinate)
	}
	placements := make([]struct {
		Handle tmuxHandle        `json:"handle"`
		Rect   types.BackendRect `json:"rect"`
	}, 0, len(panes))
	for _, pane := range panes {
		placements = append(placements, struct {
			Handle tmuxHandle        `json:"handle"`
			Rect   types.BackendRect `json:"rect"`
		}{
			Handle: tmuxHandle(pane.PaneID),
			Rect: types.BackendRect{
				Width:  float64(pane.Rect.Width),
				Height: float64(pane.Rect.Height),
				X:      float64(pane.Rect.X),
				Y:      float64(pane.Rect.Y),
			},
		})
	}
	return types.BackendGroupLayout[tmuxHandle]{Group: coordinate, Placements: placements}, nil
}

// tmuxSpaceHome inventories and changes tmux sessions, which are the homes here.
type tmuxSpaceHome struct{ tmux *TmuxBackend }

// List is every session name, as a home with its name as its label.
func (r tmuxSpaceHome) List(ctx context.Context) ([]types.PlexerHome, error) {
	names, err := r.tmux.sessionNames(ctx)
	if err != nil {
		return nil, err
	}
	homes := make([]types.PlexerHome, 0, len(names))
	for _, name := range names {
		coordinate := name
		homes = append(homes, types.PlexerHome{Coordinate: coordinate, Label: &coordinate})
	}
	return homes, nil
}

// Create opens a detached session with a window and pane. It is always named: a session with no
// name takes tmux's own counter, which says nothing about who opened it or for what (E8).
func (r tmuxSpaceHome) Create(ctx context.Context, subject types.HomeSubject, request types.CreateHomeRequest) (types.CreatedHome[tmuxHandle], error) {
	label := backends.HomeLabel(backends.HomeSubject{Kind: string(subject.Kind), ID: subject.ID}, request.Label)
	args := []string{"new-session", "-d", "-P", "-F", "#{session_name}\t#{window_id}\t#{pane_id}", "-c", request.Cwd, "-s", label}
	args = append(args, tmuxEnvArgs(request.Env)...)
	output, err := r.tmux.home(ctx, args)
	if err != nil {
		return types.CreatedHome[tmuxHandle]{}, err
	}
	parts := strings.Split(strings.TrimSpace(output), "\t")
	coordinate, rootGroup, rootHandle := field(parts, 0), field(parts, 1), field(parts, 2)
	if coordinate == "" || rootGroup == "" || rootHandle == "" {
		return types.CreatedHome[tmuxHandle]{}, errors.New("tmux new-session returned no session/window/pane id")
	}
	return types.CreatedHome[tmuxHandle]{Coordinate: coordinate, RootGroup: rootGroup, RootHandle: tmuxHandle(rootHandle)}, nil
}

// Rename renames the session.
func (r tmuxSpaceHome) Rename(ctx context.Context, coordinate string, label string) error {
	_, err := r.tmux.home(ctx, []string{"rename-session", "-t", coordinate, label})
	return err
}

// Close kills the session.
func (r tmuxSpaceHome) Close(ctx context.Context, coordinate string) error {
	_, err := r.tmux.home(ctx, []string{"kill-session", "-t", coordinate})
	return err
}

// Focus moves the attached client to the session. A space's home here IS a tmux session, and
// select-window addresses a window inside one, which left `orch space focus` on the wrong home.
func (r tmuxSpaceHome) Focus(ctx context.Context, coordinate string) error {
	_, err := r.tmux.home(ctx, []string{"switch-client", "-t", coordinate})
	return err
}

// groupFromWindowPanes describes one tmux window from the orch panes it holds.
func groupFromWindowPanes(windowID string, panes []TmuxPane) orchd.BackendGroup {
	first := panes[0]
	focused := false
	for _, pane := range panes {
		if pane.WindowActive {
			focused = true
		}
	}
	return orchd.BackendGroup{
		Id:             windowID,
		Label:          nonEmpty(first.WindowName),
		Workspace:      nonEmpty(first.Session),
		Focused:        focused,
		Number:         numberOf(first.WindowIndex),
		PlacementCount: floatPointer(float64(len(panes))),
		Status:         nil,
	}
}

// groupPanesBy groups orch panes by a key, in the order each key first appears, dropping panes with
// no value for the key.
func groupPanesBy(panes []TmuxPane, key func(TmuxPane) string) ([]string, map[string][]TmuxPane) {
	order := []string{}
	groups := map[string][]TmuxPane{}
	for _, pane := range panes {
		value := key(pane)
		if value == "" {
			continue
		}
		if _, seen := groups[value]; !seen {
			order = append(order, value)
		}
		groups[value] = append(groups[value], pane)
	}
	return order, groups
}

// numberOf reads a window index the way JavaScript's Number reads it: blank is 0, and a value that
// is not a finite number is nil.
func numberOf(text string) *float64 {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return floatPointer(0)
	}
	value, err := strconv.ParseFloat(trimmed, 64)
	if err != nil || math.IsInf(value, 0) || math.IsNaN(value) {
		return nil
	}
	return &value
}

// tmuxEnvArgs turns an environment into tmux's `-e NAME=value` flags, in name order.
func tmuxEnvArgs(env map[string]string) []string {
	names := make([]string, 0, len(env))
	for name := range env {
		names = append(names, name)
	}
	sort.Strings(names)
	args := make([]string, 0, 2*len(names))
	for _, name := range names {
		args = append(args, "-e", name+"="+env[name])
	}
	return args
}

// requirePaneHandle returns the pane id tmux printed, or an error when it printed none.
func requirePaneHandle(output *string, command string) (tmuxHandle, error) {
	handle := trimmedOrEmpty(output)
	if handle == "" {
		return "", fmt.Errorf("tmux %s returned no pane id", command)
	}
	return tmuxHandle(handle), nil
}

// placementTarget is the pane a placement splits: the target pane when one is given, else the group.
func placementTarget(handle *tmuxHandle, group *string) string {
	if handle != nil {
		return string(*handle)
	}
	if group != nil {
		return *group
	}
	return ""
}

// placedHandleOf returns the handle as a tmux pane when it is one.
func placedHandleOf(handle *types.BackendHandle) (tmuxHandle, bool) {
	if handle == nil {
		return "", false
	}
	placed, ok := (*handle).(types.PlacedHandle)
	return placed, ok
}

// isRight reports whether a split runs to the right.
func isRight(split *types.BackendSplit) bool {
	return split != nil && *split == types.BackendSplitRight
}

// splitFlag is tmux's flag for a split: -h to the right, -v below.
func splitFlag(right bool) string {
	if right {
		return "-h"
	}
	return "-v"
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

// valueOf is the string a pointer holds, or "" when it holds none.
func valueOf(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// trimmedOrEmpty is the output with its surrounding whitespace removed, or "" when there is none.
func trimmedOrEmpty(output *string) string {
	if output == nil {
		return ""
	}
	return strings.TrimSpace(*output)
}

// nonEmpty is the text as a pointer, or nil when it is empty.
func nonEmpty(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

// field is the part at index, or "" when the row has no such part.
func field(parts []string, index int) string {
	if index < len(parts) {
		return parts[index]
	}
	return ""
}

// floatPointer is a pointer to the number.
func floatPointer(value float64) *float64 {
	return &value
}
