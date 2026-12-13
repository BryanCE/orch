package doctor

import (
	"context"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// activeBackend is the backend orch would actually pick, given the configured default.
func activeBackend(reports []types.DoctorBackendReport, configured *string) *types.DoctorBackendReport {
	if configured != nil && *configured != "" {
		for index := range reports {
			report := &reports[index]
			if report.ID != *configured {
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

// BackendCapabilitiesVerdict checks that enabled backends are detected and the active backend is inside its session.
func BackendCapabilitiesVerdict(backends []types.DoctorBackendReport, configured *string) types.CheckResult {
	active := activeBackend(backends, configured)
	unavailable := make([]string, 0)
	for _, backend := range backends {
		if (backend.Enabled == nil || *backend.Enabled) && (backend.Detected == nil || !*backend.Detected) {
			unavailable = append(unavailable, backend.ID)
		}
	}
	failReasons := make([]string, 0)
	warnReasons := make([]string, 0)
	if len(unavailable) != 0 {
		failReasons = append(failReasons, "unavailable: "+strings.Join(unavailable, ", "))
	}
	if active != nil && active.Detected != nil && *active.Detected && !active.InsideSession {
		warnReasons = append(warnReasons, fmt.Sprintf("active backend %s is not inside a live session - open a %s workspace and re-run", active.ID, active.ID))
	}
	rows := make([]string, 0, len(backends))
	for index := range backends {
		backend := backends[index]
		detected := backend.Detected != nil && *backend.Detected
		enabled := backend.Enabled == nil || *backend.Enabled
		isActive := &backends[index] == active || (backend.Active != nil && *backend.Active)
		rows = append(rows, fmt.Sprintf("%s%s: detected=%t, enabled=%t, active=%t, insideSession=%t, roles=%s", backend.ID, activeMarker(isActive), detected, enabled, isActive, backend.InsideSession, rolesText(backend.Roles)))
	}
	summary := strings.Join(rows, "\n    ")
	if summary == "" {
		summary = "no supported backends"
	}
	reasons := append(append(make([]string, 0, len(failReasons)+len(warnReasons)), failReasons...), warnReasons...)
	status := types.CheckStatusOk
	if len(failReasons) != 0 {
		status = types.CheckStatusFail
	} else if len(warnReasons) != 0 {
		status = types.CheckStatusWarn
	}
	detail := summary
	if len(reasons) != 0 {
		detail = strings.Join(reasons, "; ") + "\n    " + summary
	}
	return types.CheckResult{ID: "backend-environments", Label: "Backend environments", Status: status, Detail: detail, Backends: append([]types.DoctorBackendReport{}, backends...)}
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

func serverReportFromAny(value any) *types.ServerReport {
	switch server := value.(type) {
	case *types.ServerReport:
		return server
	case map[string]any:
		report := &types.ServerReport{}
		if version, ok := server["version"].(string); ok {
			report.Version = &version
		}
		if compatible, ok := server["compatible"].(bool); ok {
			report.Compatible = &compatible
		}
		return report
	default:
		return nil
	}
}

// serverRow describes the plexer server for a report row.
func serverRow(server *types.ServerReport) string {
	if server == nil {
		return ""
	}
	version := "unknown"
	if server.Version != nil {
		version = *server.Version
	}
	compatibility := "compatibility unknown"
	if server.Compatible != nil {
		if *server.Compatible {
			compatibility = "compatible"
		} else {
			compatibility = "INCOMPATIBLE"
		}
	}
	return ", server " + version + " (" + compatibility + ")"
}

// serverMismatch describes a server the installed client cannot fully drive.
func serverMismatch(plexerID string, server *types.ServerReport) *string {
	if server == nil || server.Compatible == nil || *server.Compatible {
		return nil
	}
	version := "of unknown version"
	if server.Version != nil {
		version = *server.Version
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
		server := serverReportFromAny(observation.Server)
		if !observation.Detected {
			rows = append(rows, observation.PlexerID+": not installed")
		} else if observation.Installed == nil {
			reason := fmt.Sprintf("%s: installed but '%s --version' reported no version orch could read (supported %s)", observation.PlexerID, observation.PlexerID, observation.Range)
			unreadable = append(unreadable, reason)
			rows = append(rows, reason)
		} else if shared.VersionInRange(*observation.Installed, observation.Range) {
			rows = append(rows, fmt.Sprintf("%s: installed %s, supported %s (in range)%s", observation.PlexerID, *observation.Installed, observation.Range, serverRow(server)))
		} else {
			reason := fmt.Sprintf("%s: installed %s is older than orch's supported %s; update %s", observation.PlexerID, *observation.Installed, observation.Range, observation.PlexerID)
			failures = append(failures, reason)
			rows = append(rows, reason)
		}
		if mismatch := serverMismatch(observation.PlexerID, server); mismatch != nil {
			failures = append(failures, *mismatch)
		}
	}
	reasons := append(append(make([]string, 0, len(failures)+len(unreadable)), failures...), unreadable...)
	status := types.CheckStatusOk
	if len(failures) != 0 {
		status = types.CheckStatusFail
	} else if len(unreadable) != 0 {
		status = types.CheckStatusWarn
	}
	detail := strings.Join(rows, "\n    ")
	if len(reasons) != 0 {
		detail = strings.Join(reasons, "; ") + "\n    " + detail
	}
	if detail == "" {
		detail = "no supported plexers"
	}
	return types.CheckResult{ID: "backend-versions", Label: "Backend versions", Status: status, Detail: detail}
}

// CheckBackendVersions asks each backend for its supported and installed version observations.
func CheckBackendVersions(ctx context.Context) types.CheckResult {
	backends := registry.AllBackends()
	observations := make([]types.BackendVersionObservation, 0)
	for _, backend := range backends {
		versionInfo := backend.VersionInfo()
		if versionInfo == nil || *versionInfo == nil {
			continue
		}
		role := *versionInfo
		detected, _ := backend.IsAvailable(ctx)
		var installed *string
		if detected {
			installed, _ = role.Installed(ctx)
		}
		var server *types.ServerReport
		if detected {
			serverInfo := backend.ServerInfo()
			if serverInfo != nil && *serverInfo != nil {
				server, _ = (*serverInfo).Running(ctx)
			}
		}
		observation := types.BackendVersionObservation{PlexerID: string(backend.ID()), Range: role.Supported(), Detected: detected, Installed: installed}
		if server != nil {
			observation.Server = server
		}
		observations = append(observations, observation)
	}
	return BackendVersionsVerdict(observations)
}

// DescribeBackendEnvironments reports what each backend offers and which one orch would pick.
func DescribeBackendEnvironments(ctx context.Context, enabledIDs []string, configured *string) types.CheckResult {
	backends := registry.AllBackends()
	if enabledIDs == nil {
		enabledIDs = make([]string, 0, len(backends))
		for _, backend := range backends {
			enabledIDs = append(enabledIDs, string(backend.ID()))
		}
	}
	enabled := make(map[string]bool, len(enabledIDs))
	for _, id := range enabledIDs {
		enabled[id] = true
	}
	reports := make([]types.DoctorBackendReport, 0, len(backends))
	for _, backend := range backends {
		detected, _ := backend.IsAvailable(ctx)
		insideSession := backend.IsInsideSession()
		isEnabled := enabled[string(backend.ID())]
		var space *string
		inventory := backend.PlacementInventory()
		if inventory != nil && *inventory != nil {
			coordinate, _ := (*inventory).Current(ctx)
			if coordinate != nil {
				space = coordinate.Workspace
			}
		}
		report := types.DoctorBackendReport{
			ID: string(backend.ID()), Detected: boolPointer(detected), Enabled: boolPointer(isEnabled),
			Active: boolPointer(false), InsideSession: insideSession, Space: space,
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

func backendRoles(backend types.Backend[types.BackendHandle]) []string {
	roles := make([]string, 0)
	if backend.Placement() != nil {
		roles = append(roles, "placement")
	}
	if backend.CommandPlacement() != nil {
		roles = append(roles, "commandPlacement")
	}
	if backend.PlacementInventory() != nil {
		roles = append(roles, "placementInventory")
	}
	if backend.AgentInput() != nil {
		roles = append(roles, "agentInput")
	}
	if backend.Foreground() != nil {
		roles = append(roles, "foreground")
	}
	if backend.Relaunching() != nil {
		roles = append(roles, "relaunching")
	}
	if backend.Screen() != nil {
		roles = append(roles, "screen")
	}
	if backend.Zooming() != nil {
		roles = append(roles, "zooming")
	}
	if backend.Labeling() != nil {
		roles = append(roles, "labeling")
	}
	if backend.AgentNaming() != nil {
		roles = append(roles, "agentNaming")
	}
	if backend.AgentStatus() != nil {
		roles = append(roles, "agentStatus")
	}
	if backend.GroupHome() != nil {
		roles = append(roles, "groupHome")
	}
	if backend.GroupLayout() != nil {
		roles = append(roles, "groupLayout")
	}
	if backend.SpaceHome() != nil {
		roles = append(roles, "spaceHome")
	}
	if backend.Identity() != nil {
		roles = append(roles, "identity")
	}
	if backend.HandleLookup() != nil {
		roles = append(roles, "handleLookup")
	}
	if backend.LogPruning() != nil {
		roles = append(roles, "logPruning")
	}
	if backend.VersionInfo() != nil {
		roles = append(roles, "versionInfo")
	}
	if backend.ServerInfo() != nil {
		roles = append(roles, "serverInfo")
	}
	return roles
}
