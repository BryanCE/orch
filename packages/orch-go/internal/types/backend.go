// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript
// file: this one is packages/orch/src/types/backend.ts.
package types

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// DetectedPlexer describes the plexer containing the current process.
type DetectedPlexer struct {
	Plexer        string                 `json:"plexer"`
	Handle        orchd.Optional[string] `json:"handle,omitzero"`
	PlexerVersion orchd.Optional[string] `json:"plexerVersion,omitzero"`
}

// PlacementCoordinate is where a placed agent sits, as the environment reports it.
type PlacementCoordinate struct {
	Handle    BackendHandle          `json:"handle"`
	Workspace orchd.Optional[string] `json:"workspace"`
	Group     orchd.Optional[string] `json:"group"`
}

// PlacementRequest asks an environment to place an agent.
type PlacementRequest[Handle BackendHandle] struct {
	Cwd          string                                    `json:"cwd"`
	Workspace    orchd.Optional[string]                    `json:"workspace,omitzero"`
	Group        orchd.Optional[string]                    `json:"group,omitzero"`
	Split        orchd.Optional[orchd.PaneActionMoveSplit] `json:"split,omitzero"`
	TargetHandle *Handle                                   `json:"targetHandle,omitempty"`
	Env          map[string]string                         `json:"env,omitempty"`
}

// Placement is a newly opened place.
type Placement[Handle BackendHandle] struct {
	Handle Handle `json:"handle"`
}

// PlacementRole opens and closes a place.
type PlacementRole[Handle BackendHandle] interface {
	Open(ctx context.Context, request PlacementRequest[Handle]) (Placement[Handle], error)
	Close(ctx context.Context, handle Handle) error
}

// CommandPlacementRequest asks a place to run a command.
type CommandPlacementRequest[Handle BackendHandle] struct {
	PlacementRequest[Handle]
	Command    []string `json:"command"`
	IntoHandle *Handle  `json:"intoHandle,omitempty"`
}

// CommandPlacementRole opens a place that runs a command.
type CommandPlacementRole[Handle BackendHandle] interface {
	Open(ctx context.Context, request CommandPlacementRequest[Handle]) (Placement[Handle], error)
}

// PlacementInventoryRole reports currently placed agents and their coordinates.
type PlacementInventoryRole[Handle BackendHandle] interface {
	Current(ctx context.Context) (*PlacementCoordinate, error)
	List(ctx context.Context) ([]BackendTarget[Handle], error)
	CoordinateOf(ctx context.Context, handle Handle) (orchd.Optional[string], error)
}

// AgentInputRole sends input to an agent's place.
type AgentInputRole[Handle BackendHandle] interface {
	Shell() ShellDialect
	Submit(ctx context.Context, handle Handle, text string) error
	SendKeys(ctx context.Context, handle Handle, keys []string) error
	Focus(ctx context.Context, handle Handle) error
}

// ForegroundRole reads processes visible in a place.
type ForegroundRole[Handle BackendHandle] interface {
	Read(ctx context.Context, handle Handle) (ForegroundProcesses, error)
}

// ScreenRole reads a place's screen.
type ScreenRole[Handle BackendHandle] interface {
	Read(ctx context.Context, handle Handle, lines int) (string, error)
}

// ZoomRole controls the zoom state of a place.
type ZoomRole[Handle BackendHandle] interface {
	SetZoom(ctx context.Context, handle Handle, mode BackendZoomMode) error
}

// LabelRole sets a place's display label.
type LabelRole[Handle BackendHandle] interface {
	SetLabel(ctx context.Context, handle Handle, name string) error
}

// AgentNamingRole renames an agent.
type AgentNamingRole[Handle BackendHandle] interface {
	RenameAgent(ctx context.Context, handle Handle, name string) error
}

// RelaunchRole restarts the program an agent's place runs.
type RelaunchRole[Handle BackendHandle] interface {
	Relaunch(ctx context.Context, handle Handle, argv []string, opts BackendSpawnOpts) (RelaunchedProcess[Handle], error)
}

// RelaunchedProcess is the handle and process returned by a relaunch.
type RelaunchedProcess[Handle BackendHandle] struct {
	Handle  Handle       `json:"handle"`
	Process LocalProcess `json:"process"`
}

// CreateGroupRequest asks a plexer to create one group.
type CreateGroupRequest struct {
	Workspace orchd.Optional[string] `json:"workspace"`
	Cwd       string                 `json:"cwd"`
	Label     orchd.Optional[string] `json:"label,omitzero"`
	Env       map[string]string      `json:"env,omitempty"`
}

// CreatedGroup is the result of creating a group, including its root place.
type CreatedGroup[Handle BackendHandle] struct {
	Group      orchd.BackendGroup `json:"group"`
	RootHandle Handle             `json:"rootHandle"`
}

// MoveRequest asks to move a place into a group.
type MoveRequest[Handle BackendHandle] struct {
	Handle       Handle                 `json:"handle"`
	Group        orchd.Optional[string] `json:"group"`
	Split        BackendSplit           `json:"split"`
	Against      *Handle                `json:"against,omitempty"`
	TargetHandle *Handle                `json:"targetHandle,omitempty"`
	Label        orchd.Optional[string] `json:"label,omitzero"`
}

// GroupHomeRole inventories and mutates groups.
type GroupHomeRole[Handle BackendHandle] interface {
	List(ctx context.Context) ([]orchd.BackendGroup, error)
	Create(ctx context.Context, request CreateGroupRequest) (CreatedGroup[Handle], error)
	Rename(ctx context.Context, coordinate string, label string) error
	Close(ctx context.Context, coordinate string) error
	Focus(ctx context.Context, coordinate string) error
	Move(ctx context.Context, request MoveRequest[Handle]) error
}

// GroupLayoutRole reads the geometry of a group.
type GroupLayoutRole[Handle BackendHandle] interface {
	Read(ctx context.Context, coordinate string) (BackendGroupLayout[Handle], error)
}

// PlexerHome is one plexer home coordinate belonging to a space or pack.
type PlexerHome struct {
	Coordinate string                 `json:"coordinate"`
	Label      orchd.Optional[string] `json:"label"`
}

// CreateHomeRequest asks to create a plexer home.
type CreateHomeRequest struct {
	Cwd   string                 `json:"cwd"`
	Label orchd.Optional[string] `json:"label,omitzero"`
	Env   map[string]string      `json:"env,omitempty"`
}

// CreatedHome is a home and its root group and place.
type CreatedHome[Handle BackendHandle] struct {
	Coordinate string `json:"coordinate"`
	RootGroup  string `json:"rootGroup"`
	RootHandle Handle `json:"rootHandle"`
}

// HomeSubject is the space or the pack a home is opened for: a SpaceHome or a PackHome.
type HomeSubject interface {
	// Key is the subject's kind ("space" or "pack") and its id, as a home label and a home row write them.
	Key() (kind, id string)
	homeSubject()
}

// SpaceHome is the home of a space.
type SpaceHome struct{ Space SpaceId }

// PackHome is the home of a pack, which its root agent names.
type PackHome struct{ Root AgentId }

// Key is "space" and the space id.
func (h SpaceHome) Key() (kind, id string) { return "space", string(h.Space) }

// Key is "pack" and the root agent id.
func (h PackHome) Key() (kind, id string) { return "pack", string(h.Root) }

func (SpaceHome) homeSubject() {}
func (PackHome) homeSubject()  {}

// ParseHomeSubject reads the wire shape {"kind": "space"|"pack", "id": "..."}.
func ParseHomeSubject(raw []byte) (HomeSubject, error) {
	var head struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		return nil, err
	}
	switch head.Kind {
	case "space":
		var space struct {
			ID SpaceId `json:"id"`
		}
		err := json.Unmarshal(raw, &space)
		return SpaceHome{Space: space.ID}, err
	case "pack":
		var pack struct {
			ID AgentId `json:"id"`
		}
		err := json.Unmarshal(raw, &pack)
		return PackHome{Root: pack.ID}, err
	default:
		return nil, fmt.Errorf("home subject kind %q is not space or pack", head.Kind)
	}
}

// SpaceHomeRole inventories and mutates homes for spaces and packs.
type SpaceHomeRole[Handle BackendHandle] interface {
	List(ctx context.Context) ([]PlexerHome, error)
	Create(ctx context.Context, subject HomeSubject, request CreateHomeRequest) (CreatedHome[Handle], error)
	Rename(ctx context.Context, coordinate string, label string) error
	Close(ctx context.Context, coordinate string) error
	Focus(ctx context.Context, coordinate string) error
}

// EnvironmentIdentityRole reports the identity of the calling process.
type EnvironmentIdentityRole interface{ Current(id *string) *AgentId }

// HandleLookupRole resolves a local agent to this environment's native handle.
type HandleLookupRole[Handle BackendHandle] interface {
	HandleFor(ctx context.Context, agent HereAgent, orchDir OrchDir) (*Handle, error)
}

// ServerReport describes an environment's running server.
type ServerReport struct {
	Version    orchd.Optional[string] `json:"version"`
	Compatible orchd.Optional[bool]   `json:"compatible"`
}

// VersionRole reports an environment's integration versions.
type VersionRole interface {
	Installed(ctx context.Context) (orchd.Optional[string], error)
	Supported() string
}

// ServerInfoRole reports the server a client talks to.
type ServerInfoRole interface {
	Running(ctx context.Context) (*ServerReport, error)
}

// LogPruningRole prunes an environment's logs older than cutoff, keeping every log of liveKeys, and
// answers how many it removed.
type LogPruningRole func(ctx context.Context, cutoff time.Time, liveKeys []string, orchDir OrchDir, logger Logger) (int64, error)

// StartRequest asks an environment to launch one process.
type StartRequest struct {
	Argv     []string               `json:"argv"`
	Cwd      orchd.Optional[string] `json:"cwd,omitzero"`
	Env      map[string]string      `json:"env,omitempty"`
	Detached orchd.Optional[bool]   `json:"detached,omitzero"`
}

// StartedProcess is a process identity returned at launch with its start token.
type StartedProcess struct {
	LocalProcess
	StartToken string `json:"startToken"`
}

// ProcessRole starts, probes, and signals local processes.
type ProcessRole[Handle BackendHandle] interface {
	Start(ctx context.Context, request StartRequest) (StartedProcess, error)
	Running(ctx context.Context, handle Handle) (LocalProcess, error)
	State(ctx context.Context, process LocalProcess) (ProcessState, error)
	Kill(ctx context.Context, process LocalProcess, signal string) error
}

// BackendSpawnOpts configures a backend launch.
type BackendSpawnOpts struct {
	Form            FormId                                    `json:"form"`
	Extension       orchd.Optional[string]                    `json:"extension,omitzero"`
	Prompt          orchd.Optional[string]                    `json:"prompt,omitzero"`
	Key             orchd.Optional[string]                    `json:"key,omitzero"`
	Cwd             string                                    `json:"cwd,omitempty"`
	Model           orchd.Optional[string]                    `json:"model,omitzero"`
	Thinking        orchd.Optional[orchd.ThinkingLevel]       `json:"thinking,omitzero"`
	PreferredModels []string                                  `json:"preferredModels,omitempty"`
	OrchDir         OrchDir                                   `json:"orchDir"`
	Project         string                                    `json:"project"`
	Env             map[string]string                         `json:"env,omitempty"`
	Spawner         orchd.Optional[string]                    `json:"spawner,omitzero"`
	Origin          *AgentOrigin                              `json:"origin,omitempty"`
	Worktree        *AgentWorktree                            `json:"worktree,omitempty"`
	Lane            orchd.Optional[Lane]                      `json:"lane,omitzero"`
	Worker          orchd.Optional[bool]                      `json:"worker,omitzero"`
	Tools           orchd.Optional[string]                    `json:"tools,omitzero"`
	Workers         *WorkerPolicy                             `json:"workers,omitempty"`
	Program         []string                                  `json:"program,omitempty"`
	Name            orchd.Optional[string]                    `json:"name,omitzero"`
	Workspace       orchd.Optional[string]                    `json:"workspace,omitzero"`
	Group           orchd.Optional[string]                    `json:"group,omitzero"`
	Split           orchd.Optional[orchd.PaneActionMoveSplit] `json:"split,omitzero"`
	TargetHandle    *BackendHandle                            `json:"targetHandle,omitempty"`
	IntoHandle      *BackendHandle                            `json:"intoHandle,omitempty"`
}

// SpawnOpts is the part of a backend's spawn options an adapter builds its launch command from:
// TypeScript passes the backend's options where the adapter's are expected.
func (o BackendSpawnOpts) SpawnOpts() SpawnOpts {
	opts := o.HeadlessOpts()
	opts.Worker, opts.Extension = o.Worker, o.Extension
	return opts
}

// HeadlessOpts is the part a headless launch passes its adapter: no worker role and no extension.
func (o BackendSpawnOpts) HeadlessOpts() SpawnOpts {
	return SpawnOpts{
		Key: o.Key, Cwd: o.Cwd, Model: o.Model, Thinking: o.Thinking, PreferredModels: o.PreferredModels,
		OrchDir: orchd.Some(o.OrchDir), Env: o.Env, Tools: o.Tools, Workers: o.Workers,
	}
}

// backendHandleKind distinguishes a placed string handle from a detached process handle.
type backendHandleKind string

const (
	backendHandlePlaced   backendHandleKind = "placed"
	backendHandleHeadless backendHandleKind = "headless"
)

// BackendHandle is either a native placed handle or a headless process handle.
type BackendHandle interface {
	Kind() backendHandleKind
	isBackendHandle()
}

// PlacedHandle is a native coordinate string.
type PlacedHandle string

func (PlacedHandle) Kind() backendHandleKind { return backendHandlePlaced }
func (PlacedHandle) isBackendHandle()        {}

// BackendId names one supported backend.
type BackendId = orchd.BackendId

const (
	BackendIdHerdr    = orchd.BackendIdHerdr
	BackendIdTmux     = orchd.BackendIdTmux
	BackendIdOrca     = orchd.BackendIdOrca
	BackendIdHeadless = orchd.BackendIdHeadless
	BackendIdHeld     = orchd.BackendIdHeld
)

// IsPlexer says whether a backend is a terminal multiplexer orch integrates.
func IsPlexer(id BackendId) bool {
	switch id {
	case BackendIdHerdr, BackendIdTmux, BackendIdOrca:
		return true
	case BackendIdHeadless, BackendIdHeld:
		return false
	}
	return false
}

// BackendSplit is the protocol split direction for placement inside a group.
type BackendSplit = orchd.PaneActionMoveSplit

const (
	BackendSplitDown  BackendSplit = orchd.PaneActionMoveSplitDown
	BackendSplitRight BackendSplit = orchd.PaneActionMoveSplitRight
)

// BackendZoomMode is a zoom state applied to one place.
type BackendZoomMode = orchd.ZoomMode

// RoleOf is a role value as a backend's accessor hands it out.
func RoleOf[R any](role R) *R { return &role }

// BackendRect is the geometry of one place inside a group layout.
type BackendRect struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
}

// BackendTarget is one live target visible to a backend.
type BackendTarget[Handle BackendHandle] struct {
	Handle      Handle                 `json:"handle"`
	Workspace   orchd.Optional[string] `json:"workspace"`
	Group       orchd.Optional[string] `json:"group"`
	GroupLabel  orchd.Optional[string] `json:"groupLabel"`
	Name        orchd.Optional[string] `json:"name"`
	Agent       orchd.Optional[string] `json:"agent"`
	Focused     bool                   `json:"focused"`
	SessionPath orchd.Optional[string] `json:"sessionPath"`
}

// BackendPlacement is one handle's cell in a group layout.
type BackendPlacement[Handle BackendHandle] struct {
	Handle Handle      `json:"handle"`
	Rect   BackendRect `json:"rect"`
}

// BackendGroupLayout is the geometry of every place in one group.
type BackendGroupLayout[Handle BackendHandle] struct {
	Group      string                     `json:"group"`
	Placements []BackendPlacement[Handle] `json:"placements"`
}

// LayoutOf is group's layout with one placement for each item, in order, as place gives it.
func LayoutOf[Handle BackendHandle, Item any](group string, items []Item, place func(index int, item Item) (Handle, BackendRect)) BackendGroupLayout[Handle] {
	placements := make([]BackendPlacement[Handle], 0, len(items))
	for index, item := range items {
		handle, rect := place(index, item)
		placements = append(placements, BackendPlacement[Handle]{Handle: handle, Rect: rect})
	}
	return BackendGroupLayout[Handle]{Group: group, Placements: placements}
}

// NonEmptyLayout returns a group's layout from the items a read gave, or the read's error, or
// reports the named empty group.
func NonEmptyLayout[Handle BackendHandle, Item any](group string, items []Item, readErr error, empty string, place func(index int, item Item) (Handle, BackendRect)) (BackendGroupLayout[Handle], error) {
	if readErr != nil {
		return BackendGroupLayout[Handle]{}, readErr
	}
	if len(items) == 0 {
		return BackendGroupLayout[Handle]{}, fmt.Errorf("%s %s", empty, group)
	}
	return LayoutOf(group, items, place), nil
}

// BackendRoles is each capability a backend has beyond spawning. A nil role is one it lacks: a caller
// branches on the role, never on the backend.
type BackendRoles[Handle BackendHandle] struct {
	HandleLookup       *HandleLookupRole[Handle]
	LogPruning         *LogPruningRole
	VersionInfo        *VersionRole
	ServerInfo         *ServerInfoRole
	Placement          *PlacementRole[Handle]
	CommandPlacement   *CommandPlacementRole[Handle]
	PlacementInventory *PlacementInventoryRole[Handle]
	AgentInput         *AgentInputRole[Handle]
	Foreground         *ForegroundRole[Handle]
	Relaunching        *RelaunchRole[Handle]
	Screen             *ScreenRole[Handle]
	Zooming            *ZoomRole[Handle]
	Labeling           *LabelRole[Handle]
	AgentNaming        *AgentNamingRole[Handle]
	GroupHome          *GroupHomeRole[Handle]
	GroupLayout        *GroupLayoutRole[Handle]
	SpaceHome          *SpaceHomeRole[Handle]
}

// Backend is the lifecycle, identity, and control contract shared by every environment.
type Backend[Handle BackendHandle] interface {
	ID() BackendId
	Offers() []StdioKind
	Install() Prerequisite
	IsAvailable(ctx context.Context) (bool, error)
	IsInsideSession() bool
	Spawn(ctx context.Context, adapter AgentAdapter, opts BackendSpawnOpts) (Handle, error)
	Process() ProcessRole[Handle]
	Identity() *EnvironmentIdentityRole
	// Roles is what this backend can do beyond spawning: a nil role is a capability it lacks.
	Roles() BackendRoles[Handle]
}

// ProcessState is the result of probing a process identity.
type ProcessState string

const (
	ProcessStateAlive    ProcessState = "alive"
	ProcessStateDead     ProcessState = "dead"
	ProcessStateReplaced ProcessState = "replaced"
)

// ForegroundProcesses describes processes one agent is running now.
type ForegroundProcesses struct {
	ShellPID      orchd.Optional[int64] `json:"shellPid"`
	ForegroundPID orchd.Optional[int64] `json:"foregroundPid"`
	Processes     []string              `json:"processes"`
}

// TileFirstSplit is how a tab's first split runs.
type TileFirstSplit = orchd.TileFirstSplit

const (
	tileFirstSplitRows        = orchd.Rows
	tileFirstSplitColumns     = orchd.Columns
	tileFirstSplitLongestEdge = orchd.LongestEdge
)

// TilePlacement is where the next agent lands in a group.
type TilePlacement struct {
	TargetHandle *BackendHandle `json:"targetHandle,omitempty"`
	Split        BackendSplit   `json:"split"`
}

// ToolExecRecord records one external tool command attempt.
type ToolExecRecord struct {
	Binary    string   `json:"binary"`
	Args      []string `json:"args"`
	Attempt   int64    `json:"attempt"`
	OK        bool     `json:"ok"`
	ElapsedMs int64    `json:"elapsedMs"`
}

// ExecFileSyncOptionsWithStringEncoding is the subset boundary for execFileSync options.
type ExecFileSyncOptionsWithStringEncoding map[string]json.RawMessage
