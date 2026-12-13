package host

import (
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func currentOs() HostOs {
	switch runtime.GOOS {
	case "windows":
		return HostOsWindows
	case "darwin":
		return HostOsDarwin
	default:
		return HostOsLinux
	}
}
func TestHostParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/host.ts") {
		switch c.Fn {
		case "hostIdFrom":
			got, err := HostIdFrom(parity.Arg[string](t, c, 0))
			if err != nil {
				parity.Same(t, c, err)
			} else {
				parity.Same(t, c, got)
			}
		case "isHostOs":
			parity.Same(t, c, IsHostOs(parity.Arg[any](t, c, 0)))
		case "hostOsOf":
			got, err := HostOsOf(parity.Arg[string](t, c, 0))
			if err != nil {
				parity.Same(t, c, err)
			} else {
				parity.Same(t, c, got)
			}
		case "hostOs":
			parity.Same(t, c, HostOsCurrent())
		case "hostShell":
			parity.Same(t, c, HostShellOf(currentOs()))
		case "hostShellDialect":
			parity.Same(t, c, HostShellDialectOf(currentOs()))
		case "isWsl":
			input := parity.Arg[struct {
				Release   string `json:"release"`
				WslDistro string `json:"wslDistro"`
			}](t, c, 0)
			parity.Same(t, c, IsWsl(input.Release, input.WslDistro))
		case "isNixOs":
			parity.Same(t, c, IsNixOs(currentOs(), func(path string) bool { _, err := os.Stat(path); return err == nil }))
		case "detectHost":
			release := ""
			if data, err := os.ReadFile("/proc/sys/kernel/osrelease"); err == nil {
				release = strings.TrimSpace(string(data))
			}
			parity.Same(t, c, DetectHost(currentOs(), release, os.Getenv("WSL_DISTRO_NAME")))
		default:
			t.Fatalf("unknown function %q", c.Fn)
		}
	}
}
