// Package status renders the fleet status table.
package status

import (
	"fmt"
	"math"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/format"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/table"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

type StatusRow = orchd.StatusRow
type FleetNames = orchd.FleetNames
type FleetStatus = orchd.FleetStatus

// TableFlags control optional columns in the status table.
type TableFlags struct {
	ShowSpace  bool `json:"showSpace"`
	ShowOwner  bool `json:"showOwner"`
	ShowBranch bool `json:"showBranch"`
	Human      bool `json:"human,omitempty"`
}

// StatusTableOptions configure the status table.
type StatusTableOptions struct {
	All      bool     `json:"all"`
	Host     bool     `json:"host"`
	CallerId *string  `json:"callerId,omitempty"`
	Human    bool     `json:"human,omitempty"`
	Columns  []string `json:"columns"`
}

// OwnerLabel returns the holder's name, or why there is none.
func OwnerLabel(row StatusRow, names FleetNames) *string {
	if row.Lease == nil {
		value := shared.NoOrchDriver
		return &value
	}
	if !row.Lease.HolderAlive {
		value := shared.DeadHolderDriver
		return &value
	}
	value := agentName(names.Agents, row.Lease.HolderId)
	return &value
}

func has(columns []string, name string) bool {
	for _, column := range columns {
		if column == name {
			return true
		}
	}
	return false
}
func value(pointer *string, fallback string) string {
	if pointer == nil {
		return fallback
	}
	return *pointer
}
func optional(pointer *string) string { return value(pointer, "-") }
func same(left, right *string) bool {
	if left == nil {
		return right == nil
	}
	return right != nil && *left == *right
}
func ownerCell(row StatusRow, names FleetNames, caller *string) string {
	if same(&row.Key, caller) {
		return "-"
	}
	owner := value(OwnerLabel(row, names), "-")
	if strings.HasPrefix(owner, shared.NoOrchDriver) && IsTTY {
		return tui.Dim(owner)
	}
	return owner
}

// formCap is the widest form id, the cap of the FORM column.
func formCap() int {
	widest := 0
	for _, id := range types.FormIds {
		widest = max(widest, len(id))
	}
	return widest
}

// stateCell is the STATE cell: the state, with a question mark when it is a fallback or its host is offline.
func stateCell(row StatusRow, caller *string) string {
	state := statusState(row)
	if same(&row.Key, caller) && row.StateFallback && state == "unknown" {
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
func environment(row StatusRow) string {
	if row.PaneId == nil || strings.HasPrefix(*row.PaneId, "{") {
		return value(row.Backend, "headless")
	}
	return *row.PaneId
}
func localId(row StatusRow) string {
	id := value(row.AgentId, row.Key)
	if row.Focused {
		id += "*"
	}
	return id
}
func statusState(row StatusRow) string {
	if row.Exited || !row.Alive {
		return "exited"
	}
	return row.State
}
func kindText(row StatusRow) string {
	if row.Kind == nil {
		return "pane orch did not spawn"
	}
	switch string(*row.Kind) {
	case "operator":
		return "operator terminal"
	case "session":
		return value(row.Agent, "harness") + " session"
	default:
		return "spawned agent"
	}
}
func whoMade(row StatusRow, names FleetNames, caller *string) string {
	asked := ""
	if row.AskedBy != nil {
		asked = "asked for by host " + *row.AskedBy + ", "
	}
	if row.Kind == nil || string(*row.Kind) != "agent" {
		if same(&row.Key, caller) {
			return "started here, this is you"
		}
		return "started here"
	}
	if row.SpawnedBy == nil {
		return asked + "no spawner recorded"
	}
	if same(row.SpawnedBy, caller) {
		return asked + "spawned by you"
	}
	return asked + "spawned by " + agentName(names.Agents, *row.SpawnedBy)
}
func lastText(row StatusRow) string {
	if row.HostOffline != nil {
		return format.FormatHostOffline(row.Host.Name, row.HostOffline.LastSeen)
	}
	if row.EndReason != nil {
		return "ended: " + util.Collapse(*row.EndReason)
	}
	if row.LastText != nil {
		return util.Collapse(*row.LastText)
	}
	return ""
}
func provenance(row StatusRow, names FleetNames, caller *string, columns []string) string {
	where := row.Host.Name
	if !has(columns, "cwd") {
		where += ":" + value(row.Cwd, "-")
	}
	when := "creation unrecorded"
	if row.CreatedAt != nil {
		when = "created " + format.FormatAge(*row.CreatedAt) + " ago"
	}
	parts := []string{kindText(row), whoMade(row, names, caller), where, when}
	// Whatever the LAST column cuts short of an offline host or an ending is said here whole.
	if row.HostOffline != nil || row.EndReason != nil {
		parts = append(parts, lastText(row))
	}
	return "  " + strings.Join(parts, " | ")
}
func localName(row StatusRow, names FleetNames, flags TableFlags, caller *string, ownsOthers bool) string {
	name := CallerNameLabel(value(row.Name, ""), row, caller, ownsOthers)
	if flags.ShowSpace {
		var spaceName *string
		if row.SpaceId != nil {
			if found, ok := names.Spaces[*row.SpaceId]; ok {
				spaceName = &found
			}
		}
		return FormatSpace(row.SpaceId, spaceName) + " / " + name
	}
	return name
}
func cost(row StatusRow) string {
	if row.Cost > 0 {
		return fmt.Sprintf("$%.2f", row.Cost)
	}
	return ""
}
func ctx(row StatusRow) string {
	if row.CtxPercent != nil {
		return fmt.Sprintf("%.0f%%", math.Floor(*row.CtxPercent+0.5))
	}
	return ""
}
func cells(row StatusRow, names FleetNames, flags TableFlags, host bool, caller *string, ownsOthers bool) []string {
	if flags.Human {
		result := []string{}
		if host {
			result = append(result, row.Host.Name)
		}
		name := CallerNameLabel(value(row.Name, "-"), row, caller, ownsOthers)
		return append(result, name, optional(row.Agent), form(row.Form), text.Truncate(value(row.Cwd, "-"), 30), text.Truncate(value(row.Worktree, "-"), 24), text.Truncate(value(row.Branch, "-"), 20), ownerCell(row, names, caller), stateCell(row, caller))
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
		result = append(result, optional(row.Branch))
	}
	model := policy.ModelShort(row.Model)
	if model == "" {
		model = "-"
	}
	return append(result, optional(row.Tab), optional(row.Agent), form(row.Form), model, stateCell(row, caller), cost(row), ctx(row), text.Truncate(util.Collapse(value(row.Task, "")), 40), text.Truncate(lastText(row), 50))
}
func form(value *orchd.FormId) string {
	if value == nil {
		return "-"
	}
	return string(*value)
}

// RenderStatusTable renders the fleet rows using the supplied columns and flags.
func RenderStatusTable(fleet FleetStatus, flags TableFlags, host bool, columns []string, caller *string) string {
	if len(fleet.Rows) == 0 {
		return ""
	}
	showOwner, showBranch := flags.ShowOwner, flags.ShowBranch
	headers := []string{}
	if host {
		headers = append(headers, "HOST")
	}
	caps := []int{}
	if host {
		caps = append(caps, math.MaxInt)
	}
	if flags.Human {
		headers = append(headers, "NAME", "HARNESS", "FORM", "CWD", "WORKTREE", "BRANCH", "OWNER", "STATE")
		caps = append(caps, 32, 10, formCap(), 30, 24, 20, 32, 12)
	} else {
		headers = append(headers, "ID", "ENV", "NAME")
		caps = append(caps, 12, 10, 32)
		if showOwner {
			headers = append(headers, "OWNER")
			caps = append(caps, 32)
		}
		if showBranch {
			headers = append(headers, "BRANCH")
			caps = append(caps, 24)
		}
		headers = append(headers, "TAB", "AGENT", "FORM", "MODEL", "STATE", "COST", "CTX", "TASK", "LAST")
		caps = append(caps, 8, 6, formCap(), 20, 10, 6, 4, 24, 34)
	}
	visibleHeaders, visibleCaps := []string{}, []int{}
	indexes := []int{}
	for i, header := range headers {
		if !has(columns, strings.ToLower(header)) {
			visibleHeaders = append(visibleHeaders, header)
			visibleCaps = append(visibleCaps, caps[i])
			indexes = append(indexes, i)
		}
	}
	ownsOthers := OwnsLiveWorker(fleet.Rows, caller)
	rows := make([][]string, 0, len(fleet.Rows))
	for _, row := range fleet.Rows {
		all := cells(row, fleet.Names, flags, host, caller, ownsOthers)
		visible := make([]string, 0, len(indexes))
		for _, i := range indexes {
			if i < len(all) {
				visible = append(visible, all[i])
			}
		}
		rows = append(rows, visible)
	}
	rendered := strings.Split(table.RenderTable(visibleHeaders, rows, visibleCaps), "\n")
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
		if row.Exited && IsTTY {
			line = tui.Dim(line)
		}
		under := provenance(row, fleet.Names, caller, columns)
		if IsTTY {
			under = tui.Dim(under)
		}
		output = append(output, line, under)
	}
	if owner := ownerFooter(fleet, flags, columns, caller); owner != nil {
		output = append(output, "owner: "+*owner)
	}
	return strings.Join(output, "\n")
}

// sharedOwner is the one owner every row but the caller's has, or nil when there is none or the owners differ.
func sharedOwner(fleet FleetStatus, caller *string) *string {
	var shared *string
	for _, row := range fleet.Rows {
		if same(&row.Key, caller) {
			continue
		}
		owner := OwnerLabel(row, fleet.Names)
		if owner == nil || (shared != nil && *shared != *owner) {
			return nil
		}
		shared = owner
	}
	return shared
}

// ownerFooter is the owner the OWNER column leaves out, when it is hidden or shared and an agent is not owned.
func ownerFooter(fleet FleetStatus, flags TableFlags, columns []string, caller *string) *string {
	shared := sharedOwner(fleet, caller)
	if flags.ShowOwner || has(columns, "owner") || shared == nil {
		return nil
	}
	for _, row := range fleet.Rows {
		if !same(&row.Key, caller) && !row.Owned {
			return shared
		}
	}
	return nil
}

// FormatStatusTable formats a fleet using its display options.
func FormatStatusTable(fleet FleetStatus, options StatusTableOptions) string {
	owners := map[string]bool{}
	branches := false
	for _, row := range fleet.Rows {
		if !same(&row.Key, options.CallerId) {
			owners[value(OwnerLabel(row, fleet.Names), "-")] = true
		}
		branches = branches || (row.Branch != nil && *row.Branch != "")
	}
	flags := TableFlags{ShowSpace: options.All && spaceCount(fleet.Rows) > 1, ShowOwner: len(owners) > 1, ShowBranch: branches, Human: options.Human}
	return RenderStatusTable(fleet, flags, options.Host, options.Columns, options.CallerId)
}
func spaceCount(rows []StatusRow) int {
	found := map[string]bool{}
	for _, row := range rows {
		found[value(row.SpaceId, "-")] = true
	}
	return len(found)
}

// LocalStatusTable formats the local fleet table.
func LocalStatusTable(fleet FleetStatus, all bool) string {
	return FormatStatusTable(fleet, StatusTableOptions{All: all})
}
