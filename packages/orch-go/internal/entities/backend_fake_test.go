package entities_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// unexpectedBackend is every method of types.Backend for a test fake to embed. A fake defines the
// methods its test uses and embeds this for the rest: a method the test never set up fails the test
// by name, so a missing fake method reads as a failure rather than a nil pointer.
type unexpectedBackend struct {
	t *testing.T
}

// unexpected fails the test that reached the named backend method.
func (u unexpectedBackend) unexpected(method string) {
	u.t.Fatalf("backend method %s was called, and this test's fake does not define it", method)
}

// ID fails the test: the fake must define it.
func (u unexpectedBackend) ID() types.BackendId {
	u.unexpected("ID")
	return ""
}

// Offers fails the test: the fake must define it.
func (u unexpectedBackend) Offers() []types.StdioKind {
	u.unexpected("Offers")
	return nil
}

// Install fails the test: the fake must define it.
func (u unexpectedBackend) Install() types.Prerequisite {
	u.unexpected("Install")
	return types.Prerequisite{}
}

// IsAvailable fails the test: the fake must define it.
func (u unexpectedBackend) IsAvailable(context.Context) (bool, error) {
	u.unexpected("IsAvailable")
	return false, nil
}

// IsInsideSession fails the test: the fake must define it.
func (u unexpectedBackend) IsInsideSession() bool {
	u.unexpected("IsInsideSession")
	return false
}

// Spawn fails the test: the fake must define it.
func (u unexpectedBackend) Spawn(context.Context, types.AgentAdapter, types.BackendSpawnOpts) (types.BackendHandle, error) {
	u.unexpected("Spawn")
	return nil, nil
}

// Process fails the test: the fake must define it.
func (u unexpectedBackend) Process() types.ProcessRole[types.BackendHandle] {
	u.unexpected("Process")
	return nil
}

// Identity fails the test: the fake must define it.
func (u unexpectedBackend) Identity() *types.EnvironmentIdentityRole {
	u.unexpected("Identity")
	return nil
}

// HandleLookup fails the test: the fake must define it.
func (u unexpectedBackend) HandleLookup() *types.HandleLookupRole[types.BackendHandle] {
	u.unexpected("HandleLookup")
	return nil
}

// LogPruning fails the test: the fake must define it.
func (u unexpectedBackend) LogPruning() *types.LogPruningRole {
	u.unexpected("LogPruning")
	return nil
}

// VersionInfo fails the test: the fake must define it.
func (u unexpectedBackend) VersionInfo() *types.VersionRole {
	u.unexpected("VersionInfo")
	return nil
}

// ServerInfo fails the test: the fake must define it.
func (u unexpectedBackend) ServerInfo() *types.ServerInfoRole {
	u.unexpected("ServerInfo")
	return nil
}

// Placement fails the test: the fake must define it.
func (u unexpectedBackend) Placement() *types.PlacementRole[types.BackendHandle] {
	u.unexpected("Placement")
	return nil
}

// CommandPlacement fails the test: the fake must define it.
func (u unexpectedBackend) CommandPlacement() *types.CommandPlacementRole[types.BackendHandle] {
	u.unexpected("CommandPlacement")
	return nil
}

// PlacementInventory fails the test: the fake must define it.
func (u unexpectedBackend) PlacementInventory() *types.PlacementInventoryRole[types.BackendHandle] {
	u.unexpected("PlacementInventory")
	return nil
}

// AgentInput fails the test: the fake must define it.
func (u unexpectedBackend) AgentInput() *types.AgentInputRole[types.BackendHandle] {
	u.unexpected("AgentInput")
	return nil
}

// Foreground fails the test: the fake must define it.
func (u unexpectedBackend) Foreground() *types.ForegroundRole[types.BackendHandle] {
	u.unexpected("Foreground")
	return nil
}

// Relaunching fails the test: the fake must define it.
func (u unexpectedBackend) Relaunching() *types.RelaunchRole[types.BackendHandle] {
	u.unexpected("Relaunching")
	return nil
}

// Screen fails the test: the fake must define it.
func (u unexpectedBackend) Screen() *types.ScreenRole[types.BackendHandle] {
	u.unexpected("Screen")
	return nil
}

// Zooming fails the test: the fake must define it.
func (u unexpectedBackend) Zooming() *types.ZoomRole[types.BackendHandle] {
	u.unexpected("Zooming")
	return nil
}

// Labeling fails the test: the fake must define it.
func (u unexpectedBackend) Labeling() *types.LabelRole[types.BackendHandle] {
	u.unexpected("Labeling")
	return nil
}

// AgentNaming fails the test: the fake must define it.
func (u unexpectedBackend) AgentNaming() *types.AgentNamingRole[types.BackendHandle] {
	u.unexpected("AgentNaming")
	return nil
}

// GroupHome fails the test: the fake must define it.
func (u unexpectedBackend) GroupHome() *types.GroupHomeRole[types.BackendHandle] {
	u.unexpected("GroupHome")
	return nil
}

// GroupLayout fails the test: the fake must define it.
func (u unexpectedBackend) GroupLayout() *types.GroupLayoutRole[types.BackendHandle] {
	u.unexpected("GroupLayout")
	return nil
}

// SpaceHome fails the test: the fake must define it.
func (u unexpectedBackend) SpaceHome() *types.SpaceHomeRole[types.BackendHandle] {
	u.unexpected("SpaceHome")
	return nil
}

// Roles is each capability this backend has beyond spawning.
func (u unexpectedBackend) Roles() types.BackendRoles[types.BackendHandle] {
	return types.BackendRoles[types.BackendHandle]{
		HandleLookup:       u.HandleLookup(),
		LogPruning:         u.LogPruning(),
		VersionInfo:        u.VersionInfo(),
		ServerInfo:         u.ServerInfo(),
		Placement:          u.Placement(),
		CommandPlacement:   u.CommandPlacement(),
		PlacementInventory: u.PlacementInventory(),
		AgentInput:         u.AgentInput(),
		Foreground:         u.Foreground(),
		Relaunching:        u.Relaunching(),
		Screen:             u.Screen(),
		Zooming:            u.Zooming(),
		Labeling:           u.Labeling(),
		AgentNaming:        u.AgentNaming(),
		GroupHome:          u.GroupHome(),
		GroupLayout:        u.GroupLayout(),
		SpaceHome:          u.SpaceHome(),
	}
}
