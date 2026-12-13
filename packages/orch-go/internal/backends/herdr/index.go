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
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/config"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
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

// HerdrBlockedEvent is the harness-bus event herdr raises when its pane blocks. It is declared in
// herdr's own directory and handed to an agent through the launch stamp, so no harness spells it.
const HerdrBlockedEvent = "herdr:blocked"

// herdrPaneNameMax is the maximum length of a herdr pane name.
const herdrPaneNameMax = 32

// supportedHerdr is the oldest herdr this integration speaks to. Every command it issues and every
// JSON field it reads exists from here on; a newer herdr is still herdr.
const supportedHerdr = ">=0.8.0"

// herdrHandle is the handle one herdr pane is addressed by.
type herdrHandle = types.PlacedHandle

// herdrEnvironmentStamp is what a pane in this plexer composes, as the agent inside it reads it.
var herdrEnvironmentStamp = environmentStamp()

var agentNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)

var controlCharacter = regexp.MustCompile(`[\x00-\x1f\x7f]`)

var leadingNonLetters = regexp.MustCompile(`^[^a-z]+`)

var zoomFlags = map[types.BackendZoomMode]string{
	types.BackendZoomModeOn:     "--on",
	types.BackendZoomModeOff:    "--off",
	types.BackendZoomModeToggle: "--toggle",
}

// environmentStamp is the environment stamp for a herdr pane: it has labels and names the blocked event.
func environmentStamp() map[string]*string {
	blocked := HerdrBlockedEvent
	return pointerMap(session.EnvironmentStamp(session.EnvironmentRoles{Labels: true, BlockedEvent: &blocked}))
}

// reportGoneHandle says "gone" in orch's vocabulary when herdr says the handle is not there. A write
// to a closed handle is permanent, and the outbox has to know that: left as an ordinary failure it
// retried every 30 seconds forever, and each retry delayed the dispatches of every other agent.
func reportGoneHandle(handle herdrHandle, deliver func() error) error {
	err := deliver()
	if err == nil {
		return nil
	}
	var commandErr *HerdrCommandError
	if errors.As(err, &commandErr) && commandErr.Code != nil {
		if _, gone := GoneHandleCodes[*commandErr.Code]; gone {
			return control.NewAgentGoneError(string(handle), "herdr reports "+*commandErr.Code)
		}
	}
	return err
}

// paneWorkspace is the workspace holding one pane, or nil when herdr no longer lists it.
func paneWorkspace(handle herdrHandle, cli HerdrCli) (*string, error) {
	panes, err := cli.Panes()
	if err != nil {
		return nil, err
	}
	for _, pane := range panes {
		if pane.PaneID == string(handle) {
			return pane.WorkspaceID, nil
		}
	}
	return nil, nil
}

// targetWorkspace is the workspace a pane or tab opens in: the one orch resolved and asked for, never
// herdr's focused workspace. That is whatever the human is looking at, and a fleet that lands there
// is in someone else's project.
func targetWorkspace(requested *string) (string, error) {
	if requested == nil {
		return "", errors.New("no herdr workspace was resolved for this placement")
	}
	return *requested, nil
}

// paneName is the pane's border label. A given name is used as it is; otherwise the name is the
// adapter id and the agent key, lowercased and sanitized, at most herdrPaneNameMax long.
func paneName(adapter types.AgentAdapter, opts types.BackendSpawnOpts) string {
	if opts.Name != nil && *opts.Name != "" {
		return *opts.Name
	}
	adapterName := sanitizeName(strings.ToLower(string(adapter.Id)))
	// The key is the minted id and nothing else, so there is no component to strip. Normalization
	// stays because herdr's pane names are a 32-character grammar.
	rawID := strings.TrimSpace(valueOf(opts.Key))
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

// paneSessionPath is the path of the pane's agent session, or nil when its session is not a path.
func paneSessionPath(pane HerdrPane) *string {
	if pane.AgentSession == nil || pane.AgentSession.Kind != "path" {
		return nil
	}
	value := pane.AgentSession.Value
	return &value
}

// groupFromTab describes a herdr tab as an orch group.
func groupFromTab(tab HerdrTab) orchd.BackendGroup {
	return orchd.BackendGroup{
		Id:             tab.TabID,
		Label:          tab.Label,
		Workspace:      tab.WorkspaceID,
		Focused:        tab.Focused != nil && *tab.Focused,
		Number:         tab.Number,
		PlacementCount: tab.PaneCount,
		Status:         tab.AgentStatus,
	}
}

// optionalPid is the pid as an integer, or nil when herdr reports none.
func optionalPid(value *float64) *int64 {
	if value == nil {
		return nil
	}
	pid := int64(*value)
	return &pid
}

// herdrJSON runs a herdr command and parses its reply with parse. The CLI unwraps the result envelope
// before parse sees the reply.
func herdrJSON[T any](cli HerdrCli, args []string, parse func([]byte) (T, error)) (T, error) {
	var zero T
	value, err := cli.JSON(args, func(raw json.RawMessage) (any, error) {
		parsed, parseErr := parse(raw)
		if parseErr != nil {
			return nil, parseErr
		}
		return parsed, nil
	})
	if err != nil {
		return zero, err
	}
	typed, ok := value.(T)
	if !ok {
		return zero, fmt.Errorf("herdr %s answered an unexpected shape", strings.Join(args, " "))
	}
	return typed, nil
}

// paneEnvFlags turns an environment into herdr's `--env NAME=value` flags, in name order.
func paneEnvFlags(env map[string]string) []string {
	names := make([]string, 0, len(env))
	for name := range env {
		names = append(names, name)
	}
	sort.Strings(names)
	flags := make([]string, 0, 2*len(names))
	for _, name := range names {
		flags = append(flags, "--env", name+"="+env[name])
	}
	return flags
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

// placedHandleOf returns the handle as a herdr pane when it is one.
func placedHandleOf(handle *types.BackendHandle) (herdrHandle, bool) {
	if handle == nil {
		return "", false
	}
	placed, ok := (*handle).(types.PlacedHandle)
	return placed, ok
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
type herdrVersion struct{ cli HerdrCli }

// Installed is the version of the installed herdr client, or nil when it cannot be read.
func (r herdrVersion) Installed(ctx context.Context) (*string, error) {
	return r.cli.Version(), nil
}

// Supported is the oldest herdr this integration speaks to.
func (r herdrVersion) Supported() string { return supportedHerdr }

// herdrServer is the server-info role: herdr's server as the version port describes one.
type herdrServer struct{ cli HerdrCli }

// Running is herdr's server, or nil when it is not running. A client that cannot run, or a server that
// does not answer, IS the answer: no server. Throwing here made one missing binary the failure of every
// command that reads the fleet.
func (r herdrServer) Running(ctx context.Context) (*types.ServerReport, error) {
	status, err := r.cli.ServerStatus()
	if err != nil || !status.Running {
		return nil, nil
	}
	return &types.ServerReport{Version: status.Version, Compatible: status.EndpointCompatible}, nil
}

// herdrIdentity reads the calling agent's identity, which orch minted and handed over at launch.
type herdrIdentity struct{ herdr *HerdrBackend }

// Current returns the caller's agent id when the caller runs in a herdr pane and the id is one orch
// minted. A pane orch never spawned has no orch identity: the pane id is a plexer coordinate that
// renumbers on a move, so promoting it to an identity forks the agent in two.
func (r herdrIdentity) Current(id *string) *types.AgentId {
	if CallerPaneHandle(r.herdr.env()) == nil || id == nil || !shared.IsAgentId(*id) {
		return nil
	}
	agent := types.AgentId(*id)
	return &agent
}

// herdrAgentInput types text and keys into a pane.
type herdrAgentInput struct{ herdr *HerdrBackend }

// Shell is the posix dialect: a herdr pane runs bash.
func (r herdrAgentInput) Shell() types.ShellDialect { return types.ShellDialectPosix }

// Submit runs the text in the pane. A gone pane is reported as gone.
func (r herdrAgentInput) Submit(ctx context.Context, handle herdrHandle, text string) error {
	return reportGoneHandle(handle, func() error {
		return r.herdr.cli.Ack([]string{"pane", "run", string(handle), text}, nil, &HerdrInputRetry)
	})
}

// SendKeys sends the keys to the pane. A gone pane is reported as gone.
func (r herdrAgentInput) SendKeys(ctx context.Context, handle herdrHandle, keys []string) error {
	args := append([]string{"pane", "send-keys", string(handle)}, keys...)
	return reportGoneHandle(handle, func() error {
		return r.herdr.cli.Ack(args, nil, &HerdrInputRetry)
	})
}

// Focus focuses the pane's agent.
func (r herdrAgentInput) Focus(ctx context.Context, handle herdrHandle) error {
	return r.herdr.cli.Ack([]string{"agent", "focus", string(handle)}, nil, nil)
}

// herdrForeground reads the processes a pane runs.
type herdrForeground struct{ herdr *HerdrBackend }

// Read returns the pane's shell pid, its foreground pid, and the processes it runs.
func (r herdrForeground) Read(ctx context.Context, handle herdrHandle) (types.ForegroundProcesses, error) {
	return r.herdr.readForeground(ctx, handle)
}

// readForeground reads a pane's process info from herdr. A reply that does not parse is an error.
func (b *HerdrBackend) readForeground(ctx context.Context, handle herdrHandle) (types.ForegroundProcesses, error) {
	out, err := b.cli.Exec([]string{"pane", "process-info", "--pane", string(handle)}, nil)
	if err != nil {
		return types.ForegroundProcesses{}, err
	}
	var raw json.RawMessage
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		return types.ForegroundProcesses{}, err
	}
	parsed, err := ParseProcessInfoReply(unwrapResult(raw))
	if err != nil {
		return types.ForegroundProcesses{}, fmt.Errorf("herdr pane process-info returned invalid response for %s", handle)
	}
	var shellPID, foregroundPID *float64
	processes := make([]string, 0)
	if info := parsed.ProcessInfo; info != nil {
		shellPID = info.ShellPID
		foregroundPID = info.ForegroundProcessGroupID
		for _, process := range info.ForegroundProcesses {
			// The TypeScript reads each name as String(name), so a process with no name reads "undefined".
			name := "undefined"
			if process.Name != nil {
				name = *process.Name
			}
			processes = append(processes, name)
		}
	}
	return types.ForegroundProcesses{ShellPID: optionalPid(shellPID), ForegroundPID: optionalPid(foregroundPID), Processes: processes}, nil
}

// herdrPlacement opens and closes single panes.
type herdrPlacement struct{ herdr *HerdrBackend }

// Open opens a pane in the workspace: split from the target pane, or from the first pane of the group
// when only the group is given, or a new tab when there is nothing to split from.
func (r herdrPlacement) Open(ctx context.Context, request types.PlacementRequest[herdrHandle]) (types.Placement[herdrHandle], error) {
	workspace, err := targetWorkspace(request.Workspace)
	if err != nil {
		return types.Placement[herdrHandle]{}, err
	}
	var target *herdrHandle
	if request.TargetHandle != nil {
		handle := *request.TargetHandle
		target = &handle
	} else if request.Group != nil {
		panes, err := r.herdr.panesWithMetadata(ctx)
		if err != nil {
			return types.Placement[herdrHandle]{}, err
		}
		for _, pane := range panes {
			if pane.Group != nil && *pane.Group == *request.Group {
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
	return r.herdr.cli.Ack([]string{"pane", "close", string(handle)}, nil, nil)
}

// herdrCommandPlacement opens a pane that runs a command. herdr opens no pane with a command of its own,
// and its `agent start` runs only herdr's executable for a harness kind, so the command is typed into
// the pane's shell as `exec`: the command replaces the shell, so the pane ends when the command does.
// A pane this opened is closed again when typing fails.
type herdrCommandPlacement struct{ herdr *HerdrBackend }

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
	err := r.herdr.cli.Ack([]string{"pane", "run", string(handle), "exec " + util.ShellLine(request.Command)}, nil, &HerdrInputRetry)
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
type herdrPlacementInventory struct{ herdr *HerdrBackend }

// Current is the caller's own pane with its workspace, or nil when the caller is not in one.
func (r herdrPlacementInventory) Current(ctx context.Context) (*types.PlacementCoordinate, error) {
	handle := CallerPaneHandle(r.herdr.env())
	if handle == nil {
		return nil, nil
	}
	workspace, err := paneWorkspace(herdrHandle(*handle), r.herdr.cli)
	if err != nil {
		return nil, err
	}
	return &types.PlacementCoordinate{Handle: herdrHandle(*handle), Workspace: workspace, Group: nil}, nil
}

// List is every pane with its workspace, tab, name and agent metadata.
func (r herdrPlacementInventory) List(ctx context.Context) ([]types.BackendTarget[herdrHandle], error) {
	return r.herdr.panesWithMetadata(ctx)
}

// CoordinateOf is the workspace of the pane, or nil when herdr does not list it.
func (r herdrPlacementInventory) CoordinateOf(ctx context.Context, handle herdrHandle) (*string, error) {
	return paneWorkspace(handle, r.herdr.cli)
}

// herdrScreen reads a pane's screen.
type herdrScreen struct{ herdr *HerdrBackend }

// Read returns the pane's recent unwrapped lines.
func (r herdrScreen) Read(ctx context.Context, handle herdrHandle, lines int) (string, error) {
	return r.herdr.cli.Exec([]string{"pane", "read", string(handle), "--source", "recent-unwrapped", "--lines", strconv.Itoa(lines)}, nil)
}

// herdrZoom sets a pane's zoom state.
type herdrZoom struct{ herdr *HerdrBackend }

// SetZoom applies the zoom mode to the pane.
func (r herdrZoom) SetZoom(ctx context.Context, handle herdrHandle, mode types.BackendZoomMode) error {
	return r.herdr.cli.Ack([]string{"pane", "zoom", string(handle), zoomFlags[mode]}, nil, nil)
}

// herdrLabel sets a pane's label.
type herdrLabel struct{ herdr *HerdrBackend }

// SetLabel renames the pane.
func (r herdrLabel) SetLabel(ctx context.Context, handle herdrHandle, name string) error {
	return r.herdr.cli.Ack([]string{"pane", "rename", string(handle), name}, nil, nil)
}

// herdrAgentNaming renames the agent in a pane.
type herdrAgentNaming struct{ herdr *HerdrBackend }

// RenameAgent renames the agent herdr shows for the pane.
func (r herdrAgentNaming) RenameAgent(ctx context.Context, handle herdrHandle, name string) error {
	return r.herdr.cli.Ack([]string{"agent", "rename", string(handle), name}, nil, nil)
}

// herdrAgentStatus waits for an agent's status in herdr.
type herdrAgentStatus struct{ herdr *HerdrBackend }

// Wait blocks until herdr reports the status. Provider failures and timeouts are errors.
func (r herdrAgentStatus) Wait(ctx context.Context, handle herdrHandle, status string, timeoutMs int64) error {
	options := backends.PlexerExecOptions(int(timeoutMs) + config.PlexerTimeouts.CommandMs)
	_, err := r.herdr.cli.Exec([]string{"agent", "wait", string(handle), "--until", status, "--timeout", strconv.FormatInt(timeoutMs, 10)}, &options)
	return err
}

// herdrGroupHome inventories and changes herdr tabs, which are the groups here.
type herdrGroupHome struct{ herdr *HerdrBackend }

// List is every tab, in the order herdr lists them.
func (r herdrGroupHome) List(ctx context.Context) ([]orchd.BackendGroup, error) {
	result, err := herdrJSON(r.herdr.cli, []string{"tab", "list"}, ParseTabListReply)
	if err != nil {
		return nil, err
	}
	groups := make([]orchd.BackendGroup, 0, len(result.Tabs))
	for _, tab := range result.Tabs {
		groups = append(groups, groupFromTab(tab))
	}
	return groups, nil
}

// Create opens a tab in the workspace, without focus, and returns its root pane.
func (r herdrGroupHome) Create(ctx context.Context, request types.CreateGroupRequest) (types.CreatedGroup[herdrHandle], error) {
	workspace, err := targetWorkspace(request.Workspace)
	if err != nil {
		return types.CreatedGroup[herdrHandle]{}, err
	}
	args := []string{"tab", "create", "--workspace", workspace, "--cwd", request.Cwd, "--no-focus"}
	if request.Label != nil && *request.Label != "" {
		args = append(args, "--label", *request.Label)
	}
	args = append(args, paneEnvFlags(request.Env)...)
	result, err := herdrJSON(r.herdr.cli, args, ParseTabOpenReply)
	if err != nil {
		return types.CreatedGroup[herdrHandle]{}, err
	}
	return types.CreatedGroup[herdrHandle]{Group: groupFromTab(result.Tab), RootHandle: herdrHandle(result.RootPane.PaneID)}, nil
}

// Rename renames the tab.
func (r herdrGroupHome) Rename(ctx context.Context, coordinate string, label string) error {
	return r.herdr.cli.Ack([]string{"tab", "rename", coordinate, label}, nil, nil)
}

// Close closes the tab.
func (r herdrGroupHome) Close(ctx context.Context, coordinate string) error {
	return r.herdr.cli.Ack([]string{"tab", "close", coordinate}, nil, nil)
}

// Focus focuses the tab.
func (r herdrGroupHome) Focus(ctx context.Context, coordinate string) error {
	return r.herdr.cli.Ack([]string{"tab", "focus", coordinate}, nil, nil)
}

// Move moves a pane into a tab. A pane without a group goes to a new tab. herdr refuses a move within the
// pane's own tab, so such a pane is bounced to a new tab first and moved back in beside its target.
func (r herdrGroupHome) Move(ctx context.Context, request types.MoveRequest[herdrHandle]) error {
	if request.Group == nil {
		args := []string{"pane", "move", string(request.Handle), "--new-tab", "--no-focus"}
		if request.Label != nil && *request.Label != "" {
			args = append(args, "--label", *request.Label)
		}
		_, err := herdrJSON(r.herdr.cli, args, ParseMoveReply)
		return err
	}
	against := request.Against
	if against == nil {
		against = request.TargetHandle
	}
	move, err := r.herdr.movePaneIntoTab(request.Handle, *request.Group, request.Split, against)
	if err != nil {
		return err
	}
	if move.changed {
		return nil
	}
	if move.reason == nil || *move.reason != "same_tab" {
		reason := "unchanged"
		if move.reason != nil {
			reason = *move.reason
		}
		return fmt.Errorf("herdr refused to move %s into %s: %s", request.Handle, *request.Group, reason)
	}
	bounced, err := herdrJSON(r.herdr.cli, []string{"pane", "move", string(request.Handle), "--new-tab", "--no-focus"}, ParseMoveReply)
	if err != nil {
		return err
	}
	bouncedPane := request.Handle
	if bounced.MoveResult != nil && bounced.MoveResult.Pane != nil && bounced.MoveResult.Pane.PaneID != nil {
		bouncedPane = herdrHandle(*bounced.MoveResult.Pane.PaneID)
	}
	reseated, err := r.herdr.movePaneIntoTab(bouncedPane, *request.Group, request.Split, against)
	if err != nil {
		return err
	}
	if !reseated.changed {
		return fmt.Errorf("herdr left %s outside tab %s", bouncedPane, *request.Group)
	}
	return nil
}

// herdrGroupLayout reads a tab's pane geometry.
type herdrGroupLayout struct{ herdr *HerdrBackend }

// Read returns every pane of the tab with its geometry. Panes herdr reports without geometry are laid
// out by herdr's own layout reply instead.
func (r herdrGroupLayout) Read(ctx context.Context, coordinate string) (types.BackendGroupLayout[herdrHandle], error) {
	all, err := r.herdr.cli.Panes()
	if err != nil {
		return types.BackendGroupLayout[herdrHandle]{}, err
	}
	var panes []HerdrPane
	for _, pane := range all {
		if pane.TabID != nil && *pane.TabID == coordinate {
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
	placements := make([]struct {
		Handle herdrHandle       `json:"handle"`
		Rect   types.BackendRect `json:"rect"`
	}, 0, len(panes))
	for _, pane := range panes {
		placements = append(placements, struct {
			Handle herdrHandle       `json:"handle"`
			Rect   types.BackendRect `json:"rect"`
		}{
			Handle: herdrHandle(pane.PaneID),
			Rect:   types.BackendRect{Width: pane.Rect.Width, Height: pane.Rect.Height, X: pane.Rect.X, Y: pane.Rect.Y},
		})
	}
	return types.BackendGroupLayout[herdrHandle]{Group: coordinate, Placements: placements}, nil
}

// herdrSpaceHome inventories and changes herdr workspaces, which are the homes here.
type herdrSpaceHome struct{ herdr *HerdrBackend }

// List is every workspace, as a home with its label.
func (r herdrSpaceHome) List(ctx context.Context) ([]types.PlexerHome, error) {
	result, err := herdrJSON(r.herdr.cli, []string{"workspace", "list"}, ParseWorkspaceListReply)
	if err != nil {
		return nil, err
	}
	homes := make([]types.PlexerHome, 0, len(result.Workspaces))
	for _, workspace := range result.Workspaces {
		homes = append(homes, types.PlexerHome{Coordinate: workspace.WorkspaceID, Label: workspace.Label})
	}
	return homes, nil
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
	return r.herdr.cli.Ack([]string{"workspace", "rename", coordinate, label}, nil, nil)
}

// Close closes the workspace with the worktree homes opened under it. Close is never gated: a close that
// refuses is a home the human cannot kill through orch.
func (r herdrSpaceHome) Close(ctx context.Context, coordinate string) error {
	return r.herdr.cli.Ack([]string{"workspace", "close", coordinate, "--group"}, nil, nil)
}

// Focus focuses the workspace.
func (r herdrSpaceHome) Focus(ctx context.Context, coordinate string) error {
	return r.herdr.cli.Ack([]string{"workspace", "focus", coordinate}, nil, nil)
}

// HerdrBackend is the herdr pane backend: it adapts the herdr CLI to the plexer Backend port.
type HerdrBackend struct {
	cli      HerdrCli
	notifier types.Notifier
	getenv   func(string) string
	storeFor func(types.OrchDir) *store.Store
	orchDir  *types.OrchDir

	process     types.ProcessRole[herdrHandle]
	identity    types.EnvironmentIdentityRole
	capture     types.CaptureRole
	version     types.VersionRole
	server      types.ServerInfoRole
	agentInput  types.AgentInputRole[herdrHandle]
	foreground  types.ForegroundRole[herdrHandle]
	placementR  types.PlacementRole[herdrHandle]
	command     types.CommandPlacementRole[herdrHandle]
	inventory   types.PlacementInventoryRole[herdrHandle]
	screen      types.ScreenRole[herdrHandle]
	zooming     types.ZoomRole[herdrHandle]
	labeling    types.LabelRole[herdrHandle]
	agentNaming types.AgentNamingRole[herdrHandle]
	agentStatus types.AgentStatusRole[herdrHandle]
	groupHome   types.GroupHomeRole[herdrHandle]
	groupLayout types.GroupLayoutRole[herdrHandle]
	spaceHome   types.SpaceHomeRole[herdrHandle]
}

var _ types.Backend[herdrHandle] = (*HerdrBackend)(nil)

// NewHerdrBackend composes the herdr backend over a CLI. getenv reads the caller's environment, and
// storeFor opens the orch store of an orch directory for presence reads.
func NewHerdrBackend(cli HerdrCli, getenv func(string) string, storeFor func(types.OrchDir) *store.Store) *HerdrBackend {
	b := &HerdrBackend{cli: cli, getenv: getenv, storeFor: storeFor}
	b.notifier = CreateHerdrNotifier(cli)
	// A pane's process is its own shell. A failed read of the pane reports no pid, so the process role
	// answers that the environment reports no process for the handle.
	b.process = backends.NewLocalProcessRole[herdrHandle](func(handle herdrHandle) *int64 {
		foreground, err := b.readForeground(context.Background(), handle)
		if err != nil {
			return nil
		}
		return foreground.ShellPID
	}, backends.LocalProcessDeps{})
	b.capture = presence.CreateBackendCaptureRole("herdr", b.capturedStore)
	b.identity = herdrIdentity{herdr: b}
	b.version = herdrVersion{cli: cli}
	b.server = herdrServer{cli: cli}
	b.agentInput = herdrAgentInput{herdr: b}
	b.foreground = herdrForeground{herdr: b}
	b.placementR = herdrPlacement{herdr: b}
	b.command = herdrCommandPlacement{herdr: b}
	b.inventory = herdrPlacementInventory{herdr: b}
	b.screen = herdrScreen{herdr: b}
	b.zooming = herdrZoom{herdr: b}
	b.labeling = herdrLabel{herdr: b}
	b.agentNaming = herdrAgentNaming{herdr: b}
	b.agentStatus = herdrAgentStatus{herdr: b}
	b.groupHome = herdrGroupHome{herdr: b}
	b.groupLayout = herdrGroupLayout{herdr: b}
	b.spaceHome = herdrSpaceHome{herdr: b}
	return b
}

// DefaultHerdrBackend composes the backend over the real herdr binary, as the process-wide instance
// does. Registering its notifier with the sink registry is not ported yet.
func DefaultHerdrBackend(ctx context.Context, getenv func(string) string, storeFor func(types.OrchDir) *store.Store) *HerdrBackend {
	return NewHerdrBackend(CreateHerdrCli(ctx, run.Exec, nil), getenv, storeFor)
}

// ID is the backend's id.
func (b *HerdrBackend) ID() types.BackendId { return types.BackendIdHerdr }

// Offers is the stdio a herdr agent runs on: a terminal.
func (b *HerdrBackend) Offers() []types.StdioKind {
	return []types.StdioKind{types.StdioKindTerminal}
}

// Install is how to get herdr, per host OS.
func (b *HerdrBackend) Install() types.Prerequisite {
	const posixCommand = "curl -fsSL https://herdr.dev/install.sh | sh"
	const windowsCommand = "irm https://herdr.dev/install.ps1 | iex"
	install := types.InstallCommands{
		types.HostOsLinux:   posixCommand,
		types.HostOsDarwin:  posixCommand,
		types.HostOsWindows: windowsCommand,
	}
	docsURL := "https://herdr.dev/docs/install/"
	recommended := true
	return types.Prerequisite{Install: &install, DocsUrl: &docsURL, Recommended: &recommended}
}

// IsAvailable reports whether the herdr binary is on PATH.
func (b *HerdrBackend) IsAvailable(ctx context.Context) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return util.BinaryOnPath(b.getenv, "herdr", string(host.HostOsCurrent())), nil
}

// IsInsideSession reports whether this process runs in a herdr pane, which herdr says through the
// environment it gives every pane. Reachability is a different fact and answers a different question.
func (b *HerdrBackend) IsInsideSession() bool {
	return InsideHerdr(b.env())
}

// Spawn starts the agent in a pane: a pane handed over is used as it is, otherwise a new pane is opened
// for it and closed again if the agent cannot start. The launch argv is herdr's agent start, which runs
// herdr's executable for the harness kind with orch's arguments.
func (b *HerdrBackend) Spawn(ctx context.Context, adapter types.AgentAdapter, opts types.BackendSpawnOpts) (herdrHandle, error) {
	orchDir := opts.OrchDir
	b.orchDir = &orchDir
	// Validate before adopting or opening a pane: an adopted pane is not ours to clean up if herdr cannot
	// honor the request.
	if _, err := b.launchArgs(adapter, opts); err != nil {
		return "", err
	}
	// A handed-over pane is the caller's to clean up, and it is already seated.
	if adopted, ok := placedHandleOf(opts.IntoHandle); ok {
		if err := b.startAgentInPane(ctx, adapter, adopted, opts); err != nil {
			return "", err
		}
		return adopted, nil
	}
	cwd := ""
	if opts.Cwd != nil {
		cwd = *opts.Cwd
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
		Env:          authority.AgentLaunchEnv(opts, herdrEnvironmentStamp),
	})
	if err != nil {
		return "", err
	}
	if err := b.startAgentInPane(ctx, adapter, placed.Handle, opts); err != nil {
		if closeErr := b.cli.Ack([]string{"pane", "close", string(placed.Handle)}, nil, nil); closeErr != nil {
			return "", fmt.Errorf("%s; cleanup failed: %s", err.Error(), closeErr.Error())
		}
		return "", err
	}
	return placed.Handle, nil
}

// Process is the process role over the panes' own shells.
func (b *HerdrBackend) Process() types.ProcessRole[herdrHandle] { return b.process }

// Capture is the presence capture role for herdr panes.
func (b *HerdrBackend) Capture() types.CaptureRole { return b.capture }

// Identity is the role that reads the calling agent's identity from the environment.
func (b *HerdrBackend) Identity() *types.EnvironmentIdentityRole { return &b.identity }

// HandleLookup is nil: a pane is addressed by its own handle here.
func (b *HerdrBackend) HandleLookup() *types.HandleLookupRole[herdrHandle] { return nil }

// LogPruning is nil: herdr keeps no logs orch owns.
func (b *HerdrBackend) LogPruning() *types.LogPruningRole { return nil }

// VersionInfo is the installed herdr's version and the version this integration supports.
func (b *HerdrBackend) VersionInfo() *types.VersionRole { return &b.version }

// ServerInfo is herdr's running server.
func (b *HerdrBackend) ServerInfo() *types.ServerInfoRole { return &b.server }

// Placement opens and closes panes.
func (b *HerdrBackend) Placement() *types.PlacementRole[herdrHandle] { return b.placementRole() }

// CommandPlacement opens panes that run a command.
func (b *HerdrBackend) CommandPlacement() *types.CommandPlacementRole[herdrHandle] {
	return &b.command
}

// PlacementInventory lists the herdr panes and the caller's own pane.
func (b *HerdrBackend) PlacementInventory() *types.PlacementInventoryRole[herdrHandle] {
	return &b.inventory
}

// AgentInput sends input to a pane.
func (b *HerdrBackend) AgentInput() *types.AgentInputRole[herdrHandle] { return &b.agentInput }

// Foreground reads the processes a pane runs.
func (b *HerdrBackend) Foreground() *types.ForegroundRole[herdrHandle] { return &b.foreground }

// Relaunching is nil: a shell sits under the harness in its place, so a relaunch is typed at it.
func (b *HerdrBackend) Relaunching() *types.RelaunchRole[herdrHandle] { return nil }

// Screen reads a pane's screen.
func (b *HerdrBackend) Screen() *types.ScreenRole[herdrHandle] { return &b.screen }

// Zooming sets a pane's zoom state.
func (b *HerdrBackend) Zooming() *types.ZoomRole[herdrHandle] { return &b.zooming }

// Labeling sets a pane's label.
func (b *HerdrBackend) Labeling() *types.LabelRole[herdrHandle] { return &b.labeling }

// AgentNaming renames the agent in a pane.
func (b *HerdrBackend) AgentNaming() *types.AgentNamingRole[herdrHandle] { return &b.agentNaming }

// AgentStatus waits for an agent's status.
func (b *HerdrBackend) AgentStatus() *types.AgentStatusRole[herdrHandle] { return &b.agentStatus }

// GroupHome inventories and changes herdr tabs.
func (b *HerdrBackend) GroupHome() *types.GroupHomeRole[herdrHandle] { return &b.groupHome }

// GroupLayout reads a tab's pane geometry.
func (b *HerdrBackend) GroupLayout() *types.GroupLayoutRole[herdrHandle] { return &b.groupLayout }

// SpaceHome inventories and changes herdr workspaces.
func (b *HerdrBackend) SpaceHome() *types.SpaceHomeRole[herdrHandle] { return &b.spaceHome }

// placement is the placement role, as a value the other roles call.
func (b *HerdrBackend) placement() types.PlacementRole[herdrHandle] { return b.placementR }

// placementRole is the placement role, as the Backend port returns it.
func (b *HerdrBackend) placementRole() *types.PlacementRole[herdrHandle] { return &b.placementR }

// env is the caller's environment as the herdr helpers read it.
func (b *HerdrBackend) env() shared.PlexerEnv { return herdrEnv(b.getenv) }

// capturedStore is the orch store of the orch directory spawn last saw, or nil when there is none.
func (b *HerdrBackend) capturedStore() *store.Store {
	if b.orchDir == nil || b.storeFor == nil {
		return nil
	}
	return b.storeFor(*b.orchDir)
}

// startAgentInPane names a pane for its agent and boots the harness in it. Cleanup is the caller's: only
// it knows whether the pane is one it just opened.
func (b *HerdrBackend) startAgentInPane(ctx context.Context, adapter types.AgentAdapter, handle herdrHandle, opts types.BackendSpawnOpts) error {
	name := paneName(adapter, opts)
	if err := b.cli.Ack([]string{"pane", "rename", string(handle), name}, nil, nil); err != nil {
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
func (b *HerdrBackend) launchArgs(adapter types.AgentAdapter, opts types.BackendSpawnOpts) ([]string, error) {
	argv, err := backends.LaunchProgram(adapter, opts)
	if err != nil {
		return nil, err
	}
	args := argv[1:]
	for _, arg := range args {
		if controlCharacter.MatchString(arg) {
			quoted, _ := json.Marshal(arg)
			return nil, fmt.Errorf("herdr refuses control characters in agent arguments: %s", quoted)
		}
	}
	return args, nil
}

// openPane opens a pane for an agent: split from splitFrom when there is one, otherwise a new tab in the
// workspace. The pane's cwd and environment are set on the new pane.
func (b *HerdrBackend) openPane(workspace string, cwd string, env map[string]string, split *types.BackendSplit, splitFrom *herdrHandle) (herdrHandle, error) {
	flags := append([]string{"--cwd", cwd}, paneEnvFlags(env)...)
	flags = append(flags, "--no-focus")
	command := "tab create"
	var args []string
	if splitFrom != nil {
		direction := "right"
		if split != nil && *split == types.BackendSplitDown {
			direction = "down"
		}
		command = "pane split"
		args = append([]string{"pane", "split", string(*splitFrom), "--direction", direction}, flags...)
	} else {
		args = append([]string{"tab", "create", "--workspace", workspace}, flags...)
	}
	result, err := herdrJSON(b.cli, args, ParsePaneOpenReply)
	if err != nil {
		return "", err
	}
	handle := ""
	if result.Pane != nil {
		handle = result.Pane.PaneID
	} else if result.RootPane != nil {
		handle = result.RootPane.PaneID
	}
	if handle == "" {
		encoded, _ := json.Marshal(result)
		return "", fmt.Errorf("herdr %s returned no pane: %s", command, encoded)
	}
	return herdrHandle(handle), nil
}

// panesWithMetadata is every pane with its workspace, tab, name and agent metadata. It is private:
// PlacementInventory is the one public address for this.
func (b *HerdrBackend) panesWithMetadata(ctx context.Context) ([]types.BackendTarget[herdrHandle], error) {
	tabs, err := b.tabsByID()
	if err != nil {
		return nil, err
	}
	names, err := b.cli.Names()
	if err != nil {
		return nil, err
	}
	shownList, err := b.cli.ShownPanes()
	if err != nil {
		return nil, err
	}
	shown := make(map[string]bool, len(shownList))
	for _, pane := range shownList {
		shown[pane] = true
	}
	panes, err := b.cli.Panes()
	if err != nil {
		return nil, err
	}
	targets := make([]types.BackendTarget[herdrHandle], 0, len(panes))
	for _, pane := range panes {
		var groupLabel *string
		if pane.TabID != nil && *pane.TabID != "" {
			if tab, ok := tabs[*pane.TabID]; ok {
				groupLabel = tab.Label
			}
		}
		name := pane.Name
		if agentName, ok := names[pane.PaneID]; ok {
			name = &agentName
		}
		targets = append(targets, types.BackendTarget[herdrHandle]{
			Handle:      herdrHandle(pane.PaneID),
			Workspace:   pane.WorkspaceID,
			Group:       pane.TabID,
			GroupLabel:  groupLabel,
			Name:        name,
			Agent:       pane.Agent,
			Focused:     shown[pane.PaneID],
			Status:      pane.AgentStatus,
			SessionPath: paneSessionPath(pane),
		})
	}
	return targets, nil
}

// tabsByID is every tab keyed by its id.
func (b *HerdrBackend) tabsByID() (map[string]HerdrTab, error) {
	result, err := herdrJSON(b.cli, []string{"tab", "list"}, ParseTabListReply)
	if err != nil {
		return nil, err
	}
	tabs := make(map[string]HerdrTab, len(result.Tabs))
	for _, tab := range result.Tabs {
		tabs[tab.TabID] = tab
	}
	return tabs, nil
}

// paneMove is the outcome of one pane move: the pane's handle after it, whether herdr changed anything,
// and herdr's reason when it did not.
type paneMove struct {
	handle  herdrHandle
	changed bool
	reason  *string
}

// movePaneIntoTab moves one pane into a tab, and returns the pane's handle after the move, since herdr
// may replace it.
func (b *HerdrBackend) movePaneIntoTab(handle herdrHandle, group string, split types.BackendSplit, against *herdrHandle) (paneMove, error) {
	args := []string{"pane", "move", string(handle), "--tab", group, "--split", string(split), "--no-focus"}
	if against != nil {
		args = append(args, "--target-pane", string(*against))
	}
	result, err := herdrJSON(b.cli, args, ParseMoveReply)
	if err != nil {
		return paneMove{}, err
	}
	outcome := paneMove{handle: handle, changed: true}
	if move := result.MoveResult; move != nil {
		if move.Pane != nil && move.Pane.PaneID != nil {
			outcome.handle = herdrHandle(*move.Pane.PaneID)
		}
		outcome.changed = move.Changed == nil || *move.Changed
		outcome.reason = move.Reason
	}
	return outcome, nil
}

// tabLayoutOf is the geometry of the tab containing a pane, as herdr's layout reply gives it.
func (b *HerdrBackend) tabLayoutOf(handle string) (types.BackendGroupLayout[herdrHandle], error) {
	result, err := herdrJSON(b.cli, []string{"pane", "layout", "--pane", handle}, ParseLayoutReply)
	if err != nil {
		return types.BackendGroupLayout[herdrHandle]{}, err
	}
	layout := result.Layout
	placements := make([]struct {
		Handle herdrHandle       `json:"handle"`
		Rect   types.BackendRect `json:"rect"`
	}, 0, len(layout.Panes))
	for _, pane := range layout.Panes {
		placements = append(placements, struct {
			Handle herdrHandle       `json:"handle"`
			Rect   types.BackendRect `json:"rect"`
		}{
			Handle: herdrHandle(pane.PaneID),
			Rect:   types.BackendRect{Width: pane.Rect.Width, Height: pane.Rect.Height, X: pane.Rect.X, Y: pane.Rect.Y},
		})
	}
	return types.BackendGroupLayout[herdrHandle]{Group: layout.TabID, Placements: placements}, nil
}

// openWorkspace opens a workspace of orch's own, and returns it with its root tab and root pane.
func (b *HerdrBackend) openWorkspace(cwd string, label string, env map[string]string) (types.CreatedHome[herdrHandle], error) {
	args := append([]string{"workspace", "create", "--cwd", cwd, "--no-focus"}, paneEnvFlags(env)...)
	if label != "" {
		args = append(args, "--label", label)
	}
	result, err := herdrJSON(b.cli, args, ParseWorkspaceOpenReply)
	if err != nil {
		return types.CreatedHome[herdrHandle]{}, err
	}
	coordinate, rootGroup, rootHandle := "", "", ""
	if result.Workspace != nil {
		coordinate = result.Workspace.WorkspaceID
	}
	if result.RootPane != nil {
		if result.RootPane.TabID != nil {
			rootGroup = *result.RootPane.TabID
		}
		rootHandle = result.RootPane.PaneID
	}
	if coordinate == "" || rootGroup == "" || rootHandle == "" {
		encoded, _ := json.Marshal(result)
		return types.CreatedHome[herdrHandle]{}, fmt.Errorf("herdr workspace create returned no workspace/root tab/root pane: %s", encoded)
	}
	return types.CreatedHome[herdrHandle]{Coordinate: coordinate, RootGroup: rootGroup, RootHandle: herdrHandle(rootHandle)}, nil
}
