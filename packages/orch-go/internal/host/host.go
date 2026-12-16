// Package host contains host identity and shell helpers.
package host

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"runtime"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

type host struct {
	Os  orchd.HostOs `json:"os"`
	Wsl bool         `json:"wsl"`
}

// shellArgv is the argv prefix that runs a shell line on a host.
type shellArgv []string

// hostShellDialect is the dialect of the host shell.
type hostShellDialect string

const (
	hostShellDialectPosix hostShellDialect = "posix"
	hostShellDialectCmd   hostShellDialect = "cmd"
)

// hostIdFrom validates and returns a host id.
func hostIdFrom(value string) (orchd.HostId, error) {
	if !isHostId(value) {
		encoded, _ := json.Marshal(value)
		return "", fmt.Errorf("not a host id: %s", encoded)
	}
	return orchd.HostId(value), nil
}

// isHostId reports whether a value is a non-blank string with no surrounding space.
func isHostId(value string) bool {
	return value != "" && js.Trim(value) == value
}

// isJsonHostId reports whether a JSON value is a valid host id.
func isJsonHostId(value orchd.JsonValue) bool {
	text, ok := orchjson.JsonValueText(value)
	return ok && isHostId(text)
}

// isHostOs reports whether a value is one of the supported host operating systems.
func isHostOs(value orchd.JsonValue) bool {
	text, ok := orchjson.JsonValueText(value)
	return ok && IsHostOsName(orchd.HostOs(text))
}

// IsHostOsName reports whether value is a supported operating system name.
func IsHostOsName(value orchd.HostOs) bool {
	return value == orchd.HostOsLinux || value == orchd.HostOsWindows || value == orchd.HostOsDarwin
}

// HostOsCurrent returns the operating system for the current Go runtime.
func HostOsCurrent() orchd.HostOs {
	os, _ := hostOsOf(NodePlatform(runtime.GOOS))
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

// hostOsOf returns the host operating system for a runtime platform name.
func hostOsOf(platform string) (orchd.HostOs, error) {
	switch platform {
	case "win32":
		return orchd.HostOsWindows, nil
	case "darwin":
		return orchd.HostOsDarwin, nil
	case "linux":
		return orchd.HostOsLinux, nil
	default:
		return "", fmt.Errorf("unsupported host OS %s", platform)
	}
}

// HostShell returns the argv prefix that runs one shell line on this host.
func HostShellOf(os orchd.HostOs) shellArgv {
	if os == orchd.HostOsWindows {
		return shellArgv{"cmd.exe", "/d", "/s", "/c"}
	}
	return shellArgv{"sh", "-c"}
}

// HostShellDialectOf returns the dialect of the shell HostShellOf runs.
func HostShellDialectOf(os orchd.HostOs) hostShellDialect {
	if os == orchd.HostOsWindows {
		return hostShellDialectCmd
	}
	return hostShellDialectPosix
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
func IsNixOs(os orchd.HostOs, exists func(string) bool) bool {
	return os == orchd.HostOsLinux && exists("/etc/NIXOS")
}

// DetectHost returns the host operating system and whether it is WSL.
func DetectHost(os orchd.HostOs, release, wslDistro string) host {
	return host{Os: os, Wsl: IsWsl(release, wslDistro)}
}
