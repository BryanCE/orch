// Package herdr ports packages/orch/src/backends/herdr/index.ts: the herdr pane backend, which adapts
// the herdr CLI to the plexer Backend port.
package herdr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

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

// herdrBlockedEvent is the harness-bus event herdr raises when its pane blocks. It is declared in
// herdr's own directory and handed to an agent through the launch stamp, so no harness spells it.
const herdrBlockedEvent = "herdr:blocked"

// herdrPaneNameMax is the maximum length of a herdr pane name.
const herdrPaneNameMax = 32

// supportedHerdr is the oldest herdr this integration speaks to. Every command it issues and every
// JSON field it reads exists from here on; a newer herdr is still herdr.
const supportedHerdr = ">=0.8.0"

// herdrHandle is the handle one herdr pane is addressed by.
type herdrHandle = types.PlacedHandle

var agentNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)

var controlCharacter = regexp.MustCompile(`[\x00-\x1f\x7f]`)

var leadingNonLetters = regexp.MustCompile(`^[^a-z]+`)

var zoomFlags = map[types.BackendZoomMode]string{
	orchd.ZoomModeOn:     "--on",
	orchd.ZoomModeOff:    "--off",
	orchd.ZoomModeToggle: "--toggle",
}

// environmentStamp is what a pane in this plexer composes, as the agent inside it reads it: it has labels and names the blocked event.
func environmentStamp() map[string]*string {
	blocked := herdrBlockedEvent
	return pointerMap(session.EnvironmentStamp(session.EnvironmentRoles{Labels: true, BlockedEvent: orchd.Some(blocked)}))
}

// reportGoneHandle marks a handle gone when herdr reports one of its gone codes.
func reportGoneHandle(handle herdrHandle, deliver func() error) error {
	return backends.GoneHandle[*herdrCommandError](deliver, string(handle), "herdr", goneHandleCodes, func(err *herdrCommandError) orchd.Optional[string] { return err.Code })
}

// paneWorkspace is the workspace holding one pane, or absent when herdr no longer lists it.
func paneWorkspace(handle herdrHandle, cli herdrCLI) (orchd.Optional[string], error) {
	panes, err := cli.Panes()
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	for _, pane := range panes {
		if pane.PaneID == handle {
			return pane.WorkspaceID, nil
		}
	}
	return orchd.Optional[string]{}, nil
}

// targetWorkspace is the workspace a pane or tab opens in: the one orch resolved and asked for, never
// herdr's focused workspace. That is whatever the human is looking at, and a fleet that lands there
// is in someone else's project.
func targetWorkspace(requested orchd.Optional[string]) (string, error) {
	if !requested.Set {
		return "", errors.New("no herdr workspace was resolved for this placement")
	}
	return requested.Value, nil
}

// paneName is the pane's border label. A given name is used as it is; otherwise the name is the
// adapter id and the agent key, lowercased and sanitized, at most herdrPaneNameMax long.
func paneName(adapter types.AgentAdapter, opts types.BackendSpawnOpts) string {
	if opts.Name.Set && opts.Name.Value != "" {
		return opts.Name.Value
	}
	adapterName := sanitizeName(strings.ToLower(string(adapter.Id)))
	// The key is the minted id and nothing else, so there is no component to strip. Normalization
	// stays because herdr's pane names are a 32-character grammar.
	rawID := strings.TrimSpace(opts.Key.Value)
	id := leadingNonLetters.ReplaceAllString(sanitizeName(strings.ToLower(rawID)), "")
	suffix := id
	if suffix == "" {
		suffix = "agent"
	}
	name := adapterName + "-" + suffix
	if len(name) > herdrPaneNameMax {
		name = name[:herdrPaneNameMax]
	}
	return name
}

// sanitizeName replaces every UTF-16 code unit outside [a-z0-9_-] with "-", as the TypeScript regex
// does: a non-BMP character is two units there, so it is two dashes here.
func sanitizeName(text string) string {
	var builder strings.Builder
	for _, unit := range utf16.Encode([]rune(text)) {
		if (unit >= 'a' && unit <= 'z') || (unit >= '0' && unit <= '9') || unit == '_' || unit == '-' {
			builder.WriteByte(byte(unit))
		} else {
			builder.WriteByte('-')
		}
	}
	return builder.String()
}

// paneSessionPath is the path of the pane's agent session, or absent when its session is not a path.
func paneSessionPath(pane herdrPane) orchd.Optional[string] {
	if pane.AgentSession == nil || pane.AgentSession.Kind != "path" {
		return orchd.Optional[string]{}
	}
	return orchd.Some(pane.AgentSession.Value)
}

// groupFromTab describes a herdr tab as an orch group.
// mapped is each row turned into an item, in order.
func mapped[Row, Item any](rows []Row, item func(Row) Item) []Item {
	items := make([]Item, 0, len(rows))
	for _, row := range rows {
		items = append(items, item(row))
	}
	return items
}

// homeOfWorkspace is the home a herdr workspace is listed as.
func homeOfWorkspace(workspace herdrWorkspace) types.PlexerHome {
	return types.PlexerHome{Coordinate: workspace.WorkspaceID, Label: workspace.Label}
}

func groupFromTab(tab herdrTab) orchd.BackendGroup {
	return orchd.BackendGroup{
		Id:             tab.TabID,
		Label:          tab.Label,
		Workspace:      tab.WorkspaceID,
		Focused:        tab.Focused.Set && tab.Focused.Value,
		Number:         tab.Number,
		PlacementCount: tab.PaneCount,
		Status:         tab.AgentStatus,
	}
}

// optionalPid is the pid as an integer, or absent when herdr reports none.
func optionalPid(value orchd.Optional[float64]) orchd.Optional[int64] {
	return orchd.Maybe(int64(value.Value), value.Set)
}

// paneEnvFlags turns an environment into herdr's `--env NAME=value` flags, in name order.
func paneEnvFlags(env map[string]string) []string {
	return backends.PlexerEnvArgs("--env", env)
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

// placedHandleOf returns the handle as a herdr pane when it is one.
func placedHandleOf(handle *types.BackendHandle) (herdrHandle, bool) {
	if handle == nil {
		return "", false
	}
	switch held := (*handle).(type) {
	case types.PlacedHandle:
		return held, true
	case types.HeadlessHandle:
	}
	return "", false
}

// herdrEnv is the caller's environment as the herdr helpers read it: HERDR_ENV and HERDR_PANE_ID, when set.
func herdrEnv(getenv func(string) string) shared.PlexerEnv {
	env := shared.PlexerEnv{}
	for _, name := range []string{"HERDR_ENV", "HERDR_PANE_ID"} {
		if value := getenv(name); value != "" {
			env[name] = value
		}
	}
	return env
}

// herdrVersion is the version role: the installed herdr and the version this integration supports.
type herdrVersion struct{ cli herdrCLI }

// Installed is the version of the installed herdr client, or absent when it cannot be read.
func (r herdrVersion) Installed(ctx context.Context) (orchd.Optional[string], error) {
	return r.cli.Version(), nil
}

// Supported is the oldest herdr this integration speaks to.
func (r herdrVersion) Supported() string { return supportedHerdr }

// herdrServer is the server-info role: herdr's server as the version port describes one.
type herdrServer struct{ cli herdrCLI }

// Running is herdr's server, or nil when it is not running. A client that cannot run, or a server that
// does not answer, IS the answer: no server. Throwing here made one missing binary the failure of every
// command that reads the fleet.
func (r herdrServer) Running(ctx context.Context) (*types.ServerReport, error) {
	status, err := r.cli.serverStatus()
	if err != nil || !status.Running {
		return nil, nil
	}
	return &types.ServerReport{Version: status.Version, Compatible: status.EndpointCompatible}, nil
}

// herdrIdentity reads the calling agent's identity, which orch minted and handed over at launch.
type herdrIdentity struct{ herdr *herdrBackend }

// Current returns the caller's agent id when the caller runs in a herdr pane and the id is one orch
// minted. A pane orch never spawned has no orch identity: the pane id is a plexer coordinate that
// renumbers on a move, so promoting it to an identity forks the agent in two.
func (r herdrIdentity) Current(id *string) *types.AgentId {
	if !callerPaneHandle(r.herdr.env()).Set || id == nil || !shared.IsAgentId(*id) {
		return nil
	}
	agent := types.AgentId(*id)
	return &agent
}

// herdrAgentInput types text and keys into a pane.
type herdrAgentInput struct{ herdr *herdrBackend }

// Shell is the posix dialect: a herdr pane runs bash.
func (r herdrAgentInput) Shell() types.ShellDialect { return types.ShellDialectPosix }

// Submit runs the text in the pane. A gone pane is reported as gone.
func (r herdrAgentInput) Submit(ctx context.Context, handle herdrHandle, text string) error {
	return reportGoneHandle(handle, func() error {
		return r.herdr.cli.ack([]string{"pane", "run", string(handle), text}, nil, inputRetry())
	})
}

// SendKeys sends the keys to the pane. A gone pane is reported as gone.
func (r herdrAgentInput) SendKeys(ctx context.Context, handle herdrHandle, keys []string) error {
	args := append([]string{"pane", "send-keys", string(handle)}, keys...)
	return reportGoneHandle(handle, func() error {
		return r.herdr.cli.ack(args, nil, inputRetry())
	})
}

// Focus focuses the pane's agent.
func (r herdrAgentInput) Focus(ctx context.Context, handle herdrHandle) error {
	return r.herdr.cli.ack([]string{"agent", "focus", string(handle)}, nil, nil)
}

// herdrForeground reads the processes a pane runs.
type herdrForeground struct{ herdr *herdrBackend }

// Read returns the pane's shell pid, its foreground pid, and the processes it runs.
func (r herdrForeground) Read(ctx context.Context, handle herdrHandle) (types.ForegroundProcesses, error) {
	return r.herdr.readForeground(ctx, handle)
}

// readForeground reads a pane's process info from herdr. A reply that does not parse is an error.
func (b *herdrBackend) readForeground(ctx context.Context, handle herdrHandle) (types.ForegroundProcesses, error) {
	out, err := b.cli.Exec([]string{"pane", "process-info", "--pane", string(handle)}, nil)
	if err != nil {
		return types.ForegroundProcesses{}, err
	}
	var raw json.RawMessage
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		return types.ForegroundProcesses{}, err
	}
	parsed, err := parse[processInfoReply](unwrapResult(raw))
	if err != nil {
		return types.ForegroundProcesses{}, fmt.Errorf("herdr pane process-info returned invalid response for %s", handle)
	}
	var shellPID, foregroundPID orchd.Optional[float64]
	processes := make([]string, 0)
	if info := parsed.ProcessInfo; info != nil {
		shellPID = info.ShellPID
		foregroundPID = info.ForegroundProcessGroupID
		for _, process := range info.ForegroundProcesses {
			// The TypeScript reads each name as String(name), so a process with no name reads "undefined".
			name := "undefined"
			if process.Name.Set {
				name = process.Name.Value
			}
			processes = append(processes, name)
		}
	}
	return types.ForegroundProcesses{ShellPID: optionalPid(shellPID), ForegroundPID: optionalPid(foregroundPID), Processes: processes}, nil
}

// herdrPlacement opens and closes single panes.
type herdrPlacement struct{ herdr *herdrBackend }

// Open opens a pane in the workspace: split from the target pane, or from the first pane of the group
// when only the group is given, or a new tab when there is nothing to split from.
func (r herdrPlacement) Open(ctx context.Context, request types.PlacementRequest[herdrHandle]) (types.Placement[herdrHandle], error) {
	workspace, err := targetWorkspace(request.Workspace)
	if err != nil {
		return types.Placement[herdrHandle]{}, err
	}
	var target *herdrHandle
	if request.TargetHandle != nil {
		target = js.Copy(request.TargetHandle)
	} else if request.Group.Set {
		panes, err := r.herdr.panesWithMetadata()
		if err != nil {
			return types.Placement[herdrHandle]{}, err
		}
		for _, pane := range panes {
			if pane.Group.Set && pane.Group.Value == request.Group.Value {
				handle := pane.Handle
				target = &handle
				break
			}
		}
	}
	handle, err := r.herdr.openPane(workspace, request.Cwd, request.Env, request.Split, target)
	if err != nil {
		return types.Placement[herdrHandle]{}, err
	}
	return types.Placement[herdrHandle]{Handle: handle}, nil
}

// Close closes the pane.
func (r herdrPlacement) Close(ctx context.Context, handle herdrHandle) error {
	return r.herdr.cli.ack([]string{"pane", "close", string(handle)}, nil, nil)
}

// herdrCommandPlacement opens a pane that runs a command. herdr opens no pane with a command of its own,
// and its `agent start` runs only herdr's executable for a harness kind, so the command is typed into
// the pane's shell as `exec`: the command replaces the shell, so the pane ends when the command does.
// A pane this opened is closed again when typing fails.
type herdrCommandPlacement struct{ herdr *herdrBackend }

// Open types the command into the given pane, or into a pane opened for it.
func (r herdrCommandPlacement) Open(ctx context.Context, request types.CommandPlacementRequest[herdrHandle]) (types.Placement[herdrHandle], error) {
	var handle herdrHandle
	adopted := request.IntoHandle != nil
	if adopted {
		handle = *request.IntoHandle
	} else {
		placed, err := r.herdr.placement().Open(ctx, request.PlacementRequest)
		if err != nil {
			return types.Placement[herdrHandle]{}, err
		}
		handle = placed.Handle
	}
	err := r.herdr.cli.ack([]string{"pane", "run", string(handle), "exec " + util.ShellLine(request.Command)}, nil, inputRetry())
	if err != nil {
		if !adopted {
			if closeErr := r.herdr.placement().Close(ctx, handle); closeErr != nil {
				return types.Placement[herdrHandle]{}, closeErr
			}
		}
		return types.Placement[herdrHandle]{}, err
	}
	return types.Placement[herdrHandle]{Handle: handle}, nil
}

// herdrPlacementInventory lists the herdr panes and the caller's own pane.
type herdrPlacementInventory struct{ herdr *herdrBackend }

// Current is the caller's own pane with its workspace, or nil when the caller is not in one.
func (r herdrPlacementInventory) Current(ctx context.Context) (*types.PlacementCoordinate, error) {
	handle := callerPaneHandle(r.herdr.env())
	if !handle.Set {
		return nil, nil
	}
	workspace, err := paneWorkspace(herdrHandle(handle.Value), r.herdr.cli)
	if err != nil {
		return nil, err
	}
	return &types.PlacementCoordinate{Handle: herdrHandle(handle.Value), Workspace: workspace}, nil
}

// List is every pane with its workspace, tab, name and agent metadata.
func (r herdrPlacementInventory) List(ctx context.Context) ([]types.BackendTarget[herdrHandle], error) {
	return r.herdr.panesWithMetadata()
}

// CoordinateOf is the workspace of the pane, or absent when herdr does not list it.
func (r herdrPlacementInventory) CoordinateOf(ctx context.Context, handle herdrHandle) (orchd.Optional[string], error) {
	return paneWorkspace(handle, r.herdr.cli)
}

// herdrScreen reads a pane's screen.
type herdrScreen struct{ herdr *herdrBackend }

// Read returns the pane's recent unwrapped lines.
func (r herdrScreen) Read(ctx context.Context, handle herdrHandle, lines int) (string, error) {
	return r.herdr.cli.Exec([]string{"pane", "read", string(handle), "--source", "recent-unwrapped", "--lines", strconv.Itoa(lines)}, nil)
}

// herdrZoom sets a pane's zoom state.
type herdrZoom struct{ herdr *herdrBackend }

// SetZoom applies the zoom mode to the pane.
func (r herdrZoom) SetZoom(ctx context.Context, handle herdrHandle, mode types.BackendZoomMode) error {
	return r.herdr.cli.ack([]string{"pane", "zoom", string(handle), zoomFlags[mode]}, nil, nil)
}

// herdrLabel sets a pane's label.
type herdrLabel struct{ herdr *herdrBackend }

// SetLabel renames the pane.
func (r herdrLabel) SetLabel(ctx context.Context, handle herdrHandle, name string) error {
	return r.herdr.cli.ack([]string{"pane", "rename", string(handle), name}, nil, nil)
}

// herdrAgentNaming renames the agent in a pane.
type herdrAgentNaming struct{ herdr *herdrBackend }

// RenameAgent renames the agent herdr shows for the pane.
func (r herdrAgentNaming) RenameAgent(ctx context.Context, handle herdrHandle, name string) error {
	return r.herdr.cli.ack([]string{"agent", "rename", string(handle), name}, nil, nil)
}

// herdrGroupHome inventories and changes herdr tabs, which are the groups here.
type herdrGroupHome struct{ herdr *herdrBackend }

// List is every tab, in the order herdr lists them.
func (r herdrGroupHome) List(ctx context.Context) ([]orchd.BackendGroup, error) {
	tabs, err := r.herdr.tabs()
	if err != nil {
		return nil, err
	}
	return mapped(tabs, groupFromTab), nil
}

// Create opens a tab in the workspace, without focus, and returns its root pane.
func (r herdrGroupHome) Create(ctx context.Context, request types.CreateGroupRequest) (types.CreatedGroup[herdrHandle], error) {
	workspace, err := targetWorkspace(request.Workspace)
	if err != nil {
		return types.CreatedGroup[herdrHandle]{}, err
	}
	args := []string{"tab", "create", "--workspace", workspace, "--cwd", request.Cwd, "--no-focus"}
	args = append(args, backends.LabelArgs("--label", request.Label)...)
	args = append(args, paneEnvFlags(request.Env)...)
	result, err := backends.ReadCliJSON(r.herdr.cli.JSON, "herdr", args, parse[tabOpenReply])
	if err != nil {
		return types.CreatedGroup[herdrHandle]{}, err
	}
	return types.CreatedGroup[herdrHandle]{Group: groupFromTab(result.Tab), RootHandle: herdrHandle(result.RootPane.PaneID)}, nil
}

// Rename renames the tab.
func (r herdrGroupHome) Rename(ctx context.Context, coordinate string, label string) error {
	return r.herdr.cli.ack([]string{"tab", "rename", coordinate, label}, nil, nil)
}

// Close closes the tab.
func (r herdrGroupHome) Close(ctx context.Context, coordinate string) error {
	return r.herdr.cli.ack([]string{"tab", "close", coordinate}, nil, nil)
}

// Focus focuses the tab.
func (r herdrGroupHome) Focus(ctx context.Context, coordinate string) error {
	return r.herdr.cli.ack([]string{"tab", "focus", coordinate}, nil, nil)
}

// Move moves a pane into a tab. A pane without a group goes to a new tab. herdr refuses a move within the
// pane's own tab, so such a pane is bounced to a new tab first and moved back in beside its target.
func (r herdrGroupHome) Move(ctx context.Context, request types.MoveRequest[herdrHandle]) error {
	if !request.Group.Set {
		return r.moveToNewTab(request)
	}
	against := request.Against
	if against == nil {
		against = request.TargetHandle
	}
	move, err := r.herdr.movePaneIntoTab(request.Handle, request.Group.Value, request.Split, against)
	if err != nil {
		return err
	}
	if move.changed {
		return nil
	}
	if !move.reason.Set || move.reason.Value != "same_tab" {
		reason := "unchanged"
		if move.reason.Set {
			reason = move.reason.Value
		}
		return fmt.Errorf("herdr refused to move %s into %s: %s", request.Handle, request.Group.Value, reason)
	}
	return r.bounceAndReseatPane(request, against)
}

// moveToNewTab moves a pane without a group into a tab of its own, labeled when the request carries a label.
func (r herdrGroupHome) moveToNewTab(request types.MoveRequest[herdrHandle]) error {
	args := []string{"pane", "move", string(request.Handle), "--new-tab", "--no-focus"}
	if request.Label.Set && request.Label.Value != "" {
		args = append(args, "--label", request.Label.Value)
	}
	_, err := backends.ReadCliJSON(r.herdr.cli.JSON, "herdr", args, parse[moveReply])
	return err
}

// bounceAndReseatPane moves a pane that herdr refused to move within its own tab out to a new tab, then
// moves it back into the group beside the target.
func (r herdrGroupHome) bounceAndReseatPane(request types.MoveRequest[herdrHandle], against *herdrHandle) error {
	bounced, err := backends.ReadCliJSON(r.herdr.cli.JSON, "herdr", []string{"pane", "move", string(request.Handle), "--new-tab", "--no-focus"}, parse[moveReply])
	if err != nil {
		return err
	}
	bouncedPane := request.Handle
	if bounced.MoveResult != nil && bounced.MoveResult.Pane != nil && bounced.MoveResult.Pane.PaneID.Set {
		bouncedPane = herdrHandle(bounced.MoveResult.Pane.PaneID.Value)
	}
	reseated, err := r.herdr.movePaneIntoTab(bouncedPane, request.Group.Value, request.Split, against)
	if err != nil {
		return err
	}
	if !reseated.changed {
		return fmt.Errorf("herdr left %s outside tab %s", bouncedPane, request.Group.Value)
	}
	return nil
}

// herdrGroupLayout reads a tab's pane geometry.
type herdrGroupLayout struct{ herdr *herdrBackend }

// Read returns every pane of the tab with its geometry. Panes herdr reports without geometry are laid
// out by herdr's own layout reply instead.
func (r herdrGroupLayout) Read(ctx context.Context, coordinate string) (types.BackendGroupLayout[herdrHandle], error) {
	all, err := r.herdr.cli.Panes()
	if err != nil {
		return types.BackendGroupLayout[herdrHandle]{}, err
	}
	var panes []herdrPane
	for _, pane := range all {
		if pane.TabID.Set && pane.TabID.Value == coordinate {
			panes = append(panes, pane)
		}
	}
	if len(panes) == 0 {
		return types.BackendGroupLayout[herdrHandle]{}, fmt.Errorf("no panes on tab %s", coordinate)
	}
	complete := true
	for _, pane := range panes {
		if pane.Rect == nil {
			complete = false
			break
		}
	}
	if !complete {
		return r.herdr.tabLayoutOf(panes[0].PaneID)
	}
	return types.NonEmptyLayout(coordinate, panes, nil, "no panes on tab", func(_ int, pane herdrPane) (herdrHandle, types.BackendRect) {
		return herdrHandle(pane.PaneID), pane.Rect.backendRect()
	})
}

// herdrSpaceHome inventories and changes herdr workspaces, which are the homes here.
type herdrSpaceHome struct{ herdr *herdrBackend }

// List is every workspace, as a home with its label.
func (r herdrSpaceHome) List(ctx context.Context) ([]types.PlexerHome, error) {
	result, err := backends.ReadCliJSON(r.herdr.cli.JSON, "herdr", []string{"workspace", "list"}, parse[workspaceListReply])
	if err != nil {
		return nil, err
	}
	return mapped(result.Workspaces, homeOfWorkspace), nil
}

// Create opens a workspace of orch's own. It is labeled for the subject it was opened for: without a
// label herdr names the workspace itself, and the pack inside it reads as random agents beside the
// human's own panes (E8).
func (r herdrSpaceHome) Create(ctx context.Context, subject types.HomeSubject, request types.CreateHomeRequest) (types.CreatedHome[herdrHandle], error) {
	label := backends.HomeLabel(backends.HomeSubject{Kind: string(subject.Kind), ID: subject.ID}, request.Label)
	return r.herdr.openWorkspace(request.Cwd, label, request.Env)
}

// Rename renames the workspace.
func (r herdrSpaceHome) Rename(ctx context.Context, coordinate string, label string) error {
	return r.herdr.cli.ack([]string{"workspace", "rename", coordinate, label}, nil, nil)
}

// Close closes the workspace with the worktree homes opened under it. Close is never gated: a close that
// refuses is a home the human cannot kill through orch.
func (r herdrSpaceHome) Close(ctx context.Context, coordinate string) error {
	return r.herdr.cli.ack([]string{"workspace", "close", coordinate, "--group"}, nil, nil)
}

// Focus focuses the workspace.
func (r herdrSpaceHome) Focus(ctx context.Context, coordinate string) error {
	return r.herdr.cli.ack([]string{"workspace", "focus", coordinate}, nil, nil)
}

// herdrBackend is the herdr pane backend: it adapts the herdr CLI to the plexer Backend port.
type herdrBackend struct {
	cli      herdrCLI
	notifier types.Notifier
	getenv   func(string) string
}

var _ types.Backend[herdrHandle] = (*herdrBackend)(nil)

// NewHerdrBackendOnCli composes the herdr backend over a CLI. getenv reads the caller's environment.
func NewHerdrBackendOnCli(cli herdrCLI, getenv func(string) string) *herdrBackend {
	b := &herdrBackend{cli: cli, getenv: getenv}
	b.notifier = createHerdrNotifier(cli)
	return b
}

// NewHerdrBackend composes the backend over the real herdr binary, timed by now, with observe told of
// every attempt to run herdr.
func NewHerdrBackend(ctx context.Context, getenv func(string) string, now func() time.Time, observe func(types.ToolExecRecord)) *herdrBackend {
	return NewHerdrBackendOnCli(CreateHerdrCli(ctx, run.Exec, now, observe), getenv)
}

// Notifier returns the native notification sink built with this backend.
func (b *herdrBackend) Notifier() types.Notifier { return b.notifier }

// ID is the backend's id.
func (b *herdrBackend) ID() types.BackendId { return types.BackendIdHerdr }

// Offers is the stdio a herdr agent runs on: a terminal.
func (b *herdrBackend) Offers() []types.StdioKind {
	return []types.StdioKind{types.StdioKindTerminal}
}

// Install is how to get herdr, per host OS.
func (b *herdrBackend) Install() types.Prerequisite {
	const posixCommand = "curl -fsSL https://herdr.dev/install.sh | sh"
	const windowsCommand = "irm https://herdr.dev/install.ps1 | iex"
	install := types.InstallCommands{
		types.HostOsLinux:   posixCommand,
		types.HostOsDarwin:  posixCommand,
		types.HostOsWindows: windowsCommand,
	}
	docsURL := "https://herdr.dev/docs/install/"
	recommended := true
	return types.Prerequisite{Install: &install, DocsUrl: orchd.Some(docsURL), Recommended: orchd.Some(recommended)}
}

// IsAvailable reports whether the herdr binary is on PATH.
func (b *herdrBackend) IsAvailable(ctx context.Context) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return util.BinaryOnPath(b.getenv, "herdr", string(host.HostOsCurrent())), nil
}

// IsInsideSession reports whether this process runs in a herdr pane, which herdr says through the
// environment it gives every pane. Reachability is a different fact and answers a different question.
func (b *herdrBackend) IsInsideSession() bool {
	return insideHerdr(b.env())
}

// spawn starts the agent in a pane: a pane handed over is used as it is, otherwise a new pane is opened
// for it and closed again if the agent cannot start. The launch argv is herdr's agent start, which runs
// herdr's executable for the harness kind with orch's arguments.
func (b *herdrBackend) Spawn(ctx context.Context, adapter types.AgentAdapter, opts types.BackendSpawnOpts) (herdrHandle, error) {
	// Validate before adopting or opening a pane: an adopted pane is not ours to clean up if herdr cannot
	// honor the request.
	if _, err := b.launchArgs(adapter, opts); err != nil {
		return "", err
	}
	// A handed-over pane is the caller's to clean up, and it is already seated.
	if adopted, ok := placedHandleOf(opts.IntoHandle); ok {
		if err := b.startAgentInPane(adapter, adopted, opts); err != nil {
			return "", err
		}
		return adopted, nil
	}
	cwd := ""
	if opts.Cwd != "" {
		cwd = opts.Cwd
	} else {
		dir, err := os.Getwd()
		if err != nil {
			return "", err
		}
		cwd = dir
	}
	// opts.targetHandle is an opaque cross-backend handle; herdr's own is a string, so it is narrowed here
	// rather than trusted.
	var target *herdrHandle
	if placed, ok := placedHandleOf(opts.TargetHandle); ok {
		target = &placed
	}
	placed, err := b.placement().Open(ctx, types.PlacementRequest[herdrHandle]{
		Cwd:          cwd,
		Workspace:    opts.Workspace,
		Group:        opts.Group,
		Split:        opts.Split,
		TargetHandle: target,
		Env:          placement.AgentLaunchEnv(opts, environmentStamp()),
	})
	if err != nil {
		return "", err
	}
	if err := b.startAgentInPane(adapter, placed.Handle, opts); err != nil {
		if closeErr := b.cli.ack([]string{"pane", "close", string(placed.Handle)}, nil, nil); closeErr != nil {
			return "", fmt.Errorf("%s; cleanup failed: %s", err.Error(), closeErr.Error())
		}
		return "", err
	}
	return placed.Handle, nil
}

// Process is the process role over the panes' own shells.
func (b *herdrBackend) Process() types.ProcessRole[herdrHandle] {
	return backends.ShellProcessRole(b.readForeground)
}

// Identity is the role that reads the calling agent's identity from the environment.
func (b *herdrBackend) Identity() *types.EnvironmentIdentityRole {
	return types.RoleOf[types.EnvironmentIdentityRole](herdrIdentity{herdr: b})
}

// handleLookup is nil: a pane is addressed by its own handle here.
func (b *herdrBackend) handleLookup() *types.HandleLookupRole[herdrHandle] { return nil }

// logPruning is nil: herdr keeps no logs orch owns.
func (b *herdrBackend) logPruning() *types.LogPruningRole { return nil }

// versionInfo is the installed herdr's version and the version this integration supports.
func (b *herdrBackend) versionInfo() *types.VersionRole {
	return types.RoleOf[types.VersionRole](herdrVersion{cli: b.cli})
}

// serverInfo is herdr's running server.
func (b *herdrBackend) serverInfo() *types.ServerInfoRole {
	return types.RoleOf[types.ServerInfoRole](herdrServer{cli: b.cli})
}

// Placement opens and closes panes.
func (b *herdrBackend) Placement() *types.PlacementRole[herdrHandle] { return b.placementRole() }

// commandPlacement opens panes that run a command.
func (b *herdrBackend) commandPlacement() *types.CommandPlacementRole[herdrHandle] {
	return types.RoleOf[types.CommandPlacementRole[herdrHandle]](herdrCommandPlacement{herdr: b})
}

// placementInventory lists the herdr panes and the caller's own pane.
func (b *herdrBackend) placementInventory() *types.PlacementInventoryRole[herdrHandle] {
	return types.RoleOf[types.PlacementInventoryRole[herdrHandle]](herdrPlacementInventory{herdr: b})
}

// agentInput sends input to a pane.
func (b *herdrBackend) agentInput() *types.AgentInputRole[herdrHandle] {
	return types.RoleOf[types.AgentInputRole[herdrHandle]](herdrAgentInput{herdr: b})
}

// foreground reads the processes a pane runs.
func (b *herdrBackend) Foreground() *types.ForegroundRole[herdrHandle] {
	return types.RoleOf[types.ForegroundRole[herdrHandle]](herdrForeground{herdr: b})
}

// relaunching is nil: a shell sits under the harness in its place, so a relaunch is typed at it.
func (b *herdrBackend) relaunching() *types.RelaunchRole[herdrHandle] { return nil }

// screen reads a pane's screen.
func (b *herdrBackend) screen() *types.ScreenRole[herdrHandle] {
	return types.RoleOf[types.ScreenRole[herdrHandle]](herdrScreen{herdr: b})
}

// zooming sets a pane's zoom state.
func (b *herdrBackend) zooming() *types.ZoomRole[herdrHandle] {
	return types.RoleOf[types.ZoomRole[herdrHandle]](herdrZoom{herdr: b})
}

// labeling sets a pane's label.
func (b *herdrBackend) labeling() *types.LabelRole[herdrHandle] {
	return types.RoleOf[types.LabelRole[herdrHandle]](herdrLabel{herdr: b})
}

// agentNaming renames the agent in a pane.
func (b *herdrBackend) agentNaming() *types.AgentNamingRole[herdrHandle] {
	return types.RoleOf[types.AgentNamingRole[herdrHandle]](herdrAgentNaming{herdr: b})
}

// groupHome inventories and changes herdr tabs.
func (b *herdrBackend) groupHome() *types.GroupHomeRole[herdrHandle] {
	return types.RoleOf[types.GroupHomeRole[herdrHandle]](herdrGroupHome{herdr: b})
}

// groupLayout reads a tab's pane geometry.
func (b *herdrBackend) groupLayout() *types.GroupLayoutRole[herdrHandle] {
	return types.RoleOf[types.GroupLayoutRole[herdrHandle]](herdrGroupLayout{herdr: b})
}

// spaceHome inventories and changes herdr workspaces.
func (b *herdrBackend) spaceHome() *types.SpaceHomeRole[herdrHandle] {
	return types.RoleOf[types.SpaceHomeRole[herdrHandle]](herdrSpaceHome{herdr: b})
}

// placement is the placement role, as a value the other roles call.
func (b *herdrBackend) placement() types.PlacementRole[herdrHandle] { return herdrPlacement{herdr: b} }

// placementRole is the placement role, as the Backend port returns it.
func (b *herdrBackend) placementRole() *types.PlacementRole[herdrHandle] {
	return types.RoleOf[types.PlacementRole[herdrHandle]](herdrPlacement{herdr: b})
}

// env is the caller's environment as the herdr helpers read it.
func (b *herdrBackend) env() shared.PlexerEnv { return herdrEnv(b.getenv) }

// startAgentInPane names a pane for its agent and boots the harness in it. Cleanup is the caller's: only
// it knows whether the pane is one it just opened.
func (b *herdrBackend) startAgentInPane(adapter types.AgentAdapter, handle herdrHandle, opts types.BackendSpawnOpts) error {
	name := paneName(adapter, opts)
	if err := b.cli.ack([]string{"pane", "rename", string(handle), name}, nil, nil); err != nil {
		return err
	}
	if !agentNamePattern.MatchString(name) {
		return fmt.Errorf("invalid herdr agent name: %s", name)
	}
	names, err := b.cli.Names()
	if err != nil {
		return err
	}
	for _, taken := range names {
		if taken == name {
			return fmt.Errorf("herdr agent name collision: %s", name)
		}
	}
	// herdr owns the readiness handshake: `agent start` pins the pane's terminal id, retries
	// `agent_pane_busy` while the shell is still initializing, and only then submits the launch.
	args, err := b.launchArgs(adapter, opts)
	if err != nil {
		return err
	}
	return b.cli.StartAgent([]string{"agent", "start", name, "--kind", string(adapter.Id), "--pane", string(handle)}, args)
}

// launchArgs is the adapter's launch argv without its program: herdr's `agent start` builds the command
// from the harness kind and these arguments, so orch supplies the arguments and herdr supplies the
// binary. The arguments are raw and unquoted, since herdr quotes for the target shell itself. herdr
// rejects any argument with a control character, so such an argument is refused here by name.
func (b *herdrBackend) launchArgs(adapter types.AgentAdapter, opts types.BackendSpawnOpts) ([]string, error) {
	argv, err := backends.LaunchProgram(adapter, opts)
	if err != nil {
		return nil, err
	}
	args := argv[1:]
	for _, arg := range args {
		if controlCharacter.MatchString(arg) {
			quoted, err := json.Marshal(arg)
			if err != nil {
				return nil, fmt.Errorf("encode rejected herdr agent argument: %w", err)
			}
			return nil, fmt.Errorf("herdr refuses control characters in agent arguments: %s", quoted)
		}
	}
	return args, nil
}

// openPane opens a pane for an agent: split from splitFrom when there is one, otherwise a new tab in the
// workspace. The pane's cwd and environment are set on the new pane.
func (b *herdrBackend) openPane(workspace string, cwd string, env map[string]string, split orchd.Optional[types.BackendSplit], splitFrom *herdrHandle) (herdrHandle, error) {
	flags := append([]string{"--cwd", cwd}, paneEnvFlags(env)...)
	flags = append(flags, "--no-focus")
	command := "tab create"
	var args []string
	if splitFrom != nil {
		direction := "right"
		if split == orchd.Some(types.BackendSplitDown) {
			direction = "down"
		}
		command = "pane split"
		args = append([]string{"pane", "split", string(*splitFrom), "--direction", direction}, flags...)
	} else {
		args = append([]string{"tab", "create", "--workspace", workspace}, flags...)
	}
	result, err := backends.ReadCliJSON(b.cli.JSON, "herdr", args, parse[paneOpenReply])
	if err != nil {
		return "", err
	}
	var handle types.PlacedHandle
	if result.Pane != nil {
		handle = result.Pane.PaneID
	} else if result.RootPane != nil {
		handle = result.RootPane.PaneID
	}
	if handle == "" {
		encoded, err := json.Marshal(result)
		if err != nil {
			return "", fmt.Errorf("encode herdr %s response without a pane: %w", command, err)
		}
		return "", fmt.Errorf("herdr %s returned no pane: %s", command, encoded)
	}
	return herdrHandle(handle), nil
}

// panesWithMetadata is every pane with its workspace, tab, name and agent metadata. It is private:
// placementInventory is the one public address for this.
func (b *herdrBackend) panesWithMetadata() ([]types.BackendTarget[herdrHandle], error) {
	tabs, err := b.tabsByID()
	if err != nil {
		return nil, err
	}
	names, err := b.cli.Names()
	if err != nil {
		return nil, err
	}
	shownList, err := b.cli.shownPanes()
	if err != nil {
		return nil, err
	}
	shown := make(map[types.PlacedHandle]bool, len(shownList))
	for _, pane := range shownList {
		shown[pane] = true
	}
	panes, err := b.cli.Panes()
	if err != nil {
		return nil, err
	}
	return mapped(panes, func(pane herdrPane) types.BackendTarget[herdrHandle] {
		var groupLabel orchd.Optional[string]
		if pane.TabID.Set && pane.TabID.Value != "" {
			if tab, ok := tabs[pane.TabID.Value]; ok {
				groupLabel = tab.Label
			}
		}
		name := pane.Name
		if agentName, ok := names[pane.PaneID]; ok {
			name = orchd.Some(agentName)
		}
		return types.BackendTarget[herdrHandle]{
			Handle:      herdrHandle(pane.PaneID),
			Workspace:   pane.WorkspaceID,
			Group:       pane.TabID,
			GroupLabel:  groupLabel,
			Name:        name,
			Agent:       pane.Agent,
			Focused:     shown[pane.PaneID],
			SessionPath: paneSessionPath(pane),
		}
	}), nil
}

// tabs is every tab, in the order herdr lists them.
func (b *herdrBackend) tabs() ([]herdrTab, error) {
	result, err := backends.ReadCliJSON(b.cli.JSON, "herdr", []string{"tab", "list"}, parse[tabListReply])
	return result.Tabs, err
}

// tabsByID is every tab keyed by its id.
func (b *herdrBackend) tabsByID() (map[string]herdrTab, error) {
	listed, err := b.tabs()
	if err != nil {
		return nil, err
	}
	tabs := make(map[string]herdrTab, len(listed))
	for _, tab := range listed {
		tabs[tab.TabID] = tab
	}
	return tabs, nil
}

// paneMove is the outcome of one pane move: the pane's handle after it, whether herdr changed anything,
// and herdr's reason when it did not.
type paneMove struct {
	handle  herdrHandle
	changed bool
	reason  orchd.Optional[string]
}

// movePaneIntoTab moves one pane into a tab, and returns the pane's handle after the move, since herdr
// may replace it.
func (b *herdrBackend) movePaneIntoTab(handle herdrHandle, group string, split types.BackendSplit, against *herdrHandle) (paneMove, error) {
	args := []string{"pane", "move", string(handle), "--tab", group, "--split", string(split), "--no-focus"}
	if against != nil {
		args = append(args, "--target-pane", string(*against))
	}
	result, err := backends.ReadCliJSON(b.cli.JSON, "herdr", args, parse[moveReply])
	if err != nil {
		return paneMove{}, err
	}
	outcome := paneMove{handle: handle, changed: true}
	if move := result.MoveResult; move != nil {
		if move.Pane != nil && move.Pane.PaneID.Set {
			outcome.handle = herdrHandle(move.Pane.PaneID.Value)
		}
		outcome.changed = !move.Changed.Set || move.Changed.Value
		outcome.reason = move.Reason
	}
	return outcome, nil
}

// tabLayoutOf is the geometry of the tab containing a pane, as herdr's layout reply gives it.
func (b *herdrBackend) tabLayoutOf(handle types.PlacedHandle) (types.BackendGroupLayout[herdrHandle], error) {
	result, err := backends.ReadCliJSON(b.cli.JSON, "herdr", []string{"pane", "layout", "--pane", string(handle)}, parse[layoutReply])
	if err != nil {
		return types.BackendGroupLayout[herdrHandle]{}, err
	}
	layout := result.Layout
	return types.LayoutOf(layout.TabID, layout.Panes, func(_ int, pane layoutPane) (herdrHandle, types.BackendRect) {
		return herdrHandle(pane.PaneID), pane.Rect.backendRect()
	}), nil
}

// openWorkspace opens a workspace of orch's own, and returns it with its root tab and root pane.
func (b *herdrBackend) openWorkspace(cwd string, label string, env map[string]string) (types.CreatedHome[herdrHandle], error) {
	args := append([]string{"workspace", "create", "--cwd", cwd, "--no-focus"}, paneEnvFlags(env)...)
	if label != "" {
		args = append(args, "--label", label)
	}
	result, err := backends.ReadCliJSON(b.cli.JSON, "herdr", args, parse[workspaceOpenReply])
	if err != nil {
		return types.CreatedHome[herdrHandle]{}, err
	}
	coordinate, rootGroup := "", ""
	var rootHandle types.PlacedHandle
	if result.Workspace != nil {
		coordinate = result.Workspace.WorkspaceID
	}
	if result.RootPane != nil {
		if result.RootPane.TabID.Set {
			rootGroup = result.RootPane.TabID.Value
		}
		rootHandle = result.RootPane.PaneID
	}
	if coordinate == "" || rootGroup == "" || rootHandle == "" {
		encoded, err := json.Marshal(result)
		if err != nil {
			return types.CreatedHome[herdrHandle]{}, fmt.Errorf("encode incomplete herdr workspace response: %w", err)
		}
		return types.CreatedHome[herdrHandle]{}, fmt.Errorf("herdr workspace create returned no workspace/root tab/root pane: %s", encoded)
	}
	return types.CreatedHome[herdrHandle]{Coordinate: coordinate, RootGroup: rootGroup, RootHandle: herdrHandle(rootHandle)}, nil
}

// roles is each capability this backend has beyond spawning.
func (b *herdrBackend) Roles() types.BackendRoles[herdrHandle] {
	return types.BackendRoles[herdrHandle]{
		HandleLookup:       b.handleLookup(),
		LogPruning:         b.logPruning(),
		VersionInfo:        b.versionInfo(),
		ServerInfo:         b.serverInfo(),
		Placement:          b.Placement(),
		CommandPlacement:   b.commandPlacement(),
		PlacementInventory: b.placementInventory(),
		AgentInput:         b.agentInput(),
		Foreground:         b.Foreground(),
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
