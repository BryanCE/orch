// `orch status` as orchd answers it: every agent's row from this store, and for each agent a
// linked host runs for this one, what that host's orchd knows of it now. That orchd holds
// the agent's environment, its reports and its run, so its row's live facts are the ones a
// caller here reads; this store's reference row keeps who asked for it and who holds it.
package handlers

import (
	"context"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// withHostFacts is what an agent's host knows of it now, laid over a row: its environment, state, model
// and run.
func withHostFacts(row, there orchd.StatusRow) orchd.StatusRow {
	row.Backend = there.Backend
	row.BackendStatus = there.BackendStatus
	row.BridgeAttached = there.BridgeAttached
	row.Model = there.Model
	row.State = there.State
	row.StateFallback = there.StateFallback
	row.Exited = there.Exited
	row.Alive = there.Alive
	row.Task = there.Task
	row.LastText = there.LastText
	row.Cost = there.Cost
	row.CtxPercent = there.CtxPercent
	row.DispatchId = there.DispatchId
	row.Tokens = there.Tokens
	row.EndReason = there.EndReason
	return row
}

// hostRows asks the rows of the agents a linked host runs for this one, by agent, from each host whose
// link is up. A host that cannot answer now leaves its rows as this store has them.
func hostRows(ctx context.Context, state *server.DaemonState, rows []orchd.StatusRow) (map[string]orchd.StatusRow, error) {
	db := state.Store.Get()
	identity, err := hosts.HostIdentity()
	if err != nil {
		return nil, err
	}
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return nil, err
	}
	asked := hostsToAsk(rows, identity.Id)
	answers := make([][]orchd.StatusRow, len(asked))
	var group sync.WaitGroup
	for index, hostID := range asked {
		group.Add(1)
		go func() {
			defer group.Done()
			host, found := linked[hostID]
			if !found {
				return
			}
			answers[index] = askHostRows(ctx, state, host.Name)
		}()
	}
	group.Wait()
	far := map[string]orchd.StatusRow{}
	allRows := []orchd.StatusRow{}
	for _, rowsThere := range answers {
		for _, row := range rowsThere {
			allRows = append(allRows, row)
			far[row.Key] = row
		}
	}
	state.StatusCache.Remember(allRows)
	return far, nil
}

// hostsToAsk is each other host the rows name once, in order, leaving out hosts already offline.
func hostsToAsk(rows []orchd.StatusRow, self orchd.HostId) []orchd.HostId {
	asked := []orchd.HostId{}
	seen := map[orchd.HostId]bool{}
	for _, row := range rows {
		if row.Host.Id != self && row.HostOffline == nil && !seen[row.Host.Id] {
			seen[row.Host.Id] = true
			asked = append(asked, row.Host.Id)
		}
	}
	return asked
}

// askHostRows is the rows a linked host answers for the agents it runs, or nil when its link is not
// up or the call fails.
func askHostRows(ctx context.Context, state *server.DaemonState, name string) []orchd.StatusRow {
	hostLink, err := state.Hosts.Link(name)
	if err != nil || hostLink.Current().Kind != orchd.HostLinkStateUp {
		return nil
	}
	answer, err := link.Call(ctx, hostLink, wire.PeerStatusCall(orchd.PeerStatusRequest{}), 0)
	if err != nil {
		state.Services.Logger.Warn("status.host-rows-failed", orchlog.Text("host", name), orchlog.Text("error", err.Error()))
		return nil
	}
	return answer.Rows
}

// StatusAnywhere answers the fleet's rows, each agent on a linked host carrying what that host knows of it now.
func StatusAnywhere(ctx context.Context, state *server.DaemonState, params wire.StatusParams) (wire.StatusResult, error) {
	local, err := state.Fleet.Status(ctx, params.Caller)
	if err != nil {
		return wire.StatusResult{}, err
	}
	far, err := hostRows(ctx, state, local.Rows)
	if err != nil {
		return wire.StatusResult{}, err
	}
	rows := make([]orchd.StatusRow, 0, len(local.Rows))
	for _, row := range local.Rows {
		if there, found := far[row.Key]; found {
			rows = append(rows, withHostFacts(row, there))
			continue
		}
		// Its host is offline: it still runs in the environment that host last named.
		if row.HostOffline != nil {
			if environment, known := state.StatusCache.Backend(row.Key); known {
				row.Backend = environment
			}
		}
		rows = append(rows, row)
	}
	return wire.StatusResult{Names: local.Names, Rows: rows}, nil
}

// PeerStatus answers a linked host's orchd: the rows of the agents it asked this host to run, and the
// place in this orchd's event log they were read at. Read in one turn, so every event after that place
// is newer than the rows.
func PeerStatus(ctx context.Context, state *server.DaemonState, request types.RpcRequestContext) (wire.PeerStatusResult, error) {
	peer, err := requirePeer(request)
	if err != nil {
		return wire.PeerStatusResult{}, err
	}
	db := state.Store.Get()
	fleet, err := state.Fleet.Status(ctx, orchd.Optional[string]{})
	if err != nil {
		return wire.PeerStatusResult{}, err
	}
	rows := []orchd.StatusRow{}
	for _, row := range fleet.Rows {
		origin, err := db.OriginOf(ctx, types.AgentId(row.Key))
		if err != nil {
			return wire.PeerStatusResult{}, err
		}
		if origin != nil && origin.AskedBy == peer {
			rows = append(rows, row)
		}
	}
	seq, err := db.NewestEventSeq(ctx)
	if err != nil {
		return wire.PeerStatusResult{}, err
	}
	log, err := server.EventLogID(ctx, db, state.Boot.CodeHash, state.Clock())
	if err != nil {
		return wire.PeerStatusResult{}, err
	}
	return wire.PeerStatusResult{Names: fleet.Names, Rows: rows, Place: orchd.EventLogPlace{Seq: seq, Log: log}}, nil
}
