package processidentity

import (
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ObservedHere validates and returns a process read from this host's operating system.
func ObservedHere(pid int64, startToken *string) (types.LocalProcess, error) {
	if pid <= 0 {
		return types.LocalProcess{}, fmt.Errorf("not a process id: %v", pid)
	}
	return types.LocalProcess{ProcessInstance: orchd.ProcessInstance{Pid: pid, StartToken: startToken}}, nil
}

// LocalProcessOf returns a recorded process as the operating system here sees it, or nil when it runs on another host.
func LocalProcessOf(process orchd.HostedProcess) (*types.LocalProcess, error) {
	ids, err := hosts.BoxHostIDs()
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		if string(id) == process.Host {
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
func HostedHere(pid int64, startToken *string) (orchd.HostedProcess, error) {
	host, err := hosts.HostIdentity()
	if err != nil {
		return orchd.HostedProcess{}, err
	}
	return orchd.HostedProcess{Host: host.Id, Pid: pid, StartToken: startToken}, nil
}

// HostedPid records a process on this host by its pid: a caller on this machine names its own pid, and
// orchd reads the rest from the operating system.
func HostedPid(pid int64) (orchd.HostedProcess, error) {
	var token *string
	if value, ok := ProcessStartToken(int(pid)); ok {
		token = &value
	}
	return HostedHere(pid, token)
}

// OwnProcess records this process on this host.
func OwnProcess() (orchd.HostedProcess, error) {
	return HostedPid(int64(os.Getpid()))
}
