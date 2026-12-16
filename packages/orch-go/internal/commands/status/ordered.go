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
	clear := rowKeyClearers()
	for column := range hidden {
		keys, _ := statusColumnKeys(column)
		for _, key := range keys {
			if clearKey, known := clear[key]; known {
				clearKey(&output)
			}
		}
	}
	return output
}

// rowKeyClearers maps each JSON key of a status row to the change that leaves it out of the output.
func rowKeyClearers() map[string]func(*orchd.StatusOutputRow) {
	return map[string]func(*orchd.StatusOutputRow){
		"key":            func(o *orchd.StatusOutputRow) { o.Key = "" },
		"paneId":         func(o *orchd.StatusOutputRow) { o.PaneId = orchd.Patch[string]{} },
		"managed":        func(o *orchd.StatusOutputRow) { o.Managed = orchd.Optional[bool]{} },
		"name":           func(o *orchd.StatusOutputRow) { o.Name = orchd.Patch[string]{} },
		"agent":          func(o *orchd.StatusOutputRow) { o.Agent = orchd.Patch[string]{} },
		"focused":        func(o *orchd.StatusOutputRow) { o.Focused = orchd.Optional[bool]{} },
		"backendStatus":  func(o *orchd.StatusOutputRow) { o.BackendStatus = orchd.Patch[string]{} },
		"backend":        func(o *orchd.StatusOutputRow) { o.Backend = orchd.Patch[string]{} },
		"host":           func(o *orchd.StatusOutputRow) { o.Host = nil },
		"state":          func(o *orchd.StatusOutputRow) { o.State = orchd.Optional[string]{} },
		"task":           func(o *orchd.StatusOutputRow) { o.Task = orchd.Patch[string]{} },
		"dispatchId":     func(o *orchd.StatusOutputRow) { o.DispatchId = orchd.Patch[string]{} },
		"lastText":       func(o *orchd.StatusOutputRow) { o.LastText = orchd.Patch[string]{} },
		"agentId":        func(o *orchd.StatusOutputRow) { o.AgentId = orchd.Patch[string]{} },
		"owned":          func(o *orchd.StatusOutputRow) { o.Owned = orchd.Optional[bool]{} },
		"kind":           func(o *orchd.StatusOutputRow) { o.Kind = orchd.Patch[orchd.CallerKind]{} },
		"createdAt":      func(o *orchd.StatusOutputRow) { o.CreatedAt = orchd.Patch[float64]{} },
		"pid":            func(o *orchd.StatusOutputRow) { o.Pid = orchd.Patch[float64]{} },
		"tab":            func(o *orchd.StatusOutputRow) { o.Tab = orchd.Patch[string]{} },
		"form":           func(o *orchd.StatusOutputRow) { o.Form = orchd.Patch[orchd.FormId]{} },
		"spawnedBy":      func(o *orchd.StatusOutputRow) { o.SpawnedBy = orchd.Patch[string]{} },
		"worktree":       func(o *orchd.StatusOutputRow) { o.Worktree = orchd.Patch[string]{} },
		"branch":         func(o *orchd.StatusOutputRow) { o.Branch = orchd.Patch[string]{} },
		"cwd":            func(o *orchd.StatusOutputRow) { o.Cwd = orchd.Patch[string]{} },
		"model":          func(o *orchd.StatusOutputRow) { o.Model = orchd.Optional[string]{} },
		"stateFallback":  func(o *orchd.StatusOutputRow) { o.StateFallback = orchd.Optional[bool]{} },
		"exited":         func(o *orchd.StatusOutputRow) { o.Exited = orchd.Optional[bool]{} },
		"alive":          func(o *orchd.StatusOutputRow) { o.Alive = orchd.Optional[bool]{} },
		"cost":           func(o *orchd.StatusOutputRow) { o.Cost = orchd.Optional[float64]{} },
		"ctxPercent":     func(o *orchd.StatusOutputRow) { o.CtxPercent = orchd.Patch[float64]{} },
		"bridgeAttached": func(o *orchd.StatusOutputRow) { o.BridgeAttached = orchd.Patch[bool]{} },
		"tokens":         func(o *orchd.StatusOutputRow) { o.Tokens = orchd.Patch[orchd.TokenTotals]{} },
		"spaceId":        func(o *orchd.StatusOutputRow) { o.SpaceId = orchd.Patch[string]{} },
		"rootAgentId":    func(o *orchd.StatusOutputRow) { o.RootAgentId = orchd.Patch[string]{} },
		"hostOffline":    func(o *orchd.StatusOutputRow) { o.HostOffline = nil },
		"askedBy":        func(o *orchd.StatusOutputRow) { o.AskedBy = orchd.Patch[string]{} },
		"endReason":      func(o *orchd.StatusOutputRow) { o.EndReason = orchd.Patch[string]{} },
		"warning":        func(o *orchd.StatusOutputRow) { o.Warning = "" },
		"lease":          func(o *orchd.StatusOutputRow) { o.Lease = orchd.Patch[orchd.StatusRowLease]{} },
		"leaseKnown":     func(o *orchd.StatusOutputRow) { o.LeaseKnown = orchd.Optional[bool]{} },
	}
}
