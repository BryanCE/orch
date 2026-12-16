package status

import (
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// statusJSONText is the `--json` payload with only the selected columns.
func statusJSONText(names orchd.FleetNames, rows []orchd.StatusRow, hide map[string]struct{}) string {
	visible := make([]orchd.StatusOutputRow, len(rows))
	for i, row := range rows {
		visible[i] = FilterRowKeys(row, hide)
	}
	return orchjson.Text(orchd.StatusOutput{Names: names, Rows: visible}, true)
}

func FilterRowKeys(row orchd.StatusRow, hidden map[string]struct{}) orchd.StatusOutputRow {
	output := orchd.StatusOutputRow{
		Key: row.Key, PaneId: orchd.PatchSetOrReset(row.PaneId), Managed: &row.Managed,
		Name: orchd.PatchSetOrReset(row.Name), Agent: orchd.PatchSetOrReset(row.Agent), Focused: &row.Focused,
		BackendStatus: orchd.PatchSetOrReset(row.BackendStatus), Backend: orchd.PatchSetOrReset(row.Backend),
		Host: &row.Host, State: orchd.Some(row.State), Task: orchd.PatchSetOrReset(row.Task),
		DispatchId: orchd.PatchSetOrReset(row.DispatchId), LastText: orchd.PatchSetOrReset(row.LastText),
		AgentId: row.AgentId, Owned: &row.Owned, Kind: orchd.PatchSetOrReset(row.Kind),
		CreatedAt: orchd.PatchSetOrReset(row.CreatedAt), Pid: orchd.PatchSetOrReset(row.Pid),
		Tab: orchd.PatchSetOrReset(row.Tab), Form: orchd.PatchSetOrReset(row.Form),
		SpawnedBy: orchd.PatchSetOrReset(row.SpawnedBy), Worktree: orchd.PatchSetOrReset(row.Worktree),
		Branch: orchd.PatchSetOrReset(row.Branch), Cwd: orchd.PatchSetOrReset(row.Cwd),
		Model: orchd.Some(row.Model), StateFallback: &row.StateFallback, Exited: &row.Exited, Alive: &row.Alive,
		Cost: &row.Cost, CtxPercent: orchd.PatchSetOrReset(row.CtxPercent),
		BridgeAttached: orchd.PatchSetOrReset(row.BridgeAttached), Tokens: orchd.PatchSetOrReset(row.Tokens),
		SpaceId: row.SpaceId, RootAgentId: row.RootAgentId,
		AskedBy: orchd.PatchSetOrReset(row.AskedBy), EndReason: orchd.PatchSetOrReset(row.EndReason), Warning: row.Warning,
		Lease: orchd.PatchSetOrReset(row.Lease), LeaseKnown: &row.LeaseKnown,
	}
	if row.HostOffline != nil {
		output.HostOffline = &struct {
			LastSeen *float64 `json:"lastSeen"`
		}{LastSeen: row.HostOffline.LastSeen}
	}
	for column := range hidden {
		keys, _ := statusColumnKeys(column)
		for _, key := range keys {
			switch key {
			case "key":
				output.Key = ""
			case "paneId":
				output.PaneId = orchd.Patch[string]{}
			case "managed":
				output.Managed = nil
			case "name":
				output.Name = orchd.Patch[string]{}
			case "agent":
				output.Agent = orchd.Patch[string]{}
			case "focused":
				output.Focused = nil
			case "backendStatus":
				output.BackendStatus = orchd.Patch[string]{}
			case "backend":
				output.Backend = orchd.Patch[string]{}
			case "host":
				output.Host = nil
			case "state":
				output.State = orchd.Optional[string]{}
			case "task":
				output.Task = orchd.Patch[string]{}
			case "dispatchId":
				output.DispatchId = orchd.Patch[string]{}
			case "lastText":
				output.LastText = orchd.Patch[string]{}
			case "agentId":
				output.AgentId = orchd.Patch[string]{}
			case "owned":
				output.Owned = nil
			case "kind":
				output.Kind = orchd.Patch[orchd.CallerKind]{}
			case "createdAt":
				output.CreatedAt = orchd.Patch[float64]{}
			case "pid":
				output.Pid = orchd.Patch[float64]{}
			case "tab":
				output.Tab = orchd.Patch[string]{}
			case "form":
				output.Form = orchd.Patch[orchd.FormId]{}
			case "spawnedBy":
				output.SpawnedBy = orchd.Patch[string]{}
			case "worktree":
				output.Worktree = orchd.Patch[string]{}
			case "branch":
				output.Branch = orchd.Patch[string]{}
			case "cwd":
				output.Cwd = orchd.Patch[string]{}
			case "model":
				output.Model = orchd.Optional[string]{}
			case "stateFallback":
				output.StateFallback = nil
			case "exited":
				output.Exited = nil
			case "alive":
				output.Alive = nil
			case "cost":
				output.Cost = nil
			case "ctxPercent":
				output.CtxPercent = orchd.Patch[float64]{}
			case "bridgeAttached":
				output.BridgeAttached = orchd.Patch[bool]{}
			case "tokens":
				output.Tokens = orchd.Patch[orchd.TokenTotals]{}
			case "spaceId":
				output.SpaceId = orchd.Patch[string]{}
			case "rootAgentId":
				output.RootAgentId = orchd.Patch[string]{}
			case "hostOffline":
				output.HostOffline = nil
			case "askedBy":
				output.AskedBy = orchd.Patch[string]{}
			case "endReason":
				output.EndReason = orchd.Patch[string]{}
			case "warning":
				output.Warning = ""
			case "lease":
				output.Lease = orchd.Patch[orchd.StatusRowLease]{}
			case "leaseKnown":
				output.LeaseKnown = nil
			}
		}
	}
	return output
}
