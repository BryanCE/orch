# B1: changed backend port methods

Decided per method from packages/orch/src/backends/ (tmux, herdr, orca, headless), packages/orch/src/presence/roles.ts and packages/orch/src/backends/shell-ready.ts, tiling.ts. A method that runs a plexer or harness CLI, starts or signals a process, reads a file or store, sleeps, or throws gets `ctx context.Context` first and `error` last. Declarations live in packages/orch-go/internal/types/backend.go.

## Changed methods (Interface.Method: old -> new)

PlacementRole.Open: Open(request PlacementRequest[Handle]) Placement[Handle] -> Open(ctx context.Context, request PlacementRequest[Handle]) (Placement[Handle], error)
PlacementRole.Close: Close(handle Handle) -> Close(ctx context.Context, handle Handle) error
CommandPlacementRole.Open: Open(request CommandPlacementRequest[Handle]) Placement[Handle] -> Open(ctx context.Context, request CommandPlacementRequest[Handle]) (Placement[Handle], error)
PlacementInventoryRole.Current: Current() *PlacementCoordinate -> Current(ctx context.Context) (*PlacementCoordinate, error)
PlacementInventoryRole.List: List() []BackendTarget[Handle] -> List(ctx context.Context) ([]BackendTarget[Handle], error)
PlacementInventoryRole.CoordinateOf: CoordinateOf(handle Handle) *string -> CoordinateOf(ctx context.Context, handle Handle) (*string, error)
AgentInputRole.Submit: Submit(handle Handle, text string) -> Submit(ctx context.Context, handle Handle, text string) error
AgentInputRole.SendKeys: SendKeys(handle Handle, keys []string) -> SendKeys(ctx context.Context, handle Handle, keys []string) error
AgentInputRole.Focus: Focus(handle Handle) -> Focus(ctx context.Context, handle Handle) error
ForegroundRole.Read: Read(handle Handle) ForegroundProcesses -> Read(ctx context.Context, handle Handle) (ForegroundProcesses, error)
ScreenRole.Read: Read(handle Handle, lines int) string -> Read(ctx context.Context, handle Handle, lines int) (string, error)
ZoomRole.SetZoom: SetZoom(handle Handle, mode BackendZoomMode) -> SetZoom(ctx context.Context, handle Handle, mode BackendZoomMode) error
LabelRole.SetLabel: SetLabel(handle Handle, name string) -> SetLabel(ctx context.Context, handle Handle, name string) error
AgentNamingRole.RenameAgent: RenameAgent(handle Handle, name string) -> RenameAgent(ctx context.Context, handle Handle, name string) error
AgentStatusRole.Wait: Wait(handle Handle, status string, timeoutMs int64) -> Wait(ctx context.Context, handle Handle, status string, timeoutMs int64) error
GroupHomeRole.List: List() []orchd.BackendGroup -> List(ctx context.Context) ([]orchd.BackendGroup, error)
GroupHomeRole.Create: Create(request CreateGroupRequest) CreatedGroup[Handle] -> Create(ctx context.Context, request CreateGroupRequest) (CreatedGroup[Handle], error)
GroupHomeRole.Rename: Rename(coordinate string, label string) -> Rename(ctx context.Context, coordinate string, label string) error
GroupHomeRole.Close: Close(coordinate string) -> Close(ctx context.Context, coordinate string) error
GroupHomeRole.Focus: Focus(coordinate string) -> Focus(ctx context.Context, coordinate string) error
GroupHomeRole.Move: Move(request MoveRequest[Handle]) -> Move(ctx context.Context, request MoveRequest[Handle]) error
GroupLayoutRole.Read: Read(coordinate string) BackendGroupLayout[Handle] -> Read(ctx context.Context, coordinate string) (BackendGroupLayout[Handle], error)
SpaceHomeRole.List: List() []PlexerHome -> List(ctx context.Context) ([]PlexerHome, error)
SpaceHomeRole.Create: Create(subject HomeSubject, request CreateHomeRequest) CreatedHome[Handle] -> Create(ctx context.Context, subject HomeSubject, request CreateHomeRequest) (CreatedHome[Handle], error)
SpaceHomeRole.Rename: Rename(coordinate string, label string) -> Rename(ctx context.Context, coordinate string, label string) error
SpaceHomeRole.Close: Close(coordinate string) -> Close(ctx context.Context, coordinate string) error
SpaceHomeRole.Focus: Focus(coordinate string) -> Focus(ctx context.Context, coordinate string) error
HandleLookupRole.HandleFor: HandleFor(agent HereAgent, orchDir OrchDir) *Handle -> HandleFor(ctx context.Context, agent HereAgent, orchDir OrchDir) (*Handle, error)
VersionRole.Installed: Installed() *string -> Installed(ctx context.Context) (*string, error)
ServerInfoRole.Running: Running() *ServerReport -> Running(ctx context.Context) (*ServerReport, error)
ProcessRole.Start: Start(request StartRequest) StartedProcess -> Start(ctx context.Context, request StartRequest) (StartedProcess, error)
ProcessRole.Running: Running(handle Handle) LocalProcess -> Running(ctx context.Context, handle Handle) (LocalProcess, error)
ProcessRole.State: State(process LocalProcess) ProcessState -> State(ctx context.Context, process LocalProcess) (ProcessState, error)
ProcessRole.Kill: Kill(process LocalProcess, signal string) -> Kill(ctx context.Context, process LocalProcess, signal string) error
Backend.IsAvailable: IsAvailable() bool -> IsAvailable(ctx context.Context) (bool, error)
Backend.Spawn: Spawn(adapter AgentAdapter, opts BackendSpawnOpts) Handle -> Spawn(ctx context.Context, adapter AgentAdapter, opts BackendSpawnOpts) (Handle, error)

## Kept (already ctx and error, or a value the object holds)

RelaunchRole.Relaunch, LogPruningRole.Prune, CaptureRole.Read: already `ctx` and `error`, unchanged.
Backend.IsInsideSession: reads only the environment, never throws.
AgentInputRole.Shell: a value the role holds.
VersionRole.Supported: a constant the integration declares.
EnvironmentIdentityRole.Current: reads only the environment and the id it is given.
Backend.ID, Offers, Install and the role getters: values the object holds.

## Implementations and callers changed

packages/orch-go/internal/backends/process.go: LocalProcessRole.Start, Running, State, Kill take ctx and return error. Each checks ctx.Err() first. Kill calls State with ctx.
packages/orch-go/internal/backends/process_test.go: TestLocalProcessRoleUsesInjectedDependencies calls the new signatures with context.Background().
packages/orch-go/internal/backends/shell-ready.go: ForegroundOf(ctx, backend, handle) (ForegroundProcesses, error).
packages/orch-go/internal/backends/shell-ready_test.go: foregroundRole.Read and the ForegroundOf call use the new signatures.
packages/orch-go/internal/backends/tiling.go: ReadGroupLayout(ctx, role, group) (BackendGroupLayout, error); NextTilePlacement(ctx, role, group, policy) (TilePlacement, error).
packages/orch-go/internal/backends/tiling_test.go: layoutRole.Read and the two calls use the new signatures.
packages/orch-go/internal/queue/claim.go: agentMayClaim compared *string to string, which vet named. Now `task.ScopeAgentId != nil && *task.ScopeAgentId == agentID`, the TypeScript `scopeAgentId === agentId` with a null scope never matching.

No implementation outside backends/ calls these interface methods. The Go herdr, tmux and orca packages hold CLI wrappers only and do not implement the interfaces yet.

## Vet state

go vet ./internal/backends/... ./internal/presence/...: clean.
go vet on ./internal/daemon/... and ./internal/agent/... stops at packages/orch-go/internal/protocol/wire: undefined orchd.RouteField and orchd.SchemasJSON (generated, not B1). daemon/server/handlers/self is a second package clause in one directory (T25).
