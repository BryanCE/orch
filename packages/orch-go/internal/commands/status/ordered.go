package status

import (
	"bytes"
	"sort"

	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// orderedField is one key of a JSON object and the value it holds.
type orderedField struct {
	Key   string
	Value any
}

// orderedObject is a JSON object whose keys are written in the order they are listed.
type orderedObject []orderedField

// MarshalJSON writes the object with its keys in the order they are listed.
func (object orderedObject) MarshalJSON() ([]byte, error) {
	var buffer bytes.Buffer
	buffer.WriteByte('{')
	for i, field := range object {
		if i > 0 {
			buffer.WriteByte(',')
		}
		value, err := orchjson.Stringify(field.Value, false)
		if err != nil {
			return nil, err
		}
		buffer.WriteString(orchjson.Quote(field.Key) + ":" + value)
	}
	buffer.WriteByte('}')
	return buffer.Bytes(), nil
}

// statusJSONText is the `--json` payload: the names, then the rows, each row without the hidden columns.
func statusJSONText(names orchd.FleetNames, rows []orchd.StatusRow, hide map[string]struct{}) string {
	visible := make([]orderedObject, len(rows))
	for i, row := range rows {
		visible[i] = FilterRowKeys(row, hide)
	}
	return orchjson.Text(orderedObject{
		{Key: "names", Value: statusNames(rows, names)},
		{Key: "rows", Value: visible},
	}, true)
}

// statusNames is the names object: each map's entries in the order the rows first name them, then any
// name no row names, sorted by id.
func statusNames(rows []orchd.StatusRow, names orchd.FleetNames) orderedObject {
	agentIds := []string{}
	spaceIds := []string{}
	for _, row := range rows {
		if row.SpawnedBy != nil {
			agentIds = append(agentIds, *row.SpawnedBy)
		}
		if row.RootAgentId.Ptr() != nil {
			agentIds = append(agentIds, *row.RootAgentId.Ptr())
		}
		if row.Lease != nil {
			agentIds = append(agentIds, row.Lease.HolderId)
		}
		if row.SpaceId.Ptr() != nil {
			spaceIds = append(spaceIds, *row.SpaceId.Ptr())
		}
	}
	return orderedObject{
		{Key: "agents", Value: namedEntries(agentIds, names.Agents)},
		{Key: "spaces", Value: namedEntries(spaceIds, names.Spaces)},
	}
}

// namedEntries is one names map as an object: the ids in the order given, each once, when the map names
// them; then the rest of the map, sorted by id.
func namedEntries(ids []string, names map[string]string) orderedObject {
	entries := orderedObject{}
	seen := map[string]bool{}
	add := func(id string) {
		name, named := names[id]
		if !named || seen[id] {
			return
		}
		seen[id] = true
		entries = append(entries, orderedField{Key: id, Value: name})
	}
	for _, id := range ids {
		add(id)
	}
	rest := make([]string, 0, len(names))
	for id := range names {
		rest = append(rest, id)
	}
	sort.Strings(rest)
	for _, id := range rest {
		add(id)
	}
	return entries
}

// statusRowFields is every key of a row in the order the STATUS_ROW schema emits them. The CLI parses
// orchd's reply with that schema, and a parsed object keeps the schema's key order, not the order the
// handler built the row in: ENTITY's picked keys come first, then the keys STATUS_ROW extends with.
// Optional keys are present only when the row has them. Nested objects follow their own schemas the same
// way: host, lease, hostOffline and tokens each list their keys in schema order.
func statusRowFields(row orchd.StatusRow) orderedObject {
	fields := orderedObject{
		{Key: "key", Value: row.Key},
		{Key: "paneId", Value: row.PaneId},
		{Key: "managed", Value: row.Managed},
		{Key: "name", Value: row.Name},
		{Key: "agent", Value: row.Agent},
		{Key: "focused", Value: row.Focused},
		{Key: "backendStatus", Value: row.BackendStatus},
		{Key: "backend", Value: row.Backend},
		{Key: "host", Value: hostFields(row.Host)},
		{Key: "state", Value: row.State},
		{Key: "task", Value: row.Task},
		{Key: "dispatchId", Value: row.DispatchId},
		{Key: "lastText", Value: row.LastText},
		{Key: "agentId", Value: row.AgentId},
		{Key: "owned", Value: row.Owned},
		{Key: "kind", Value: row.Kind},
		{Key: "createdAt", Value: row.CreatedAt},
		{Key: "pid", Value: row.Pid},
		{Key: "tab", Value: row.Tab},
		{Key: "form", Value: row.Form},
		{Key: "spawnedBy", Value: row.SpawnedBy},
		{Key: "worktree", Value: row.Worktree},
		{Key: "branch", Value: row.Branch},
		{Key: "cwd", Value: row.Cwd},
		{Key: "model", Value: row.Model},
		{Key: "stateFallback", Value: row.StateFallback},
		{Key: "exited", Value: row.Exited},
		{Key: "alive", Value: row.Alive},
		{Key: "cost", Value: row.Cost},
		{Key: "ctxPercent", Value: row.CtxPercent},
		{Key: "bridgeAttached", Value: row.BridgeAttached},
		{Key: "tokens", Value: tokenFields(row.Tokens)},
		{Key: "spaceId", Value: row.SpaceId},
		{Key: "rootAgentId", Value: row.RootAgentId},
	}
	if row.HostOffline != nil {
		fields = append(fields, orderedField{Key: "hostOffline", Value: orderedObject{
			{Key: "lastSeen", Value: row.HostOffline.LastSeen},
		}})
	}
	fields = append(fields,
		orderedField{Key: "askedBy", Value: row.AskedBy},
		orderedField{Key: "endReason", Value: row.EndReason},
	)
	if row.Warning != nil {
		fields = append(fields, orderedField{Key: "warning", Value: row.Warning})
	}
	// The lease lists holderId then holderAlive, as STATUS_ROW's lease object does, or is null when unheld.
	var lease any
	if row.Lease != nil {
		lease = orderedObject{
			{Key: "holderId", Value: row.Lease.HolderId},
			{Key: "holderAlive", Value: row.Lease.HolderAlive},
		}
	}
	return append(fields,
		orderedField{Key: "lease", Value: lease},
		orderedField{Key: "leaseKnown", Value: row.LeaseKnown},
	)
}

// hostFields is a host identity as the HOST_IDENTITY schema emits it: id, name, os.
func hostFields(host orchd.HostIdentity) orderedObject {
	return orderedObject{
		{Key: "id", Value: host.Id},
		{Key: "name", Value: host.Name},
		{Key: "os", Value: host.Os},
	}
}

// tokenFields is a row's token totals as the TOKEN_TOTALS schema emits them: input, output, cacheRead and
// cacheWrite, each present only when the totals have it; null when the row has no totals.
func tokenFields(tokens *orchd.TokenTotals) any {
	if tokens == nil {
		return nil
	}
	fields := orderedObject{}
	if tokens.Input != nil {
		fields = append(fields, orderedField{Key: "input", Value: *tokens.Input})
	}
	if tokens.Output != nil {
		fields = append(fields, orderedField{Key: "output", Value: *tokens.Output})
	}
	if tokens.CacheRead != nil {
		fields = append(fields, orderedField{Key: "cacheRead", Value: *tokens.CacheRead})
	}
	if tokens.CacheWrite != nil {
		fields = append(fields, orderedField{Key: "cacheWrite", Value: *tokens.CacheWrite})
	}
	return fields
}
