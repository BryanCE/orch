package registry

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// A registered backend is generic over its own handle type. The registry hands every caller the same
// backend with the handle erased to types.BackendHandle: each role below wraps one typed role and turns
// the handle a caller passes back into the backend's own type before it calls the role.

// convert turns the erased handle a caller passes back into a backend's own handle type.
type convert[Handle types.BackendHandle] func(types.BackendHandle) (Handle, error)

// placedOf is the handle as a placed handle, the one handle type of every plexer backend.
func placedOf(handle types.BackendHandle) (types.PlacedHandle, error) {
	switch held := handle.(type) {
	case types.PlacedHandle:
		return held, nil
	case types.HeadlessHandle:
	}
	return "", fmt.Errorf("handle %v is not a handle of this backend", handle)
}

// headlessOf is the handle as a headless handle, the handle type of the headless backend.
func headlessOf(handle types.BackendHandle) (types.HeadlessHandle, error) {
	switch held := handle.(type) {
	case types.HeadlessHandle:
		return held, nil
	case types.PlacedHandle:
	}
	return types.HeadlessHandle{}, fmt.Errorf("handle %v is not a handle of this backend", handle)
}

// placedNamed is the placed handle the text of a pane names.
func placedNamed(text string) (types.PlacedHandle, error) { return types.PlacedHandle(text), nil }

// headlessNamed refuses a pane's text: a headless agent has no pane to name.
func headlessNamed(text string) (types.HeadlessHandle, error) {
	return types.HeadlessHandle{}, fmt.Errorf("this backend has no placed handle to name with %q", text)
}

// handlePtrOf turns an optional erased handle into the backend's own handle type.
func handlePtrOf[Handle types.BackendHandle](of convert[Handle], handle *types.BackendHandle) (*Handle, error) {
	if handle == nil {
		return nil, nil
	}
	typed, err := of(*handle)
	if err != nil {
		return nil, err
	}
	return &typed, nil
}

// erasedPtr turns an optional typed handle into an erased one.
func erasedPtr[Handle types.BackendHandle](handle *Handle) *types.BackendHandle {
	if handle == nil {
		return nil
	}
	erased := types.BackendHandle(*handle)
	return &erased
}

func (r registered[Handle]) Offers() []types.StdioKind { return r.backend.Offers() }

func (r registered[Handle]) Install() types.Prerequisite { return r.backend.Install() }

func (r registered[Handle]) Spawn(ctx context.Context, adapter types.AgentAdapter, opts types.BackendSpawnOpts) (types.BackendHandle, error) {
	handle, err := r.backend.Spawn(ctx, adapter, opts)
	if err != nil {
		return nil, err
	}
	return handle, nil
}

// RunningProcess is the running process of the pane a handle names.
func (r registered[Handle]) RunningProcess(ctx context.Context, handle string) (types.LocalProcess, error) {
	typed, err := r.named(handle)
	if err != nil {
		return types.LocalProcess{}, err
	}
	return r.backend.Process().Running(ctx, typed)
}

func (r registered[Handle]) Process() types.ProcessRole[types.BackendHandle] {
	return processRole[Handle]{role: r.backend.Process(), of: r.of}
}

func (r registered[Handle]) Identity() *types.EnvironmentIdentityRole { return r.backend.Identity() }

func (r registered[Handle]) handleLookup() *types.HandleLookupRole[types.BackendHandle] {
	role := r.backend.Roles().HandleLookup
	if role == nil || *role == nil {
		return nil
	}
	var erased types.HandleLookupRole[types.BackendHandle] = handleLookupRole[Handle]{role: *role, of: r.of}
	return &erased
}

func (r registered[Handle]) logPruning() *types.LogPruningRole { return r.backend.Roles().LogPruning }

func (r registered[Handle]) versionInfo() *types.VersionRole { return r.backend.Roles().VersionInfo }

func (r registered[Handle]) serverInfo() *types.ServerInfoRole { return r.backend.Roles().ServerInfo }

func (r registered[Handle]) placement() *types.PlacementRole[types.BackendHandle] {
	role := r.backend.Roles().Placement
	if role == nil || *role == nil {
		return nil
	}
	var erased types.PlacementRole[types.BackendHandle] = placementRole[Handle]{role: *role, of: r.of}
	return &erased
}

func (r registered[Handle]) commandPlacement() *types.CommandPlacementRole[types.BackendHandle] {
	role := r.backend.Roles().CommandPlacement
	if role == nil || *role == nil {
		return nil
	}
	var erased types.CommandPlacementRole[types.BackendHandle] = commandPlacementRole[Handle]{role: *role, of: r.of}
	return &erased
}

func (r registered[Handle]) placementInventory() *types.PlacementInventoryRole[types.BackendHandle] {
	role := r.backend.Roles().PlacementInventory
	if role == nil || *role == nil {
		return nil
	}
	var erased types.PlacementInventoryRole[types.BackendHandle] = placementInventoryRole[Handle]{role: *role, of: r.of}
	return &erased
}

func (r registered[Handle]) agentInput() *types.AgentInputRole[types.BackendHandle] {
	role := r.backend.Roles().AgentInput
	if role == nil || *role == nil {
		return nil
	}
	var erased types.AgentInputRole[types.BackendHandle] = agentInputRole[Handle]{role: *role, of: r.of}
	return &erased
}

func (r registered[Handle]) Foreground() *types.ForegroundRole[types.BackendHandle] {
	role := r.backend.Roles().Foreground
	if role == nil || *role == nil {
		return nil
	}
	var erased types.ForegroundRole[types.BackendHandle] = foregroundRole[Handle]{role: *role, of: r.of}
	return &erased
}

func (r registered[Handle]) relaunching() *types.RelaunchRole[types.BackendHandle] {
	role := r.backend.Roles().Relaunching
	if role == nil || *role == nil {
		return nil
	}
	var erased types.RelaunchRole[types.BackendHandle] = relaunchRole[Handle]{role: *role, of: r.of}
	return &erased
}

func (r registered[Handle]) screen() *types.ScreenRole[types.BackendHandle] {
	role := r.backend.Roles().Screen
	if role == nil || *role == nil {
		return nil
	}
	var erased types.ScreenRole[types.BackendHandle] = screenRole[Handle]{role: *role, of: r.of}
	return &erased
}

func (r registered[Handle]) zooming() *types.ZoomRole[types.BackendHandle] {
	role := r.backend.Roles().Zooming
	if role == nil || *role == nil {
		return nil
	}
	var erased types.ZoomRole[types.BackendHandle] = zoomRole[Handle]{role: *role, of: r.of}
	return &erased
}

func (r registered[Handle]) labeling() *types.LabelRole[types.BackendHandle] {
	role := r.backend.Roles().Labeling
	if role == nil || *role == nil {
		return nil
	}
	var erased types.LabelRole[types.BackendHandle] = labelRole[Handle]{role: *role, of: r.of}
	return &erased
}

func (r registered[Handle]) agentNaming() *types.AgentNamingRole[types.BackendHandle] {
	role := r.backend.Roles().AgentNaming
	if role == nil || *role == nil {
		return nil
	}
	var erased types.AgentNamingRole[types.BackendHandle] = agentNamingRole[Handle]{role: *role, of: r.of}
	return &erased
}

func (r registered[Handle]) groupHome() *types.GroupHomeRole[types.BackendHandle] {
	role := r.backend.Roles().GroupHome
	if role == nil || *role == nil {
		return nil
	}
	var erased types.GroupHomeRole[types.BackendHandle] = groupHomeRole[Handle]{role: *role, of: r.of}
	return &erased
}

func (r registered[Handle]) groupLayout() *types.GroupLayoutRole[types.BackendHandle] {
	role := r.backend.Roles().GroupLayout
	if role == nil || *role == nil {
		return nil
	}
	var erased types.GroupLayoutRole[types.BackendHandle] = groupLayoutRole[Handle]{role: *role, of: r.of}
	return &erased
}

func (r registered[Handle]) spaceHome() *types.SpaceHomeRole[types.BackendHandle] {
	role := r.backend.Roles().SpaceHome
	if role == nil || *role == nil {
		return nil
	}
	var erased types.SpaceHomeRole[types.BackendHandle] = spaceHomeRole[Handle]{role: *role, of: r.of}
	return &erased
}

type processRole[Handle types.BackendHandle] struct {
	role types.ProcessRole[Handle]
	of   convert[Handle]
}

func (r processRole[Handle]) Start(ctx context.Context, request types.StartRequest) (types.StartedProcess, error) {
	return r.role.Start(ctx, request)
}

func (r processRole[Handle]) Running(ctx context.Context, handle types.BackendHandle) (types.LocalProcess, error) {
	typed, err := r.of(handle)
	if err != nil {
		return types.LocalProcess{}, err
	}
	return r.role.Running(ctx, typed)
}

func (r processRole[Handle]) State(ctx context.Context, process types.LocalProcess) (types.ProcessState, error) {
	return r.role.State(ctx, process)
}

func (r processRole[Handle]) Kill(ctx context.Context, process types.LocalProcess, signal string) error {
	return r.role.Kill(ctx, process, signal)
}

type handleLookupRole[Handle types.BackendHandle] struct {
	role types.HandleLookupRole[Handle]
	of   convert[Handle]
}

func (r handleLookupRole[Handle]) HandleFor(ctx context.Context, agent types.HereAgent, orchDir types.OrchDir) (*types.BackendHandle, error) {
	handle, err := r.role.HandleFor(ctx, agent, orchDir)
	if err != nil {
		return nil, err
	}
	return erasedPtr(handle), nil
}

type placementRole[Handle types.BackendHandle] struct {
	role types.PlacementRole[Handle]
	of   convert[Handle]
}

func (r placementRole[Handle]) Open(ctx context.Context, request types.PlacementRequest[types.BackendHandle]) (types.Placement[types.BackendHandle], error) {
	typedRequest, err := placementRequestOf(r.of, request)
	if err != nil {
		return types.Placement[types.BackendHandle]{}, err
	}
	placed, err := r.role.Open(ctx, typedRequest)
	if err != nil {
		return types.Placement[types.BackendHandle]{}, err
	}
	return types.Placement[types.BackendHandle]{Handle: placed.Handle}, nil
}

func (r placementRole[Handle]) Close(ctx context.Context, handle types.BackendHandle) error {
	typed, err := r.of(handle)
	if err != nil {
		return err
	}
	return r.role.Close(ctx, typed)
}

func placementRequestOf[Handle types.BackendHandle](of convert[Handle], request types.PlacementRequest[types.BackendHandle]) (types.PlacementRequest[Handle], error) {
	target, err := handlePtrOf(of, request.TargetHandle)
	if err != nil {
		return types.PlacementRequest[Handle]{}, err
	}
	return types.PlacementRequest[Handle]{Cwd: request.Cwd, Workspace: request.Workspace, Group: request.Group, Split: request.Split, TargetHandle: target, Env: request.Env}, nil
}

type commandPlacementRole[Handle types.BackendHandle] struct {
	role types.CommandPlacementRole[Handle]
	of   convert[Handle]
}

func (r commandPlacementRole[Handle]) Open(ctx context.Context, request types.CommandPlacementRequest[types.BackendHandle]) (types.Placement[types.BackendHandle], error) {
	base, err := placementRequestOf(r.of, request.PlacementRequest)
	if err != nil {
		return types.Placement[types.BackendHandle]{}, err
	}
	into, err := handlePtrOf(r.of, request.IntoHandle)
	if err != nil {
		return types.Placement[types.BackendHandle]{}, err
	}
	placed, err := r.role.Open(ctx, types.CommandPlacementRequest[Handle]{PlacementRequest: base, Command: request.Command, IntoHandle: into})
	if err != nil {
		return types.Placement[types.BackendHandle]{}, err
	}
	return types.Placement[types.BackendHandle]{Handle: placed.Handle}, nil
}

type placementInventoryRole[Handle types.BackendHandle] struct {
	role types.PlacementInventoryRole[Handle]
	of   convert[Handle]
}

func (r placementInventoryRole[Handle]) Current(ctx context.Context) (*types.PlacementCoordinate, error) {
	return r.role.Current(ctx)
}

func eraseTargets[Handle types.BackendHandle](listed []types.BackendTarget[Handle]) []types.BackendTarget[types.BackendHandle] {
	targets := make([]types.BackendTarget[types.BackendHandle], 0, len(listed))
	for _, target := range listed {
		targets = append(targets, types.BackendTarget[types.BackendHandle]{
			Handle: target.Handle, Workspace: target.Workspace, Group: target.Group, GroupLabel: target.GroupLabel,
			Name: target.Name, Agent: target.Agent, Focused: target.Focused, SessionPath: target.SessionPath,
		})
	}
	return targets
}

func (r placementInventoryRole[Handle]) List(ctx context.Context) ([]types.BackendTarget[types.BackendHandle], error) {
	listed, err := r.role.List(ctx)
	if err != nil {
		return nil, err
	}
	return eraseTargets(listed), nil
}

func (r placementInventoryRole[Handle]) CoordinateOf(ctx context.Context, handle types.BackendHandle) (orchd.Optional[string], error) {
	typed, err := r.of(handle)
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	return r.role.CoordinateOf(ctx, typed)
}

type agentInputRole[Handle types.BackendHandle] struct {
	role types.AgentInputRole[Handle]
	of   convert[Handle]
}

func (r agentInputRole[Handle]) Shell() types.ShellDialect { return r.role.Shell() }

func (r agentInputRole[Handle]) Submit(ctx context.Context, handle types.BackendHandle, text string) error {
	typed, err := r.of(handle)
	if err != nil {
		return err
	}
	return r.role.Submit(ctx, typed, text)
}

func (r agentInputRole[Handle]) SendKeys(ctx context.Context, handle types.BackendHandle, keys []string) error {
	typed, err := r.of(handle)
	if err != nil {
		return err
	}
	return r.role.SendKeys(ctx, typed, keys)
}

func (r agentInputRole[Handle]) Focus(ctx context.Context, handle types.BackendHandle) error {
	typed, err := r.of(handle)
	if err != nil {
		return err
	}
	return r.role.Focus(ctx, typed)
}

type foregroundRole[Handle types.BackendHandle] struct {
	role types.ForegroundRole[Handle]
	of   convert[Handle]
}

func (r foregroundRole[Handle]) Read(ctx context.Context, handle types.BackendHandle) (types.ForegroundProcesses, error) {
	typed, err := r.of(handle)
	if err != nil {
		return types.ForegroundProcesses{}, err
	}
	return r.role.Read(ctx, typed)
}

type relaunchRole[Handle types.BackendHandle] struct {
	role types.RelaunchRole[Handle]
	of   convert[Handle]
}

func (r relaunchRole[Handle]) Relaunch(ctx context.Context, handle types.BackendHandle, argv []string, opts types.BackendSpawnOpts) (types.RelaunchedProcess[types.BackendHandle], error) {
	typed, err := r.of(handle)
	if err != nil {
		return types.RelaunchedProcess[types.BackendHandle]{}, err
	}
	relaunched, err := r.role.Relaunch(ctx, typed, argv, opts)
	if err != nil {
		return types.RelaunchedProcess[types.BackendHandle]{}, err
	}
	return types.RelaunchedProcess[types.BackendHandle]{Handle: relaunched.Handle, Process: relaunched.Process}, nil
}

type screenRole[Handle types.BackendHandle] struct {
	role types.ScreenRole[Handle]
	of   convert[Handle]
}

func (r screenRole[Handle]) Read(ctx context.Context, handle types.BackendHandle, lines int) (string, error) {
	typed, err := r.of(handle)
	if err != nil {
		return "", err
	}
	return r.role.Read(ctx, typed, lines)
}

type zoomRole[Handle types.BackendHandle] struct {
	role types.ZoomRole[Handle]
	of   convert[Handle]
}

func (r zoomRole[Handle]) SetZoom(ctx context.Context, handle types.BackendHandle, mode types.BackendZoomMode) error {
	typed, err := r.of(handle)
	if err != nil {
		return err
	}
	return r.role.SetZoom(ctx, typed, mode)
}

type labelRole[Handle types.BackendHandle] struct {
	role types.LabelRole[Handle]
	of   convert[Handle]
}

func (r labelRole[Handle]) SetLabel(ctx context.Context, handle types.BackendHandle, name string) error {
	typed, err := r.of(handle)
	if err != nil {
		return err
	}
	return r.role.SetLabel(ctx, typed, name)
}

type agentNamingRole[Handle types.BackendHandle] struct {
	role types.AgentNamingRole[Handle]
	of   convert[Handle]
}

func (r agentNamingRole[Handle]) RenameAgent(ctx context.Context, handle types.BackendHandle, name string) error {
	typed, err := r.of(handle)
	if err != nil {
		return err
	}
	return r.role.RenameAgent(ctx, typed, name)
}

type groupHomeRole[Handle types.BackendHandle] struct {
	role types.GroupHomeRole[Handle]
	of   convert[Handle]
}

func (r groupHomeRole[Handle]) List(ctx context.Context) ([]orchd.BackendGroup, error) {
	return r.role.List(ctx)
}

func (r groupHomeRole[Handle]) Create(ctx context.Context, request types.CreateGroupRequest) (types.CreatedGroup[types.BackendHandle], error) {
	created, err := r.role.Create(ctx, request)
	if err != nil {
		return types.CreatedGroup[types.BackendHandle]{}, err
	}
	return types.CreatedGroup[types.BackendHandle]{Group: created.Group, RootHandle: created.RootHandle}, nil
}

func (r groupHomeRole[Handle]) Rename(ctx context.Context, coordinate string, label string) error {
	return r.role.Rename(ctx, coordinate, label)
}

func (r groupHomeRole[Handle]) Close(ctx context.Context, coordinate string) error {
	return r.role.Close(ctx, coordinate)
}

func (r groupHomeRole[Handle]) Focus(ctx context.Context, coordinate string) error {
	return r.role.Focus(ctx, coordinate)
}

func (r groupHomeRole[Handle]) Move(ctx context.Context, request types.MoveRequest[types.BackendHandle]) error {
	handle, err := r.of(request.Handle)
	if err != nil {
		return err
	}
	against, err := handlePtrOf(r.of, request.Against)
	if err != nil {
		return err
	}
	target, err := handlePtrOf(r.of, request.TargetHandle)
	if err != nil {
		return err
	}
	return r.role.Move(ctx, types.MoveRequest[Handle]{Handle: handle, Group: request.Group, Split: request.Split, Against: against, TargetHandle: target, Label: request.Label})
}

type groupLayoutRole[Handle types.BackendHandle] struct {
	role types.GroupLayoutRole[Handle]
	of   convert[Handle]
}

func (r groupLayoutRole[Handle]) Read(ctx context.Context, coordinate string) (types.BackendGroupLayout[types.BackendHandle], error) {
	layout, err := r.role.Read(ctx, coordinate)
	if err != nil {
		return types.BackendGroupLayout[types.BackendHandle]{}, err
	}
	erased := types.LayoutOf(layout.Group, layout.Placements, func(_ int, placement types.BackendPlacement[Handle]) (types.BackendHandle, types.BackendRect) {
		return placement.Handle, placement.Rect
	})
	return erased, nil
}

type spaceHomeRole[Handle types.BackendHandle] struct {
	role types.SpaceHomeRole[Handle]
	of   convert[Handle]
}

func (r spaceHomeRole[Handle]) List(ctx context.Context) ([]types.PlexerHome, error) {
	return r.role.List(ctx)
}

func (r spaceHomeRole[Handle]) Create(ctx context.Context, subject types.HomeSubject, request types.CreateHomeRequest) (types.CreatedHome[types.BackendHandle], error) {
	created, err := r.role.Create(ctx, subject, request)
	if err != nil {
		return types.CreatedHome[types.BackendHandle]{}, err
	}
	return types.CreatedHome[types.BackendHandle]{Coordinate: created.Coordinate, RootGroup: created.RootGroup, RootHandle: created.RootHandle}, nil
}

func (r spaceHomeRole[Handle]) Rename(ctx context.Context, coordinate string, label string) error {
	return r.role.Rename(ctx, coordinate, label)
}

func (r spaceHomeRole[Handle]) Close(ctx context.Context, coordinate string) error {
	return r.role.Close(ctx, coordinate)
}

func (r spaceHomeRole[Handle]) Focus(ctx context.Context, coordinate string) error {
	return r.role.Focus(ctx, coordinate)
}

// Roles is each capability this backend has beyond spawning.
func (r registered[Handle]) Roles() types.BackendRoles[types.BackendHandle] {
	return types.BackendRoles[types.BackendHandle]{
		HandleLookup:       r.handleLookup(),
		LogPruning:         r.logPruning(),
		VersionInfo:        r.versionInfo(),
		ServerInfo:         r.serverInfo(),
		Placement:          r.placement(),
		CommandPlacement:   r.commandPlacement(),
		PlacementInventory: r.placementInventory(),
		AgentInput:         r.agentInput(),
		Foreground:         r.Foreground(),
		Relaunching:        r.relaunching(),
		Screen:             r.screen(),
		Zooming:            r.zooming(),
		Labeling:           r.labeling(),
		AgentNaming:        r.agentNaming(),
		GroupHome:          r.groupHome(),
		GroupLayout:        r.groupLayout(),
		SpaceHome:          r.spaceHome(),
	}
}
