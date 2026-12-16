// Package status renders the fleet status table.
package status

import (
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/format"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

type statusRow = orchd.StatusRow
type fleetNames = orchd.FleetNames
type fleetStatus = orchd.FleetStatus

// tableFlags control optional columns in the status table.
type tableFlags struct {
	ShowSpace  bool `json:"showSpace"`
	ShowOwner  bool `json:"showOwner"`
	ShowBranch bool `json:"showBranch"`
	Human      bool `json:"human,omitempty"`
}

// statusTableOptions configure the status table.
type statusTableOptions struct {
	All      bool                   `json:"all"`
	Host     bool                   `json:"host"`
	CallerId orchd.Optional[string] `json:"callerId,omitzero"`
	Human    bool                   `json:"human,omitempty"`
	Columns  []string               `json:"columns"`
	// Now is the instant, in milliseconds, every age in the table is counted from.
	Now float64 `json:"now"`
}

// ownerLabel returns the holder's name, or why there is none.
func ownerLabel(row statusRow, names fleetNames) orchd.Optional[string] {
	if row.Lease == nil {
		return orchd.Some(shared.NoOrchDriver)
	}
	if !row.Lease.HolderAlive {
		return orchd.Some(shared.DeadHolderDriver)
	}
	return orchd.Some(agentName(names.Agents, row.Lease.HolderId))
}

func has(columns []string, name string) bool {
	for _, column := range columns {
		if column == name {
			return true
		}
	}
	return false
}
func value(pointer orchd.Optional[string], fallback string) string {
	if !pointer.Set {
		return fallback
	}
	return pointer.Value
}
func ownerCell(row statusRow, names fleetNames, caller orchd.Optional[string]) string {
	if caller == orchd.Some(row.Key) {
		return "-"
	}
	owner := ownerLabel(row, names).Else("-").Value
	if strings.HasPrefix(owner, shared.NoOrchDriver) && util.IsTerminal(os.Stdout) {
		return tui.Dim(owner)
	}
	return owner
}

// formCap is the widest form id, the cap of the FORM column.
func formCap() int {
	widest := 0
	for _, id := range orchd.FormIdValues {
		widest = max(widest, len(id))
	}
	return widest
}

// stateCell is the STATE cell: the state, with a question mark when it is a fallback or its host is offline.
func stateCell(row statusRow, caller orchd.Optional[string]) string {
	state := statusState(row)
	if caller == orchd.Some(row.Key) && row.StateFallback && state == "unknown" {
		return "-"
	}
	if row.StateFallback || row.HostOffline != nil {
		return state + "?"
	}
	return state
}

// agentName is a name from the map, or the id itself when the map holds none.
func agentName(names map[string]string, id string) string {
	if name, found := names[id]; found {
		return name
	}
	return id
}
func environment(row statusRow) string {
	if !row.PaneId.Set || strings.HasPrefix(row.PaneId.Value, "{") {
		return value(row.Backend, "headless")
	}
	return row.PaneId.Value
}
func localId(row statusRow) string {
	id := value(orchd.Maybe(row.AgentId.Value()), row.Key)
	if row.Focused {
		id += "*"
	}
	return id
}
func statusState(row statusRow) string {
	if row.Exited || !row.Alive {
		return "exited"
	}
	return row.State
}
func kindText(row statusRow) string {
	if !row.Kind.Set {
		return "pane orch did not spawn"
	}
	switch string(row.Kind.Value) {
	case "operator":
		return "operator terminal"
	case "session":
		return value(row.Agent, "harness") + " session"
	default:
		return "spawned agent"
	}
}
func whoMade(row statusRow, names fleetNames, caller orchd.Optional[string]) string {
	asked := ""
	if row.AskedBy.Set {
		asked = "asked for by host " + row.AskedBy.Value + ", "
	}
	if !row.Kind.Set || string(row.Kind.Value) != "agent" {
		if caller == orchd.Some(row.Key) {
			return "started here, this is you"
		}
		return "started here"
	}
	if !row.SpawnedBy.Set {
		return asked + "no spawner recorded"
	}
	if caller == orchd.Some(row.SpawnedBy.Value) {
		return asked + "spawned by you"
	}
	return asked + "spawned by " + agentName(names.Agents, row.SpawnedBy.Value)
}
func lastText(row statusRow, now float64) string {
	if row.HostOffline != nil {
		return format.FormatHostOffline(row.Host.Name, row.HostOffline.LastSeen, now)
	}
	if row.EndReason.Set {
		return "ended: " + util.Collapse(row.EndReason.Value)
	}
	if row.LastText.Set {
		return util.Collapse(row.LastText.Value)
	}
	return ""
}
func provenance(row statusRow, names fleetNames, caller orchd.Optional[string], columns []string, now float64) string {
	where := row.Host.Name
	if !has(columns, "cwd") {
		where += ":" + value(row.Cwd, "-")
	}
	when := "creation unrecorded"
	if row.CreatedAt.Set {
		when = "created " + format.FormatAgeAt(row.CreatedAt.Value, now) + " ago"
	}
	parts := []string{kindText(row), whoMade(row, names, caller), where, when}
	// Whatever the LAST column cuts short of an offline host or an ending is said here whole.
	if row.HostOffline != nil || row.EndReason.Set {
		parts = append(parts, lastText(row, now))
	}
	return "  " + strings.Join(parts, " | ")
}
func localName(row statusRow, names fleetNames, flags tableFlags, caller orchd.Optional[string], ownsOthers bool) string {
	name := callerNameLabel(value(row.Name, ""), row, caller, ownsOthers)
	if flags.ShowSpace {
		spaceId := orchd.Maybe(row.SpaceId.Value())
		spaceName, found := names.Spaces[spaceId.Value]
		return formatSpace(spaceId, orchd.Maybe(spaceName, spaceId.Set && found)) + " / " + name
	}
	return name
}
func cost(row statusRow) string {
	if row.Cost > 0 {
		return fmt.Sprintf("$%.2f", row.Cost)
	}
	return ""
}
func ctx(row statusRow) string {
	if row.CtxPercent.Set {
		return fmt.Sprintf("%.0f%%", math.Floor(row.CtxPercent.Value+0.5))
	}
	return ""
}
func cells(row statusRow, names fleetNames, flags tableFlags, host bool, caller orchd.Optional[string], ownsOthers bool, now float64) []string {
	if flags.Human {
		result := []string{}
		if host {
			result = append(result, row.Host.Name)
		}
		name := callerNameLabel(value(row.Name, "-"), row, caller, ownsOthers)
		return append(result, name, value(row.Agent, "-"), form(row.Form), text.Truncate(value(row.Cwd, "-"), 30), text.Truncate(value(row.Worktree, "-"), 24), text.Truncate(value(row.Branch, "-"), 20), ownerCell(row, names, caller), stateCell(row, caller))
	}
	name := localName(row, names, flags, caller, ownsOthers)
	result := []string{}
	if host {
		result = append(result, row.Host.Name)
	}
	result = append(result, localId(row), environment(row), name)
	if flags.ShowOwner {
		result = append(result, ownerCell(row, names, caller))
	}
	if flags.ShowBranch {
		result = append(result, value(row.Branch, "-"))
	}
	model := policy.ModelShort(row.Model)
	if model == "" {
		model = "-"
	}
	return append(result, value(row.Tab, "-"), value(row.Agent, "-"), form(row.Form), model, stateCell(row, caller), cost(row), ctx(row), text.Truncate(util.Collapse(value(row.Task, "")), 40), text.Truncate(lastText(row, now), 50))
}
func form(value orchd.Optional[orchd.FormId]) string {
	if !value.Set {
		return "-"
	}
	return string(value.Value)
}

// tableHeaders are the table's headers and each one's width cap, before any column is hidden.
func tableHeaders(flags tableFlags, host bool) ([]string, []int) {
	headers, caps := []string{}, []int{}
	if host {
		headers = append(headers, "HOST")
		caps = append(caps, math.MaxInt)
	}
	if flags.Human {
		headers = append(headers, "NAME", "HARNESS", "FORM", "CWD", "WORKTREE", "BRANCH", "OWNER", "STATE")
		caps = append(caps, 32, 10, formCap(), 30, 24, 20, 32, 12)
		return headers, caps
	}
	headers = append(headers, "ID", "ENV", "NAME")
	caps = append(caps, 12, 10, 32)
	if flags.ShowOwner {
		headers = append(headers, "OWNER")
		caps = append(caps, 32)
	}
	if flags.ShowBranch {
		headers = append(headers, "BRANCH")
		caps = append(caps, 24)
	}
	headers = append(headers, "TAB", "AGENT", "FORM", "MODEL", "STATE", "COST", "CTX", "TASK", "LAST")
	caps = append(caps, 8, 6, formCap(), 20, 10, 6, 4, 24, 34)
	return headers, caps
}

// visibleColumns are the headers, caps and cell indexes of the columns not hidden.
func visibleColumns(flags tableFlags, host bool, columns []string) ([]string, []int, []int) {
	headers, caps := tableHeaders(flags, host)
	visibleHeaders, visibleCaps, indexes := []string{}, []int{}, []int{}
	for i, header := range headers {
		if !has(columns, strings.ToLower(header)) {
			visibleHeaders = append(visibleHeaders, header)
			visibleCaps = append(visibleCaps, caps[i])
			indexes = append(indexes, i)
		}
	}
	return visibleHeaders, visibleCaps, indexes
}

// pickCells are the cells at indexes, skipping any index past the row's end.
func pickCells(all []string, indexes []int) []string {
	visible := make([]string, 0, len(indexes))
	for _, i := range indexes {
		if i < len(all) {
			visible = append(visible, all[i])
		}
	}
	return visible
}

// renderStatusTable renders the fleet rows using the supplied columns and flags; now is the instant every age counts from.
func renderStatusTable(fleet fleetStatus, flags tableFlags, host bool, columns []string, caller orchd.Optional[string], now float64) string {
	if len(fleet.Rows) == 0 {
		return ""
	}
	visibleHeaders, visibleCaps, indexes := visibleColumns(flags, host, columns)
	ownsOthers := ownsLiveWorker(fleet.Rows, caller)
	rows := make([][]string, 0, len(fleet.Rows))
	for _, row := range fleet.Rows {
		rows = append(rows, pickCells(cells(row, fleet.Names, flags, host, caller, ownsOthers, now), indexes))
	}
	rendered := strings.Split(text.RenderTable(visibleHeaders, rows, visibleCaps), "\n")
	output := []string{"", ""}
	if len(rendered) > 0 {
		output[0] = rendered[0]
	}
	if len(rendered) > 1 {
		output[1] = rendered[1]
	}
	for i, row := range fleet.Rows {
		line := ""
		if i+2 < len(rendered) {
			line = rendered[i+2]
		}
		if row.Exited && util.IsTerminal(os.Stdout) {
			line = tui.Dim(line)
		}
		under := provenance(row, fleet.Names, caller, columns, now)
		if util.IsTerminal(os.Stdout) {
			under = tui.Dim(under)
		}
		output = append(output, line, under)
	}
	if owner := ownerFooter(fleet, flags, columns, caller); owner.Set {
		output = append(output, "owner: "+owner.Value)
	}
	return strings.Join(output, "\n")
}

// sharedOwner is the one owner every row but the caller's has, or nil when there is none or the owners differ.
func sharedOwner(fleet fleetStatus, caller orchd.Optional[string]) orchd.Optional[string] {
	var shared orchd.Optional[string]
	for _, row := range fleet.Rows {
		if caller == orchd.Some(row.Key) {
			continue
		}
		owner := ownerLabel(row, fleet.Names)
		if shared.Set && shared != owner {
			return orchd.Optional[string]{}
		}
		shared = owner
	}
	return shared
}

// ownerFooter is the owner the OWNER column leaves out, when it is hidden or shared and an agent is not owned.
func ownerFooter(fleet fleetStatus, flags tableFlags, columns []string, caller orchd.Optional[string]) orchd.Optional[string] {
	shared := sharedOwner(fleet, caller)
	if flags.ShowOwner || has(columns, "owner") || !shared.Set {
		return orchd.Optional[string]{}
	}
	for _, row := range fleet.Rows {
		if caller != orchd.Some(row.Key) && !row.Owned {
			return shared
		}
	}
	return orchd.Optional[string]{}
}

// formatStatusTable formats a fleet using its display options.
func formatStatusTable(fleet fleetStatus, options statusTableOptions) string {
	owners := map[string]bool{}
	branches := false
	for _, row := range fleet.Rows {
		if options.CallerId != orchd.Some(row.Key) {
			owners[ownerLabel(row, fleet.Names).Else("-").Value] = true
		}
		branches = branches || (row.Branch.Set && row.Branch.Value != "")
	}
	flags := tableFlags{ShowSpace: options.All && spaceCount(fleet.Rows) > 1, ShowOwner: len(owners) > 1, ShowBranch: branches, Human: options.Human}
	return renderStatusTable(fleet, flags, options.Host, options.Columns, options.CallerId, options.Now)
}
func spaceCount(rows []statusRow) int {
	found := map[string]bool{}
	for _, row := range rows {
		found[value(orchd.Maybe(row.SpaceId.Value()), "-")] = true
	}
	return len(found)
}
