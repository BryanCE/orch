// Package processidentity proves that a pid still names the process instance orch recorded.
package processidentity

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// InstanceProbe provides the OS observations used to prove a process instance.
type InstanceProbe struct {
	IsAlive    func(int) bool
	StartToken func(int) (string, bool)
}

func readProcessField(command string, args ...string) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, command, args...).Output()
	if err != nil {
		return "", false
	}
	value := js.Trim(string(output))
	return value, value != ""
}

// LinuxStatFields returns the fields after the command name in /proc/<pid>/stat.
func LinuxStatFields(pid int) ([]string, bool) {
	data, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	if err != nil {
		return nil, false
	}
	text := string(data)
	end := strings.LastIndex(text, ")")
	if end < 0 {
		return nil, false
	}
	return js.Fields(text[end+1:]), true
}

// LinuxStartTicks reads field 22 of /proc/<pid>/stat.
func LinuxStartTicks(pid int) (string, bool) {
	fields, ok := LinuxStatFields(pid)
	if !ok || len(fields) <= 19 {
		return "", false
	}
	return fields[19], true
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
func PidStampedWith(name, value string) *int {
	if runtime.GOOS != "linux" {
		return nil
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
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
	var root *int
	for pid := range stamped {
		fields, ok := LinuxStatFields(pid)
		if !ok || len(fields) < 2 {
			continue
		}
		parent, err := strconv.Atoi(fields[1])
		if err != nil || stamped[parent] {
			continue
		}
		if root == nil || pid < *root {
			value := pid
			root = &value
		}
	}
	return root
}

// LinuxTtyOf returns the terminal device a process writes to, or nil when unavailable.
func LinuxTtyOf(pid int) *string {
	if runtime.GOOS != "linux" {
		return nil
	}
	path, err := os.Readlink(filepath.Join("/proc", strconv.Itoa(pid), "fd/1"))
	if err != nil || !(strings.HasPrefix(path, "/dev/pts/") || strings.HasPrefix(path, "/dev/tty")) {
		return nil
	}
	return &path
}

var windowsChains = struct {
	sync.Mutex
	values map[int]cachedChain
}{values: make(map[int]cachedChain)}

type cachedChain struct {
	token string
	chain []int
}

var knownTokens = struct {
	sync.Mutex
	values map[int]string
}{values: make(map[int]string)}

// ProcessStartToken reads the identity token of a process, if the OS allows it.
func ProcessStartToken(pid int) (string, bool) { return knownStartToken(pid, osProbe) }

// FreshStartToken reads the token for a process just started by this orch.
func FreshStartToken(pid int) (string, bool) {
	knownTokens.Lock()
	delete(knownTokens.values, pid)
	knownTokens.Unlock()
	return knownStartToken(pid, osProbe)
}

func probeStartToken(pid int) (string, bool) {
	switch runtime.GOOS {
	case "linux":
		return LinuxStartTicks(pid)
	case "windows":
		return readProcessField("powershell", "-NoProfile", "-NonInteractive", "-Command", "(Get-Process -Id "+strconv.Itoa(pid)+").StartTime.Ticks")
	default:
		return readProcessField("ps", "-o", "lstart=", "-p", strconv.Itoa(pid))
	}
}
func parentPid(pid int) (int, bool) {
	var raw string
	var ok bool
	if runtime.GOOS == "linux" {
		fields, found := LinuxStatFields(pid)
		if found && len(fields) > 1 {
			raw, ok = fields[1], true
		}
	} else {
		raw, ok = readProcessField("ps", "-o", "ppid=", "-p", strconv.Itoa(pid))
	}
	parent, err := strconv.Atoi(raw)
	return parent, ok && err == nil && parent > 0
}
func knownStartToken(pid int, probe InstanceProbe) (string, bool) {
	knownTokens.Lock()
	token, ok := knownTokens.values[pid]
	knownTokens.Unlock()
	if ok {
		return token, true
	}
	token, ok = probe.StartToken(pid)
	if ok {
		knownTokens.Lock()
		knownTokens.values[pid] = token
		knownTokens.Unlock()
	}
	return token, ok
}

// AncestorPids returns pids above a process, nearest first.
func AncestorPids(pid int) []int {
	if runtime.GOOS == "windows" {
		return windowsAncestorPids(pid)
	}
	var chain []int
	for parent, ok := parentPid(pid); ok && parent != pid && !contains(chain, parent); parent, ok = parentPid(parent) {
		chain = append(chain, parent)
	}
	return chain
}
func windowsAncestorPids(pid int) []int {
	token, ok := ProcessStartToken(pid)
	windowsChains.Lock()
	known, found := windowsChains.values[pid]
	windowsChains.Unlock()
	if ok && found && known.token == token {
		return append([]int(nil), known.chain...)
	}
	script := "$p=" + strconv.Itoa(pid) + "; $seen=@{}; while ($true) { $p=(Get-CimInstance Win32_Process -Filter \"ProcessId=$p\").ParentProcessId; if (-not $p -or $seen[$p]) { break }; $seen[$p]=1; $p }"
	output, _ := readProcessField("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	var chain []int
	for _, part := range js.Fields(output) {
		n, err := strconv.Atoi(part)
		if err == nil && n > 0 {
			chain = append(chain, n)
		}
	}
	if ok {
		windowsChains.Lock()
		windowsChains.values[pid] = cachedChain{token, chain}
		windowsChains.Unlock()
	}
	return chain
}
func contains(values []int, v int) bool {
	for _, item := range values {
		if item == v {
			return true
		}
	}
	return false
}

// RecordedInstanceIsLive tests liveness and, when available, the recorded start token.
func RecordedInstanceIsLive(process types.LocalProcess, probe InstanceProbe) bool {
	pid := int(process.Pid)
	if !probe.IsAlive(pid) {
		knownTokens.Lock()
		delete(knownTokens.values, pid)
		knownTokens.Unlock()
		return false
	}
	if process.StartToken == nil {
		return true
	}
	token, ok := knownStartToken(pid, probe)
	return ok && token == *process.StartToken
}

var osProbe = InstanceProbe{IsAlive: ProcessIsAlive, StartToken: probeStartToken}

// OSProbe is the probe of the operating system here, for a caller outside this package.
var OSProbe = osProbe
