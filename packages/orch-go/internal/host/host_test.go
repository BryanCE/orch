package host_test

import (
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/host"
)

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

// checkHostCall compares one parity call's result with the TypeScript one.

// checkHostPlatform compares one platform parity call, such as the shell or the detected host, with the TypeScript one.
