package host_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func currentOs() orchd.HostOs {
	switch runtime.GOOS {
	case "windows":
		return orchd.HostOsWindows
	case "darwin":
		return orchd.HostOsDarwin
	default:
		return orchd.HostOsLinux
	}
}
func TestRelease(t *testing.T) {
	got := host.Release()
	if runtime.GOOS != "linux" {
		if got != "" {
			t.Fatalf("Release() = %q off Linux", got)
		}
		return
	}
	data, err := os.ReadFile("/proc/sys/kernel/osrelease")
	if err != nil {
		t.Skip("no kernel release file")
	}
	if want := strings.TrimSpace(string(data)); got != want {
		t.Fatalf("Release() = %q, want %q", got, want)
	}
}

func TestNodeWords(t *testing.T) {
	for _, test := range []struct {
		goos, goarch, wantPlatform, wantArch string
	}{
		{goos: "linux", goarch: "amd64", wantPlatform: "linux", wantArch: "x64"},
		{goos: "darwin", goarch: "arm64", wantPlatform: "darwin", wantArch: "arm64"},
		{goos: "windows", goarch: "amd64", wantPlatform: "win32", wantArch: "x64"},
		{goos: "linux", goarch: "386", wantPlatform: "linux", wantArch: "ia32"},
	} {
		if got := host.NodePlatform(test.goos); got != test.wantPlatform {
			t.Fatalf("NodePlatform(%q) = %q, want %q", test.goos, got, test.wantPlatform)
		}
		if got := host.NodeArch(test.goarch); got != test.wantArch {
			t.Fatalf("NodeArch(%q) = %q, want %q", test.goarch, got, test.wantArch)
		}
	}
}

func TestHostParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/host.ts") {
		checkHostCall(t, c)
	}
}

// checkHostCall compares one parity call's result with the TypeScript one.
func checkHostCall(t *testing.T, c parity.Call) {
	switch c.Fn {
	case "hostIdFrom":
		got, err := host.HostIdFrom(parity.Arg[string](t, c, 0))
		parity.SameResult(t, c, got, err)
	case "hostOsOf":
		got, err := host.HostOsOf(parity.Arg[string](t, c, 0))
		parity.SameResult(t, c, got, err)
	case "isHostOs":
		var value orchd.JsonValue
		if err := json.Unmarshal(c.Args[0], &value); err != nil {
			t.Fatal(err)
		}
		parity.Same(t, c, host.IsHostOs(value))
	case "hostOs":
		parity.Same(t, c, host.HostOsCurrent())
	default:
		checkHostPlatform(t, c)
	}
}

// checkHostPlatform compares one platform parity call, such as the shell or the detected host, with the TypeScript one.
func checkHostPlatform(t *testing.T, c parity.Call) {
	switch c.Fn {
	case "hostShell":
		parity.Same(t, c, host.HostShellOf(currentOs()))
	case "hostShellDialect":
		parity.Same(t, c, host.HostShellDialectOf(currentOs()))
	case "isWsl":
		input := parity.Arg[struct {
			Release   string `json:"release"`
			WslDistro string `json:"wslDistro"`
		}](t, c, 0)
		parity.Same(t, c, host.IsWsl(input.Release, input.WslDistro))
	case "isNixOs":
		parity.Same(t, c, host.IsNixOs(currentOs(), func(path string) bool { _, err := os.Stat(path); return err == nil }))
	case "detectHost":
		release := ""
		if data, err := os.ReadFile("/proc/sys/kernel/osrelease"); err == nil {
			release = strings.TrimSpace(string(data))
		}
		parity.Same(t, c, host.DetectHost(currentOs(), release, os.Getenv("WSL_DISTRO_NAME")))
	default:
		t.Fatalf("unknown function %q", c.Fn)
	}
}
