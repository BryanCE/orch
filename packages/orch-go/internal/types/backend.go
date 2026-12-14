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
	Plexer        string  `json:"plexer"`
	Handle        *string `json:"handle,omitempty"`
	PlexerVersion *string `json:"plexerVersion,omitempty"`
}

// PlacementCoordinate is where a placed agent sits, as the environment reports it.
type PlacementCoordinate struct {
	Handle    BackendHandle `json:"handle"`
	Workspace *string       `json:"workspace"`
	Group     *string       `json:"group"`
}

// PlacementRequest asks an environment to place an agent.
type PlacementRequest[Handle BackendHandle] struct {
	Cwd          string            `json:"cwd"`
	Workspace    *string           `json:"workspace,omitempty"`
	Group        *string           `json:"group,omitempty"`
	Split        *BackendSplit     `json:"split,omitempty"`
	TargetHandle *Handle           `json:"targetHandle,omitempty"`
	Env          map[string]string `json:"env,omitempty"`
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
	CoordinateOf(ctx context.Context, handle Handle) (*string, error)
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

// AgentStatusRole waits for an agent status.
type AgentStatusRole[Handle BackendHandle] interface {
	Wait(ctx context.Context, handle Handle, status string, timeoutMs int64) error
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
	Workspace *string           `json:"workspace"`
	Cwd       string            `json:"cwd"`
	Label     *string           `json:"label,omitempty"`
	Env       map[string]string `json:"env,omitempty"`
}

// CreatedGroup is the result of creating a group, including its root place.
type CreatedGroup[Handle BackendHandle] struct {
	Group      orchd.BackendGroup `json:"group"`
	RootHandle Handle             `json:"rootHandle"`
}

// MoveRequest asks to move a place into a group.
type MoveRequest[Handle BackendHandle] struct {
	Handle       Handle       `json:"handle"`
	Group        *string      `json:"group"`
	Split        BackendSplit `json:"split"`
	Against      *Handle      `json:"against,omitempty"`
	TargetHandle *Handle      `json:"targetHandle,omitempty"`
	Label        *string      `json:"label,omitempty"`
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
	Coordinate string  `json:"coordinate"`
	Label      *string `json:"label"`
}

// CreateHomeRequest asks to create a plexer home.
type CreateHomeRequest struct {
	Cwd   string            `json:"cwd"`
	Label *string           `json:"label,omitempty"`
	Env   map[string]string `json:"env,omitempty"`
}

// CreatedHome is a home and its root group and place.
type CreatedHome[Handle BackendHandle] struct {
	Coordinate string `json:"coordinate"`
	RootGroup  string `json:"rootGroup"`
	RootHandle Handle `json:"rootHandle"`
}

// HomeSubject identifies the space or pack a home is opened for.
type HomeSubject struct {
	Kind HomeSubjectKind `json:"kind"`
	ID   string          `json:"id"`
}

// HomeSubjectKind identifies a home subject.
type HomeSubjectKind string

const (
	HomeSubjectSpace HomeSubjectKind = "space"
	HomeSubjectPack  HomeSubjectKind = "pack"
)

func (v HomeSubjectKind) Valid() bool { return v == HomeSubjectSpace || v == HomeSubjectPack }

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
	Version    *string `json:"version"`
	Compatible *bool   `json:"compatible"`
}

// VersionRole reports an environment's integration versions.
type VersionRole interface {
	Installed(ctx context.Context) (*string, error)
	Supported() string
}

// ServerInfoRole reports the server a client talks to.
type ServerInfoRole interface {
	Running(ctx context.Context) (*ServerReport, error)
}

// LogPruningRole prunes an environment's logs.
type LogPruningRole interface {
	Prune(ctx context.Context, cutoff time.Time, liveKeys []string, orchDir OrchDir, logger Logger) (int64, error)
}

// StartRequest asks an environment to launch one process.
type StartRequest struct {
	Argv     []string          `json:"argv"`
	Cwd      *string           `json:"cwd,omitempty"`
	Env      map[string]string `json:"env,omitempty"`
	Detached *bool             `json:"detached,omitempty"`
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

// CaptureRequest selects captured orch-owned output.
type CaptureRequest struct {
	Source *CaptureSource `json:"source,omitempty"`
}

// CaptureSource selects the captured output.
type CaptureSource string

const (
	CaptureSourceStatus CaptureSource = "status"
	CaptureSourceResult CaptureSource = "result"
	CaptureSourceAll    CaptureSource = "all"
)

func (v CaptureSource) Valid() bool {
	return v == CaptureSourceStatus || v == CaptureSourceResult || v == CaptureSourceAll
}

// CapturedOutput is captured output from the orch presence/result protocol.
type CapturedOutput struct {
	Status json.RawMessage `json:"status"`
	Result json.RawMessage `json:"result"`
}

// CaptureRole reads orch-owned captured records.
type CaptureRole interface {
	Read(ctx context.Context, agentID string, request CaptureRequest) (CapturedOutput, error)
}

// BackendSpawnOpts configures a backend launch.
type BackendSpawnOpts struct {
	Form            FormId            `json:"form"`
	Extension       *string           `json:"extension,omitempty"`
	Prompt          *string           `json:"prompt,omitempty"`
	Key             *string           `json:"key,omitempty"`
	Cwd             *string           `json:"cwd,omitempty"`
	Model           *string           `json:"model,omitempty"`
	Thinking        *ThinkingLevel    `json:"thinking,omitempty"`
	PreferredModels []string          `json:"preferredModels,omitempty"`
	OrchDir         OrchDir           `json:"orchDir"`
	Project         string            `json:"project"`
	Env             map[string]string `json:"env,omitempty"`
	Spawner         *string           `json:"spawner,omitempty"`
	Origin          *AgentOrigin      `json:"origin,omitempty"`
	Worktree        *AgentWorktree    `json:"worktree,omitempty"`
	Lane            *Lane             `json:"lane,omitempty"`
	Worker          *bool             `json:"worker,omitempty"`
	Tools           *string           `json:"tools,omitempty"`
	Workers         *WorkerPolicy     `json:"workers,omitempty"`
	Program         []string          `json:"program,omitempty"`
	Name            *string           `json:"name,omitempty"`
	Workspace       *string           `json:"workspace,omitempty"`
	Group           *string           `json:"group,omitempty"`
	Split           *BackendSplit     `json:"split,omitempty"`
	TargetHandle    *BackendHandle    `json:"targetHandle,omitempty"`
	IntoHandle      *BackendHandle    `json:"intoHandle,omitempty"`
}

// SpawnOpts is the part of a backend's spawn options an adapter builds its launch command from:
// TypeScript passes the backend's options where the adapter's are expected.
func (o BackendSpawnOpts) SpawnOpts() SpawnOpts {
	orchDir := o.OrchDir
	return SpawnOpts{
		Key: o.Key, Cwd: o.Cwd, Model: o.Model, Thinking: o.Thinking, PreferredModels: o.PreferredModels,
		OrchDir: &orchDir, Env: o.Env, Tools: o.Tools, Workers: o.Workers, Worker: o.Worker, Extension: o.Extension,
	}
}

// BackendHandleKind distinguishes a placed string handle from a detached process handle.
type BackendHandleKind string

const (
	BackendHandlePlaced   BackendHandleKind = "placed"
	BackendHandleHeadless BackendHandleKind = "headless"
)

// BackendHandle is either a native placed handle or a headless process handle.
type BackendHandle interface{ Kind() BackendHandleKind }

// PlacedHandle is a native coordinate string.
type PlacedHandle string

func (PlacedHandle) Kind() BackendHandleKind { return BackendHandlePlaced }

// BackendId names one supported backend.
type BackendId string

const (
	BackendIdHerdr    BackendId = "herdr"
	BackendIdTmux     BackendId = "tmux"
	BackendIdOrca     BackendId = "orca"
	BackendIdHeadless BackendId = "headless"
	BackendIdHeld     BackendId = "held"
)

func (v BackendId) Valid() bool {
	return v == BackendIdHerdr || v == BackendIdTmux || v == BackendIdOrca || v == BackendIdHeadless || v == BackendIdHeld
}

// PlexerIds lists the terminal multiplexers orch integrates.
var PlexerIds = [...]BackendId{BackendIdHerdr, BackendIdTmux, BackendIdOrca}

// BACKEND_IDS lists every backend: the plexers, then headless and held.
var BACKEND_IDS = [...]BackendId{BackendIdHerdr, BackendIdTmux, BackendIdOrca, BackendIdHeadless, BackendIdHeld}

// BackendSplit is a split direction for placement inside a group.
type BackendSplit string

const (
	BackendSplitDown  BackendSplit = "down"
	BackendSplitRight BackendSplit = "right"
)

func (v BackendSplit) Valid() bool { return v == BackendSplitDown || v == BackendSplitRight }

// BackendZoomMode is a zoom state applied to one place.
type BackendZoomMode string

const (
	BackendZoomModeOn     BackendZoomMode = "on"
	BackendZoomModeOff    BackendZoomMode = "off"
	BackendZoomModeToggle BackendZoomMode = "toggle"
)

func (v BackendZoomMode) Valid() bool {
	return v == BackendZoomModeOn || v == BackendZoomModeOff || v == BackendZoomModeToggle
}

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
	Handle      Handle  `json:"handle"`
	Workspace   *string `json:"workspace"`
	Group       *string `json:"group"`
	GroupLabel  *string `json:"groupLabel"`
	Name        *string `json:"name"`
	Agent       *string `json:"agent"`
	Focused     bool    `json:"focused"`
	Status      *string `json:"status"`
	SessionPath *string `json:"sessionPath"`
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

// Backend is the lifecycle, identity, and control contract shared by every environment.
type Backend[Handle BackendHandle] interface {
	ID() BackendId
	Offers() []StdioKind
	Install() Prerequisite
	IsAvailable(ctx context.Context) (bool, error)
	IsInsideSession() bool
	Spawn(ctx context.Context, adapter AgentAdapter, opts BackendSpawnOpts) (Handle, error)
	Process() ProcessRole[Handle]
	Capture() CaptureRole
	Identity() *EnvironmentIdentityRole
	HandleLookup() *HandleLookupRole[Handle]
	LogPruning() *LogPruningRole
	VersionInfo() *VersionRole
	ServerInfo() *ServerInfoRole
	Placement() *PlacementRole[Handle]
	CommandPlacement() *CommandPlacementRole[Handle]
	PlacementInventory() *PlacementInventoryRole[Handle]
	AgentInput() *AgentInputRole[Handle]
	Foreground() *ForegroundRole[Handle]
	Relaunching() *RelaunchRole[Handle]
	Screen() *ScreenRole[Handle]
	Zooming() *ZoomRole[Handle]
	Labeling() *LabelRole[Handle]
	AgentNaming() *AgentNamingRole[Handle]
	AgentStatus() *AgentStatusRole[Handle]
	GroupHome() *GroupHomeRole[Handle]
	GroupLayout() *GroupLayoutRole[Handle]
	SpaceHome() *SpaceHomeRole[Handle]
}

// ProcessState is the result of probing a process identity.
type ProcessState string

const (
	ProcessStateAlive    ProcessState = "alive"
	ProcessStateDead     ProcessState = "dead"
	ProcessStateReplaced ProcessState = "replaced"
)

func (v ProcessState) Valid() bool {
	return v == ProcessStateAlive || v == ProcessStateDead || v == ProcessStateReplaced
}

// ForegroundProcesses describes processes one agent is running now.
type ForegroundProcesses struct {
	ShellPID      *int64   `json:"shellPid"`
	ForegroundPID *int64   `json:"foregroundPid"`
	Processes     []string `json:"processes"`
}

// TileFirstSplit is how a tab's first split runs.
type TileFirstSplit string

const (
	TileFirstSplitRows        TileFirstSplit = "rows"
	TileFirstSplitColumns     TileFirstSplit = "columns"
	TileFirstSplitLongestEdge TileFirstSplit = "longest-edge"
)

func (v TileFirstSplit) Valid() bool {
	return v == TileFirstSplitRows || v == TileFirstSplitColumns || v == TileFirstSplitLongestEdge
}

// TilePlacement is where the next agent lands in a group.
type TilePlacement struct {
	TargetHandle *BackendHandle `json:"targetHandle,omitempty"`
	Split        BackendSplit   `json:"split"`
}

// LocalProcessRoleDeps are dependencies for local process operations.
type LocalProcessRoleDeps struct {
	IsAlive    func(int64) bool                  `json:"-"`
	StartToken func(int64) *string               `json:"-"`
	Spawn      func(StartRequest) StartedProcess `json:"-"`
	Signal     func(LocalProcess, string)        `json:"-"`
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

// ToolExecutor is one exec seam for every external tool orch drives.
type ToolExecutor func(binary string, args []string, options ExecFileSyncOptionsWithStringEncoding) string
