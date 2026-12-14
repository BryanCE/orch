package registry

import (
	"context"
	"fmt"
	"reflect"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// A registered backend is generic over its own handle type. The registry hands every caller the same
// backend with the handle erased to types.BackendHandle: each role below wraps one typed role and turns
// the handle a caller passes back into the backend's own type before it calls the role.

// handleOf turns an erased handle back into the backend's own handle type.
func handleOf[Handle types.BackendHandle](handle types.BackendHandle) (Handle, error) {
	if typed, ok := handle.(Handle); ok {
		return typed, nil
	}
	var zero Handle
	target := reflect.ValueOf(&zero).Elem()
	source := reflect.ValueOf(handle)
	if source.IsValid() && source.Kind() == reflect.String && target.Kind() == reflect.String {
		target.SetString(source.String())
		return zero, nil
	}
	return zero, fmt.Errorf("handle %v is not a handle of this backend", handle)
}

// handleOfText turns the text of a placed handle into the backend's own handle type.
func handleOfText[Handle types.BackendHandle](text string) (Handle, error) {
	var zero Handle
	target := reflect.ValueOf(&zero).Elem()
	if target.Kind() != reflect.String {
		return zero, fmt.Errorf("this backend has no placed handle to name with %q", text)
	}
	target.SetString(text)
	return zero, nil
}

// handlePtrOf turns an optional erased handle into the backend's own handle type.
func handlePtrOf[Handle types.BackendHandle](handle *types.BackendHandle) (*Handle, error) {
	if handle == nil {
		return nil, nil
	}
	typed, err := handleOf[Handle](*handle)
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
	typed, err := handleOfText[Handle](handle)
	if err != nil {
		return types.LocalProcess{}, err
	}
	return r.backend.Process().Running(ctx, typed)
}

func (r registered[Handle]) Process() types.ProcessRole[types.BackendHandle] {
	return processRole[Handle]{role: r.backend.Process()}
}

func (r registered[Handle]) Capture() types.CaptureRole { return r.backend.Capture() }

func (r registered[Handle]) Identity() *types.EnvironmentIdentityRole { return r.backend.Identity() }

func (r registered[Handle]) HandleLookup() *types.HandleLookupRole[types.BackendHandle] {
	role := r.backend.HandleLookup()
	if role == nil || *role == nil {
		return nil
	}
	var erased types.HandleLookupRole[types.BackendHandle] = handleLookupRole[Handle]{role: *role}
	return &erased
}

func (r registered[Handle]) LogPruning() *types.LogPruningRole { return r.backend.LogPruning() }

func (r registered[Handle]) VersionInfo() *types.VersionRole { return r.backend.VersionInfo() }

func (r registered[Handle]) ServerInfo() *types.ServerInfoRole { return r.backend.ServerInfo() }

func (r registered[Handle]) Placement() *types.PlacementRole[types.BackendHandle] {
	role := r.backend.Placement()
	if role == nil || *role == nil {
		return nil
	}
	var erased types.PlacementRole[types.BackendHandle] = placementRole[Handle]{role: *role}
	return &erased
}

func (r registered[Handle]) CommandPlacement() *types.CommandPlacementRole[types.BackendHandle] {
	role := r.backend.CommandPlacement()
	if role == nil || *role == nil {
		return nil
	}
	var erased types.CommandPlacementRole[types.BackendHandle] = commandPlacementRole[Handle]{role: *role}
	return &erased
}

func (r registered[Handle]) PlacementInventory() *types.PlacementInventoryRole[types.BackendHandle] {
	role := r.backend.PlacementInventory()
	if role == nil || *role == nil {
		return nil
	}
	var erased types.PlacementInventoryRole[types.BackendHandle] = placementInventoryRole[Handle]{role: *role}
	return &erased
}

func (r registered[Handle]) AgentInput() *types.AgentInputRole[types.BackendHandle] {
	role := r.backend.AgentInput()
	if role == nil || *role == nil {
		return nil
	}
	var erased types.AgentInputRole[types.BackendHandle] = agentInputRole[Handle]{role: *role}
	return &erased
}

func (r registered[Handle]) Foreground() *types.ForegroundRole[types.BackendHandle] {
	role := r.backend.Foreground()
	if role == nil || *role == nil {
		return nil
	}
	var erased types.ForegroundRole[types.BackendHandle] = foregroundRole[Handle]{role: *role}
	return &erased
}

func (r registered[Handle]) Relaunching() *types.RelaunchRole[types.BackendHandle] {
	role := r.backend.Relaunching()
	if role == nil || *role == nil {
		return nil
	}
	var erased types.RelaunchRole[types.BackendHandle] = relaunchRole[Handle]{role: *role}
	return &erased
}

func (r registered[Handle]) Screen() *types.ScreenRole[types.BackendHandle] {
	role := r.backend.Screen()
	if role == nil || *role == nil {
		return nil
	}
	var erased types.ScreenRole[types.BackendHandle] = screenRole[Handle]{role: *role}
	return &erased
}

func (r registered[Handle]) Zooming() *types.ZoomRole[types.BackendHandle] {
	role := r.backend.Zooming()
	if role == nil || *role == nil {
		return nil
	}
	var erased types.ZoomRole[types.BackendHandle] = zoomRole[Handle]{role: *role}
	return &erased
}

func (r registered[Handle]) Labeling() *types.LabelRole[types.BackendHandle] {
	role := r.backend.Labeling()
	if role == nil || *role == nil {
		return nil
	}
	var erased types.LabelRole[types.BackendHandle] = labelRole[Handle]{role: *role}
	return &erased
}

func (r registered[Handle]) AgentNaming() *types.AgentNamingRole[types.BackendHandle] {
	role := r.backend.AgentNaming()
	if role == nil || *role == nil {
		return nil
	}
	var erased types.AgentNamingRole[types.BackendHandle] = agentNamingRole[Handle]{role: *role}
	return &erased
}

func (r registered[Handle]) AgentStatus() *types.AgentStatusRole[types.BackendHandle] {
	role := r.backend.AgentStatus()
	if role == nil || *role == nil {
		return nil
	}
	var erased types.AgentStatusRole[types.BackendHandle] = agentStatusRole[Handle]{role: *role}
	return &erased
}

func (r registered[Handle]) GroupHome() *types.GroupHomeRole[types.BackendHandle] {
	role := r.backend.GroupHome()
	if role == nil || *role == nil {
		return nil
	}
	var erased types.GroupHomeRole[types.BackendHandle] = groupHomeRole[Handle]{role: *role}
	return &erased
}

func (r registered[Handle]) GroupLayout() *types.GroupLayoutRole[types.BackendHandle] {
	role := r.backend.GroupLayout()
	if role == nil || *role == nil {
		return nil
	}
	var erased types.GroupLayoutRole[types.BackendHandle] = groupLayoutRole[Handle]{role: *role}
	return &erased
}

func (r registered[Handle]) SpaceHome() *types.SpaceHomeRole[types.BackendHandle] {
	role := r.backend.SpaceHome()
	if role == nil || *role == nil {
		return nil
	}
	var erased types.SpaceHomeRole[types.BackendHandle] = spaceHomeRole[Handle]{role: *role}
	return &erased
}

type processRole[Handle types.BackendHandle] struct{ role types.ProcessRole[Handle] }

func (r processRole[Handle]) Start(ctx context.Context, request types.StartRequest) (types.StartedProcess, error) {
	return r.role.Start(ctx, request)
}

func (r processRole[Handle]) Running(ctx context.Context, handle types.BackendHandle) (types.LocalProcess, error) {
	typed, err := handleOf[Handle](handle)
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
}

func (r handleLookupRole[Handle]) HandleFor(ctx context.Context, agent types.HereAgent, orchDir types.OrchDir) (*types.BackendHandle, error) {
	handle, err := r.role.HandleFor(ctx, agent, orchDir)
	if err != nil {
		return nil, err
	}
	return erasedPtr(handle), nil
}

type placementRole[Handle types.BackendHandle] struct{ role types.PlacementRole[Handle] }

func (r placementRole[Handle]) Open(ctx context.Context, request types.PlacementRequest[types.BackendHandle]) (types.Placement[types.BackendHandle], error) {
	typedRequest, err := placementRequestOf[Handle](request)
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
	typed, err := handleOf[Handle](handle)
	if err != nil {
		return err
	}
	return r.role.Close(ctx, typed)
}

func placementRequestOf[Handle types.BackendHandle](request types.PlacementRequest[types.BackendHandle]) (types.PlacementRequest[Handle], error) {
	target, err := handlePtrOf[Handle](request.TargetHandle)
	if err != nil {
		return types.PlacementRequest[Handle]{}, err
	}
	return types.PlacementRequest[Handle]{Cwd: request.Cwd, Workspace: request.Workspace, Group: request.Group, Split: request.Split, TargetHandle: target, Env: request.Env}, nil
}

type commandPlacementRole[Handle types.BackendHandle] struct {
	role types.CommandPlacementRole[Handle]
}

func (r commandPlacementRole[Handle]) Open(ctx context.Context, request types.CommandPlacementRequest[types.BackendHandle]) (types.Placement[types.BackendHandle], error) {
	base, err := placementRequestOf[Handle](request.PlacementRequest)
	if err != nil {
		return types.Placement[types.BackendHandle]{}, err
	}
	into, err := handlePtrOf[Handle](request.IntoHandle)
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
}

func (r placementInventoryRole[Handle]) Current(ctx context.Context) (*types.PlacementCoordinate, error) {
	return r.role.Current(ctx)
}

func eraseTargets[Handle types.BackendHandle](listed []types.BackendTarget[Handle]) []types.BackendTarget[types.BackendHandle] {
	targets := make([]types.BackendTarget[types.BackendHandle], 0, len(listed))
	for _, target := range listed {
		targets = append(targets, types.BackendTarget[types.BackendHandle]{
			Handle: target.Handle, Workspace: target.Workspace, Group: target.Group, GroupLabel: target.GroupLabel,
			Name: target.Name, Agent: target.Agent, Focused: target.Focused, Status: target.Status, SessionPath: target.SessionPath,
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

func (r placementInventoryRole[Handle]) CoordinateOf(ctx context.Context, handle types.BackendHandle) (*string, error) {
	typed, err := handleOf[Handle](handle)
	if err != nil {
		return nil, err
	}
	return r.role.CoordinateOf(ctx, typed)
}

type agentInputRole[Handle types.BackendHandle] struct{ role types.AgentInputRole[Handle] }

func (r agentInputRole[Handle]) Shell() types.ShellDialect { return r.role.Shell() }

func (r agentInputRole[Handle]) Submit(ctx context.Context, handle types.BackendHandle, text string) error {
	typed, err := handleOf[Handle](handle)
	if err != nil {
		return err
	}
	return r.role.Submit(ctx, typed, text)
}

func (r agentInputRole[Handle]) SendKeys(ctx context.Context, handle types.BackendHandle, keys []string) error {
	typed, err := handleOf[Handle](handle)
	if err != nil {
		return err
	}
	return r.role.SendKeys(ctx, typed, keys)
}

func (r agentInputRole[Handle]) Focus(ctx context.Context, handle types.BackendHandle) error {
	typed, err := handleOf[Handle](handle)
	if err != nil {
		return err
	}
	return r.role.Focus(ctx, typed)
}

type foregroundRole[Handle types.BackendHandle] struct{ role types.ForegroundRole[Handle] }

func (r foregroundRole[Handle]) Read(ctx context.Context, handle types.BackendHandle) (types.ForegroundProcesses, error) {
	typed, err := handleOf[Handle](handle)
	if err != nil {
		return types.ForegroundProcesses{}, err
	}
	return r.role.Read(ctx, typed)
}

type relaunchRole[Handle types.BackendHandle] struct{ role types.RelaunchRole[Handle] }

func (r relaunchRole[Handle]) Relaunch(ctx context.Context, handle types.BackendHandle, argv []string, opts types.BackendSpawnOpts) (types.RelaunchedProcess[types.BackendHandle], error) {
	typed, err := handleOf[Handle](handle)
	if err != nil {
		return types.RelaunchedProcess[types.BackendHandle]{}, err
	}
	relaunched, err := r.role.Relaunch(ctx, typed, argv, opts)
	if err != nil {
		return types.RelaunchedProcess[types.BackendHandle]{}, err
	}
	return types.RelaunchedProcess[types.BackendHandle]{Handle: relaunched.Handle, Process: relaunched.Process}, nil
}

type screenRole[Handle types.BackendHandle] struct{ role types.ScreenRole[Handle] }

func (r screenRole[Handle]) Read(ctx context.Context, handle types.BackendHandle, lines int) (string, error) {
	typed, err := handleOf[Handle](handle)
	if err != nil {
		return "", err
	}
	return r.role.Read(ctx, typed, lines)
}

type zoomRole[Handle types.BackendHandle] struct{ role types.ZoomRole[Handle] }

func (r zoomRole[Handle]) SetZoom(ctx context.Context, handle types.BackendHandle, mode types.BackendZoomMode) error {
	typed, err := handleOf[Handle](handle)
	if err != nil {
		return err
	}
	return r.role.SetZoom(ctx, typed, mode)
}

type labelRole[Handle types.BackendHandle] struct{ role types.LabelRole[Handle] }

func (r labelRole[Handle]) SetLabel(ctx context.Context, handle types.BackendHandle, name string) error {
	typed, err := handleOf[Handle](handle)
	if err != nil {
		return err
	}
	return r.role.SetLabel(ctx, typed, name)
}

type agentNamingRole[Handle types.BackendHandle] struct {
	role types.AgentNamingRole[Handle]
}

func (r agentNamingRole[Handle]) RenameAgent(ctx context.Context, handle types.BackendHandle, name string) error {
	typed, err := handleOf[Handle](handle)
	if err != nil {
		return err
	}
	return r.role.RenameAgent(ctx, typed, name)
}

type agentStatusRole[Handle types.BackendHandle] struct {
	role types.AgentStatusRole[Handle]
}

func (r agentStatusRole[Handle]) Wait(ctx context.Context, handle types.BackendHandle, status string, timeoutMs int64) error {
	typed, err := handleOf[Handle](handle)
	if err != nil {
		return err
	}
	return r.role.Wait(ctx, typed, status, timeoutMs)
}

type groupHomeRole[Handle types.BackendHandle] struct{ role types.GroupHomeRole[Handle] }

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
	handle, err := handleOf[Handle](request.Handle)
	if err != nil {
		return err
	}
	against, err := handlePtrOf[Handle](request.Against)
	if err != nil {
		return err
	}
	target, err := handlePtrOf[Handle](request.TargetHandle)
	if err != nil {
		return err
	}
	return r.role.Move(ctx, types.MoveRequest[Handle]{Handle: handle, Group: request.Group, Split: request.Split, Against: against, TargetHandle: target, Label: request.Label})
}

type groupLayoutRole[Handle types.BackendHandle] struct {
	role types.GroupLayoutRole[Handle]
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

type spaceHomeRole[Handle types.BackendHandle] struct{ role types.SpaceHomeRole[Handle] }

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
