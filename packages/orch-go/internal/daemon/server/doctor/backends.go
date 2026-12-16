package doctor

import (
	"context"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// activeBackend is the backend orch would actually pick, given the configured default.
func activeBackend(reports []types.DoctorBackendReport, configured orchd.Optional[string]) *types.DoctorBackendReport {
	if configured.Set && configured.Value != "" {
		for index := range reports {
			report := &reports[index]
			if report.Id != configured.Value {
				continue
			}
			if report.Enabled == nil || *report.Enabled {
				return report
			}
			return nil
		}
		return nil
	}
	for index := range reports {
		report := &reports[index]
		if containsRole(report.Roles, "placementInventory") && report.Detected != nil && *report.Detected && report.InsideSession && (report.Enabled == nil || *report.Enabled) {
			return report
		}
	}
	for index := range reports {
		report := &reports[index]
		if !containsRole(report.Roles, "placementInventory") && (report.Enabled == nil || *report.Enabled) {
			return report
		}
	}
	return nil
}

func containsRole(roles []string, target string) bool {
	for _, role := range roles {
		if role == target {
			return true
		}
	}
	return false
}

func backendVerdict(id, label string, rows, failures, warnings []string, empty string, backends []types.DoctorBackendReport) types.CheckResult {
	reasons := append(append(make([]string, 0, len(failures)+len(warnings)), failures...), warnings...)
	status := backendVerdictStatus(len(failures), len(warnings))
	detail := strings.Join(rows, "\n    ")
	if detail == "" {
		detail = empty
	}
	if len(reasons) != 0 {
		detail = strings.Join(reasons, "; ") + "\n    " + detail
	}
	result := types.CheckResult{ID: id, Label: label, Status: status, Detail: detail}
	if backends != nil {
		result.Backends = append([]types.DoctorBackendReport{}, backends...)
	}
	return result
}

// BackendCapabilitiesVerdict checks that enabled backends are detected and the active backend is inside its session.
func BackendCapabilitiesVerdict(backends []types.DoctorBackendReport, configured orchd.Optional[string]) types.CheckResult {
	active := activeBackend(backends, configured)
	unavailable := make([]string, 0)
	for _, backend := range backends {
		if (backend.Enabled == nil || *backend.Enabled) && (backend.Detected == nil || !*backend.Detected) {
			unavailable = append(unavailable, backend.Id)
		}
	}
	failReasons := make([]string, 0)
	warnReasons := make([]string, 0)
	if len(unavailable) != 0 {
		failReasons = append(failReasons, "unavailable: "+strings.Join(unavailable, ", "))
	}
	if active != nil && active.Detected != nil && *active.Detected && !active.InsideSession {
		warnReasons = append(warnReasons, fmt.Sprintf("active backend %s is not inside a live session - open a %s workspace and re-run", active.Id, active.Id))
	}
	rows := make([]string, 0, len(backends))
	for index := range backends {
		backend := backends[index]
		detected := backend.Detected != nil && *backend.Detected
		enabled := backend.Enabled == nil || *backend.Enabled
		isActive := &backends[index] == active || (backend.Active != nil && *backend.Active)
		rows = append(rows, fmt.Sprintf("%s%s: detected=%t, enabled=%t, active=%t, insideSession=%t, roles=%s", backend.Id, activeMarker(isActive), detected, enabled, isActive, backend.InsideSession, rolesText(backend.Roles)))
	}
	return backendVerdict("backend-environments", "Backend environments", rows, failReasons, warnReasons, "no supported backends", backends)
}

func backendVerdictStatus(failures, warnings int) types.CheckStatus {
	if failures != 0 {
		return types.CheckStatusFail
	}
	if warnings != 0 {
		return types.CheckStatusWarn
	}
	return types.CheckStatusOk
}

func activeMarker(isActive bool) string {
	if isActive {
		return " (active)"
	}
	return ""
}

func rolesText(roles []string) string {
	if len(roles) == 0 {
		return "none"
	}
	return strings.Join(roles, ",")
}

// serverRow describes the plexer server for a report row.
func serverRow(server *types.ServerReport) string {
	if server == nil {
		return ""
	}
	version := "unknown"
	if server.Version.Set {
		version = server.Version.Value
	}
	compatibility := "compatibility unknown"
	if server.Compatible.Set {
		if server.Compatible.Value {
			compatibility = "compatible"
		} else {
			compatibility = "INCOMPATIBLE"
		}
	}
	return ", server " + version + " (" + compatibility + ")"
}

// serverMismatch describes a server the installed client cannot fully drive.
func serverMismatch(plexerID string, server *types.ServerReport) *string {
	if server == nil || !server.Compatible.Set || server.Compatible.Value {
		return nil
	}
	version := "of unknown version"
	if server.Version.Set {
		version = server.Version.Value
	}
	message := fmt.Sprintf("%s: the running server %s is not compatible with the installed client; restart the %s server", plexerID, version, plexerID)
	return &message
}

// BackendVersionsVerdict compares supported versions separately from host discovery.
func BackendVersionsVerdict(observations []types.BackendVersionObservation) types.CheckResult {
	rows := make([]string, 0, len(observations))
	failures := make([]string, 0)
	unreadable := make([]string, 0)
	for _, observation := range observations {
		server := observation.Server
		if !observation.Detected {
			rows = append(rows, observation.PlexerID+": not installed")
		} else if !observation.Installed.Set {
			reason := fmt.Sprintf("%s: installed but '%s --version' reported no version orch could read (supported %s)", observation.PlexerID, observation.PlexerID, observation.Range)
			unreadable = append(unreadable, reason)
			rows = append(rows, reason)
		} else if shared.VersionInRange(observation.Installed.Value, observation.Range) {
			rows = append(rows, fmt.Sprintf("%s: installed %s, supported %s (in range)%s", observation.PlexerID, observation.Installed.Value, observation.Range, serverRow(server)))
		} else {
			reason := fmt.Sprintf("%s: installed %s is older than orch's supported %s; update %s", observation.PlexerID, observation.Installed.Value, observation.Range, observation.PlexerID)
			failures = append(failures, reason)
			rows = append(rows, reason)
		}
		if mismatch := serverMismatch(observation.PlexerID, server); mismatch != nil {
			failures = append(failures, *mismatch)
		}
	}
	return backendVerdict("backend-versions", "Backend versions", rows, failures, unreadable, "no supported plexers", nil)
}

// checkBackendVersions asks each backend for its supported and installed version observations.
func checkBackendVersions(ctx context.Context, backends *registry.Registry) types.CheckResult {
	all := backends.AllBackends()
	observations := make([]types.BackendVersionObservation, 0)
	for _, backend := range all {
		versionInfo := backend.VersionInfo()
		if !offered(versionInfo) {
			continue
		}
		role := *versionInfo
		detected, _ := backend.IsAvailable(ctx)
		var installed orchd.Optional[string]
		if detected {
			installed, _ = role.Installed(ctx)
		}
		var server *types.ServerReport
		if detected {
			if serverInfo := backend.ServerInfo(); offered(serverInfo) {
				server, _ = (*serverInfo).Running(ctx)
			}
		}
		observation := types.BackendVersionObservation{PlexerID: string(backend.ID()), Range: role.Supported(), Detected: detected, Installed: installed, Server: server}
		observations = append(observations, observation)
	}
	return BackendVersionsVerdict(observations)
}

// describeBackendEnvironments reports what each backend offers and which one orch would pick.
func describeBackendEnvironments(ctx context.Context, backends *registry.Registry, enabledIDs []string, configured orchd.Optional[string]) types.CheckResult {
	all := backends.AllBackends()
	if enabledIDs == nil {
		enabledIDs = make([]string, 0, len(all))
		for _, backend := range all {
			enabledIDs = append(enabledIDs, string(backend.ID()))
		}
	}
	enabled := make(map[string]bool, len(enabledIDs))
	for _, id := range enabledIDs {
		enabled[id] = true
	}
	reports := make([]types.DoctorBackendReport, 0, len(all))
	for _, backend := range all {
		detected, _ := backend.IsAvailable(ctx)
		insideSession := backend.IsInsideSession()
		isEnabled := enabled[string(backend.ID())]
		var space orchd.Optional[string]
		if inventory := backend.PlacementInventory(); offered(inventory) {
			coordinate, _ := (*inventory).Current(ctx)
			if coordinate != nil {
				space = coordinate.Workspace
			}
		}
		report := types.DoctorBackendReport{
			Id: string(backend.ID()), Detected: boolPointer(detected), Enabled: boolPointer(isEnabled),
			Active: boolPointer(false), InsideSession: insideSession, Space: space.Pointer(),
			Roles: backendRoles(backend),
		}
		reports = append(reports, report)
	}
	active := activeBackend(reports, configured)
	if active != nil {
		for index := range reports {
			reports[index].Active = boolPointer(&reports[index] == active)
		}
	}
	return BackendCapabilitiesVerdict(reports, configured)
}

func boolPointer(value bool) *bool { return &value }

// offered reports whether a role accessor answered a role the backend offers.
func offered[Role comparable](role *Role) bool {
	var none Role
	return role != nil && *role != none
}

// backendRoles names the roles a backend offers, in report order.
func backendRoles(backend registry.Backend) []string {
	roles := make([]string, 0)
	for _, role := range []struct {
		name    string
		offered bool
	}{
		{"placement", offered(backend.Placement())},
		{"commandPlacement", offered(backend.CommandPlacement())},
		{"placementInventory", offered(backend.PlacementInventory())},
		{"agentInput", offered(backend.AgentInput())},
		{"foreground", offered(backend.Foreground())},
		{"relaunching", offered(backend.Relaunching())},
		{"screen", offered(backend.Screen())},
		{"zooming", offered(backend.Zooming())},
		{"labeling", offered(backend.Labeling())},
		{"agentNaming", offered(backend.AgentNaming())},
		{"groupHome", offered(backend.GroupHome())},
		{"groupLayout", offered(backend.GroupLayout())},
		{"spaceHome", offered(backend.SpaceHome())},
		{"identity", offered(backend.Identity())},
		{"handleLookup", offered(backend.HandleLookup())},
		{"logPruning", offered(backend.LogPruning())},
		{"versionInfo", offered(backend.VersionInfo())},
		{"serverInfo", offered(backend.ServerInfo())},
	} {
		if role.offered {
			roles = append(roles, role.name)
		}
	}
	return roles
}
