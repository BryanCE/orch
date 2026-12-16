// Package processidentity proves that a pid still names the process instance orch recorded.
package processidentity

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// InstanceProbe observes a process instance: whether its pid lives and what its start token is.
type InstanceProbe interface {
	IsAlive(pid int) bool
	StartToken(pid int) (string, bool)
}

func linuxHasEnvironment(pid int, name, value string) bool {
	data, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "environ"))
	if err != nil {
		return false
	}
	for _, item := range strings.Split(string(data), "\x00") {
		if item == name+"="+value {
			return true
		}
	}
	return false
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
	var root orchd.Optional[int]
	for pid := range stamped {
		fields, ok := util.LinuxStatFields(pid)
		if !ok || len(fields) < 2 {
			continue
		}
		parent, err := strconv.Atoi(fields[1])
		if err != nil || stamped[parent] {
			continue
		}
		if !root.Set || pid < root.Value {
			root = orchd.Some(pid)
		}
	}
	return root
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

// ProcessStartToken reads the identity token of a process, if the OS allows it. It is read each time:
// a pid can be reused, and a remembered token would then name the process that held the pid before.
func ProcessStartToken(pid int) (string, bool) { return OSProbe{}.StartToken(pid) }

// RecordedInstanceIsLive tests liveness and, when available, the recorded start token.
func RecordedInstanceIsLive(process types.LocalProcess, probe InstanceProbe) bool {
	pid := int(process.Pid)
	if !probe.IsAlive(pid) {
		return false
	}
	if !process.StartToken.Set {
		return true
	}
	token, ok := probe.StartToken(pid)
	return ok && token == process.StartToken.Value
}

// OSProbe observes processes on the operating system here. A caller outside this package passes OSProbe{}.
type OSProbe struct{}

// IsAlive reports whether a pid is alive here.
func (OSProbe) IsAlive(pid int) bool { return util.PIDAlive(pid) }

// StartToken reads the start token of a pid here.
func (OSProbe) StartToken(pid int) (string, bool) { return util.StartToken(pid) }
