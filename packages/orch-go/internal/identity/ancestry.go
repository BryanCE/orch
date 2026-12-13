package identity

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/localprocess"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

// EnclosingAgent returns the nearest ancestor of process with a live row, or nil. Only the OS here can walk a
// process's ancestors, so a process on another host has none.
func EnclosingAgent(ctx context.Context, s *store.Store, process orchd.HostedProcess) (*string, error) {
	local, err := localprocess.LocalProcessOf(process)
	if err != nil || local == nil {
		return nil, err
	}
	rowed, err := s.LiveProcessPids(ctx, orchd.HostId(process.Host))
	if err != nil {
		return nil, err
	}
	set := make(map[int64]struct{}, len(rowed))
	for _, pid := range rowed {
		if pid != local.Pid {
			set[pid] = struct{}{}
		}
	}
	for _, ancestor := range processidentity.AncestorPids(int(local.Pid)) {
		if _, ok := set[int64(ancestor)]; !ok {
			continue
		}
		token, ok := processidentity.ProcessStartToken(ancestor)
		if !ok {
			continue
		}
		id, err := s.AgentIDByProcess(ctx, orchd.HostedProcess{Host: orchd.HostId(process.Host), Pid: int64(ancestor), StartToken: &token})
		if err != nil {
			return nil, err
		}
		if id != nil {
			return id, nil
		}
	}
	return nil, nil
}
