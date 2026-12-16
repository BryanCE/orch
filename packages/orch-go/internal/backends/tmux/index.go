// Package tmux ports packages/orch/src/backends/tmux/index.ts: the backend for panes managed by a
// tmux server. Every tmux command runs through the ported cli.go with the runner it is given.
package tmux

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/placement"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// tmuxHandle is the handle one tmux pane is addressed by.
type tmuxHandle = types.PlacedHandle

// installDocsURL is where tmux's install instructions are.
const installDocsURL = "https://github.com/tmux/tmux/wiki/Installing"

// tmuxBackend is the backend for panes managed by a tmux session.
type tmuxBackend struct {
	runner   run.Runner
	getenv   func(string) string
	homeExec func(ctx context.Context, args []string) (string, error)
	observe  func(types.ToolExecRecord)
	now      func() time.Time
}

var _ types.Backend[tmuxHandle] = (*tmuxBackend)(nil)

// tmuxBackendOf composes the tmux backend from its required dependencies.
func tmuxBackendOf(runner run.Runner, getenv func(string) string, homeExec func(ctx context.Context, args []string) (string, error), observe func(types.ToolExecRecord), now func() time.Time) *tmuxBackend {
	return &tmuxBackend{runner: runner, getenv: getenv, homeExec: homeExec, observe: observe, now: now}
}

// NewTmuxBackend is the tmux backend over the real runner and the environment given, timed by now, with
// observe told of every attempt to run tmux.
func NewTmuxBackend(getenv func(string) string, now func() time.Time, observe func(types.ToolExecRecord)) *tmuxBackend {
	runner := run.Exec
	homeExec := func(ctx context.Context, args []string) (string, error) {
		return execTmux(ctx, runner, observe, now, args)
	}
	return tmuxBackendOf(runner, getenv, homeExec, observe, now)
}

// ID is the backend's id.
func (b *tmuxBackend) ID() types.BackendId { return types.BackendIdTmux }

// Offers is the stdio a tmux agent runs on: a terminal.
func (b *tmuxBackend) Offers() []types.StdioKind {
	return []types.StdioKind{types.StdioKindTerminal}
}

// Install is where to get tmux.
func (b *tmuxBackend) Install() types.Prerequisite {
	url := installDocsURL
	return types.Prerequisite{DocsUrl: orchd.Some(url)}
}

// IsAvailable reports whether a tmux binary is on PATH.
func (b *tmuxBackend) IsAvailable(ctx context.Context) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return util.BinaryOnPath(b.getenv, "tmux", string(host.HostOsCurrent())), nil
}

// isInsideSession reports whether the caller runs inside a tmux session.
func (b *tmuxBackend) IsInsideSession() bool {
	return insideTmux(b.env())
}

// spawn starts the adapter's launch argv in a new pane, in the target pane or group when one is
// given, and stamps the pane with the agent's key and adapter.
func (b *tmuxBackend) Spawn(ctx context.Context, adapter types.AgentAdapter, opts types.BackendSpawnOpts) (tmuxHandle, error) {
	if !b.IsInsideSession() {
		return "", errors.New("tmux spawn requires running inside a tmux session")
	}
	command, cwd, err := backends.LaunchIn(adapter, opts)
	if err != nil {
		return "", err
	}
	// The environment stamp every tmux agent is launched with. tmux has panes but orch composes no HUD role
	// for them yet: nothing to read, nothing to relay.
	stamp := pointerMap(session.EnvironmentStamp(session.EnvironmentRoles{Labels: false}))
	envArgs := tmuxEnvArgs(placement.AgentLaunchEnv(opts, stamp))

	// A planned target pane wins over the group: `-t <window>` splits whatever pane happens to be
	// active there, which makes placement depend on focus.
	splitTarget := ""
	if opts.Group.Set {
		splitTarget = opts.Group.Value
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

	b.best(ctx, []string{"set-option", "-p", "-t", string(handle), "@orch_agent_key", opts.Key.Value})
	b.best(ctx, []string{"set-option", "-p", "-t", string(handle), "@orch_agent", string(adapter.Id)})
	return handle, nil
}

// Process is the process role over the panes' own shells.
func (b *tmuxBackend) Process() types.ProcessRole[tmuxHandle] {
	return backends.ShellProcessRole(b.readForeground)
}

// Identity is the role that reads the calling agent's identity from the environment.
func (b *tmuxBackend) Identity() *types.EnvironmentIdentityRole {
	return types.RoleOf[types.EnvironmentIdentityRole](tmuxIdentity{tmux: b})
}

// handleLookup is nil: a pane is addressed by its own handle here.
func (b *tmuxBackend) handleLookup() *types.HandleLookupRole[tmuxHandle] { return nil }

// logPruning is nil: tmux keeps no logs orch owns.
func (b *tmuxBackend) logPruning() *types.LogPruningRole { return nil }

// versionInfo is nil: tmux reports no orch integration version of its own.
func (b *tmuxBackend) versionInfo() *types.VersionRole { return nil }

// serverInfo is nil: tmux reports no client/server compatibility fact to read.
func (b *tmuxBackend) serverInfo() *types.ServerInfoRole { return nil }

// Placement opens and closes panes.
func (b *tmuxBackend) Placement() *types.PlacementRole[tmuxHandle] {
	return types.RoleOf[types.PlacementRole[tmuxHandle]](tmuxPlacement{tmux: b})
}

// commandPlacement opens panes that run a command.
func (b *tmuxBackend) commandPlacement() *types.CommandPlacementRole[tmuxHandle] {
	return types.RoleOf[types.CommandPlacementRole[tmuxHandle]](tmuxCommandPlacement{tmux: b})
}

// placementInventory lists the orch panes and the caller's own pane.
func (b *tmuxBackend) placementInventory() *types.PlacementInventoryRole[tmuxHandle] {
	return types.RoleOf[types.PlacementInventoryRole[tmuxHandle]](tmuxPlacementInventory{tmux: b})
}

// agentInput sends input to a pane.
func (b *tmuxBackend) agentInput() *types.AgentInputRole[tmuxHandle] {
	return types.RoleOf[types.AgentInputRole[tmuxHandle]](tmuxAgentInput{tmux: b})
}

// foreground reads the processes a pane runs.
func (b *tmuxBackend) foreground() *types.ForegroundRole[tmuxHandle] {
	return types.RoleOf[types.ForegroundRole[tmuxHandle]](tmuxForeground{tmux: b})
}

// relaunching is nil: a shell sits under the harness in its place, so a relaunch is typed at it.
func (b *tmuxBackend) relaunching() *types.RelaunchRole[tmuxHandle] { return nil }

// screen reads a pane's screen.
func (b *tmuxBackend) screen() *types.ScreenRole[tmuxHandle] {
	return types.RoleOf[types.ScreenRole[tmuxHandle]](tmuxScreen{tmux: b})
}

// zooming is nil: tmux panes have no zoom role here.
func (b *tmuxBackend) zooming() *types.ZoomRole[tmuxHandle] { return nil }

// labeling sets a pane's border label.
func (b *tmuxBackend) labeling() *types.LabelRole[tmuxHandle] {
	return types.RoleOf[types.LabelRole[tmuxHandle]](tmuxLabel{tmux: b})
}

// agentNaming renames the agent shown for a pane.
func (b *tmuxBackend) agentNaming() *types.AgentNamingRole[tmuxHandle] {
	return types.RoleOf[types.AgentNamingRole[tmuxHandle]](tmuxAgentNaming{tmux: b})
}

// groupHome inventories and changes tmux windows.
func (b *tmuxBackend) groupHome() *types.GroupHomeRole[tmuxHandle] {
	return types.RoleOf[types.GroupHomeRole[tmuxHandle]](tmuxGroupHome{tmux: b})
}

// groupLayout reads a window's pane geometry.
func (b *tmuxBackend) groupLayout() *types.GroupLayoutRole[tmuxHandle] {
	return types.RoleOf[types.GroupLayoutRole[tmuxHandle]](tmuxGroupLayout{tmux: b})
}

// spaceHome inventories and changes tmux sessions.
func (b *tmuxBackend) spaceHome() *types.SpaceHomeRole[tmuxHandle] {
	return types.RoleOf[types.SpaceHomeRole[tmuxHandle]](tmuxSpaceHome{tmux: b})
}

// env is the caller's environment as the tmux helpers read it: TMUX and TMUX_PANE, when set.
func (b *tmuxBackend) env() map[string]string {
	env := map[string]string{}
	for _, name := range []string{"TMUX", "TMUX_PANE"} {
		if value := b.getenv(name); value != "" {
			env[name] = value
		}
	}
	return env
}

// home runs a home command through the backend's HomeExec.
func (b *tmuxBackend) home(ctx context.Context, args []string) (string, error) {
	return b.homeExec(ctx, args)
}

// exec runs tmux and lets a failure return as an error.
func (b *tmuxBackend) exec(ctx context.Context, args []string) (string, error) {
	return execTmux(ctx, b.runner, b.observe, b.now, args)
}

// best runs tmux and returns nil on any failure.
func (b *tmuxBackend) best(ctx context.Context, args []string) orchd.Optional[string] {
	return bestEffortTmux(ctx, b.runner, b.observe, b.now, args)
}

// sessionOf resolves the session owning a pane, or "" when tmux does not answer.
func (b *tmuxBackend) sessionOf(ctx context.Context, pane string) string {
	return trimmedOrEmpty(b.best(ctx, []string{"display-message", "-p", "-t", pane, "#{session_name}"}))
}

// readForeground reads a pane's shell pid and the command its pane runs.
func (b *tmuxBackend) readForeground(ctx context.Context, handle tmuxHandle) (types.ForegroundProcesses, error) {
	pidText, err := b.exec(ctx, []string{"display-message", "-p", "-t", string(handle), "#{pane_pid}"})
	if err != nil {
		return types.ForegroundProcesses{}, err
	}
	current, err := b.exec(ctx, []string{"display-message", "-p", "-t", string(handle), "#{pane_current_command}"})
	if err != nil {
		return types.ForegroundProcesses{}, err
	}
	var shellPID orchd.Optional[int64]
	if pid, parseErr := strconv.ParseInt(strings.TrimSpace(pidText), 10, 64); parseErr == nil && pid > 0 && pid <= js.MaxSafeInteger {
		shellPID = orchd.Some(pid)
	}
	processes := make([]string, 0)
	if name := strings.TrimSpace(current); name != "" {
		processes = append(processes, name)
	}
	return types.ForegroundProcesses{ShellPID: shellPID, Processes: processes}, nil
}

// placeInGroup splits the target pane to place a new pane running the command.
func (b *tmuxBackend) placeInGroup(ctx context.Context, target string, split orchd.Optional[types.BackendSplit], cwd string, envArgs []string, command string) (tmuxHandle, error) {
	args := []string{"split-window", "-t", target, splitFlag(isRight(split)), "-P", "-F", "#{pane_id}", "-c", cwd}
	return b.placeCommand(ctx, "split-window", args, envArgs, command)
}

// placeInNewWindow opens a fresh window whose pane runs the command.
func (b *tmuxBackend) placeInNewWindow(ctx context.Context, cwd string, envArgs []string, command string) (tmuxHandle, error) {
	args := []string{"new-window", "-P", "-F", "#{pane_id}", "-c", cwd}
	return b.placeCommand(ctx, "new-window", args, envArgs, command)
}

func (b *tmuxBackend) placeCommand(ctx context.Context, name string, args, envArgs []string, command string) (tmuxHandle, error) {
	args = append(args, envArgs...)
	args = append(args, "--", "bash", "-lc", command)
	return requirePaneHandle(b.best(ctx, args), name)
}

// runInPane replaces a pane's shell with the command, so a window's own pane becomes the agent's
// rather than a second pane opened beside it and the first left to be closed.
func (b *tmuxBackend) runInPane(ctx context.Context, handle tmuxHandle, cwd string, envArgs []string, command string) (tmuxHandle, error) {
	target := string(handle)
	args := []string{"respawn-pane", "-k", "-t", target, "-c", cwd}
	args = append(args, envArgs...)
	args = append(args, "--", "bash", "-lc", command)
	if !b.best(ctx, args).Set {
		return "", fmt.Errorf("tmux could not start the agent in pane %s", target)
	}
	return handle, nil
}

// sessionNames lists every session name. No server running holds no sessions.
func (b *tmuxBackend) sessionNames(ctx context.Context) ([]string, error) {
	output, err := b.home(ctx, []string{"list-sessions", "-F", "#{session_name}"})
	if err != nil {
		if noTmuxServer(err) {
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
type tmuxIdentity struct{ tmux *tmuxBackend }

// Current returns the id orch minted for the caller, or nil when the caller is not in a tmux pane or
// the id is not one orch minted.
func (r tmuxIdentity) Current(id *string) *types.AgentId {
	if !callerTmuxPane(r.tmux.env()).Set || id == nil || !shared.IsAgentId(*id) {
		return nil
	}
	agent := types.AgentId(*id)
	return &agent
}

// tmuxAgentInput types text and keys into a pane.
type tmuxAgentInput struct{ tmux *tmuxBackend }

// Shell is the posix dialect: a tmux pane runs bash.
func (r tmuxAgentInput) Shell() types.ShellDialect { return types.ShellDialectPosix }

// Submit types the text into the pane and presses Enter.
func (r tmuxAgentInput) Submit(ctx context.Context, handle tmuxHandle, text string) error {
	if !r.tmux.best(ctx, []string{"send-keys", "-t", string(handle), "--", text}).Set ||
		!r.tmux.best(ctx, []string{"send-keys", "-t", string(handle), "--", "Enter"}).Set {
		return fmt.Errorf("tmux failed to submit text to %s", handle)
	}
	return nil
}

// SendKeys sends the keys to the pane.
func (r tmuxAgentInput) SendKeys(ctx context.Context, handle tmuxHandle, keys []string) error {
	args := []string{"send-keys", "-t", string(handle), "--"}
	args = append(args, keys...)
	if !r.tmux.best(ctx, args).Set {
		return fmt.Errorf("tmux failed to send keys to %s", handle)
	}
	return nil
}

// Focus selects the pane's window and then the pane.
func (r tmuxAgentInput) Focus(ctx context.Context, handle tmuxHandle) error {
	if !r.tmux.best(ctx, []string{"select-window", "-t", string(handle)}).Set ||
		!r.tmux.best(ctx, []string{"select-pane", "-t", string(handle)}).Set {
		return fmt.Errorf("tmux failed to focus %s", handle)
	}
	return nil
}

// tmuxForeground reads the processes a pane runs.
type tmuxForeground struct{ tmux *tmuxBackend }

// Read returns the pane's shell pid and the command it runs.
func (r tmuxForeground) Read(ctx context.Context, handle tmuxHandle) (types.ForegroundProcesses, error) {
	return r.tmux.readForeground(ctx, handle)
}

// tmuxPlacement opens and closes single panes.
type tmuxPlacement struct{ tmux *tmuxBackend }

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
type tmuxCommandPlacement struct{ tmux *tmuxBackend }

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
type tmuxPlacementInventory struct{ tmux *tmuxBackend }

// Current is the caller's own pane, or nil when the caller is not in one.
func (r tmuxPlacementInventory) Current(ctx context.Context) (*types.PlacementCoordinate, error) {
	handle := callerTmuxPane(r.tmux.env())
	if !handle.Set {
		return nil, nil
	}
	workspace := r.tmux.sessionOf(ctx, handle.Value)
	return &types.PlacementCoordinate{Handle: tmuxHandle(handle.Value), Workspace: orchd.Some(workspace)}, nil
}

// List is every orch pane with its workspace, group and name.
func (r tmuxPlacementInventory) List(ctx context.Context) ([]types.BackendTarget[tmuxHandle], error) {
	panes := orchPanes(ctx, r.tmux.runner, r.tmux.observe, r.tmux.now)
	targets := make([]types.BackendTarget[tmuxHandle], 0, len(panes))
	for _, pane := range panes {
		name := pane.AgentName
		if name == "" {
			name = pane.PaneTitle
		}
		targets = append(targets, types.BackendTarget[tmuxHandle]{
			Handle:     tmuxHandle(pane.PaneID),
			Workspace:  orchd.NonEmpty(pane.Session),
			Group:      orchd.NonEmpty(pane.WindowID),
			GroupLabel: orchd.NonEmpty(pane.WindowName),
			Name:       orchd.NonEmpty(name),
			Agent:      orchd.NonEmpty(pane.Agent),
			Focused:    pane.PaneActive && pane.WindowActive && pane.SessionAttached,
		})
	}
	return targets, nil
}

// CoordinateOf is the session owning the pane, absent when there is none.
func (r tmuxPlacementInventory) CoordinateOf(ctx context.Context, handle tmuxHandle) (orchd.Optional[string], error) {
	return orchd.NonEmpty(r.tmux.sessionOf(ctx, string(handle))), nil
}

// tmuxScreen reads a pane's last visible lines.
type tmuxScreen struct{ tmux *tmuxBackend }

// Read returns the last lines of the pane's screen.
func (r tmuxScreen) Read(ctx context.Context, handle tmuxHandle, lines int) (string, error) {
	return r.tmux.exec(ctx, []string{"capture-pane", "-p", "-t", string(handle), "-S", fmt.Sprintf("-%d", lines)})
}

// tmuxLabel sets a pane's border label.
type tmuxLabel struct{ tmux *tmuxBackend }

// SetLabel sets the pane's title.
func (r tmuxLabel) SetLabel(ctx context.Context, handle tmuxHandle, name string) error {
	if !r.tmux.best(ctx, []string{"select-pane", "-t", string(handle), "-T", name}).Set {
		return fmt.Errorf("tmux failed to rename pane %s", handle)
	}
	return nil
}

// tmuxAgentNaming sets the agent shown for a pane, as the @orch_agent_name pane option.
type tmuxAgentNaming struct{ tmux *tmuxBackend }

// RenameAgent sets the pane's agent name.
func (r tmuxAgentNaming) RenameAgent(ctx context.Context, handle tmuxHandle, name string) error {
	if !r.tmux.best(ctx, []string{"set-option", "-p", "-t", string(handle), "@orch_agent_name", name}).Set {
		return fmt.Errorf("tmux failed to rename agent %s", handle)
	}
	return nil
}

// tmuxGroupHome inventories and changes tmux windows, which are the groups here.
type tmuxGroupHome struct{ tmux *tmuxBackend }

// List is every window that holds an orch pane.
func (r tmuxGroupHome) List(ctx context.Context) ([]orchd.BackendGroup, error) {
	order, byWindow := groupPanesBy(orchPanes(ctx, r.tmux.runner, r.tmux.observe, r.tmux.now), func(pane tmuxPane) string { return pane.WindowID })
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
	if request.Workspace.Set {
		args = append(args, "-t", request.Workspace.Value)
	}
	args = append(args, "-c", request.Cwd)
	args = append(args, backends.LabelArgs("-n", request.Label)...)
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
	var number orchd.Optional[float64]
	if len(parts) > 1 {
		number = numberOf(parts[1])
	}
	group := orchd.BackendGroup{Id: windowID, Label: request.Label, Workspace: request.Workspace, Focused: false, Number: number, PlacementCount: orchd.Some(1.0)}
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
	if !request.Group.Set {
		args := []string{"break-pane", "-d", "-s", string(request.Handle)}
		if request.Label.Set && request.Label.Value != "" {
			args = append(args, "-n", request.Label.Value)
		}
		_, err := r.tmux.exec(ctx, args)
		return err
	}
	target := request.Group.Value
	if request.TargetHandle != nil {
		target = string(*request.TargetHandle)
	}
	if request.Against != nil {
		target = string(*request.Against)
	}
	_, err := r.tmux.exec(ctx, []string{"join-pane", splitFlag(request.Split == orchd.PaneActionMoveSplitRight), "-s", string(request.Handle), "-t", target})
	return err
}

// tmuxGroupLayout reads a window's pane geometry.
type tmuxGroupLayout struct{ tmux *tmuxBackend }

// Read returns every pane of the window with its geometry. A window with no panes is an error.
func (r tmuxGroupLayout) Read(ctx context.Context, coordinate string) (types.BackendGroupLayout[tmuxHandle], error) {
	panes, err := windowPaneRects(ctx, r.tmux.runner, r.tmux.observe, r.tmux.now, coordinate)
	return types.NonEmptyLayout(coordinate, panes, err, "no panes on window", func(_ int, pane tmuxPaneRect) (tmuxHandle, types.BackendRect) {
		return tmuxHandle(pane.PaneID), types.BackendRect{
			Width: float64(pane.Rect.Width), Height: float64(pane.Rect.Height),
			X: float64(pane.Rect.X), Y: float64(pane.Rect.Y),
		}
	})
}

// tmuxSpaceHome inventories and changes tmux sessions, which are the homes here.
type tmuxSpaceHome struct{ tmux *tmuxBackend }

// List is every session name, as a home with its name as its label.
func (r tmuxSpaceHome) List(ctx context.Context) ([]types.PlexerHome, error) {
	names, err := r.tmux.sessionNames(ctx)
	if err != nil {
		return nil, err
	}
	homes := make([]types.PlexerHome, 0, len(names))
	for _, name := range names {
		coordinate := name
		homes = append(homes, types.PlexerHome{Coordinate: coordinate, Label: orchd.Some(coordinate)})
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
func groupFromWindowPanes(windowID string, panes []tmuxPane) orchd.BackendGroup {
	first := panes[0]
	focused := false
	for _, pane := range panes {
		if pane.WindowActive {
			focused = true
		}
	}
	return orchd.BackendGroup{
		Id:             windowID,
		Label:          orchd.NonEmpty(first.WindowName),
		Workspace:      orchd.NonEmpty(first.Session),
		Focused:        focused,
		Number:         numberOf(first.WindowIndex),
		PlacementCount: orchd.Some(float64(len(panes))),
	}
}

// groupPanesBy groups orch panes by a key, in the order each key first appears, dropping panes with
// no value for the key.
func groupPanesBy(panes []tmuxPane, key func(tmuxPane) string) ([]string, map[string][]tmuxPane) {
	order := []string{}
	groups := map[string][]tmuxPane{}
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
func numberOf(text string) orchd.Optional[float64] {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return orchd.Some(0.0)
	}
	value, err := strconv.ParseFloat(trimmed, 64)
	if err != nil || math.IsInf(value, 0) || math.IsNaN(value) {
		return orchd.Optional[float64]{}
	}
	return orchd.Some(value)
}

// tmuxEnvArgs turns an environment into tmux's `-e NAME=value` flags, in name order.
func tmuxEnvArgs(env map[string]string) []string {
	return backends.PlexerEnvArgs("-e", env)
}

// requirePaneHandle returns the pane id tmux printed, or an error when it printed none.
func requirePaneHandle(output orchd.Optional[string], command string) (tmuxHandle, error) {
	handle := trimmedOrEmpty(output)
	if handle == "" {
		return "", fmt.Errorf("tmux %s returned no pane id", command)
	}
	return tmuxHandle(handle), nil
}

// placementTarget is the pane a placement splits: the target pane when one is given, else the group.
func placementTarget(handle *tmuxHandle, group orchd.Optional[string]) string {
	if handle != nil {
		return string(*handle)
	}
	return group.Value
}

// placedHandleOf returns the handle as a tmux pane when it is one.
func placedHandleOf(handle *types.BackendHandle) (tmuxHandle, bool) {
	if handle == nil {
		return "", false
	}
	switch placed := (*handle).(type) {
	case types.PlacedHandle:
		return placed, true
	case types.HeadlessHandle:
		return "", false
	}
	return "", false
}

// isRight reports whether a split runs to the right.
func isRight(split orchd.Optional[types.BackendSplit]) bool {
	return split == orchd.Some(orchd.PaneActionMoveSplitRight)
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

// trimmedOrEmpty is the output with its surrounding whitespace removed, or "" when there is none.
func trimmedOrEmpty(output orchd.Optional[string]) string {
	return strings.TrimSpace(output.Value)
}

// field is the part at index, or "" when the row has no such part.
func field(parts []string, index int) string {
	if index < len(parts) {
		return parts[index]
	}
	return ""
}

// Roles is each capability this backend has beyond spawning.
func (b *tmuxBackend) Roles() types.BackendRoles[tmuxHandle] {
	return types.BackendRoles[tmuxHandle]{
		HandleLookup:       b.handleLookup(),
		LogPruning:         b.logPruning(),
		VersionInfo:        b.versionInfo(),
		ServerInfo:         b.serverInfo(),
		Placement:          b.Placement(),
		CommandPlacement:   b.commandPlacement(),
		PlacementInventory: b.placementInventory(),
		AgentInput:         b.agentInput(),
		Foreground:         b.foreground(),
		Relaunching:        b.relaunching(),
		Screen:             b.screen(),
		Zooming:            b.zooming(),
		Labeling:           b.labeling(),
		AgentNaming:        b.agentNaming(),
		GroupHome:          b.groupHome(),
		GroupLayout:        b.groupLayout(),
		SpaceHome:          b.spaceHome(),
	}
}
