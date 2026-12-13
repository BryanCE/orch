// Package host contains host identity and shell helpers.
package host

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// HostOs is an operating system orch can be installed on.
type HostOs string

// HostOs values list the supported host operating systems.
var HostOsValues = []HostOs{HostOsLinux, HostOsWindows, HostOsDarwin}

const (
	HostOsLinux   HostOs = "linux"
	HostOsWindows HostOs = "windows"
	HostOsDarwin  HostOs = "darwin"
)

type Host struct {
	Os  HostOs `json:"os"`
	Wsl bool   `json:"wsl"`
}

// ShellArgv is the argv prefix that runs a shell line on a host.
type ShellArgv []string

// HostShell is where orch is installed on a host.
type HostShell string

const (
	HostShellPosix   HostShell = "posix"
	HostShellWsl     HostShell = "wsl"
	HostShellWindows HostShell = "windows"
)

// HostShells lists the host shell environments.
var HostShells = []HostShell{HostShellPosix, HostShellWsl, HostShellWindows}

// HostShellDialect is the dialect of the host shell.
type HostShellDialect string

const (
	HostShellDialectPosix HostShellDialect = "posix"
	HostShellDialectCmd   HostShellDialect = "cmd"
)

type HostId string

// AmbiguousCandidate is one target matched ambiguously.
type AmbiguousCandidate = types.AmbiguousCandidate

// HostIdFrom validates and returns a host id.
func HostIdFrom(value string) (HostId, error) {
	if !IsHostId(value) {
		encoded, _ := json.Marshal(value)
		return "", fmt.Errorf("not a host id: %s", encoded)
	}
	return HostId(value), nil
}

// IsHostId reports whether a value is a non-blank string with no surrounding space.
func IsHostId(value any) bool {
	s, ok := value.(string)
	return ok && s != "" && strings.TrimSpace(s) == s
}

// IsHostOs reports whether a value is one of the supported host operating systems.
func IsHostOs(value any) bool {
	s, ok := value.(string)
	return ok && (s == "linux" || s == "windows" || s == "darwin")
}

// HostOsCurrent returns the operating system for the current Go runtime.
func HostOsCurrent() HostOs {
	platform := runtime.GOOS
	if platform == "windows" {
		platform = "win32"
	}
	os, _ := HostOsOf(platform)
	return os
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
func HostShellOf(os HostOs) ShellArgv {
	if os == HostOsWindows {
		return ShellArgv{"cmd.exe", "/d", "/s", "/c"}
	}
	return ShellArgv{"sh", "-c"}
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
	return strings.TrimSpace(string(data))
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
