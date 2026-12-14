// Package host contains host identity and shell helpers.
package host

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"runtime"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// HostOs is an operating system orch can be installed on.
type HostOs string

// HostOs values list the supported host operating systems.
var hostOsValues = []HostOs{HostOsLinux, HostOsWindows, HostOsDarwin}

const (
	HostOsLinux   HostOs = "linux"
	HostOsWindows HostOs = "windows"
	HostOsDarwin  HostOs = "darwin"
)

type Host struct {
	Os  HostOs `json:"os"`
	Wsl bool   `json:"wsl"`
}

// shellArgv is the argv prefix that runs a shell line on a host.
type shellArgv []string

// HostShell is where orch is installed on a host.
type HostShell string

const (
	HostShellPosix   HostShell = "posix"
	HostShellWsl     HostShell = "wsl"
	HostShellWindows HostShell = "windows"
)

// hostShells lists the host shell environments.
var hostShells = []HostShell{HostShellPosix, HostShellWsl, HostShellWindows}

// HostShellDialect is the dialect of the host shell.
type HostShellDialect string

const (
	HostShellDialectPosix HostShellDialect = "posix"
	HostShellDialectCmd   HostShellDialect = "cmd"
)

type hostId string

// ambiguousCandidate is one target matched ambiguously.
type ambiguousCandidate = types.AmbiguousCandidate

// HostIdFrom validates and returns a host id.
func HostIdFrom(value string) (hostId, error) {
	if !isHostId(value) {
		encoded, _ := json.Marshal(value)
		return "", fmt.Errorf("not a host id: %s", encoded)
	}
	return hostId(value), nil
}

// isHostId reports whether a value is a non-blank string with no surrounding space.
func isHostId(value any) bool {
	s, ok := value.(string)
	return ok && s != "" && js.Trim(s) == s
}

// IsHostOs reports whether a value is one of the supported host operating systems.
func IsHostOs(value any) bool {
	s, ok := value.(string)
	return ok && (s == "linux" || s == "windows" || s == "darwin")
}

// HostOsCurrent returns the operating system for the current Go runtime.
func HostOsCurrent() HostOs {
	os, _ := HostOsOf(NodePlatform(runtime.GOOS))
	return os
}

// NodePlatform returns the name Node gives the operating system goos: win32 for windows, and the
// same name for the rest.
func NodePlatform(goos string) string {
	if goos == "windows" {
		return "win32"
	}
	return goos
}

// NodeArch returns the name Node gives the processor goarch: x64 for amd64, ia32 for 386, and the
// same name for the rest.
func NodeArch(goarch string) string {
	switch goarch {
	case "amd64":
		return "x64"
	case "386":
		return "ia32"
	}
	return goarch
}

// HostOsOf returns the host operating system for a runtime platform name.
func HostOsOf(platform string) (HostOs, error) {
	switch platform {
	case "win32":
		return HostOsWindows, nil
	case "darwin":
		return HostOsDarwin, nil
	case "linux":
		return HostOsLinux, nil
	default:
		return "", fmt.Errorf("unsupported host OS %s", platform)
	}
}

// HostShell returns the argv prefix that runs one shell line on this host.
func HostShellOf(os HostOs) shellArgv {
	if os == HostOsWindows {
		return shellArgv{"cmd.exe", "/d", "/s", "/c"}
	}
	return shellArgv{"sh", "-c"}
}

// HostShellDialectOf returns the dialect of the shell HostShellOf runs.
func HostShellDialectOf(os HostOs) HostShellDialect {
	if os == HostOsWindows {
		return HostShellDialectCmd
	}
	return HostShellDialectPosix
}

// Release returns the operating system release string, as node's os.release does: the kernel release
// on Linux. Other systems give an empty string, which IsWsl never matches.
func Release() string {
	if runtime.GOOS != "linux" {
		return ""
	}
	data, err := os.ReadFile("/proc/sys/kernel/osrelease")
	if err != nil {
		return ""
	}
	return js.Trim(string(data))
}

// IsWsl reports whether a host is running under WSL.
func IsWsl(release, wslDistro string) bool {
	if wslDistro != "" {
		return true
	}
	return regexp.MustCompile(`(?i)microsoft|wsl`).MatchString(release)
}

// IsNixOs reports whether Linux has the NixOS marker.
func IsNixOs(os HostOs, exists func(string) bool) bool {
	return os == HostOsLinux && exists("/etc/NIXOS")
}

// DetectHost returns the host operating system and whether it is WSL.
func DetectHost(os HostOs, release, wslDistro string) Host {
	return Host{Os: os, Wsl: IsWsl(release, wslDistro)}
}
