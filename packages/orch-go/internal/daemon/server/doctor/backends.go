package doctor

import (
	"context"
	"fmt"
	"reflect"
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
		role, hasVersion := backendRole(backend, "VersionInfo").(types.VersionRole)
		if !hasVersion {
			continue
		}
		detected, _ := backend.IsAvailable(ctx)
		var installed *string
		if detected {
			installed, _ = role.Installed(ctx)
		}
		var server *types.ServerReport
		if detected {
			if serverInfo, hasServer := backendRole(backend, "ServerInfo").(types.ServerInfoRole); hasServer {
				server, _ = serverInfo.Running(ctx)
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
		if inventory, hasInventory := backendRole(backend, "PlacementInventory").(currentPlacement); hasInventory {
			coordinate, _ := inventory.Current(ctx)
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

// currentPlacement is the part of a placement inventory role that names where the calling process sits.
type currentPlacement interface {
	Current(ctx context.Context) (*types.PlacementCoordinate, error)
}

// backendRole reads one role off a backend whose handle type the registry hides. It returns the role's
// implementation, or nil when the backend offers no such role.
func backendRole(backend registry.Backend, accessor string) any {
	typed := reflect.ValueOf(backend.Unwrap())
	if !typed.IsValid() {
		return nil
	}
	method := typed.MethodByName(accessor)
	if !method.IsValid() {
		return nil
	}
	out := method.Call(nil)
	if len(out) != 1 || out[0].Kind() != reflect.Pointer || out[0].IsNil() {
		return nil
	}
	role := out[0].Elem()
	if role.Kind() == reflect.Interface {
		if role.IsNil() {
			return nil
		}
		return role.Elem().Interface()
	}
	return role.Interface()
}

// backendRoleNames pairs each role's name in a report with the accessor that reads it, in report order.
var backendRoleNames = []struct{ name, accessor string }{
	{"placement", "Placement"},
	{"commandPlacement", "CommandPlacement"},
	{"placementInventory", "PlacementInventory"},
	{"agentInput", "AgentInput"},
	{"foreground", "Foreground"},
	{"relaunching", "Relaunching"},
	{"screen", "Screen"},
	{"zooming", "Zooming"},
	{"labeling", "Labeling"},
	{"agentNaming", "AgentNaming"},
	{"agentStatus", "AgentStatus"},
	{"groupHome", "GroupHome"},
	{"groupLayout", "GroupLayout"},
	{"spaceHome", "SpaceHome"},
	{"identity", "Identity"},
	{"handleLookup", "HandleLookup"},
	{"logPruning", "LogPruning"},
	{"versionInfo", "VersionInfo"},
	{"serverInfo", "ServerInfo"},
}

func backendRoles(backend registry.Backend) []string {
	roles := make([]string, 0)
	for _, role := range backendRoleNames {
		if backendRole(backend, role.accessor) != nil {
			roles = append(roles, role.name)
		}
	}
	return roles
}
