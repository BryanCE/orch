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
		return configuredBackend(reports, configured.Value)
	}
	inSession := firstBackend(reports, func(report *types.DoctorBackendReport) bool {
		return containsRole(report.Roles, "placementInventory") && backendDetected(report) && report.InsideSession && backendEnabled(report)
	})
	if inSession != nil {
		return inSession
	}
	return firstBackend(reports, func(report *types.DoctorBackendReport) bool {
		return !containsRole(report.Roles, "placementInventory") && backendEnabled(report)
	})
}

// configuredBackend is the report of the configured backend when it is enabled, and nil otherwise.
func configuredBackend(reports []types.DoctorBackendReport, id string) *types.DoctorBackendReport {
	report := firstBackend(reports, func(report *types.DoctorBackendReport) bool { return report.Id == id })
	if report == nil || !backendEnabled(report) {
		return nil
	}
	return report
}

// firstBackend is the first report that matches, or nil.
func firstBackend(reports []types.DoctorBackendReport, matches func(*types.DoctorBackendReport) bool) *types.DoctorBackendReport {
	for index := range reports {
		if matches(&reports[index]) {
			return &reports[index]
		}
	}
	return nil
}

// backendEnabled reports whether a backend is enabled; one that does not say is.
func backendEnabled(report *types.DoctorBackendReport) bool {
	return !report.Enabled.Set || report.Enabled.Value
}

// backendDetected reports whether a backend was detected on this host.
func backendDetected(report *types.DoctorBackendReport) bool {
	return report.Detected.Set && report.Detected.Value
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
	result := types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: status, Detail: detail}}
	if backends != nil {
		result.Backends = append([]types.DoctorBackendReport{}, backends...)
	}
	return result
}

// backendCapabilitiesVerdict checks that enabled backends are detected and the active backend is inside its session.
func backendCapabilitiesVerdict(backends []types.DoctorBackendReport, configured orchd.Optional[string]) types.CheckResult {
	active := activeBackend(backends, configured)
	unavailable := make([]string, 0)
	for index := range backends {
		if backendEnabled(&backends[index]) && !backendDetected(&backends[index]) {
			unavailable = append(unavailable, backends[index].Id)
		}
	}
	failReasons := make([]string, 0)
	warnReasons := make([]string, 0)
	if len(unavailable) != 0 {
		failReasons = append(failReasons, "unavailable: "+strings.Join(unavailable, ", "))
	}
	if active != nil && backendDetected(active) && !active.InsideSession {
		warnReasons = append(warnReasons, fmt.Sprintf("active backend %s is not inside a live session - open a %s workspace and re-run", active.Id, active.Id))
	}
	rows := make([]string, 0, len(backends))
	for index := range backends {
		backend := &backends[index]
		isActive := backend == active || (backend.Active.Set && backend.Active.Value)
		rows = append(rows, backendRow(backend, isActive))
	}
	return backendVerdict("backend-environments", "Backend environments", rows, failReasons, warnReasons, "no supported backends", backends)
}

// backendRow describes one backend for the environments report.
func backendRow(backend *types.DoctorBackendReport, isActive bool) string {
	return fmt.Sprintf("%s%s: detected=%t, enabled=%t, active=%t, insideSession=%t, roles=%s", backend.Id, activeMarker(isActive), backendDetected(backend), backendEnabled(backend), isActive, backend.InsideSession, rolesText(backend.Roles))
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
func serverMismatch(plexerID types.BackendId, server *types.ServerReport) *string {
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

// backendVersionsVerdict compares supported versions separately from host discovery.
func backendVersionsVerdict(observations []types.BackendVersionObservation) types.CheckResult {
	rows := make([]string, 0, len(observations))
	failures := make([]string, 0)
	unreadable := make([]string, 0)
	for _, observation := range observations {
		server := observation.Server
		if !observation.Detected {
			rows = append(rows, fmt.Sprintf("%s: not installed", observation.PlexerID))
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
	var probeFailures []string
	probeFailed := func(id types.BackendId, probe string, err error) {
		probeFailures = append(probeFailures, fmt.Sprintf("%s: %s failed: %v", id, probe, err))
	}
	for _, backend := range all {
		versionInfo := backend.Roles().VersionInfo
		if !offered(versionInfo) {
			continue
		}
		role := *versionInfo
		detected, err := backend.IsAvailable(ctx)
		if err != nil {
			probeFailed(backend.ID(), "availability probe", err)
		}
		var installed orchd.Optional[string]
		if detected {
			if installed, err = role.Installed(ctx); err != nil {
				probeFailed(backend.ID(), "installed version probe", err)
			}
		}
		var server *types.ServerReport
		if detected {
			if serverInfo := backend.Roles().ServerInfo; offered(serverInfo) {
				if server, err = (*serverInfo).Running(ctx); err != nil {
					probeFailed(backend.ID(), "server probe", err)
				}
			}
		}
		observation := types.BackendVersionObservation{PlexerID: backend.ID(), Range: role.Supported(), Detected: detected, Installed: installed, Server: server}
		observations = append(observations, observation)
	}
	verdict := backendVersionsVerdict(observations)
	if len(probeFailures) != 0 {
		verdict.Status = types.CheckStatusFail
		verdict.Detail = strings.Join(probeFailures, "; ") + "\n    " + verdict.Detail
	}
	return verdict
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
		if inventory := backend.Roles().PlacementInventory; offered(inventory) {
			coordinate, _ := (*inventory).Current(ctx)
			if coordinate != nil {
				space = coordinate.Workspace
			}
		}
		report := types.DoctorBackendReport{
			Id: string(backend.ID()), Detected: orchd.Some(detected), Enabled: orchd.Some(isEnabled),
			Active: orchd.Some(false), InsideSession: insideSession, Space: space,
			Roles: backendRoles(backend),
		}
		reports = append(reports, report)
	}
	active := activeBackend(reports, configured)
	if active != nil {
		for index := range reports {
			reports[index].Active = orchd.Some(&reports[index] == active)
		}
	}
	return backendCapabilitiesVerdict(reports, configured)
}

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
		{"placement", offered(backend.Roles().Placement)},
		{"commandPlacement", offered(backend.Roles().CommandPlacement)},
		{"placementInventory", offered(backend.Roles().PlacementInventory)},
		{"agentInput", offered(backend.Roles().AgentInput)},
		{"foreground", offered(backend.Roles().Foreground)},
		{"relaunching", offered(backend.Roles().Relaunching)},
		{"screen", offered(backend.Roles().Screen)},
		{"zooming", offered(backend.Roles().Zooming)},
		{"labeling", offered(backend.Roles().Labeling)},
		{"agentNaming", offered(backend.Roles().AgentNaming)},
		{"groupHome", offered(backend.Roles().GroupHome)},
		{"groupLayout", offered(backend.Roles().GroupLayout)},
		{"spaceHome", offered(backend.Roles().SpaceHome)},
		{"identity", offered(backend.Identity())},
		{"handleLookup", offered(backend.Roles().HandleLookup)},
		{"logPruning", backend.Roles().LogPruning != nil},
		{"versionInfo", offered(backend.Roles().VersionInfo)},
		{"serverInfo", offered(backend.Roles().ServerInfo)},
	} {
		if role.offered {
			roles = append(roles, role.name)
		}
	}
	return roles
}
