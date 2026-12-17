package processidentity

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ObservedHere validates and returns a process read from this host's operating system.
func ObservedHere(pid int64, startToken orchd.Optional[string]) (types.LocalProcess, error) {
	if pid <= 0 {
		return types.LocalProcess{}, fmt.Errorf("not a process id: %v", pid)
	}
	return types.LocalProcess{ProcessInstance: orchd.ProcessInstance{Pid: pid, StartToken: startToken}}, nil
}

// LocalProcessOf returns a recorded process as the operating system here sees it, or nil when it runs on another host.
func LocalProcessOf(thisHost hosts.Here, process orchd.HostedProcess) (*types.LocalProcess, error) {
	ids, err := thisHost.BoxIDs()
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		if id == process.Host {
			local, err := ObservedHere(process.Pid, process.StartToken)
			if err != nil {
				return nil, err
			}
			return &local, nil
		}
	}
	return nil, nil
}

// HostedHere names a process this host's operating system reported with this host's identity.
func HostedHere(thisHost hosts.Here, pid int64, startToken orchd.Optional[string]) (orchd.HostedProcess, error) {
	host, err := thisHost.Identity()
	if err != nil {
		return orchd.HostedProcess{}, err
	}
	return orchd.HostedProcess{Host: host.Id, Pid: pid, StartToken: startToken}, nil
}

// HostedPid records a process on this host by its pid: a caller on this machine names its own pid, and
// orchd reads the rest from the operating system.
func HostedPid(ctx context.Context, thisHost hosts.Here, pid int64) (orchd.HostedProcess, error) {
	var token orchd.Optional[string]
	if value, ok := (OSProbe{}).StartToken(ctx, int(pid)); ok {
		token = orchd.Some(value)
	}
	return HostedHere(thisHost, pid, token)
}
