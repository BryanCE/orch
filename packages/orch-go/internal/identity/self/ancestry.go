package self

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

// EnclosingAgent returns the nearest ancestor of process with a live row, absent when there is none. Only the OS here can walk a
// process's ancestors, so a process on another host has none.
func EnclosingAgent(ctx context.Context, thisHost hosts.Here, s *store.Store, process orchd.HostedProcess) (orchd.Optional[string], error) {
	local, err := processidentity.LocalProcessOf(thisHost, process)
	if err != nil || local == nil {
		return orchd.Optional[string]{}, err
	}
	rowed, err := s.LiveProcessPids(ctx, orchd.HostId(process.Host))
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	set := make(map[int64]struct{}, len(rowed))
	for _, pid := range rowed {
		if pid != local.Pid {
			set[pid] = struct{}{}
		}
	}
	for _, ancestor := range processidentity.AncestorPids(ctx, int(local.Pid)) {
		if _, ok := set[int64(ancestor)]; !ok {
			continue
		}
		token, ok := processidentity.OSProbe{}.StartToken(ctx, ancestor)
		if !ok {
			continue
		}
		id, err := s.AgentIDByProcess(ctx, orchd.HostedProcess{Host: orchd.HostId(process.Host), Pid: int64(ancestor), StartToken: orchd.Some(token)})
		if err != nil {
			return orchd.Optional[string]{}, err
		}
		if id != nil {
			return orchd.Some(*id), nil
		}
	}
	return orchd.Optional[string]{}, nil
}
