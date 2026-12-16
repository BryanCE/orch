package backends

import "github.com/BryanCE/orch/packages/orch-go/internal/types"

// hostRoles are the roles about the backend's own install and server.
type hostRoles interface {
	LogPruning() *types.LogPruningRole
	VersionInfo() *types.VersionRole
	ServerInfo() *types.ServerInfoRole
}

// placementRoles are the roles that find, open and relaunch a pane.
type placementRoles[H types.BackendHandle] interface {
	HandleLookup() *types.HandleLookupRole[H]
	Placement() *types.PlacementRole[H]
	CommandPlacement() *types.CommandPlacementRole[H]
	PlacementInventory() *types.PlacementInventoryRole[H]
	Relaunching() *types.RelaunchRole[H]
}

// paneRoles are the roles that act on an open pane.
type paneRoles[H types.BackendHandle] interface {
	AgentInput() *types.AgentInputRole[H]
	Foreground() *types.ForegroundRole[H]
	Screen() *types.ScreenRole[H]
	Zooming() *types.ZoomRole[H]
	Labeling() *types.LabelRole[H]
	AgentNaming() *types.AgentNamingRole[H]
}

// homeRoles are the roles over the groups and spaces that hold panes.
type homeRoles[H types.BackendHandle] interface {
	GroupHome() *types.GroupHomeRole[H]
	GroupLayout() *types.GroupLayoutRole[H]
	SpaceHome() *types.SpaceHomeRole[H]
}

// roleSource exposes the roles a backend supports.
type roleSource[H types.BackendHandle] interface {
	hostRoles
	placementRoles[H]
	paneRoles[H]
	homeRoles[H]
}

// RolesOf collects a backend's capability accessors into its role set.
func RolesOf[H types.BackendHandle](s roleSource[H]) types.BackendRoles[H] {
	return types.BackendRoles[H]{
		HandleLookup:       s.HandleLookup(),
		LogPruning:         s.LogPruning(),
		VersionInfo:        s.VersionInfo(),
		ServerInfo:         s.ServerInfo(),
		Placement:          s.Placement(),
		CommandPlacement:   s.CommandPlacement(),
		PlacementInventory: s.PlacementInventory(),
		AgentInput:         s.AgentInput(),
		Foreground:         s.Foreground(),
		Relaunching:        s.Relaunching(),
		Screen:             s.Screen(),
		Zooming:            s.Zooming(),
		Labeling:           s.Labeling(),
		AgentNaming:        s.AgentNaming(),
		GroupHome:          s.GroupHome(),
		GroupLayout:        s.GroupLayout(),
		SpaceHome:          s.SpaceHome(),
	}
}
