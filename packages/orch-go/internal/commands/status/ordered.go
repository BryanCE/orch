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
		Key: row.Key, PaneId: row.PaneId.PatchOrReset(), Managed: orchd.Some(row.Managed),
		Name: row.Name.PatchOrReset(), Agent: row.Agent.PatchOrReset(), Focused: orchd.Some(row.Focused),
		BackendStatus: row.BackendStatus.PatchOrReset(), Backend: row.Backend.PatchOrReset(),
		Host: &row.Host, State: orchd.Some(row.State), Task: row.Task.PatchOrReset(),
		DispatchId: row.DispatchId.PatchOrReset(), LastText: row.LastText.PatchOrReset(),
		AgentId: row.AgentId, Owned: orchd.Some(row.Owned), Kind: row.Kind.PatchOrReset(),
		CreatedAt: row.CreatedAt.PatchOrReset(), Pid: row.Pid.PatchOrReset(),
		Tab: row.Tab.PatchOrReset(), Form: row.Form.PatchOrReset(),
		SpawnedBy: row.SpawnedBy.PatchOrReset(), Worktree: row.Worktree.PatchOrReset(),
		Branch: row.Branch.PatchOrReset(), Cwd: row.Cwd.PatchOrReset(),
		Model: orchd.Some(row.Model), StateFallback: orchd.Some(row.StateFallback), Exited: orchd.Some(row.Exited), Alive: orchd.Some(row.Alive),
		Cost: orchd.Some(row.Cost), CtxPercent: row.CtxPercent.PatchOrReset(),
		BridgeAttached: row.BridgeAttached.PatchOrReset(), Tokens: orchd.PatchSetOrReset(row.Tokens),
		SpaceId: row.SpaceId, RootAgentId: row.RootAgentId,
		AskedBy: row.AskedBy.PatchOrReset(), EndReason: row.EndReason.PatchOrReset(), Warning: row.Warning,
		Lease: orchd.PatchSetOrReset(row.Lease), LeaseKnown: orchd.Some(row.LeaseKnown),
	}
	if row.HostOffline != nil {
		output.HostOffline = &struct {
			LastSeen orchd.Optional[float64] `json:"lastSeen"`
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
				output.Managed = orchd.Optional[bool]{}
			case "name":
				output.Name = orchd.Patch[string]{}
			case "agent":
				output.Agent = orchd.Patch[string]{}
			case "focused":
				output.Focused = orchd.Optional[bool]{}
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
				output.Owned = orchd.Optional[bool]{}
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
				output.StateFallback = orchd.Optional[bool]{}
			case "exited":
				output.Exited = orchd.Optional[bool]{}
			case "alive":
				output.Alive = orchd.Optional[bool]{}
			case "cost":
				output.Cost = orchd.Optional[float64]{}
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
				output.LeaseKnown = orchd.Optional[bool]{}
			}
		}
	}
	return output
}
