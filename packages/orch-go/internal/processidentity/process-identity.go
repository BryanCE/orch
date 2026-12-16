// Package processidentity proves that a pid still names the process instance orch recorded.
package processidentity

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// InstanceProbe observes a process instance: whether its pid lives and what its start token is.
type InstanceProbe interface {
	IsAlive(pid int) bool
	StartToken(ctx context.Context, pid int) (string, bool)
}

func linuxHasEnvironment(pid int, name, value string) bool {
	data, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "environ"))
	if err != nil {
		return false
	}
	return slices.Contains(strings.Split(string(data), "\x00"), name+"="+value)
}

var pidPattern = regexp.MustCompile(`^\d+$`)

// PidStampedWith returns the topmost live process whose environment carries name=value.
func PidStampedWith(name, value string) orchd.Optional[int] {
	if runtime.GOOS != "linux" {
		return orchd.Optional[int]{}
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return orchd.Optional[int]{}
	}
	stamped := pidsStampedWith(entries, name, value)
	var root orchd.Optional[int]
	for pid := range stamped {
		if hasStampedParent(pid, stamped) {
			continue
		}
		if !root.Set || pid < root.Value {
			root = orchd.Some(pid)
		}
	}
	return root
}

// pidsStampedWith is the set of pids among the /proc entries whose environment holds name=value.
func pidsStampedWith(entries []os.DirEntry, name, value string) map[int]bool {
	stamped := map[int]bool{}
	for _, entry := range entries {
		n := entry.Name()
		if !pidPattern.MatchString(n) {
			continue
		}
		pid, err := strconv.Atoi(n)
		if err == nil && pid > 0 && linuxHasEnvironment(pid, name, value) {
			stamped[pid] = true
		}
	}
	return stamped
}

// hasStampedParent reports whether the parent of pid is itself stamped. A process whose parent cannot
// be read counts as having one, so it is never taken as the root.
func hasStampedParent(pid int, stamped map[int]bool) bool {
	fields, ok := util.LinuxStatFields(pid)
	if !ok || len(fields) < 2 {
		return true
	}
	parent, err := strconv.Atoi(fields[1])
	return err != nil || stamped[parent]
}

// LinuxTtyOf returns the terminal device a process writes to, absent when unavailable.
func LinuxTtyOf(pid int) orchd.Optional[string] {
	if runtime.GOOS != "linux" {
		return orchd.Optional[string]{}
	}
	path, err := os.Readlink(filepath.Join("/proc", strconv.Itoa(pid), "fd/1"))
	if err != nil || !(strings.HasPrefix(path, "/dev/pts/") || strings.HasPrefix(path, "/dev/tty")) {
		return orchd.Optional[string]{}
	}
	return orchd.Some(path)
}

// RecordedInstanceIsLive tests liveness and, when available, the recorded start token.
func RecordedInstanceIsLive(ctx context.Context, process types.LocalProcess, probe InstanceProbe) bool {
	pid := int(process.Pid)
	if !probe.IsAlive(pid) {
		return false
	}
	if !process.StartToken.Set {
		return true
	}
	token, ok := probe.StartToken(ctx, pid)
	return ok && token == process.StartToken.Value
}

// OSProbe observes processes on the operating system here. A caller outside this package passes OSProbe{}.
type OSProbe struct{}

// IsAlive reports whether a pid is alive here.
func (OSProbe) IsAlive(pid int) bool { return util.PIDAlive(pid) }

// StartToken reads the start token of a pid here.
func (OSProbe) StartToken(ctx context.Context, pid int) (string, bool) {
	return util.StartToken(ctx, pid)
}
